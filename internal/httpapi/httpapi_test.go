//go:build integration

package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/db"
	"github.com/bercats/smart-campaign-composer/internal/httpapi"
)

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
