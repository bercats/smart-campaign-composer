// Package httpapi is the HTTP surface of the api service: routes, handlers and streams.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
)

type server struct{ db *pgxpool.Pool }

// New returns the API's routes. nginx maps /api/ onto them, so the browser sees /api/campaigns.
func New(db *pgxpool.Pool) http.Handler {
	s := &server{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /campaigns", s.create)
	mux.HandleFunc("GET /campaigns", s.list)
	mux.HandleFunc("GET /campaigns/{id}", s.get)
	mux.HandleFunc("POST /campaigns/{id}/audience", s.change(campaign.DeriveAudience))
	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
	mux.HandleFunc("POST /campaigns/{id}/approve", s.change(campaign.Approve))
	mux.HandleFunc("GET /campaigns/{id}/events", s.events)
	return mux
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Brief string `json:"brief"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in)
	if err != nil || strings.TrimSpace(in.Brief) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "brief is required"})
		return
	}
	c, err := campaign.Create(r.Context(), s.db, in.Brief)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	campaigns, err := campaign.List(r.Context(), s.db)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, campaigns)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	c, err := campaign.Get(r.Context(), s.db, pathID(r))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// change runs a status change and answers with the campaign as it is afterwards:
// 200 when the change happened, 409 with the current campaign when its status did not allow it.
func (s *server) change(apply func(context.Context, *pgxpool.Pool, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := pathID(r)
		applyErr := apply(r.Context(), s.db, id)
		if applyErr != nil && !errors.Is(applyErr, campaign.ErrConflict) {
			fail(w, applyErr)
			return
		}
		c, err := campaign.Get(r.Context(), s.db, id)
		if err != nil {
			fail(w, err) // 404: the conflict was a missing campaign
			return
		}
		if applyErr != nil {
			writeJSON(w, http.StatusConflict, map[string]any{"error": applyErr.Error(), "campaign": c})
			return
		}
		writeJSON(w, http.StatusOK, c)
	}
}

// fakeContent stands in for Claude until item 6.
var fakeContent = campaign.Content{
	SMS:          "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirim fırsatını kaçırma.",
	EmailSubject: "Sepetin için %30 indirim seni bekliyor",
	EmailBody: "Merhaba {{first_name}},\n\n" +
		"Sepetine eklediğin ürünler hâlâ seni bekliyor. Bu hafta sonuna kadar %30 indirimle alışverişini tamamlayabilirsin.\n\n" +
		"Görüşmek üzere!",
}

// contentEvent is one line of the content stream.
type contentEvent struct {
	Type  string `json:"type"` // "delta" or "failed"
	Field string `json:"field,omitempty"`
	Text  string `json:"text,omitempty"`
	Error string `json:"error,omitempty"`
}

// content streams the copy as newline-delimited JSON, a few letters per line, then stores it.
// It is a POST because it has a side effect; the client reads the body as a stream.
func (s *server) content(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := pathID(r)
	c, err := campaign.Get(ctx, s.db, id)
	if err == nil && c.Status != "audience_ready" {
		err = campaign.ErrConflict
	}
	if err != nil {
		fail(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	lines := json.NewEncoder(w)
	flush := http.NewResponseController(w).Flush
	for _, field := range []struct{ name, text string }{
		{"sms", fakeContent.SMS},
		{"email_subject", fakeContent.EmailSubject},
		{"email_body", fakeContent.EmailBody},
	} {
		letters := []rune(field.text) // cut between code points, never inside a multi-byte letter
		for i := 0; i < len(letters); i += 4 {
			lines.Encode(contentEvent{Type: "delta", Field: field.name, Text: string(letters[i:min(i+4, len(letters))])})
			flush()
			select {
			case <-ctx.Done():
				return // the client left: nothing is stored
			case <-time.After(40 * time.Millisecond):
			}
		}
	}
	if err := campaign.SaveContent(ctx, s.db, id, fakeContent); err != nil {
		slog.Error("save content", "campaign", id, "err", err)
		lines.Encode(contentEvent{Type: "failed", Error: "the content could not be saved"})
	}
}

// snapshot is one dashboard event.
type snapshot struct {
	Status string                    `json:"status"`
	Counts map[string]map[string]int `json:"counts"` // counts[channel][status]
}

func (s *server) snapshot(ctx context.Context, id int64) (snapshot, error) {
	c, err := campaign.Get(ctx, s.db, id)
	if err != nil {
		return snapshot{}, err
	}
	counts, err := campaign.Counts(ctx, s.db, id)
	return snapshot{Status: c.Status, Counts: counts}, err
}

// events sends a snapshot every second as server-sent events until the client leaves.
// Snapshots are stateless, so a reconnecting EventSource needs no replay.
func (s *server) events(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := pathID(r)
	snap, err := s.snapshot(ctx, id)
	if err != nil {
		fail(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flush := http.NewResponseController(w).Flush
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		data, _ := json.Marshal(snap)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flush()
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if snap, err = s.snapshot(ctx, id); err != nil {
			if ctx.Err() == nil {
				slog.Error("events snapshot", "campaign", id, "err", err)
			}
			return // the EventSource reconnects on its own
		}
	}
}

// pathID reads {id}. A malformed id becomes 0, which no campaign has, so the lookup answers 404.
func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// fail maps an error to a status code. Unexpected errors are logged and hidden from the client.
func fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal error"
	switch {
	case errors.Is(err, campaign.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, campaign.ErrConflict):
		status, message = http.StatusConflict, err.Error()
	default:
		slog.Error("request failed", "err", err)
	}
	writeJSON(w, status, map[string]string{"error": message})
}
