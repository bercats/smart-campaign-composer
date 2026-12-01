package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/llm"
)

const (
	// contentDeadline bounds a whole generation, every attempt included.
	contentDeadline = 2 * time.Minute
	// contentLease is how long a generation holds the campaign. It is longer than the deadline,
	// so a generation that is still running always holds its lease. After a crash it is how
	// long the campaign waits for the next one.
	contentLease = contentDeadline + 15*time.Second

	noteLimit = 500 // Unicode code points
)

// contentBlocked names what stops the copy of c from being written, as a 409 code of
// docs/API.md, or "" when nothing does. generation says whether a running generation stands
// in the way: it does for a second generation and for a save, and not for a check. version is
// the content_version a save or a generation carries.
func contentBlocked(c campaign.Campaign, generation bool, version *int) string {
	switch {
	case !campaign.CanWriteContent(c.Status):
		return "wrong_status"
	case generation && c.Generating:
		return "generating"
	case version != nil && *version != c.ContentVersion:
		return "stale_version"
	case c.Audience.SMS.Reachable+c.Audience.Email.Reachable == 0:
		return "audience_empty" // nobody matches, or nobody who matches gave consent
	}
	return ""
}

// forCopy loads the campaign for a request about its copy, with the longest first name of
// its audience, which the copy is measured with. When the campaign is missing or its state
// stands in the way, it answers and returns false.
func (s *server) forCopy(w http.ResponseWriter, r *http.Request, id int64, generation bool, version *int) (c campaign.Campaign, longest string, ok bool) {
	c, err := campaign.Get(r.Context(), s.db, id)
	if err != nil {
		fail(w, err)
		return c, "", false
	}
	if code := contentBlocked(c, generation, version); code != "" {
		conflict(w, c, code)
		return c, "", false
	}
	if longest, err = campaign.LongestFirstName(r.Context(), s.db, id); err != nil {
		fail(w, err)
		return c, "", false
	}
	return c, longest, true
}

// contentProblem is a problem of the copy in the shape of docs/API.md.
func contentProblem(p content.Problem) problem {
	out := problem{Field: &p.Field, Code: string(p.Code), Message: p.Message}
	if p.Code == content.TooLong {
		out.Limit, out.Actual = &p.Limit, &p.Actual
	}
	return out
}

// versionGiven answers 422 for a request that has to carry content_version and does not, and
// returns false.
func versionGiven(w http.ResponseWriter, version *int) bool {
	if version == nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The request needs a change.", []problem{{
			Field: new("content_version"), Code: "required", Message: "The version of the messages this page shows is missing.",
		}}, nil)
	}
	return version != nil
}

func contentProblems(found []content.Problem) []problem {
	problems := []problem{} // [] in JSON, never null
	for _, p := range found {
		problems = append(problems, contentProblem(p))
	}
	return problems
}

