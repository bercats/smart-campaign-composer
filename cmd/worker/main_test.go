//go:build integration

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bercats/smart-campaign-composer/internal/db"
)

func TestHealthFollowsTheDatabase(t *testing.T) {
	pool := db.Open(t)
	check := func() (int, string) {
		rec := httptest.NewRecorder()
		health(pool)(rec, httptest.NewRequest("GET", "/health", nil))
		return rec.Code, rec.Body.String()
	}
	if code, body := check(); code != http.StatusOK || body != `{"status":"ok"}` {
		t.Errorf("with the database: %d %s", code, body)
	}
	pool.Close()
	if code, body := check(); code != http.StatusServiceUnavailable || body != `{"status":"unavailable"}` {
		t.Errorf("without the database: %d %s", code, body)
	}
}
