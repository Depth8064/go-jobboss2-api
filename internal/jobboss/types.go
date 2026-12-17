package jobboss

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ListResponse is the common JobBOSS list envelope.
type ListResponse[T any] struct {
	Data []T `json:"Data"`
}

// SingleResponse is the common JobBOSS single-item envelope.
type SingleResponse[T any] struct {
	Data T `json:"Data"`
}

func (r *SingleResponse[T]) decodeOnPremisesPost(body []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(body, &object); err != nil {
		return err
	}
	if object == nil {
		return fmt.Errorf("expected a JSON object")
	}
	for key := range object {
		if strings.EqualFold(key, "Data") {
			return json.Unmarshal(body, r)
		}
	}
	return json.Unmarshal(body, &r.Data)
}

// UpdateResult describes the outcome of a successful PATCH/Update call.
type UpdateResult struct {
	StatusCode int  `json:"statusCode"`
	NoContent  bool `json:"noContent"`
}

// ProblemResponse models typical API error payload fields.
type ProblemResponse struct {
	Title   string `json:"Title,omitempty"`
	Status  int    `json:"Status,omitempty"`
	Detail  string `json:"Detail,omitempty"`
	TraceID string `json:"TraceId,omitempty"`
}
