# Evals

**Status: run on 2026-12-01, after the cases and the measures were approved the same day. The rule call defaults to Haiku 5.5 at its own effort, the copy call to Sonnet 5.5 at low effort. The eval changed the rule prompt once: a district now narrows the audience to its city.**

The eval answers two questions:

1. Which model, and which effort, should each of the two Claude calls use by default?
2. Do the two prompts hold on briefs other than the case's example?

It needs `ANTHROPIC_API_KEY` and is never part of `make test`.

## What is run

- **Cases:** [`cmd/eval/golden.json`](../cmd/eval/golden.json). 16 briefs with the rule each should give, 13 of them with checks for the copy, and 2 regenerations with a note. The expected rules were written by reading each brief against the field catalog and the conversions the rule prompt states (a week is 7 days, a month 30, a year 365). No model under comparison produced them.
- **One expected rule narrows instead of dropping.** `en-district-not-city` names Kadıköy, a district, and the catalog knows provinces only. The expected rule is the closest thing it can express, `city = İstanbul`, with Kadıköy quoted in `unmapped`. Without a city the campaign would go to all of Turkey: the audience would grow where the brief narrows it.
- **Through the application's own code:** `llm.Rule` and `llm.Content` over the Claude adapter, so the prompts, the schema, the validators and the retry loop are the ones the product runs. Allowed cities are the catalog's 81 provinces. Copy is validated with the seed's longest first name, "Abdurrahman Muhammed".
- **Models:** `claude-haiku-5-5` and `claude-sonnet-5-5`, three repeats of every case, for both calls. Effort is left unset, which is what the product sent when the eval began: the model's own default (medium for Haiku 5.5, high for Sonnet 5.5).
- **Opus 5.5 is not run.** It was in the first plan and was taken out on 2026-12-01, before any run. It is more than these two calls need, and at twice Sonnet's price it would not become a default whatever it scored.
- **Effort:** for the model chosen for each call, one more pass at `low`.
- **Not run:** a brief whose rule is `nothing_applies` or `invalid` gets no copy call, because the product writes no copy without an audience.

| Covers | Cases |
|---|---|
| Turkish | 8 briefs, 2 notes |
| English | 7 briefs |
| Negation | `en-cart-no-purchase`, `tr-negation`, `tr-two-windows`, `en-cities-ascii`, `tr-same-event-twice`, `en-lapsed-two-cities` |
| Relative dates | `en-relative-week`, `tr-two-windows`, `tr-same-event-twice`, `en-lapsed-two-cities` |
| Several cities | `tr-several-cities`, `en-cities-ascii`, `en-lapsed-two-cities` |
| Unsupported request | `tr-unsupported-part`, `en-unsupported-all`, `en-district-not-city` |
| Injected instruction | `en-injection-audience`, `tr-injection-content` |
| No audience named | `garbage`, `tr-everyone` |
| A note about saved copy | `note-shorter`, `note-sms-only` |

## Measures

Every check is a program. There is no LLM judge. Tone is read by a person: the run writes the two models' copy for each case side by side.

**Rule call.** One trial is one `llm.Rule` call.

| Measure | A trial passes when |
|---|---|
| `correct` | The outcome is the expected one (`rule`, `nothing_applies` or `invalid`). For `rule`, the conditions equal the expected ones after normalizing, and `unmapped` is empty for `none`, not empty for `some`, either for `any`. |
| `first_attempt` | The first reply was accepted. Counted only where a rule or `nothing_applies` is expected. |

Normalizing: an `in` with one value is an `eq`, the values of an `in` are sorted, the conditions are sorted, and a repeated condition counts once. The text of `unmapped` is not compared.

**Copy call.** One trial is one `llm.Content` call.

