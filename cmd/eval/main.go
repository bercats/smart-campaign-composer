// Command eval measures the two Claude calls on the briefs of golden.json: which model and
// effort each call should use by default, and whether the prompts hold on more than the
// case's example. docs/evals.md says what is measured and how a default is chosen.
//
// It makes paid calls to the Claude API and needs ANTHROPIC_API_KEY. It is never part of
// make test. Every trial goes through llm.Rule or llm.Content over the Claude adapter, so the
// prompts, the schema, the validators and the retry loop are the ones the product runs.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/llm"
	"github.com/bercats/smart-campaign-composer/internal/segment"
)

//go:embed golden.json
var golden []byte

// prices are list prices in USD per million tokens, input and output. docs/evals.md has the
// date they were read. A model without a price is not run.
var prices = map[string][2]float64{
	"claude-haiku-5-5":  {0.10, 0.50},
	"claude-sonnet-5-5": {2, 10},
}

// longestFirstName is the longest first name of the seed (cmd/setup/seed.sql). The copy is
// validated with it, as the product validates with the longest name of the audience.
const longestFirstName = "Abdurrahman Muhammed"

// trial is one call of llm.Rule or llm.Content, and one line of the results file.
type trial struct {
	Call   string `json:"call"` // rule or copy
	Model  string `json:"model"`
	Effort string `json:"effort"` // empty is the model's own default
	Case   string `json:"case"`
	Repeat int    `json:"repeat"`

	Served      string   `json:"served"`       // the model the API says answered
	StopReasons []string `json:"stop_reasons"` // one per reply
	Attempts    int      `json:"attempts"`     // replies the validation loop asked for
	Retries     int      `json:"sdk_retries"`  // requests the SDK sent again after a 429 or 5xx
	In          int      `json:"input_tokens"` // summed over the attempts
	Out         int      `json:"output_tokens"`
	Thinking    int      `json:"thinking_tokens"` // the part of Out that was thinking
	Millis      int64    `json:"ms"`
	FirstMillis int64    `json:"first_text_ms,omitempty"` // copy only: until the first text of a field

	Outcome string           `json:"outcome"` // rule: rule, nothing_applies, invalid. copy: valid, invalid. Both: error
	Error   string           `json:"error,omitempty"`
	Rule    *segment.Rule    `json:"rule,omitempty"`
	Copy    *content.Content `json:"copy,omitempty"`
	Checks  map[string]bool  `json:"checks"`
	Found   string           `json:"found,omitempty"` // what a failed check of the copy found
}

func (t trial) usd() float64 {
	p := prices[t.Model]
	return (float64(t.In)*p[0] + float64(t.Out)*p[1]) / 1e6
}

