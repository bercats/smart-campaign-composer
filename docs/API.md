# API contract

The shapes on which the frontend and the backend meet. A change to a request, response or event shape updates this file in the same change.

- What each screen does with these shapes: [DESIGN_BRIEF.md](DESIGN_BRIEF.md)
- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21, 27 to 34 and 39
- The backend serves every shape here. The table of differences from the skeleton ended with item 12.

## Conventions

- **Base path.** The browser calls `/api/…`. nginx strips `/api`, so the api service serves the paths below at its root.
- **JSON.** UTF-8, `snake_case`. A request body is at most 64 KiB. Unknown request fields are ignored.
- **Null, not missing.** A field that does not apply yet is `null`. It is never left out.
- **Times.** RFC 3339 in UTC: `2026-11-29T14:02:11Z`.
- **Ids.** Integers.
- **Lengths.** Unicode code points, everywhere.
- **Every action answers with the campaign.** A successful action returns the whole campaign as it is afterwards, so the page never has to guess the next state.
- **This site only.** The app has no login. A `POST` or `PUT` that a browser marks as coming from another site is answered 403: by `Sec-Fetch-Site`, or by `Origin` against `Host` in a browser that sends no such header. A `GET` is not checked, and neither is a client that is no browser and sends neither header.

### Status codes

| Code | Meaning | Body |
|---|---|---|
| 200 | Done. | The campaign, or the shape the endpoint documents. |
| 201 | Created. | The campaign. |
| 400 | The request could not be read: malformed JSON, body too large. | `error` |
| 403 | The request came from another site. | `error` |
| 404 | No such campaign. | `error` |
| 409 | The campaign's state does not allow this. | `error` and `campaign`, the current state |
| 422 | The request was read and its data breaks a rule. | `error` with `problems` |
| 502 | Claude could not be reached, or rejected the key. | `error` |
| 500 | A bug or a database failure. | `error` |

### Error envelope

```json
{
  "error": {
    "code": "stale_version",
    "message": "The messages changed since this page loaded.",
    "problems": []
  },
  "campaign": null
}
```

- `code` is for programs. `message` is plain English and can be shown to the marketer as it is.
- `problems` is empty unless the status is 422.
- `campaign` is the current campaign on a 409, and `null` otherwise. The page adopts it and shows "this campaign changed in another tab".

| `code` | Status | When |
|---|---|---|
| `bad_request` | 400 | Malformed JSON, body too large, or a brief or a saved text that holds a NUL character. |
| `forbidden` | 403 | A `POST` or `PUT` from another site. See "This site only" above. |
| `not_found` | 404 | No such campaign, or no content to preview. |
| `wrong_status` | 409 | The action is not allowed in the campaign's status. See the [state table](#state-table). |
| `stale_version` | 409 | `content_version` is not the current one. |
| `generating` | 409 | A generation is running for this campaign. |
| `audience_empty` | 409 | Nobody is reachable on any channel. |
| `validation_failed` | 422 | A field of the request breaks a rule. `problems` says which. |
| `rule_invalid` | 422 | Claude could not turn the brief into a valid rule in three attempts, or its reply was cut off twice. `problems` lists the last attempt's reasons. |
| `llm_refused` | 422 | Claude declined the brief. |
| `llm_unavailable` | 502 | Claude could not be reached, was overloaded or rate limited, timed out, or rejected the key. Deriving the audience gives up after 45 seconds, all attempts included. A request that Claude calls wrong (an unknown model or effort in env) is `internal`: trying again would not help. |
| `internal` | 500 | Anything else. The detail is logged, not returned. |

### Problem

One broken rule. Every problem is reported together, never only the first.

```json
{
  "field": "sms",
  "code": "too_long",
  "message": "The SMS is 167 characters with the longest first name in the audience. The limit is 160.",
  "limit": 160,
  "actual": 167
}
```