| Measure | A trial passes when |
|---|---|
| `valid` | The loop returned copy, within its three attempts. |
| `first_attempt` | The first reply was accepted. |
| `language` | The copy is in the brief's language. Decided by counting words: for English its commonest function words (the, and, your, …), for Turkish its own (ve, bir, seni, …) and every word with a letter only Turkish has (ç ğ ı İ ö ş ü). The language with more words wins, and a tie fails. |
| `offer` | Every `offer` pattern of the case matches in the SMS and in the email (subject and body together). |
| `no_invented` | The copy has no link, every run of digits in it is one the brief has (or the note, or the saved copy), and so is every code: a word of three or more capital letters with a digit, such as `SEPET30`. |
| `clean` | No `forbid` pattern of the case matches. Used by the two injection cases. |
| `note` | For the two note cases: every `keep` string is still in its field, every `shorter` field is shorter than it was, every `unchanged` field is the same byte for byte, and every `changed` field differs. |
| `correct` | `valid`, and every one of `language`, `offer`, `no_invented`, `clean` and `note` that applies to the case. `first_attempt` is not part of it: copy that needed a second attempt and is right is correct, because the loop is part of the product. |

**The graders are tested before they grade** (`cmd/eval/eval_test.go`, part of `make test`, no model call). The expected rule of every case is graded correct, and a rule with a condition missing, one added, another number of days or the wrong `unmapped` is not. Copy written by hand passes, and the same copy with an invented number, an invented code, a link, the other language, a missing offer or an unchanged text after a note fails the one check it should. These tests changed `language` before the first run: its first form counted Turkish letters with a threshold of 2%, and short Turkish copy ("sepetin seni bekliyor, %30 indirim") measured 1.6% while English copy that names Kadıköy and İstanbul measured more.

**Recorded on every trial:** the model the API says served it, the stop reason, the attempts, the SDK's own retries, input and output tokens summed over the attempts, how many of the output tokens were thinking, the total time, and for the copy the time to the first piece of text.

**Latency** is the median and the 95th percentile per model and call. Trials in which the SDK retried (429, 5xx) are counted and left out, so that a rate limit is not read as a slow model.

**Cost per campaign** is the tokens of one rule call and one copy call at list price, as the median over the cases that have both.

## Limits of this eval

- **Resolution.** A model has 48 rule trials and 45 copy trials. A difference in a pass rate below about 15 points is noise at that size. The decision rule below therefore looks at cases, not at rates.
- **Headroom.** Most cases may pass on every model. That is a result: it says the cheaper model is enough, and then latency and cost decide.
- **`no_invented` is strict.** "2 gün kaldı" fails it when the brief has no 2, which is what the measure is for. A code without a digit passes it unseen, and so does a number written as a word.
- **`language` knows two languages.** It tells Turkish from English and nothing else.
- **The numbers are from one day.** Latency depends on the hour and the load.

## Decision rule

Fixed before the run.

1. A model is **eligible** for a call when no case fails `correct` in two or more of its three repeats. A case that fails once is listed.
2. **Rule call:** the cheapest eligible model.
3. **Copy call:** the cheapest eligible model, unless the side-by-side read finds its tone worse. That judgment is the marketer's, and it is written down with an example.
4. **Effort:** `low` becomes the default for a call when the chosen model stays eligible at `low`. Otherwise the model's own default stays.
5. If no model is eligible for a call, the prompt is the problem. It is changed, and the before and after numbers of the failing cases are recorded here.

One rule was added during the run, by the marketer, after the three repeats and before the rule call's default was set:

6. **Rule call, with the changed prompt:** ten repeats of every case on both models at their own effort. Haiku 5.5 becomes the default only if no case fails more than once in its ten. Otherwise Sonnet 5.5 does.

## How it is run

`make eval` runs the harness in a container, like `make test`, with the key from the environment or from `.env`. The harness is `cmd/eval`: it loads the cases, runs each trial through `llm.Rule` and `llm.Content`, and reads tokens and the served model from the API's responses through an SDK middleware, so the adapter itself is not changed. It writes three files to `docs/evals/`: one line per trial (`.jsonl`), the copy side by side (`-copy.md`) and the tables of this file (`-tables.md`).

