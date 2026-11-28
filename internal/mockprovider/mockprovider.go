// Package mockprovider is the fake SMS and email provider the worker sends to.
package mockprovider

import (
	"io"
	"log/slog"
	"net/http"
)

// Handler accepts every message. Failures, rate limits and the delivery ledger arrive in item 10.
func Handler() http.Handler {
	accept := func(w http.ResponseWriter, r *http.Request) {
		slog.Info("accepted", "path", r.URL.Path, "idempotency_key", r.Header.Get("Idempotency-Key"))
		io.WriteString(w, `{"status":"accepted"}`)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sms", accept)
	mux.HandleFunc("POST /email", accept)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"status":"ok"}`)
	})
	return mux
}