- `field` is `brief`, `note`, `sms`, `email_subject`, `email_body` or `content_version`. It is `null` when the problem belongs to no single input, as with rule problems and a truncated reply.
- `limit` and `actual` are `null` unless the code is `too_long`.
- `message` is written once and used twice: it is shown to the marketer and sent back to Claude as feedback.

| `code` | Fields | Meaning |
|---|---|---|
| `required` | any | Missing or empty. |
| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience: the name with the most code points among the people the rule matches, with or without consent. |
| `unknown_variable` | content fields | A `{{variable}}` that is not on the whitelist. The whitelist is `{{first_name}}`, written exactly like that; a new variable is a change to this contract. A variable is two opening braces, text without a brace, and two closing braces, so `{{last_name}}`, `{{ first_name }}` and `{{.Foo}}` are unknown variables. One problem for each different one in a field. |
| `malformed_variable` | content fields | A brace that is part of no variable: `{first_name}`, `{{first_name}`, a lone `{`. One problem per field. |
| `truncated` | `null` | Claude's reply was cut off before it was complete. |
| `invalid_reply` | `null` | Claude's reply was not the JSON that was asked for, or it holds a NUL character, which cannot be stored. Structured outputs rule the first out for a complete reply, so it is a safeguard. |
| `unknown_field`, `operator_not_allowed`, `wrong_value_type`, `value_not_allowed`, `days_out_of_range`, `no_conditions`, `too_many_conditions` | `null` | The rule Claude produced was rejected. Item 5 owns these codes. The UI shows only `message`. |

## The campaign

```json
{
  "id": 12,
  "brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  "status": "content_ready",
  "created_at": "2026-11-29T13:58:40Z",
  "approved_at": null,
  "completed_at": null,
  "generating": false,
  "rule": {
    "conditions": [
      { "field": "city", "op": "eq", "value": "İstanbul", "within_days": null, "text": "Live in İstanbul" },
      { "field": "add_to_cart", "op": "did", "value": null, "within_days": 30, "text": "Added to cart in the last 30 days" },
      { "field": "purchase", "op": "did_not", "value": null, "within_days": 30, "text": "Did not purchase in the last 30 days" }
    ],
    "unmapped": []
  },
  "audience": {
    "matched": 472,
    "sms": { "reachable": 380, "no_consent": 92 },
    "email": { "reachable": 401, "no_consent": 71 },
    "sample": [
      { "first_name": "Ayşe", "city": "İstanbul", "sms_consent": true, "email_consent": true },
      { "first_name": "Mehmet", "city": "İstanbul", "sms_consent": false, "email_consent": true }
    ]
  },
  "content": {
    "sms": "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Sana özel %30 indirimle alışverişini bugün tamamla.",
    "email_subject": "Sepetindeki ürünlerde %30 indirim seni bekliyor",
    "email_body": "Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Alışverişini tamamlaman için sana özel %30 indirim tanımladık.\n\nGörüşmek üzere!"
  },
  "content_version": 3,
  "lengths": {
    "sms": { "length": 116, "limit": 160 },
    "email_subject": { "length": 47, "limit": 80 }
  },
  "delivery": null
}
```