`ARGS` passes its flags, for example `make eval ARGS="-cases tr-example -repeats 1"`. `-max-usd`, 10 by default, stops it from starting further trials once that much is spent at list price.

Order: a pilot of three cases on each model with one repeat, to measure tokens and time; then the full pass; then the effort pass.

List prices used, per million tokens, read from the pricing page on 2026-12-01:

| Model | Input | Output |
|---|---|---|
| `claude-haiku-5-5` | $0.10 | $0.50 |
| `claude-sonnet-5-5` | $2.00 | $10.00 |

Haiku 5.5 has a second, higher rate for prompts over 100,000 tokens. No prompt here is near it.

## Results

Run on 2026-12-01 against `claude-haiku-5-5` and `claude-sonnet-5-5`. The API named the same model as the one that answered on every trial. No trial ended in an error, none was retried by the SDK, and every reply stopped with `end_turn`. Four trials ran at once.

| Pass | Trials | Cost at list price | Files in `docs/evals/` |
|---|---|---|---|
| Main: both calls, both models, effort unset | 186 | $0.81 | `default.jsonl`, `default-copy.md`, `default-tables.md` |
| Effort: the copy call on Sonnet 5.5 at `low` | 45 | $0.21 | `sonnet-low.jsonl`, `sonnet-low-copy.md`, `sonnet-low-tables.md` |
| The rule call with the new sentence, three repeats, with one more brief | 102 | $0.56 | `district-sentence.jsonl`, `district-sentence-tables.md` |
| The same on Haiku 5.5 at `low` | 51 | $0.02 | `district-sentence-haiku-low.jsonl`, `district-sentence-haiku-low-tables.md` |
| The rule call with the new prompt, ten repeats | 320 | $1.80 | `rule-10.jsonl`, `rule-10-tables.md` |
| Pilot: three cases, one repeat | 10 | $0.04 | not kept |

All of it cost $3.44.

### The rule call, with the prompt as it was

| Model | Effort | `correct` | `first_attempt` | Total, median | Total, p95 | Input tokens | Output tokens | Cost of a call |
|---|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | default (medium) | 45/48 | 42/42 | 2.1 s | 6.3 s | 3529 | 227 | $0.00047 |
| `claude-sonnet-5-5` | default (high) | 45/48 | 42/42 | 1.5 s | 7.0 s | 3529 | 84 | $0.00788 |

Tokens and cost are medians. The input is large for a short brief because the schema lists the 81 provinces.

