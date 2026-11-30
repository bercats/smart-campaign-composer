package llm

import (
	"context"
	"errors"
)

// Scripted is the Client for tests. Each call, to either method, is answered with the next
// queued Reply, and its request is recorded. Scripted does not look at ctx, and it is not safe
// for concurrent use.
type Scripted struct {
	// Replies is the queue. A call removes the first element and returns its Text and Err as
	// they are. A call that finds the queue empty returns an empty text and an error that is
	// none of ErrRefused, ErrTruncated and ErrUnavailable.
	Replies []Reply
	// RuleRequests and ContentRequests hold the request of every call so far, in order,
	// including a call that found the queue empty.
	RuleRequests    []RuleRequest
	ContentRequests []ContentRequest
}

var _ Client = (*Scripted)(nil)

// Reply is what one call to a Scripted returns.
type Reply struct {
	Text string
	Err  error
}

func (s *Scripted) next() (string, error) {
	if len(s.Replies) == 0 {
		return "", errors.New("llm: the script has no reply left")
	}
	r := s.Replies[0]
	s.Replies = s.Replies[1:]
	return r.Text, r.Err
}

func (s *Scripted) GenerateRule(_ context.Context, req RuleRequest) (string, error) {
	s.RuleRequests = append(s.RuleRequests, req)
	return s.next()
}

// StreamContent passes a Text that is not empty to emit in one piece, then returns.
func (s *Scripted) StreamContent(_ context.Context, req ContentRequest, emit func(text string)) (string, error) {
	s.ContentRequests = append(s.ContentRequests, req)
	text, err := s.next()
	if text != "" {
		emit(text)
	}
	return text, err
}