func main() {
	models := flag.String("models", "claude-haiku-5-5,claude-sonnet-5-5", "models to compare, comma separated")
	effort := flag.String("effort", "", "effort of both calls; empty leaves it to the model's default")
	repeats := flag.Int("repeats", 3, "repeats of every case")
	only := flag.String("cases", "", "case ids, comma separated; empty runs every case")
	calls := flag.String("calls", "rule,copy", "the calls to run")
	name := flag.String("name", "results", "the name of the output files")
	out := flag.String("out", "docs/evals", "the directory of the output files")
	parallel := flag.Int("parallel", 4, "trials that run at once")
	maxUSD := flag.Float64("max-usd", 10, "start no further trial once this much is spent at list price")
	flag.Parse()

	key := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	if key == "" {
		log.Fatal("ANTHROPIC_API_KEY is not set. The eval calls the Claude API.")
	}
	var cases []testCase
	if err := json.Unmarshal(golden, &cases); err != nil {
		log.Fatal("golden.json: ", err)
	}
	// What a flag can get wrong is found here, before the first paid call.
	for _, model := range strings.Split(*models, ",") {
		if _, ok := prices[model]; !ok {
			log.Fatalf("-models: no list price for %q: add it to prices", model)
		}
	}
	for _, call := range strings.Split(*calls, ",") {
		if call != "rule" && call != "copy" {
			log.Fatalf("-calls: %q is neither rule nor copy", call)
		}
	}
	if *only != "" {
		ids := strings.Split(*only, ",")
		for _, id := range ids {
			if !slices.ContainsFunc(cases, func(c testCase) bool { return c.ID == id }) {
				log.Fatalf("-cases: golden.json has no case %q", id)
			}
		}
		cases = slices.DeleteFunc(cases, func(c testCase) bool { return !slices.Contains(ids, c.ID) })
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal("-out: ", err)
	}

	var (
		mu      sync.Mutex
		trials  []trial
		spent   float64
		skipped int
		wg      sync.WaitGroup
		slots   = make(chan struct{}, *parallel)
	)
	for _, model := range strings.Split(*models, ",") {
		for _, c := range cases {
			for _, call := range strings.Split(*calls, ",") {
				if call == "rule" && c.Rule == nil || call == "copy" && c.Content == nil {
					continue
				}
				for repeat := 1; repeat <= *repeats; repeat++ {
					wg.Add(1)
					slots <- struct{}{}
					go func() {
						defer wg.Done()
						defer func() { <-slots }()
						mu.Lock()
						over := spent >= *maxUSD
						mu.Unlock()
						if over {
							mu.Lock()
							skipped++
							mu.Unlock()
							return
						}
						t := run(context.Background(), key, model, *effort, call, c, repeat)
						mu.Lock()
						defer mu.Unlock()
						trials = append(trials, t)
						spent += t.usd()
						fmt.Fprintf(os.Stderr, "%-5s %-18s %-22s %d  %-15s correct=%-5v %5.1fs  $%.4f\n",
							t.Call, t.Model, t.Case, t.Repeat, t.Outcome, t.Checks["correct"], float64(t.Millis)/1000, spent)
					}()
				}
			}
		}
	}
	wg.Wait()
	if skipped > 0 {
		fmt.Fprintf(os.Stderr, "\nSTOPPED at the budget of $%.2f: %d trials were not run.\n", *maxUSD, skipped)
	}

	slices.SortFunc(trials, func(a, b trial) int {
		return strings.Compare(fmt.Sprint(a.Call, a.Model, a.Case, a.Repeat), fmt.Sprint(b.Call, b.Model, b.Case, b.Repeat))
	})
	// shortcut: the results are written once, here, so a run that is killed keeps nothing. Write
	// a line as each trial ends when a run costs more than the few dollars these do.
	var lines, sideBySide bytes.Buffer
	enc := json.NewEncoder(&lines)
	enc.SetEscapeHTML(false) // the copy is read by a person
	for _, t := range trials {
		enc.Encode(t)
	}
	summary := summarize(trials, *repeats)
	files := map[string][]byte{*name + ".jsonl": lines.Bytes(), *name + "-tables.md": []byte(summary)}
	if slices.ContainsFunc(trials, func(t trial) bool { return t.Copy != nil }) {
		writeCopy(&sideBySide, cases, trials)
		files[*name+"-copy.md"] = sideBySide.Bytes()
	}
	for file, data := range files {
		if err := os.WriteFile(filepath.Join(*out, file), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Print(summary)
	fmt.Printf("\n%d trials, $%.2f at list price.\n", len(trials), spent)
}

// run is one trial. opts go to the SDK: the test points it at a recorded server.
func run(ctx context.Context, key, model, effort, call string, c testCase, repeat int, opts ...option.RequestOption) trial {
	t := trial{Call: call, Model: model, Effort: effort, Case: c.ID, Repeat: repeat}
	getenv := func(name string) string {
		switch name {
		case "ANTHROPIC_API_KEY":
			return key
		case "ANTHROPIC_MODEL_RULE", "ANTHROPIC_MODEL_CONTENT":
			return model
		case "ANTHROPIC_EFFORT_RULE", "ANTHROPIC_EFFORT_CONTENT":
			return effort
		}
		return ""
	}
	// A recorder and a client per trial: what the recorder reads belongs to this trial alone.
	rec := &recorder{}
	client := &counted{Client: llm.NewClaude(getenv, append(opts, option.WithMiddleware(rec.middleware))...)}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	start := time.Now()
	var err error
	switch call {
	case "rule":
		var rule segment.Rule
		rule, err = llm.Rule(ctx, client, c.Brief, allowed())
		t.Millis = time.Since(start).Milliseconds()
		var nothing *llm.NothingApplies
		switch {
		case err == nil:
			t.Outcome, t.Rule = "rule", &rule
		case errors.As(err, &nothing):
			t.Outcome, t.Rule = "nothing_applies", &segment.Rule{Unmapped: nothing.Unmapped}
		}
		t.outcomeOf(err)
		t.Checks = gradeRule(*c.Rule, t.Outcome, rule, client.calls)
	case "copy":
		var got content.Content
		got, err = llm.Content(ctx, client, c.Brief, c.Note, c.Current, longestFirstName, func(e llm.Event) {
			if e.Field != "" && t.FirstMillis == 0 {
				t.FirstMillis = time.Since(start).Milliseconds()
			}
		})
		t.Millis = time.Since(start).Milliseconds()
		if err == nil {
			t.Outcome, t.Copy = "valid", &got
		}
		t.outcomeOf(err)
		t.Checks, t.Found = gradeCopy(c, got, err == nil, client.calls)
	}
	t.Attempts = client.calls
	t.Retries = rec.requests - client.calls
	rec.read(&t)
	return t
}

// outcomeOf names the outcome of an error that is not an answer: the loop gave up, or the
// call failed.
func (t *trial) outcomeOf(err error) {
	if t.Outcome != "" {
		return
	}
	t.Outcome, t.Error = "error", err.Error()
	var failed *llm.Failed
	if errors.As(err, &failed) {
		t.Outcome, t.Error = "invalid", fmt.Sprint(failed.Attempts)
	}
}

// allowed is what the product validates a rule against on the seeded database: the catalog's
// known values, which hold every city of the seed.
func allowed() segment.Values {
	values := segment.Values{}
	for _, f := range segment.Catalog {
		if f.Kind == segment.Attribute {
			values[f.Name] = f.Known
		}
	}
	return values
}

// counted counts the replies the validation loop asks for.
type counted struct {
	llm.Client
	calls int
}

func (c *counted) GenerateRule(ctx context.Context, req llm.RuleRequest) (string, error) {
	c.calls++
	return c.Client.GenerateRule(ctx, req)
}

func (c *counted) StreamContent(ctx context.Context, req llm.ContentRequest, emit func(string)) (string, error) {
	c.calls++
	return c.Client.StreamContent(ctx, req, emit)
}

// recorder reads what the adapter does not return: the model that answered, the stop reason
// and the tokens. It is a middleware of the SDK, which runs once per HTTP request, so it
// counts the SDK's own retries too. The adapter is not changed for the eval.
type recorder struct {
	requests int
	bodies   []*bytes.Buffer
}

func (r *recorder) middleware(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	r.requests++
	resp, err := next(req)
	if err == nil && resp.StatusCode == http.StatusOK {
		body := &bytes.Buffer{}
		r.bodies = append(r.bodies, body)
		resp.Body = struct {
			io.Reader
			io.Closer
		}{io.TeeReader(resp.Body, body), resp.Body}
	}
	return resp, err
}

// wire is the part of a reply the recorder reads. A reply is one message, or a stream of
// events: message_start has the model and the input tokens, message_delta the stop reason
// and the output tokens.
type wire struct {
	Type       string `json:"type"`
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		In      int `json:"input_tokens"`
		Out     int `json:"output_tokens"`
		Details struct {
			Thinking int `json:"thinking_tokens"`
		} `json:"output_tokens_details"`
	} `json:"usage"`
	Message *wire `json:"message"`
	Delta   *wire `json:"delta"`
}

func (r *recorder) read(t *trial) {
	for _, body := range r.bodies {
		var stop string
		var in, out, thinking int
		lines := strings.Split(body.String(), "\n")
		if strings.HasPrefix(body.String(), "{") {
			lines = []string{body.String()} // one message, on however many lines
		}
		for _, line := range lines {
			line, _ = strings.CutPrefix(line, "data:")
			var e wire
			if json.Unmarshal([]byte(line), &e) != nil {
				continue
			}
			switch {
			case e.Message != nil: // message_start
				t.Served, in = e.Message.Model, e.Message.Usage.In
			case e.Type == "message_delta" && e.Delta != nil:
				stop, out, thinking = e.Delta.StopReason, e.Usage.Out, e.Usage.Details.Thinking
			case e.Type == "message": // a reply that was not streamed
				t.Served, stop, in, out, thinking = e.Model, e.StopReason, e.Usage.In, e.Usage.Out, e.Usage.Details.Thinking
			}
		}
		t.StopReasons = append(t.StopReasons, stop)
		t.In += in
		t.Out += out
		t.Thinking += thinking
	}
}