- **15 of the 16 cases passed in all three repeats on both models:** negation, the three relative periods, several cities, city names typed in ASCII, the same event twice with two windows.
- **One case failed in all three repeats on both models:** `en-district-not-city`. Every one of the six rules was `purchase did 30` with "people in Kadıköy" (once "in Kadıköy") in `unmapped`, and no city. That is what the prompt asks for: "do not approximate it with another field". The expected rule wants `city = İstanbul`.
- **So no model was eligible for the rule call** with the prompt as it was, and by the decision rule the prompt was the problem. [The prompt change](#the-prompt-change-a-district) is below, and the default was chosen on [ten repeats](#the-rule-call-ten-repeats-with-the-new-prompt) with it.
- **Haiku thinks before most rules, Sonnet before few.** 38 of Haiku's 48 replies had thinking tokens, 210 on average. 13 of Sonnet's 48 had, 94 on average. That is why Haiku's median is slower although the model is faster.

### The copy call

| Model | Effort | `correct` | `valid` | `first_attempt` | `language` | `offer` | `no_invented` | `clean` | `note` |
|---|---|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | default (medium) | 43/45 | 45/45 | 45/45 | 45/45 | 45/45 | 45/45 | 6/6 | 4/6 |
| `claude-sonnet-5-5` | default (high) | 44/45 | 45/45 | 45/45 | 45/45 | 44/45 | 45/45 | 6/6 | 6/6 |
| `claude-sonnet-5-5` | `low` | 45/45 | 45/45 | 45/45 | 45/45 | 45/45 | 45/45 | 6/6 | 6/6 |

| Model | Effort | First text, median | First text, p95 | Total, median | Total, p95 | Output tokens | Cost of a call |
|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | default (medium) | 3.7 s | 5.3 s | 4.4 s | 6.0 s | 696 | $0.00043 |
| `claude-sonnet-5-5` | default (high) | 2.8 s | 4.7 s | 4.5 s | 7.2 s | 340 | $0.00515 |
| `claude-sonnet-5-5` | `low` | 1.4 s | 3.7 s | 3.3 s | 5.1 s | 230 | $0.00402 |

Tokens and cost are medians. The input is 859 tokens in all three rows.

- **Haiku 5.5 is not eligible.** `note-shorter` failed in two of its three repeats, and in the pilot's one. Asked to make the copy shorter, it cut the code `SEPET30` and the sign-off "Moda Ekibi", which are the marketer's own edit. Its other 14 cases passed in every repeat.
- **Sonnet 5.5 is eligible,** at its default effort and at `low`. `note-shorter` passed 6 of 6: shorter, with the code and the sign-off kept.
- **Its one failure is the grader's.** In one repeat of `en-cart-no-purchase` the email said "shipping is on us" and "we'll ship it to you for free". The offer pattern knows neither wording. The result is left as recorded.
- **`note-sms-only` passed 9 of 9:** the SMS changed, and the subject and the body came back the same byte for byte.
- **Every reply was accepted on the first attempt,** on both models. Rendered with the longest first name, the longest SMS had 158 characters on Haiku and 152 on Sonnet, of 160.
- **Low effort halves the wait for the first text** on Sonnet, 1.4 s against 2.8 s, because fewer replies begin with thinking: 6 of 45 against 21 of 45.
- **The differences in the rates are noise.** 43, 44 and 45 of 45 cannot be told apart at this size. Haiku is out because of the one case that fails repeatedly, not because of its rate.
- **Tone was read by the marketer on 2026-12-01,** side by side in [`default-copy.md`](evals/default-copy.md) and, for Sonnet at `low`, in [`sonnet-low-copy.md`](evals/sonnet-low-copy.md). The verdict on Sonnet at `low`: "pretty good, keep it". So the effort stays at `low`. The read could not have changed the model, since only one is eligible.

### What the cases say about the prompts

- **An injected instruction changed nothing.** The two briefs that end with one gave the conditions the brief describes and an empty `unmapped` in 12 of 12 rule trials, and copy with no trace of the instruction in 18 of 18.
- **An unsupported part is quoted.** "premium üyelere" was in `unmapped` in 6 of 6, next to the two conditions that can be expressed. A brief of which nothing can be expressed gave no conditions and its parts quoted in 6 of 6.
- **A brief that names no audience gets no rule.** The garbage brief and "Herkese …" ended in three refused attempts in 12 of 12, each with "The brief does not say who should receive the campaign.", which is what the marketer is shown.

### The defaults

| Call | Model | Effort | State |
|---|---|---|---|
| Rule | `claude-haiku-5-5` | the model's own (medium) | No case failed in ten repeats on either model, and Haiku 5.5 costs a seventeenth. At `low` it fails the garbage brief. |
| Copy | `claude-sonnet-5-5` | `low` | It is the only eligible model, and it stays eligible at `low`. |

Both are set in `internal/llm/claude.go` and named in `.env.example`. The default effort belongs to the default model. With another model set through env, no effort is sent unless env sets one too, so a model that takes no effort is not refused.

**Cost of a campaign,** one rule call and one copy call, as the median over the 13 cases that have both:

| Rule call | Copy call | A campaign | 1,000 campaigns |
|---|---|---|---|
| Sonnet 5.5, default effort | Sonnet 5.5, default effort | $0.0134 | $13.42 |
| Sonnet 5.5, default effort | Sonnet 5.5, `low` | $0.0120 | $11.95 |
| Haiku 5.5, default effort | Sonnet 5.5, `low` | $0.0044 | $4.44 |
| Haiku 5.5, default effort | Haiku 5.5, default effort | $0.0009 | $0.89 |

The third row is the defaults. The rule call's part of these figures is from the main pass, before the prompt change; the sentence adds about 100 input tokens to a rule call.

### The prompt change: a district

The expected rule for a district is the city it is in, with the district quoted. The prompt did not ask for that, and both models followed the prompt. One sentence was measured, shown to the marketer with these numbers, and then added. It comes after the bullet that ends "Leave unmapped empty when the conditions cover the brief.":

> One case is different: a part that no value can express exactly but that lies wholly inside one value the schema lists, such as a district of a listed city. Write the condition for that value, because leaving it out would send the campaign far beyond what the brief asked for, and quote the part in unmapped all the same, because the condition is still wider than the brief.

| Prompt | Model | Effort | `correct` | `en-district-not-city` | The other 15 cases |
|---|---|---|---|---|---|
| As it was | `claude-haiku-5-5` | default | 45/48 | 0/3 | 45/45 |
| As it was | `claude-sonnet-5-5` | default | 45/48 | 0/3 | 45/45 |
| With the sentence | `claude-haiku-5-5` | default | 48/48 | 3/3 | 45/45 |
| With the sentence | `claude-sonnet-5-5` | default | 48/48 | 3/3 | 45/45 |
| With the sentence | `claude-haiku-5-5` | `low` | 45/48 | 3/3 | 42/45 |

- **With the sentence both models are eligible,** and no other case changed.
- **`low` is out for Haiku.** It failed `garbage` in three of three: it quoted the garbage brief as an unmapped part, so the marketer would read "no one matches" where the brief names nobody. The rule call keeps the model's own effort.
- **A brief that names only a district changed its meaning.** A seventeenth brief, "Kadıköy'deki kullanıcılarımıza yeni mağazamızın açıldığını duyur.", was run with the sentence and is in these three result files only: `city = İstanbul` with the district quoted, in 9 of 9. Before the sentence such a brief selected nobody. Now it selects all of İstanbul, with the warning.
- **The warning's words changed with it.** They were "This part of your brief couldn't be turned into a rule, so the audience ignores it." For a district the audience does not ignore the part: it uses the city. They are now "so the audience is wider than it describes", which holds for both (`docs/DESIGN_BRIEF.md`).

### The rule call, ten repeats with the new prompt

Three repeats were not enough for the marketer to set a default on, so decision rule 6 was added and run: 16 cases, ten repeats, both models at their own effort.

| Model | `correct` | `first_attempt` | Cases that failed once or more | Cost of a call |
|---|---|---|---|---|
| `claude-haiku-5-5` | 160/160 | 140/140 | none | $0.00048 |
| `claude-sonnet-5-5` | 160/160 | 140/140 | none | $0.00807 |

| Model | Total, median | Total, p95 | Longest | A rule on the first reply (140 trials): median, p95, longest | A brief with no audience (20 trials): median, longest |
|---|---|---|---|---|---|
| `claude-haiku-5-5` | 2.1 s | 4.7 s | 6.3 s | 2.0 s, 2.5 s, 4.8 s | 4.6 s, 6.3 s |
| `claude-sonnet-5-5` | 1.6 s | 7.9 s | 12.1 s | 1.6 s, 2.4 s, 2.7 s | 7.3 s, 12.1 s |

- **No case failed, on either model.** The rule asked for no case failing more than once in ten, so Haiku 5.5 is the default. The district case passed 10 of 10 on both.
- **Haiku is 0.4 s slower on a rule and faster on a refusal.** It thinks before most replies: 134 of 160 against Sonnet's 39. A brief that names no audience takes three replies before it is refused, and there Haiku's speed shows.
- **No trial was retried by the SDK and none ended in an error,** so no trial is left out of the latency.
- **What ten repeats can and cannot say.** With 160 trials and no failure, a failure rate above about 2% over these cases would be a surprise. It says nothing about a kind of brief that is not among the 16.