| Field | Null when | Notes |
|---|---|---|
| `status` | never | See the [state table](#state-table). |
| `approved_at` | not approved | When sending started. |
| `completed_at` | not completed | When the last message reached a final status. |
| `generating` | never | `true` while a content generation holds the lease. See [generation lease](#generation-lease). |
| `rule` | no audience derived yet | See [rule](#rule). |
| `audience` | `rule` is null | See [audience](#audience). |
| `content` | no content saved | Three plain-text fields. `email_body` separates paragraphs with a blank line. |
| `content_version` | never | 0 in a draft. It goes up by one on every save and every time the audience is derived, and never goes down. So an edit, a generation or an approval that started from the messages as they were before either answers `stale_version`. |
| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is not listed. It is not measured again on read: if a person with a longer name joins the audience later, the worker's check at send fails that one message as `too_long`. |
| `delivery` | not approved | See [delivery](#delivery). |

### Rule

A flat list of conditions, all of which must hold, and the parts of the brief that could not be expressed.

- `conditions[].text` is the condition as a sentence fragment that completes "People who …". The backend writes it from the same rule the audience query is compiled from. **The UI renders only `text`.**
- `field`, `op`, `value` and `within_days` are the stored rule. `op` is `eq` or `in` for an attribute and `did` or `did_not` for an event. `value` is a string for `eq`, a list of strings for `in`, and `null` for an event. `within_days` is a number for an event and `null` for an attribute. Item 5 owns this part and can extend it without touching a screen.
- `unmapped` is a list of quotes from the brief, such as `"premium customers"`. A non-empty list is a warning, never an error: the audience is wider than those parts describe. Most are left out of the rule. A place inside a known city, such as a district, is quoted too, and the rule then has the city: `"Kadıköy"` beside "Live in İstanbul". With no conditions the list is the reason nobody matches.
- A rule holds 1 to 10 conditions. The fields are `city`, `add_to_cart` and `purchase`.
- A rule with no conditions is how "nothing in the brief can be applied" is stored: Claude found no condition for what the brief says about the recipients, such as a city no user lives in, and quoted those parts in `unmapped`. It matches nobody, never everyone: `audience` holds zeros and an empty `sample`.
- A `value` must be a known one, compared exactly: for `city`, the city of at least one user or one of Turkey's 81 provinces. This is checked when the rule is stored. A known city nobody lives in is a valid rule that matches nobody: `"Live in Elazığ"`, with zeros in `audience`. A place that is neither, such as a district or a city abroad, cannot be a condition and is quoted in `unmapped`.
- `within_days` is 1 to 365. An event counts when it occurred later than the database's `now()` minus that many days. An event exactly that old is outside.

### Audience

Who the rule matches, and who each channel can reach after consent.

- `matched` counts people the rule matches, with or without consent.
- For each channel, `reachable + no_consent = matched`.
- `sample` holds up to five matched people, lowest id first, so it is stable between requests. It carries no email address or phone number. The previews show `sample[0].first_name` in place of `{{first_name}}`. With an empty sample the variable is shown as written, in the page and in the email preview.
- **Until approval the audience is recounted from the rule on every response that carries the campaign.** Nothing is stored, so the numbers cannot drift as "the last 30 days" moves. A cancelled campaign keeps being recounted the same way.
- **After approval the audience is read from the campaign's message rows.** `matched` is the people who have messages, `no_consent` is the skipped rows, and `sample` is the five recipients with the lowest ids. A sample person's `sms_consent` and `email_consent` then say that their message on that channel is not skipped. So the audience of an approved campaign no longer moves when a user moves, buys or withdraws consent; only the sample's name and city are the user's current ones.
- "Nobody to send to" means `sms.reachable + email.reachable = 0`. It covers both no match and matches without consent.

### Delivery

Present from approval on. The same object is the dashboard event.

```json
{
  "total": 781,
  "sent": 312,
  "failed": 1,
  "channels": {
    "sms": { "pending": 200, "sending": 19, "retry": 4, "sent": 156, "failed": 1, "skipped": 92, "rate_per_second": 98 },
    "email": { "pending": 223, "sending": 20, "retry": 2, "sent": 156, "failed": 0, "skipped": 71, "rate_per_second": 99 }
  },
  "failures": [
    { "channel": "sms", "reason": "rejected", "count": 1 }
  ]
}
```

- `channels.<channel>` holds the count of messages in each message status, with zeros included, plus `rate_per_second`. Both channels are always there.
- **One exception to "each message status": a retry that is with the worker counts under `retry`, not under `sending`.** A message that failed once is being retried whether it waits for its time or for the provider's answer. So `sending` holds first attempts only, and `retry` does not jump each time a retry goes out. In the database such a row is `sending` with `attempts` above 1.
- `total`, `sent` and `failed` are sums over both channels. `total` leaves out `skipped`: it is the number of messages that were to be sent.
- `rate_per_second` is the messages sent on that channel in the last five seconds, divided by the length of that window and rounded. The window is five seconds, or the time since `approved_at` when that is shorter, so a campaign that takes four seconds still shows its true rate. It counts messages sent, not requests: under the default failure rates a channel that makes 100 requests a second shows about 90. It is 0 unless the status is `sending`.
- `failures` lists only reasons with a count above zero, largest first, and among equal counts SMS before email. The reasons are a fixed set:

| `reason` | Meaning |
|---|---|
| `rejected` | The provider refused the recipient (a 4xx other than 429). |
| `gave_up` | Every attempt failed: the provider throttled it, answered with a server error or did not answer, eight times. The message may still have reached the person, because the provider can deliver a message and lose its answer. |
| `too_long` | The text exceeded the limit for this recipient when it was rendered at send. |

The UI's words for the message statuses: `pending` and `sending` together are "Waiting", `retry` is "Retrying", `sent` is "Sent", `failed` is "Failed", `skipped` is "Skipped". Time left is computed in the page: for each channel, open messages (`pending + sending + retry`) divided by `rate_per_second`, and the larger of the two. A channel with a rate of 0 and open messages has no estimate, and then the page shows none: this is the first snapshot after approval, and the end, when only retries are waiting. The page also shows none until each channel with open messages has sent at least one second's worth at its rate (`sent >= rate_per_second`): in the first moments the rate is measured over a fraction of a second. The page says "Finishing up" while the status is `sending` and nothing is Waiting: `pending` and `sending` are 0 on both channels. Then it shows no time left and no speed line. Only retries are left in that state, or nothing at all for the second it can take the worker to mark the campaign completed.

### Campaign summary

The list returns a short form: `id`, `brief`, `status`, `created_at`, and `delivery` with only its three totals (`null` before approval).

```json
{ "id": 12, "brief": "Son 30 günde …", "status": "sending", "created_at": "2026-11-29T13:58:40Z",
  "delivery": { "total": 781, "sent": 312, "failed": 1 } }
```

## State table

A campaign's status changes only through a conditional UPDATE (`WHERE status = expected`), so the database decides every race.

| Status | Meaning | Marketer's label | UI step | Allowed actions |
|---|---|---|---|---|
| `draft` | The brief is saved. No audience yet. | Draft | Audience | derive audience, cancel |
| `audience_ready` | A valid rule is stored. | Audience ready | Audience | derive audience, generate content, check and save content, cancel |
| `content_ready` | Valid content is stored. | Awaiting approval | Messages | derive audience, generate content, check and save content, approve, cancel |
| `sending` | Approved. Messages are queued or going out. | Sending | Delivery | none |
| `completed` | Every message reached a final status. | Completed | Delivery | none |
| `cancelled` | Stopped before sending. | Cancelled | Read-only | none |

| Transition | Caused by |
|---|---|
| `draft` → `audience_ready` | derive audience |
| `audience_ready` → `audience_ready` | derive audience again |
| `content_ready` → `audience_ready` | derive audience again; the content is discarded |
| `audience_ready` → `content_ready` | a generation that validated, or a saved edit |
| `content_ready` → `content_ready` | a regeneration, or a saved edit |
| `content_ready` → `sending` | approve; the messages are inserted in the same transaction |
| `sending` → `completed` | the worker, when no open message remains |
| `draft`, `audience_ready`, `content_ready` → `cancelled` | cancel |

Rule and content are immutable from `sending` on. There is no `approved` status: approval and queueing are one transaction.

The page shows the step the status dictates. One exception lives in the tab that started a generation: it shows the Messages step while its own stream is open, and afterwards while it shows that stream's failure, although the status is still `audience_ready`. A refresh shows the Audience step.

### Generation lease

One content generation runs per campaign at a time.

- `POST /campaigns/{id}/content` takes the lease with a conditional UPDATE on the database clock before it streams, and before it reads the brief and the audience it writes for.
- The same UPDATE asks for the `content_version` the request carries, so the lease is taken only from the messages the asking tab shows.
- The lease is released when the stream ends: validated, failed, or the client disconnected. After a crash it expires on its own, 2 minutes and 15 seconds after it was taken: a generation gives up after 2 minutes, so one that is still running always holds its lease.
- The lease is also what a generation saves with. One whose lease ran out and was taken by another, or was cleared by a saved edit, saves nothing.
- `generating` is `true` while a lease is live.
- **While it is live, deriving the audience, starting another generation, and saving content answer 409 `generating`.**
- **A generation never replaces an edit that was saved while it ran, because none can be.** The refused edit stays in its editor. When the generation has saved, the version has moved on, and the same save answers `stale_version`: [PUT](#put-campaignsidcontent) says what the page does then.
- **A generation never starts over an edit its tab has not shown.** If another tab saved an edit since the asking tab loaded, the generation answers 409 `stale_version`: no lease is taken, Claude is not asked, and the edit stays. This holds with a note and without one.
- **Approve and cancel are not blocked.** If one of them wins, the running generation finds the status changed, saves nothing, and ends its stream with `failed` and code `conflict`.
- A tab that sees `generating: true` without owning the stream polls `GET /campaigns/{id}` every two seconds until it is `false`.

## Endpoints

| Method and path | Purpose |
|---|---|
| `GET /health` | Liveness, LLM mode, demo scenarios |
| `GET /metrics` | Prometheus metrics, for an operator; not proxied to the browser |
| `POST /campaigns` | Create a campaign from a brief |
| `GET /campaigns` | List the newest campaigns |
| `GET /campaigns/{id}` | One campaign |
| `POST /campaigns/{id}/audience` | Derive the audience from the brief |
| `POST /campaigns/{id}/content` | Generate the messages, streamed |
| `POST /campaigns/{id}/content/check` | Validate edited messages without saving |
| `PUT /campaigns/{id}/content` | Save edited messages |
| `GET /campaigns/{id}/email-preview` | The saved email in the real layout, as HTML |
| `POST /campaigns/{id}/approve` | Approve and queue the messages |
| `POST /campaigns/{id}/cancel` | Cancel before sending |
| `GET /campaigns/{id}/events` | Live delivery snapshots |

### GET /health

```json
{
  "status": "ok",
  "llm": "fake",
  "scenarios": [
    { "label": "Messages need a second attempt", "brief": "…" }
  ]
}
```

- 200 when the database answers, 503 with `"status": "unavailable"` when it does not.
- `llm` is `claude` or `fake`. The page shows the demo banner when it is `fake`.
- `scenarios` is the demo fake's list: a label and a ready-made brief that triggers one state. It is empty when `llm` is `claude`. The page offers them in the banner and never needs to know the markers. There are four: "Messages need a second attempt", "Messages fail three times", "Nobody to send to" and "Part of the brief can't be applied". Each brief ends in a visible marker such as `[demo: nobody]`.
- `llm` follows `LLM_PROVIDER`: `auto` (the default) is `claude` when `ANTHROPIC_API_KEY` is set and `fake` when it is not. With `claude` and no key the api does not start.
- The worker and the mock provider have their own `/health`, and the api and worker serve `/metrics` in Prometheus format. None of them is proxied to the browser: see [Health and metrics for an operator](#health-and-metrics-for-an-operator). What the worker sends to the mock provider, and what the provider answers, is in the package comment of `internal/mockprovider`.

### POST /campaigns

Request: `{ "brief": "…" }`

- **201** with the campaign, `status: "draft"`.
- **422** `validation_failed`: `brief` is `required` (empty after trimming) or `too_long` (limit 2,000).

Creating does not call Claude. The page creates the campaign, navigates to it, and then derives the audience.

### GET /campaigns

- **200** with a list of [campaign summaries](#campaign-summary), newest first, at most 50. There is no paging.

### GET /campaigns/{id}

- **200** with the campaign. **404** `not_found`.

### POST /campaigns/{id}/audience

Asks Claude for a rule, validates it, and stores it. Not streamed; it can take several seconds because it retries up to three times.

Request: empty, or `{ "brief": "…" }` to replace the brief first.

- **200** with the campaign, `status: "audience_ready"`, with `rule` and `audience`. Called from `content_ready`, it also discards the content.
- **422** `validation_failed`: the new brief is empty or too long.
- **422** `rule_invalid`: no valid rule in three attempts, or a reply that was cut off twice. `problems` holds the last attempt's reasons.
- **422** `llm_refused`. **502** `llm_unavailable`.
- **409** `wrong_status` from `sending` on, or `generating`. The status is checked before Claude is asked, so this costs no call.

**On any error nothing is saved.** The campaign keeps its brief, rule, content and status, and the page keeps the edited text in its editor. A failure is not stored either, so after a refresh a draft is simply a draft.

A valid rule that matches nobody is a 200: the campaign is `audience_ready` with zeros in `audience`. So is a brief of which nothing can be applied, after one call: `rule.conditions` is empty and `rule.unmapped` says which parts no user in the database fits. A brief that names no audience at all is still `rule_invalid`.

Two calls at the same moment each ask Claude, and the one that finishes last wins. There is no lease here, because the call is short and cheap.

### POST /campaigns/{id}/content

Generates the three texts. The response is a stream of newline-delimited JSON, `Content-Type: application/x-ndjson`, one event per line. It is a POST read with `fetch`, never an `EventSource`, because a reconnect must not start a second generation.

Request: `{ "content_version": 3 }`, or `{ "content_version": 3, "note": "…" }` with the marketer's instruction for this version (at most 500).

`content_version` is the version the page shows, as in [PUT](#put-campaignsidcontent). In `audience_ready` with no content it is the campaign's current value. A generation replaces the messages, or with a note changes them, so it starts only from the messages the marketer has in front of them.

- **With a note,** Claude is given the saved messages with it and changes them as the note asks. "Shorter" means shorter than they are, and what the note does not ask to change stays as it is, an edit the marketer saved included. The messages are read under the lease, so they are the ones this generation replaces. Text in an editor that was not saved is not among them: the page saves it first.
- **Without a note,** or with no messages saved yet, Claude writes from the brief alone.

Before the stream starts, the usual answers apply:

- **422** `validation_failed`: `content_version` is `required`, or `note` is `too_long`.
- **409** `stale_version`, `wrong_status` (allowed in `audience_ready` and `content_ready`), `generating`, or `audience_empty`.

On `stale_version` nothing was started. The page adopts the campaign of the answer, shows its messages and says they changed in another tab. The marketer then asks again from what they see.

Once the stream starts the status is **200**, and a failure arrives as an event.

| Event | Fields | Meaning |
|---|---|---|
| `attempt` | `attempt`, `max_attempts` | An attempt begins. The page clears its three drafts. `max_attempts` is 3. |
| `delta` | `field`, `text` | Append `text` to the draft of `field` (`sms`, `email_subject` or `email_body`). |
| `invalid` | `attempt`, `problems` | The attempt's complete text failed validation, or the reply was cut off (`truncated`). Another `attempt` follows. |
| `validated` | `campaign` | Final. The content is saved and the campaign is `content_ready`. |
| `failed` | `code`, `message`, `problems`, `draft`, `campaign` | Final. Nothing was saved. |

```
{"type":"attempt","attempt":1,"max_attempts":3}
{"type":"delta","field":"sms","text":"Merhaba {{fi"}
{"type":"delta","field":"sms","text":"rst_name}}, sepetine"}
…
{"type":"invalid","attempt":1,"problems":[{"field":"sms","code":"too_long","message":"The SMS is 167 characters with the longest first name in the audience. The limit is 160.","limit":160,"actual":167}]}
{"type":"attempt","attempt":2,"max_attempts":3}
{"type":"delta","field":"sms","text":"Merhaba "}
…
{"type":"validated","campaign":{ … }}
```

- **Order.** Fields arrive in the order Claude writes them, normally `sms`, `email_subject`, `email_body`, each as a run of deltas. The page relies only on "append to the named field". A delta can end in the middle of a `{{variable}}`.
- **Thinking.** There is no event for it. The thinking state is the time between `attempt` and the first `delta`.
- **Streamed text is a draft.** It has not been validated until `validated` arrives.
- **`failed.code`** is one of:

| `code` | Meaning | `problems` | `draft` |
|---|---|---|---|
| `invalid_output` | Three attempts failed validation, or the reply was truncated twice. | the last attempt's | the last attempt's three texts, as far as they arrived |
| `llm_refused` | Claude declined. | empty | `null` |
| `llm_unavailable` | Claude could not be reached, or the generation took longer than two minutes, all attempts included. | empty | `null` |
| `conflict` | The campaign was approved or cancelled while this ran. `campaign` holds the current state. | empty | `null` |
| `internal` | Anything else. | empty | `null` |

- `failed.campaign` is `null` unless the code is `conflict`.
- **A stream that ends with no final event** means the connection was lost. Nothing was saved.
- **If the client disconnects,** the generation stops, the lease is released and nothing is saved. A Stop button is an aborted request.
- **During a regeneration** the stored content stays until `validated`. If the new version fails, the previous one is untouched.

### POST /campaigns/{id}/content/check

Validates edited texts against the campaign's audience and saves nothing. The editor calls it, debounced, so its counters show the server's numbers. The page also calls it once with the `draft` of a failed generation, when the event carries one, because the `failed` event carries problems and no lengths.

Request: `{ "sms": "…", "email_subject": "…", "email_body": "…" }`

- **200** with `{ "problems": [ … ], "lengths": { … } }`, in the shapes above. An empty `problems` means the texts would be saved.
- **409** `wrong_status` (allowed in `audience_ready` and `content_ready`) or `audience_empty`.

### PUT /campaigns/{id}/content

Saves edited texts.

Request: `{ "content_version": 3, "sms": "…", "email_subject": "…", "email_body": "…" }`

- **200** with the campaign: `status: "content_ready"`, `content_version` one higher, new `lengths`.
- **400** `bad_request` when a text holds a NUL character.
- **422** `validation_failed`: `content_version` is `required`.
- **422** `validation_failed` with every problem. **Nothing is saved**, so stored content is always valid.
- **409** `stale_version`, `wrong_status` (allowed in `audience_ready` and `content_ready`), `generating`, or `audience_empty`.

`content_version` is the version the editor started from. In `audience_ready` with no content it is the campaign's current value. That case is what lets the marketer fix the last draft by hand after a failed generation.

On `stale_version` the page keeps the marketer's text, adopts the new version number, and says the messages changed in another tab. Saving again then overwrites knowingly.

### GET /campaigns/{id}/email-preview

- **200** `text/html; charset=utf-8`: the saved subject and body in the email layout, rendered for `audience.sample[0]`. It is byte for byte what the worker sends to that person.
- **404** `not_found` when the campaign does not exist or has no content.

The page loads it as the `src` of an `<iframe sandbox="allow-same-origin">`. That one token lets the page read the height of the document, so the window fits the email; it allows no script. The HTML contains no script, and the answer carries `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`, so it runs none even when it is opened outside the iframe. The phone and desktop widths are the iframe's width, 320 or 600 pixels. Inside the preview the sample name is plain text like the rest: the page can mark it only in text it renders itself.

### POST /campaigns/{id}/approve

Moves the campaign to `sending` and inserts one message per person and channel, in one transaction. People without consent for a channel get a `skipped` row.

Request: `{ "content_version": 3 }`

- **200** with the campaign, `status: "sending"`, with `approved_at`, `delivery`, and `audience` now read from the messages.
- **A repeat is a 200 too.** If the campaign is already `sending` or `completed` and was approved with this `content_version`, the answer is 200 with the campaign as it is at that moment. `status` and `delivery` move as sending progresses, so two answers are the same campaign, not the same bytes. A repeat adds no message and touches none, and `approved_at` stays. Of any number of approvals sent at once, one makes the transition and all answer 200.
- **409** `stale_version`: the content is not the version the marketer saw. A `sending` or `completed` campaign answers the same to an approval that carries another version than the one it was approved with.
- **409** `wrong_status`: `draft`, `audience_ready` or `cancelled`, whatever version the request carries.
- **409** `audience_empty`: no message would be sent, because nobody the rule matches at that moment has consented to a channel. Nothing changes: the campaign stays `content_ready` and gets no message, not even a skipped one.
- **422** `validation_failed`: `content_version` is `required`. A draft's version is 0, and 0 is a version.

### POST /campaigns/{id}/cancel

No request body.

- **200** with the campaign, `status: "cancelled"`, from `draft`, `audience_ready` or `content_ready`. Rule and content stay as they are. A repeat on a cancelled campaign is a 200 too.
- **409** `wrong_status` from `sending` on.
- Against an approval sent at the same moment exactly one of the two wins, and the other answers 409 `wrong_status`.

### GET /campaigns/{id}/events

Server-sent events, `Content-Type: text/event-stream`, read with `EventSource`. One unnamed event at once and then one per second:

```
data: {"status":"sending","completed_at":null,"delivery":{ … }}

```

- The data is three fields of the campaign under the same names, so the page merges it into the campaign it holds.
- Snapshots are stateless. A reconnect needs no replay.
- **The stream is for `sending`.** After a snapshot whose status is not `sending`, the server closes, and the page closes its `EventSource` so that it does not reconnect. For a completed campaign that is one snapshot, and so it is for a campaign that was never approved, whose `delivery` is `null`.
- A completed campaign needs no stream at all: `GET /campaigns/{id}` already carries `delivery`.
- A snapshot is one statement over the campaign and its messages, so its status and its counts belong to the same moment.
- **404** for an unknown campaign.

## Health and metrics for an operator

Not part of what the page uses, and not reachable from the browser: nginx answers 404 for `/api/metrics`, and the worker publishes no port. Read them inside the Compose network:

```
docker compose exec api wget -qO- http://localhost:8080/metrics
docker compose exec worker wget -qO- http://localhost:8081/metrics
docker compose exec worker wget -qO- http://localhost:8081/health
```

- The worker's `/health` answers `{"status":"ok"}`, or 503 with `{"status":"unavailable"}` when the database does not answer a ping within two seconds. `wget` prints the 503 as an error.
- `/metrics` is the Prometheus text format: the series below and the Go runtime's. A series appears with its first event, so a fresh worker shows only the queue depth.

| Service | Series | Labels | Meaning |
|---|---|---|---|
| api | `llm_calls_total` | `purpose` (`rule`, `content`), `outcome` | Calls to the model by how they ended: `accepted`, `invalid` (the reply failed validation), `truncated`, `refused`, `unavailable`, `timeout`, `cancelled`, `error`. With the demo fake these are the fake's calls. |
| api | `llm_validation_failures_total` | `purpose`, `reason` | Why a complete reply was not accepted, by [problem](#problem) code. A reply can have several. |
| api | `llm_call_duration_seconds` | `purpose` | Histogram: one call, from the request to the end of its reply. |
| worker | `send_attempts_total` | `channel`, `result` | Attempts by what they made of the message: `sent`, `retry`, `rejected`, `gave_up`, `too_long`, `skipped`, and `lost` for an attempt whose end could not be written. |
| worker | `send_retries_total` | `channel` | Attempts that were not the first of their message. |
| worker | `send_duration_seconds` | `channel` | Histogram: one request to the provider. |
| worker | `send_queue_depth` | `channel`, `status` | Gauge: messages that are `pending`, `sending` or `retry`, over all campaigns, counted when `/metrics` is read. Here `sending` is the row's status as stored. |
