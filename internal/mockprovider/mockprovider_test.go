package mockprovider

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerAcceptsBothChannelsAndReportsHealth(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	for _, path := range []string{"/sms", "/email"} {
		resp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(`{"to":"x"}`))
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("POST %s: status %d, want 200", path, resp.StatusCode)
		}
	}

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /health: status %d, want 200", resp.StatusCode)
	}

	// A provider that answered GET /sms with 200 would hide a worker that used the wrong method.
	resp, err = http.Get(srv.URL + "/sms")
	if err != nil {
		t.Fatalf("GET /sms: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /sms: status %d, want 405", resp.StatusCode)
	}
}
