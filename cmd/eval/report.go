package main

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
)

// summarize writes the tables of docs/evals.md from the trials of one run.
func summarize(trials []trial, repeats int) string {
	var b strings.Builder
	models := distinct(trials, func(t trial) string { return t.Model })
	for _, call := range []string{"rule", "copy"} {
		of := filter(trials, func(t trial) bool { return t.Call == call })
		if len(of) == 0 {
			continue
		}
		measures := []string{"correct", "first_attempt"}
		if call == "copy" {
			measures = []string{"correct", "valid", "first_attempt", "language", "offer", "no_invented", "clean", "note"}
		}
		fmt.Fprintf(&b, "### The %s call\n\n| Model | Effort | %s | Errors |\n|---|---|%s---|\n",
			call, strings.Join(measures, " | "), strings.Repeat("---|", len(measures)))
		for _, model := range models {
			mine := filter(of, func(t trial) bool { return t.Model == model })
			fmt.Fprintf(&b, "| `%s` | %s |", model, effortOf(mine))
			for _, measure := range measures {
				var passed, counted int
				for _, t := range mine {
					if ok, applies := t.Checks[measure]; applies {
						counted++
						if ok {
							passed++
						}
					}
				}
				fmt.Fprintf(&b, " %d/%d |", passed, counted)
			}
			fmt.Fprintf(&b, " %d |\n", len(filter(mine, func(t trial) bool { return t.Outcome == "error" })))
		}

		fmt.Fprintf(&b, "\n| Model | Total, median | Total, p95 |%s Retried, left out | Input tokens | Output tokens | Of them thinking | Cost of a call |\n|---|---|---|%s---|---|---|---|---|\n",
			map[bool]string{true: " First text, median | First text, p95 |"}[call == "copy"], map[bool]string{true: "---|---|"}[call == "copy"])
		for _, model := range models {
			mine := filter(of, func(t trial) bool { return t.Model == model })
			// A trial the SDK retried waited on a rate limit or an outage, not on the model.
			clean := filter(mine, func(t trial) bool { return t.Retries == 0 && t.Outcome != "error" })
			total := numbers(clean, func(t trial) float64 { return float64(t.Millis) / 1000 })
			fmt.Fprintf(&b, "| `%s` | %.1f s | %.1f s |", model, median(total), p95(total))
			if call == "copy" {
				first := numbers(clean, func(t trial) float64 { return float64(t.FirstMillis) / 1000 })
				fmt.Fprintf(&b, " %.1f s | %.1f s |", median(first), p95(first))
			}
			fmt.Fprintf(&b, " %d | %.0f | %.0f | %.0f | $%.5f |\n", len(mine)-len(clean),
				median(numbers(mine, func(t trial) float64 { return float64(t.In) })),
				median(numbers(mine, func(t trial) float64 { return float64(t.Out) })),
				median(numbers(mine, func(t trial) float64 { return float64(t.Thinking) })),
				median(numbers(mine, trial.usd)))
		}

		// The decision rule looks at cases: a case that fails in two or more repeats rules its model out.
		fmt.Fprintf(&b, "\n| Model | Eligible | Cases that failed `correct` (repeats failed of %d) |\n|---|---|---|\n", repeats)
		for _, model := range models {
			mine := filter(of, func(t trial) bool { return t.Model == model })
			eligible, failures := "yes", []string{}
			for _, id := range distinct(mine, func(t trial) string { return t.Case }) {
				failed := filter(mine, func(t trial) bool { return t.Case == id && !t.Checks["correct"] })
				if len(failed) == 0 {
					continue
				}
				if len(failed) >= 2 {
					eligible = "**no**"
				}
				failures = append(failures, fmt.Sprintf("`%s` %d: %s", id, len(failed), strings.Join(distinct(failed, why), "; ")))
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", model, eligible, strings.ReplaceAll(strings.Join(failures, "<br>"), "|", "\\|"))
		}
		b.WriteString("\n")
	}

	// One campaign is one rule call and one copy call, for the cases that have both.
	if len(distinct(trials, func(t trial) string { return t.Call })) < 2 {
		return b.String()
	}
	b.WriteString("### Cost of a campaign\n\n| Model for both calls | Median over the cases | Per 1,000 campaigns |\n|---|---|---|\n")
	for _, model := range models {
		var costs []float64
		for _, id := range distinct(trials, func(t trial) string { return t.Case }) {
			rule := numbers(filter(trials, func(t trial) bool { return t.Model == model && t.Case == id && t.Call == "rule" }), trial.usd)
			text := numbers(filter(trials, func(t trial) bool { return t.Model == model && t.Case == id && t.Call == "copy" }), trial.usd)
			if len(rule) > 0 && len(text) > 0 {
				costs = append(costs, mean(rule)+mean(text))
			}
		}
		slices.Sort(costs)
		fmt.Fprintf(&b, "| `%s` | $%.5f | $%.2f |\n", model, median(costs), 1000*median(costs))
	}
	return b.String()
}

// why says in a few words what a failed trial gave.
func why(t trial) string {
	switch {
	case t.Outcome == "error":
		return "error: " + t.Error
	case t.Call == "rule" && t.Rule != nil:
		return fmt.Sprintf("%s %v, unmapped %q", t.Outcome, normalize(t.Rule.Conditions), t.Rule.Unmapped)
	case t.Call == "rule":
		return t.Outcome
	}
	var failed []string
	for _, name := range []string{"valid", "language", "offer", "no_invented", "clean", "note"} {
		if ok, applies := t.Checks[name]; applies && !ok {
			failed = append(failed, name)
		}
	}
	if t.Found != "" {
		return strings.Join(failed, ", ") + " (" + t.Found + ")"
	}
	return strings.Join(failed, ", ")
}

// writeCopy writes the copy of every case side by side, for the read of its tone: the first
// repeat of each model.
func writeCopy(w io.Writer, cases []testCase, trials []trial) {
	fmt.Fprintln(w, "# The copy, side by side\n\nThe first repeat of every model, as written. Tone is read here by a person.")
	for _, c := range cases {
		of := filter(trials, func(t trial) bool { return t.Call == "copy" && t.Case == c.ID && t.Repeat == 1 && t.Copy != nil })
		if len(of) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n## %s\n\n> %s\n", c.ID, c.Brief)
		if c.Note != "" {
			fmt.Fprintf(w, ">\n> Note: %s\n\nBefore the note:\n\n%s", c.Note, fenced(c.Current.SMS, c.Current.EmailSubject, c.Current.EmailBody))
		}
		for _, t := range of {
			fmt.Fprintf(w, "\n**`%s`**%s\n\n%s", t.Model, map[bool]string{true: ", effort " + t.Effort}[t.Effort != ""],
				fenced(t.Copy.SMS, t.Copy.EmailSubject, t.Copy.EmailBody))
		}
	}
}

func fenced(sms, subject, body string) string {
	return fmt.Sprintf("```text\nSMS      %s\nSubject  %s\n\n%s\n```\n", sms, subject, body)
}

func effortOf(trials []trial) string {
	if len(trials) == 0 || trials[0].Effort == "" {
		return "default"
	}
	return trials[0].Effort
}

func filter(trials []trial, keep func(trial) bool) []trial {
	var kept []trial
	for _, t := range trials {
		if keep(t) {
			kept = append(kept, t)
		}
	}
	return kept
}

// distinct returns the different values of key, in the order they first appear.
func distinct(trials []trial, key func(trial) string) []string {
	var values []string
	for _, t := range trials {
		if v := key(t); !slices.Contains(values, v) {
			values = append(values, v)
		}
	}
	return values
}

func numbers(trials []trial, of func(trial) float64) []float64 {
	values := make([]float64, 0, len(trials))
	for _, t := range trials {
		values = append(values, of(t))
	}
	slices.Sort(values)
	return values
}

// median, p95 and mean take sorted values. Of nothing they are zero.
func median(sorted []float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

// p95 is the nearest rank: the smallest value that at least 95 in 100 do not exceed.
func p95(sorted []float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[int(math.Ceil(0.95*float64(len(sorted))))-1]
}

func mean(values []float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