// content has the model write the copy and streams it as newline-delimited JSON, one event
// of docs/API.md per line. It is a POST because it has a side effect; the client reads the
// body as a stream. One generation runs per campaign: the lease is taken before the model is
// asked and given back when the stream ends, however it ends. The lease is taken only from the
// version the request names, so a generation never starts over copy its tab has not shown.
func (s *server) content(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentVersion *int   `json:"content_version"` // the version the tab that asks shows
		Note           string `json:"note"`            // optional: what the marketer asked of this version
	}
	if !readJSON(w, r, &in) || !versionGiven(w, in.ContentVersion) {
		return
	}
	if n := utf8.RuneCountInString(in.Note); n > noteLimit {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The note needs a change.", []problem{{
			Field: new("note"), Code: "too_long", Limit: new(noteLimit), Actual: &n,
			Message: fmt.Sprintf("The note is %d characters. The limit is %d.", n, noteLimit),
		}}, nil)
		return
	}
	id := pathID(r)
	lease, err := campaign.StartGeneration(r.Context(), s.db, id, *in.ContentVersion, contentLease)
	if err != nil {
		s.answer(w, r, id, err, func(c campaign.Campaign) string { return contentBlocked(c, true, in.ContentVersion) })
		return
	}
	defer func() {
		// Not the request's context: when the client left, the lease still has to go back.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		defer cancel()
		if err := campaign.EndGeneration(ctx, s.db, id, lease); err != nil {
			slog.Error("give back the generation lease", "campaign", id, "err", err)
		}
	}()
	// Read under the lease: while it is held the audience cannot be derived again and no edit
	// can be saved, so the brief and the longest name are those the copy is saved beside, and
	// the copy a note is about is the one this generation replaces, in the version the request named.
	c, longest, ok := s.forCopy(w, r, id, false, nil)
	if !ok {
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	lines := json.NewEncoder(w)
	flush := http.NewResponseController(w).Flush
	send := func(event map[string]any) {
		lines.Encode(event) // an error means the client left, and the context ends the generation
		flush()
	}
	var draft map[string]string // the texts of the attempt that is running, as the page has them
	ctx, cancel := context.WithTimeout(r.Context(), contentDeadline)
	defer cancel()
	copy, err := llm.Content(ctx, s.llm, c.Brief, in.Note, c.Content, longest, func(e llm.Event) {
		switch {
		case e.Text != "":
			draft[e.Field] += e.Text
			send(map[string]any{"type": "delta", "field": e.Field, "text": e.Text})
		case e.Rejected != nil:
			send(map[string]any{"type": "invalid", "attempt": e.Attempt, "problems": problemsOf(e.Rejected)})
		default:
			draft = map[string]string{content.FieldSMS: "", content.FieldEmailSubject: "", content.FieldEmailBody: ""}
			send(map[string]any{"type": "attempt", "attempt": e.Attempt, "max_attempts": llm.MaxAttempts})
		}
	})
	if err == nil {
		// Fenced by the lease and by the status: an approval or a cancellation that came
		// meanwhile wins, and then nothing is saved.
		err = campaign.SaveGenerated(ctx, s.db, id, lease, copy, content.Measure(copy, longest))
	}
	if err == nil {
		if c, err = campaign.Get(ctx, s.db, id); err == nil {
			send(map[string]any{"type": "validated", "campaign": c})
			return
		}
	}

	failed := map[string]any{"type": "failed", "problems": []problem{}, "draft": nil, "campaign": nil}
	var invalid *llm.Failed
	switch {
	case r.Context().Err() != nil:
		return // the client left: nobody reads an answer, and nothing was saved
	case errors.Is(err, campaign.ErrConflict):
		failed["code"], failed["message"] = "conflict", "The campaign changed while the messages were being written."
		if c, err := campaign.Get(ctx, s.db, id); err == nil {
			failed["campaign"] = c
		}
	case errors.As(err, &invalid):
		// The marketer is shown why the last attempt was refused. Every attempt is in the log.
		slog.Info("no valid content", "campaign", id, "attempts", invalid.Attempts)
		failed["code"], failed["message"] = "invalid_output", "Claude couldn't write messages that pass the checks."
		failed["problems"], failed["draft"] = problemsOf(invalid.Attempts[len(invalid.Attempts)-1]), draft
	case errors.Is(err, llm.ErrRefused):
		failed["code"], failed["message"] = "llm_refused", "Claude declined to work on this brief. Try wording it differently."
	case errors.Is(err, llm.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		slog.Error("the model is unavailable", "campaign", id, "err", err)
		failed["code"], failed["message"] = "llm_unavailable", "Claude could not be reached. Try again in a moment."
	default:
		slog.Error("content generation failed", "campaign", id, "err", err)
		failed["code"], failed["message"] = "internal", "Something went wrong on our side."
	}
	send(failed)
}

// checkContent validates edited copy against the campaign's audience and saves nothing. The
// editor's counters are these numbers: the backend is the only one that measures.
func (s *server) checkContent(w http.ResponseWriter, r *http.Request) {
	var in content.Content
	if !readJSON(w, r, &in) {
		return
	}
	_, longest, ok := s.forCopy(w, r, pathID(r), false, nil)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"problems": contentProblems(content.Validate(in, longest)),
		"lengths":  content.Measure(in, longest),
	})
}

// saveContent stores copy the marketer edited. Copy with a problem is refused whole, so
// what is stored is always valid.
func (s *server) saveContent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ContentVersion *int `json:"content_version"` // the version the editor started from
		content.Content
	}
	if !readJSON(w, r, &in) {
		return
	}
	if strings.ContainsRune(in.SMS+in.EmailSubject+in.EmailBody, 0) { // Postgres cannot store it
		writeError(w, http.StatusBadRequest, "bad_request", "The request could not be read.", nil, nil)
		return
	}
	if !versionGiven(w, in.ContentVersion) {
		return
	}
	id := pathID(r)
	_, longest, ok := s.forCopy(w, r, id, true, in.ContentVersion)
	if !ok {
		return
	}
	if problems := content.Validate(in.Content, longest); len(problems) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "The messages need a change.", contentProblems(problems), nil)
		return
	}
	err := campaign.SaveContent(r.Context(), s.db, id, *in.ContentVersion, in.Content, content.Measure(in.Content, longest))
	s.answer(w, r, id, err, func(c campaign.Campaign) string { return contentBlocked(c, true, in.ContentVersion) })
}

// emailPreview serves the saved email in the layout, for the first person of the sample: the
// HTML the worker sends to that person. The page shows it in a sandboxed iframe.
func (s *server) emailPreview(w http.ResponseWriter, r *http.Request) {
	c, err := campaign.Get(r.Context(), s.db, pathID(r))
	if err != nil {
		fail(w, err)
		return
	}
	if c.Content == nil {
		writeError(w, http.StatusNotFound, "not_found", "This campaign has no messages yet.", nil, nil)
		return
	}
	subject, body := c.Content.EmailSubject, c.Content.EmailBody
	if len(c.Audience.Sample) > 0 { // with nobody in the sample the variable is shown as written
		name := c.Audience.Sample[0].FirstName
		subject, body = content.Render(subject, name), content.Render(body, name)
	}
	html, err := content.Email(subject, body)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The layout holds no script and loads nothing. This keeps it so even opened outside the iframe.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.Write([]byte(html))
}
