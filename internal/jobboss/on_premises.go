package jobboss

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// OnPremisesCredentials identifies a registered local API user.
// PasswordHash is the secret returned by RegisterOnPremises, not the user's password.
type OnPremisesCredentials struct {
	APIKey            string
	Username          string
	PasswordHash      string
	AllowInsecureHTTP bool
}

// NewOnPremisesClient creates a client using local registration credentials.
// Config.BaseURL must identify the installed application, including its virtual directory.
func NewOnPremisesClient(cfg Config, credentials OnPremisesCredentials) (*Client, error) {
	if err := validateOnPremisesConfig(cfg, credentials, credentials.PasswordHash); err != nil {
		return nil, err
	}
	cfg.HTTPClient = onPremisesHTTPClient(cfg.HTTPClient)
	c := NewClient(cfg)
	c.tokenURL, _ = buildAPIURL(cfg.BaseURL, "/api/v1/login")
	c.onPremises = &credentials
	return c, nil
}

// RegisterOnPremises registers a local user and returns the password hash used for login.
// Registration sends the API key and password as query parameters, as required by the API.
func RegisterOnPremises(ctx context.Context, cfg Config, credentials OnPremisesCredentials, password string) (string, error) {
	if err := validateOnPremisesConfig(cfg, credentials, password); err != nil {
		return "", err
	}
	return onPremisesAuth(ctx, onPremisesHTTPClient(cfg.HTTPClient), cfg.BaseURL, "/api/v1/register", credentials, password)
}

func validateOnPremisesConfig(cfg Config, credentials OnPremisesCredentials, password string) error {
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u == nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && u.Scheme != "http") ||
		strings.Contains(u.Path, "\\") || (u.Path != "" && path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") && u.Path != "/") {
		return fmt.Errorf("on-premises base URL must be an absolute HTTP(S) URL without credentials, query, or fragment")
	}
	if u.Scheme == "http" && !credentials.AllowInsecureHTTP {
		return fmt.Errorf("on-premises HTTP requires explicit AllowInsecureHTTP opt-in")
	}
	if credentials.APIKey == "" || credentials.Username == "" || password == "" {
		return fmt.Errorf("on-premises API key, username, and password or password hash are required")
	}
	return nil
}

func onPremisesHTTPClient(client *http.Client) *http.Client {
	if client == nil {
		client = &http.Client{Timeout: defaultHTTPTimeout}
	}
	copy := *client
	copy.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &copy
}

func (c *Client) validateOnPremisesTarget(target string) error {
	base, err := url.Parse(c.baseURL)
	if err != nil {
		return fmt.Errorf("invalid on-premises base URL")
	}
	u, err := url.Parse(target)
	if err != nil || u.Scheme != base.Scheme || u.Host != base.Host ||
		!strings.HasPrefix(u.Path, strings.TrimSuffix(base.Path, "/")+"/") ||
		strings.Contains(u.Path, "\\") ||
		(path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") && u.Path != "/") ||
		u.User != nil || u.Fragment != "" {
		return fmt.Errorf("on-premises request must stay within the configured application URL")
	}
	return nil
}

func (c *Client) onPremisesAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.accessToken != "" {
		return c.accessToken, nil
	}
	token, err := onPremisesAuth(ctx, c.httpClient, c.baseURL, "/api/v1/login", *c.onPremises, c.onPremises.PasswordHash)
	if err != nil {
		return "", err
	}
	c.accessToken = token
	c.tokenExpiry = time.Time{}
	return token, nil
}

func onPremisesAuth(ctx context.Context, client *http.Client, baseURL, endpoint string, credentials OnPremisesCredentials, password string) (string, error) {
	target, err := buildAPIURL(baseURL, endpoint)
	if err != nil {
		return "", fmt.Errorf("construct on-premises authentication URL: %w", err)
	}
	u, _ := url.Parse(target) // buildAPIURL has already parsed the URL.
	q := u.Query()
	q.Set("apiKey", credentials.APIKey)
	q.Set("username", credentials.Username)
	q.Set("password", password)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("create on-premises authentication request")
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("on-premises authentication request failed: %w", ctx.Err())
		}
		return "", fmt.Errorf("on-premises authentication request failed; check connectivity and context")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("on-premises authentication failed with HTTP status %d", resp.StatusCode)
	}
	var result struct {
		Result       string `json:"result"`
		ErrorMessage string `json:"errorMessage"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, defaultResponseBodySize)).Decode(&result); err != nil {
		return "", fmt.Errorf("decode on-premises authentication response: %w", err)
	}
	if result.ErrorMessage != "" || result.Result == "" {
		return "", fmt.Errorf("on-premises authentication was rejected or returned an empty result")
	}
	return result.Result, nil
}
