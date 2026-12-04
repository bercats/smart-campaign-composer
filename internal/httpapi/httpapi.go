// Package httpapi is the HTTP surface of the api service: routes, handlers and streams.
package httpapi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

type server struct {
	db  *pgxpool.Pool
	llm llm.Client
}

// New returns the API's routes. nginx maps /api/ onto them, so the browser sees /api/campaigns.
func New(db *pgxpool.Pool, client llm.Client) http.Handler {
	s := &server{db: db, llm: client}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	// The model layer's counters (internal/llm) and the Go runtime's. nginx does not pass it on.
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("POST /campaigns", s.create)
	mux.HandleFunc("GET /campaigns", s.list)
	mux.HandleFunc("GET /campaigns/{id}", s.get)
	mux.HandleFunc("POST /campaigns/{id}/audience", s.audience)
	mux.HandleFunc("POST /campaigns/{id}/content", s.content)
	mux.HandleFunc("PUT /campaigns/{id}/content", s.saveContent)
	mux.HandleFunc("POST /campaigns/{id}/content/check", s.checkContent)
	mux.HandleFunc("GET /campaigns/{id}/email-preview", s.emailPreview)
	mux.HandleFunc("POST /campaigns/{id}/approve", s.approve)
	mux.HandleFunc("POST /campaigns/{id}/cancel", s.cancel)
	mux.HandleFunc("GET /campaigns/{id}/events", s.events)

	// The app has no login, so where a request comes from is the only thing to go by. A page of
	// another site can POST here without the browser asking first, and this refuses it: by
	// Sec-Fetch-Site, or by Origin against Host in a browser that sends no such header.
	sameSite := http.NewCrossOriginProtection()
	sameSite.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusForbidden, "forbidden", "This request came from another site.", nil, nil)
	}))
	return sameSite.Handler(mux)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Brief string `json:"brief"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if !briefOK(w, in.Brief) {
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

// health says whether the database answers and which model layer does: 200, or 503 with the
// status "unavailable" when a ping gets no answer in two seconds. The demo fake's scenarios
// are listed only when the fake is what answers, so the page needs to know no marker.
func (s *server) health(w http.ResponseWriter, r *http.Request) {
	health := map[string]any{"status": "ok", "llm": "claude", "scenarios": []llm.Scenario{}}
	if _, fake := s.llm.(*llm.Demo); fake {
		health["llm"], health["scenarios"] = "fake", llm.Scenarios
	}
	status := http.StatusOK
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		slog.Error("health: the database does not answer", "err", err)
		health["status"], status = "unavailable", http.StatusServiceUnavailable
	}
	writeJSON(w, status, health)
}

// ruleDeadline bounds the whole derivation, every attempt included. It is below the 60 seconds
// after which nginx gives up on a response that has not started.
const ruleDeadline = 45 * time.Second

// audience asks the model for a rule, validates it against the values in the database and
// stores it. Nothing is saved unless the brief and the rule are both valid.
func (s *server) audience(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Brief *string `json:"brief"` // optional: an edited brief, saved together with its rule
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Brief != nil && !briefOK(w, *in.Brief) {
		return
	}
	id := pathID(r)
	c, err := campaign.Get(r.Context(), s.db, id)
	if err != nil {
		fail(w, err)
		return
	}
	if code := audienceBlocked(c); code != "" {
		conflict(w, c, code) // before the model is asked: its rule could not be stored
		return
	}
	allowed, err := campaign.AllowedValues(r.Context(), s.db)
	if err != nil {
		fail(w, err)
		return
	}
	brief := c.Brief
	if in.Brief != nil {
		brief = *in.Brief
	}
	ctx, cancel := context.WithTimeout(r.Context(), ruleDeadline)
	defer cancel()
	rule, err := llm.Rule(ctx, s.llm, brief, allowed)
	if nothing := (*llm.NothingApplies)(nil); errors.As(err, &nothing) {
		// Not a failure: no user in the database fits what the brief asks for. It is stored as a
		// rule without conditions, which matches nobody (campaign.Get).
		rule, err = segment.Rule{Conditions: []segment.Condition{}, Unmapped: nothing.Unmapped}, nil
	}
	if err != nil {
		ruleFailed(w, r, err)
		return
	}
	// The brief the model read is stored with its rule, edited or not: if another request
	// changed the brief meanwhile, the pair that is stored still belongs together.
	s.answer(w, r, id, campaign.DeriveAudience(r.Context(), s.db, id, brief, rule), audienceBlocked)
}

// audienceBlocked names what stops the audience of c from being derived, as a 409 code of
// docs/API.md, or "" when nothing does.
func audienceBlocked(c campaign.Campaign) string {
	switch {
	case !campaign.CanDeriveAudience(c.Status):
		return "wrong_status"
	case c.Generating:
		return "generating" // the copy being written is for the audience as it is
	}
	return ""
}

// ruleFailed answers for a rule that could not be had, in the codes of docs/API.md.
func ruleFailed(w http.ResponseWriter, r *http.Request, err error) {
	var failed *llm.Failed
	switch {
	case r.Context().Err() != nil:
		// The client left. Nobody reads an answer.
	case errors.As(err, &failed):
		// The marketer is shown why the last attempt was refused. Every attempt is in the log.
		slog.Info("no valid rule", "attempts", failed.Attempts)
		writeError(w, http.StatusUnprocessableEntity, "rule_invalid", "The brief could not be turned into an audience.",
			problemsOf(failed.Attempts[len(failed.Attempts)-1]), nil)
	case errors.Is(err, llm.ErrRefused):
		writeError(w, http.StatusUnprocessableEntity, "llm_refused", "Claude declined to work on this brief. Try wording it differently.", nil, nil)
	case errors.Is(err, llm.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		slog.Error("the model is unavailable", "err", err)
		writeError(w, http.StatusBadGateway, "llm_unavailable", "Claude could not be reached. Try again in a moment.", nil, nil)
	default:
		fail(w, err)
	}
}

// problemsOf turns the reasons of one attempt of the validation loop into the problems of
// docs/API.md.
func problemsOf(reasons []error) []problem {
	problems := []problem{}
	for _, reason := range reasons {
		var rule segment.Problem
		var copy content.Problem
		switch {
		case errors.As(reason, &rule):
			problems = append(problems, problem{Code: string(rule.Code), Message: rule.Message})
		case errors.As(reason, &copy):
			problems = append(problems, contentProblem(copy))
		case errors.Is(reason, llm.ErrTruncated):
			problems = append(problems, problem{Code: "truncated", Message: "Claude's reply was cut off before it was complete."})
		default:
			problems = append(problems, problem{Code: "invalid_reply", Message: "Claude's reply was not what was asked for."})
		}
	}
	return problems
}

// approve answers 200 for the approval and for every repeat of it: campaign.Approve is
// idempotent, so a double click and a client's retry get the campaign, not an error.
func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentVersion *int `json:"content_version"` // a pointer: 0 is a draft's version, not a missing one
	}
	if !readJSON(w, r, &in) || !versionGiven(w, in.ContentVersion) {
		return
	}
	id, version := pathID(r), *in.ContentVersion
	err := campaign.Approve(r.Context(), s.db, id, version)
	s.answer(w, r, id, err, func(c campaign.Campaign) string {
		switch {
		case errors.Is(err, campaign.ErrAudienceEmpty):
			return "audience_empty"
		case (c.Status == "content_ready" || c.ApprovedAt != nil) && c.ContentVersion != version:
			return "stale_version"
		}
		return "" // wrong_status: a draft, audience_ready or cancelled, whatever the version
	})
}

// cancel answers 200 for a repeat too (campaign.Cancel), and 409 wrong_status from sending on.
func (s *server) cancel(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	s.answer(w, r, id, campaign.Cancel(r.Context(), s.db, id), nil)
}

// answer finishes a change with the campaign as it is afterwards: 200 when the change
// happened, 409 with the current campaign when its state did not allow it. blocked names what
// stood in the way, given the campaign as it is now. Without it, or when it finds nothing any
// more, the answer is wrong_status.
func (s *server) answer(w http.ResponseWriter, r *http.Request, id int64, changeErr error, blocked func(campaign.Campaign) string) {
	if changeErr != nil && !errors.Is(changeErr, campaign.ErrConflict) {
		fail(w, changeErr)
		return
	}
	c, err := campaign.Get(r.Context(), s.db, id)
	if err != nil {
		fail(w, err) // 404: the conflict was a missing campaign
		return
	}
	if changeErr != nil {
		code := "wrong_status"
		if blocked != nil {
			code = cmp.Or(blocked(c), code)
		}
		conflict(w, c, code)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// events sends the campaign's snapshot as server-sent events: one at once, and then one a
// second while the campaign is sending. After a snapshot of any other status nothing moves
// any more, and the stream ends. Until then only the client ends it. Snapshots are stateless,
// so a reconnecting EventSource needs no replay.
func (s *server) events(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := pathID(r)
	snap, err := campaign.Progress(ctx, s.db, id)
	if err != nil {
		fail(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flush := http.NewResponseController(w).Flush
	// write sends a snapshot and says whether another one follows.
	write := func(snap campaign.Snapshot) bool {
		data, _ := json.Marshal(snap)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flush()
		return snap.Status == "sending"
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for more := write(snap); more; {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		// A snapshot that fails is skipped, and the stream stays open for the next one. Ending
		// it would have the browser reconnect, be answered 500 while the database is still
		// away, and then give up for good.
		if snap, err = campaign.Progress(ctx, s.db, id); err != nil {
			if ctx.Err() == nil {
				slog.Error("events snapshot", "campaign", id, "err", err)
			}
			continue
		}
		more = write(snap)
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

// readJSON decodes the request body into v. An empty body leaves v as it is, since some
// actions take an optional body. On a body it cannot read it answers 400 and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v)
	if err != nil && err != io.EOF {
		writeError(w, http.StatusBadRequest, "bad_request", "The request could not be read.", nil, nil)
		return false
	}
	return true
}

// problem is one broken rule, in the shape of docs/API.md. Field, Limit and Actual are null
// when they do not apply.
type problem struct {
	Field   *string `json:"field"`
	Code    string  `json:"code"`
	Message string  `json:"message"`
	Limit   *int    `json:"limit"`
	Actual  *int    `json:"actual"`
}

const briefLimit = 2000 // Unicode code points

// briefOK answers for a brief that cannot be saved, and returns false: 400 when it holds a NUL
// character, which a Postgres text cannot store, and 422 when it is empty or too long.
func briefOK(w http.ResponseWriter, brief string) bool {
	if strings.ContainsRune(brief, 0) {
		writeError(w, http.StatusBadRequest, "bad_request", "The request could not be read.", nil, nil)
		return false
	}
	if problems := briefProblems(brief); problems != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The brief needs a change.", problems, nil)
		return false
	}
	return true
}

// briefProblems checks a brief: not empty after trimming, and within the limit.
func briefProblems(brief string) []problem {
	n := utf8.RuneCountInString(brief)
	switch {
	case strings.TrimSpace(brief) == "":
		return []problem{{Field: new("brief"), Code: "required", Message: "Write a brief first."}}
	case n > briefLimit:
		return []problem{{
			Field: new("brief"), Code: "too_long", Limit: new(briefLimit), Actual: &n,
			Message: fmt.Sprintf("The brief is %d characters. The limit is %d.", n, briefLimit),
		}}
	}
	return nil
}

// writeError writes the error envelope of docs/API.md. problems is sent as [] when nil, and
// c, the current campaign, is sent only with a 409.
func writeError(w http.ResponseWriter, status int, code, message string, problems []problem, c *campaign.Campaign) {
	if problems == nil {
		problems = []problem{}
	}
	writeJSON(w, status, map[string]any{
		"error":    map[string]any{"code": code, "message": message, "problems": problems},
		"campaign": c,
	})
}

// conflicts holds the 409 codes of docs/API.md that say what stood in the way, with their
// sentence for the marketer.
var conflicts = map[string]string{
	"wrong_status":   "The campaign changed, and this action is no longer possible.",
	"generating":     "The messages are being written right now. Try again when that has finished.",
	"stale_version":  "The messages changed since this page loaded.",
	"audience_empty": "Nobody in this audience can be reached by SMS or email.",
}

// conflict answers 409 with the campaign as it is now, so the page can adopt it.
func conflict(w http.ResponseWriter, c campaign.Campaign, code string) {
	writeError(w, http.StatusConflict, code, conflicts[code], nil, &c)
}

// fail answers for an error that carries no campaign. Unexpected errors are logged and hidden
// from the client.
func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, campaign.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "This campaign does not exist.", nil, nil)
		return
	}
	slog.Error("request failed", "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "Something went wrong on our side.", nil, nil)
}
