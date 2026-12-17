package jobboss

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestOnPremisesRegistrationAndAuthenticatedRequests(t *testing.T) {
	var mu sync.Mutex
	logins := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/E2Shop/api/v1/register", "/E2Shop/api/v1/login":
			if r.Method != http.MethodPost || r.URL.Query().Get("apiKey") != "key +&" || r.URL.Query().Get("username") != "user" {
				t.Errorf("unexpected authentication request: %s %s", r.Method, r.URL.Path)
			}
			if r.URL.Path == "/E2Shop/api/v1/register" {
				if r.URL.Query().Get("password") != "plain & password" {
					t.Error("registration password not encoded correctly")
				}
				fmt.Fprint(w, `{"result":"hashed-password","errorMessage":null}`)
				return
			}
			if r.URL.Query().Get("password") != "hashed-password" {
				t.Error("expected registered hash")
			}
			mu.Lock()
			logins++
			n := logins
			mu.Unlock()
			fmt.Fprintf(w, `{"result":"token-%d","errorMessage":null}`, n)
		case "/E2Shop/api/v1/orders":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				fmt.Fprint(w, `{"orderNumber":"SO-100"}`)
				return
			}
			if r.Header.Get("Authorization") == "Bearer token-1" && r.URL.Query().Get("refresh") == "true" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer token-") {
				t.Error("missing local bearer token")
			}
			fmt.Fprint(w, `{"Data":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cfg := Config{BaseURL: server.URL + "/E2Shop", HTTPClient: server.Client(), MaxRetries: -1}
	credentials := OnPremisesCredentials{APIKey: "key +&", Username: "user", AllowInsecureHTTP: true}
	hash, err := RegisterOnPremises(context.Background(), cfg, credentials, "plain & password")
	if err != nil || hash != "hashed-password" {
		t.Fatalf("register: hash=%q error=%v", hash, err)
	}
	credentials.PasswordHash = hash
	client, err := NewOnPremisesClient(cfg, credentials)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetOrders(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetOrders(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(context.Background(), "/api/v1/orders?refresh=true", nil); err != nil {
		t.Fatal(err)
	}
	order, err := client.CreateOrder(context.Background(), OrderCreate{CustomerCode: "customer"})
	if err != nil || order.Data.OrderNumber != "SO-100" {
		t.Fatalf("bare create response: order=%+v error=%v", order, err)
	}
	if logins != 2 {
		t.Fatalf("expected cached token and one refresh, got %d logins", logins)
	}
}

func TestOnPremisesPostResponses(t *testing.T) {
	for _, tc := range []struct {
		body string
		want string
		fail bool
	}{
		{`{"Data":{"orderNumber":"wrapped"}}`, "wrapped", false},
		{`{"orderNumber":"bare"}`, "bare", false},
		{`null`, "", true},
		{`{`, "", true},
		{`{"orderNumber":42}`, "", true},
	} {
		t.Run(tc.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/login" {
					fmt.Fprint(w, `{"result":"token"}`)
				} else {
					fmt.Fprint(w, tc.body)
				}
			}))
			defer server.Close()
			client, err := NewOnPremisesClient(Config{BaseURL: server.URL}, OnPremisesCredentials{APIKey: "k", Username: "u", PasswordHash: "p", AllowInsecureHTTP: true})
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.CreateOrder(context.Background(), OrderCreate{})
			if (err != nil) != tc.fail || result.Data.OrderNumber != tc.want {
				t.Fatalf("result=%+v error=%v", result, err)
			}
		})
	}
}

func TestOnPremisesValidationAndTargetIsolation(t *testing.T) {
	creds := OnPremisesCredentials{APIKey: "key", Username: "user", PasswordHash: "hash"}
	for _, base := range []string{"", "://bad", "https://u:p@example.test", "https://example.test/a?x=1", "https://example.test/a#f", "ftp://example.test", "https://example.test/a/../b", "https://example.test/a%5cb"} {
		if _, err := NewOnPremisesClient(Config{BaseURL: base}, creds); err == nil {
			t.Errorf("expected invalid base URL %q", base)
		}
	}
	if _, err := NewOnPremisesClient(Config{BaseURL: "http://example.test"}, creds); err == nil {
		t.Error("expected HTTP opt-in error")
	}
	for _, c := range []OnPremisesCredentials{{Username: "u", PasswordHash: "p"}, {APIKey: "k", PasswordHash: "p"}, {APIKey: "k", Username: "u"}} {
		if _, err := NewOnPremisesClient(Config{BaseURL: "https://example.test"}, c); err == nil {
			t.Error("expected missing credential error")
		}
	}
	if _, err := RegisterOnPremises(context.Background(), Config{BaseURL: "https://example.test"}, creds, ""); err == nil {
		t.Error("expected missing registration password error")
	}
	calls := 0
	client, err := NewOnPremisesClient(Config{BaseURL: "https://example.test/app", HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("unexpected request")
	})}}, creds)
	if err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"https://other.test/app/api/v1/orders", "https://example.test/other", "/../other", "/%2e%2e/other", "/x%5c..%5cother"} {
		if _, err := client.Get(context.Background(), endpoint, nil); err == nil {
			t.Errorf("expected target isolation for %q", endpoint)
		}
	}
	if calls != 0 {
		t.Errorf("disallowed targets made %d HTTP requests", calls)
	}
}

func TestOnPremisesEscapedResourceIdentifier(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/api/v1/login" {
			fmt.Fprint(w, `{"result":"token"}`)
			return
		}
		if r.URL.EscapedPath() != "/app/api/v1/orders/PO%2F123" {
			t.Errorf("unexpected escaped path: %s", r.URL.EscapedPath())
		}
		fmt.Fprint(w, `{"Data":{"orderNumber":"PO/123"}}`)
	}))
	defer server.Close()
	client, err := NewOnPremisesClient(Config{BaseURL: server.URL + "/app"}, OnPremisesCredentials{APIKey: "k", Username: "u", PasswordHash: "p", AllowInsecureHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	order, err := client.GetOrderByNumber(context.Background(), "PO/123", nil)
	if err != nil || order.Data.OrderNumber != "PO/123" {
		t.Fatalf("order=%+v error=%v", order, err)
	}
}

func TestOnPremisesAuthenticationErrorsAreSanitized(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"redirect", http.StatusFound, ""},
		{"server error", http.StatusInternalServerError, "secret"},
		{"invalid JSON", http.StatusOK, "{"},
		{"rejected", http.StatusOK, `{"errorMessage":"secret"}`},
		{"empty result", http.StatusOK, `{"result":""}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://other.test")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			creds := OnPremisesCredentials{APIKey: "secret", Username: "user", PasswordHash: "secret", AllowInsecureHTTP: true}
			client, err := NewOnPremisesClient(Config{BaseURL: server.URL, HTTPClient: server.Client()}, creds)
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.AccessToken(context.Background())
			if err == nil || strings.Contains(err.Error(), "secret") {
				t.Fatalf("expected sanitized error, got %v", err)
			}
		})
	}
	client, err := NewOnPremisesClient(Config{BaseURL: "https://example.test", HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("secret")
	})}}, OnPremisesCredentials{APIKey: "secret", Username: "user", PasswordHash: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.AccessToken(context.Background()); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("expected sanitized transport error, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.AccessToken(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestOnPremisesRejectsAPIRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/login" {
			fmt.Fprint(w, `{"result":"token"}`)
			return
		}

		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer server.Close()
	client, err := NewOnPremisesClient(Config{BaseURL: server.URL}, OnPremisesCredentials{APIKey: "k", Username: "u", PasswordHash: "p", AllowInsecureHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(context.Background(), "/api/v1/orders", nil); err == nil {
		t.Fatal("expected API redirect error")
	}
}

func TestOnPremisesInvalidInternalRequest(t *testing.T) {
	client := &Client{baseURL: "://invalid"}
	if err := client.validateOnPremisesTarget("https://example.test"); err == nil {
		t.Fatal("expected invalid base URL error")
	}
	if _, err := onPremisesAuth(context.Background(), http.DefaultClient, "://invalid", "/api/v1/login", OnPremisesCredentials{}, ""); err == nil {
		t.Fatal("expected authentication URL error")
	}
	if _, err := onPremisesAuth(nil, http.DefaultClient, "https://example.test", "/api/v1/login", OnPremisesCredentials{}, ""); err == nil {
		t.Fatal("expected request construction error")
	}
}
