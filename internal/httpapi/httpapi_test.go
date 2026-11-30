//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
)

// envelope is the error body of docs/API.md.
type envelope struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Problems []struct {
			Field  *string `json:"field"`
			Code   string  `json:"code"`
			Limit  *int    `json:"limit"`
			Actual *int    `json:"actual"`
		} `json:"problems"`
	} `json:"error"`
	Campaign *struct {
		Status string `json:"status"`
	} `json:"campaign"`
}

// Errors that need no campaign state answer with the envelope, and a brief is measured in
// code points: 2,000 two-byte letters fit, 2,001 do not.
func TestErrorsUseTheEnvelope(t *testing.T) {
	api := httptest.NewServer(httpapi.New(db.Open(t)))
	defer api.Close()

	for name, tc := range map[string]struct {
		method, path, body string
		status             int
		code, problem      string
	}{
		"brief at the limit": {"POST", "/campaigns", `{"brief": "` + strings.Repeat("ş", 2000) + `"}`, http.StatusCreated, "", ""},
		"brief too long":     {"POST", "/campaigns", `{"brief": "` + strings.Repeat("ş", 2001) + `"}`, http.StatusUnprocessableEntity, "validation_failed", "too_long"},
		"blank brief":        {"POST", "/campaigns", `{"brief": "  "}`, http.StatusUnprocessableEntity, "validation_failed", "required"},
		"no body":            {"POST", "/campaigns", ``, http.StatusUnprocessableEntity, "validation_failed", "required"},
		"malformed JSON":     {"POST", "/campaigns", `{"brief": `, http.StatusBadRequest, "bad_request", ""},
		"unknown campaign":   {"GET", "/campaigns/999", ``, http.StatusNotFound, "not_found", ""},
	} {
		t.Run(name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, api.URL+tc.path, strings.NewReader(tc.body))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("want status %d, got %d", tc.status, resp.StatusCode)
			}
			if tc.code == "" {
				return
			}
			var env envelope
			if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
				t.Fatal(err)
			}
			if env.Error.Code != tc.code || env.Error.Message == "" || env.Error.Problems == nil || env.Campaign != nil {
				t.Fatalf("want code %q, a message, a problems list and a null campaign, got %+v", tc.code, env)
			}
			if tc.problem == "" {
				if len(env.Error.Problems) != 0 {
					t.Fatalf("want no problems, got %+v", env.Error.Problems)
				}
				return
			}
			if len(env.Error.Problems) != 1 {
				t.Fatalf("want one problem, got %+v", env.Error.Problems)
			}
			p := env.Error.Problems[0]
			if p.Code != tc.problem || p.Field == nil || *p.Field != "brief" {
				t.Fatalf("want problem %q on brief, got %+v", tc.problem, p)
			}
			if tooLong := tc.problem == "too_long"; tooLong != (p.Limit != nil) || tooLong != (p.Actual != nil) {
				t.Fatalf("limit and actual are set only for too_long, got %+v", p)
			}
			if p.Limit != nil && (*p.Limit != 2000 || *p.Actual != 2001) {
				t.Fatalf("want limit 2000 and actual 2001, got %d and %d", *p.Limit, *p.Actual)
			}
		})
	}
}

// The skeleton's status changes: a repeat answers 409 and writes nothing.
// Item 9's approval spec tests replace this: there a repeated approve answers the same 200.
func TestRepeatedAudienceAndApproveAnswer409AndAddNoRows(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	api := httptest.NewServer(httpapi.New(pool))
	defer api.Close()

	post := func(path string, want int) {
		t.Helper()
		resp, err := http.Post(api.URL+path, "application/json", strings.NewReader(`{"brief": "Son 30 günde sepetine ürün ekleyenler"}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("POST %s: want %d, got %d", path, want, resp.StatusCode)
		}
	}
	messages := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM messages`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	post("/campaigns", http.StatusCreated)
	post("/campaigns/1/audience", http.StatusOK)
	post("/campaigns/1/audience", http.StatusConflict)
	if n := messages(); n != 0 {
		t.Fatalf("audience wrote %d messages", n)
	}

	// Skip the content stream: it is slow on purpose, and this test is about approval.
	if err := campaign.SaveContent(ctx, pool, 1, campaign.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}); err != nil {
		t.Fatal(err)
	}
	post("/campaigns/1/approve", http.StatusOK)
	queued := messages()
	if queued != 6*2 { // the fixture's six users on two channels
		t.Fatalf("approve queued %d messages, want 12", queued)
	}
	post("/campaigns/1/approve", http.StatusConflict)
	if n := messages(); n != queued {
		t.Fatalf("repeated approve changed the queue from %d to %d messages", queued, n)
	}
}
