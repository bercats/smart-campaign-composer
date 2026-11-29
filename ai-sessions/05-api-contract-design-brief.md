# Session 05: API contract and design brief (work item 3)

It agreed the product with the user one screen at a time before writing anything: the page frame, home, audience, messages, approval and delivery, each with its states, its open choices and what the API must return. It then wrote docs/API.md and docs/DESIGN_BRIEF.md, changed the later work items in docs/PLAN.md to match, recorded the decisions as DECISIONS rows 28 to 34, ran /ponytail-review and fixed its five findings.

Claude Code session, 29 Nov 2026 16:40 to 29 Nov 2026 20:55 UTC. Model `claude-fable-5-2`. 6 prompts, 59 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The last steps (this export, its commit and the merge to main) happened after this export.

---

## Prompt 1 (29 Nov 16:40 UTC)

Let's do work item 3 from docs/PLAN.md, but as a discussion first.
Before you write docs/API.md or the design brief, I want to decide the
product side with you: what the marketer sees on each screen and in what
order, which states each screen has (streaming, validation error, zero
audience, generating in another tab, send errors and retries), and what
the API has to return to support them.

Go one screen at a time. For each, propose what you would show and why,
list the open choices with your recommendation, and wait for my answer
before the next screen.

My first thoughts:

*  The SMS message is shown inside a phone screen cut in half, not full because it would be unnecessary. Also the e-mail with the subject and content shown in a similar manner (pretty much mocking an e-mail send screen)

*  We should present the user useful statistics, not just show everything leave anyone confused. Our users are marketers, not statisticans or programmers. 

* Smooth animations would be cool (maybe for streaming the text even)  


After we agree on every screen, write API.md and the brief, following the
session protocol. Keep in mind that I am expecting brief to be in a shape that I can copy-paste into claude design. Then after I am done with Claude design, we can have the review session.

### Claude

**Plan**

- [ ] Read plan item 3, case and current code
- [ ] Agree each screen with you, one by one
- [ ] Write docs/API.md
- [ ] Write the Claude Design brief
- [ ] Run session-end protocol (review, tests, status, decisions)

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/CASE.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/DECISIONS.md`

**Bash**: List tracked files and check where main is

````bash
git ls-files | grep -v '^ai-sessions/' | head -200 && echo --- && git log --oneline main -5 && git fetch -q origin 2>/dev/null; git log --oneline origin/main -3 2>/dev/null
````

<details><summary>Result (61 lines)</summary>

````text
.claude/settings.json
.dockerignore
.env.example
.gitignore
CLAUDE.md
DECISIONS.md
Dockerfile
Makefile
README.md
cmd/api/main.go
cmd/mockprovider/main.go
cmd/setup/main.go
cmd/setup/seed.sql
cmd/setup/setup_test.go
cmd/worker/main.go
compose.yaml
docs/CASE.md
docs/CASE.tr.md
docs/PLAN.md
docs/architecture-1 Components.drawio.png
docs/architecture-2 Campaign flow.drawio.png
docs/architecture-3 State machines.drawio.png
docs/architecture.drawio
go.mod
go.sum
internal/campaign/campaign.go
internal/db/db.go
internal/db/dbtest.go
internal/db/schema_test.go
internal/httpapi/httpapi.go
… (cut; 61 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/internal/httpapi/httpapi.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/internal/campaign/campaign.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/web/src/api.ts`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/migrations/00001_init.sql`

**Bash**: Size up the bare page and check for a design folder

````bash
wc -l web/src/*.vue cmd/setup/seed.sql && ls docs design 2>&1 | head -30
````

<details><summary>Result (14 lines)</summary>

````text
13 web/src/App.vue
     112 web/src/CampaignPage.vue
      55 web/src/HomePage.vue
      39 cmd/setup/seed.sql
     219 total
ls: design: No such file or directory
docs:
CASE.md
CASE.tr.md
PLAN.md
architecture-1 Components.drawio.png
architecture-2 Campaign flow.drawio.png
architecture-3 State machines.drawio.png
architecture.drawio
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/architecture-2 Campaign flow.drawio.png`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/architecture-3 State machines.drawio.png`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/web/src/CampaignPage.vue`

**Next-step box**: You have a proposal for the page frame and the home screen (brief box plus campaign list), with my recommendation on each open choice. Nothing is written yet: docs/API.md and the design brief wait until all five screens are agreed.

Question: Accept my recommendations for the frame and the home screen? Buttons: Accept all.

**Scope, as I read item 3.** Two documents and no code: `docs/API.md` (the contract, plus a list of where the skeleton's routes differ) and `docs/DESIGN_BRIEF.md` (paste-ready for Claude Design). We agree the screens first, in this order: frame, home, audience, content, approval, dashboard.

Your three ideas all fit. The half phone and the email-client mock belong to the content screen, the statistics to the dashboard, and smooth streaming is a client-side reveal that costs the API nothing. I'll bring each up at its screen.

#### Frame: the campaign page

`/campaigns/:id` always shows the step the server status dictates, so a refresh, a second tab and a pasted link all agree.

| Status | Label the marketer sees | Step shown |
|---|---|---|
| `draft` | Draft | Audience (not found yet) |
| `audience_ready` | Audience ready | Audience |
| `content_ready` | Awaiting approval | Messages |
| `sending` | Sending | Delivery |
| `completed` | Completed | Delivery |
| `cancelled` | Cancelled | Read-only, whatever existed |

**F1. Layout.** I recommend a slim progress stepper, one main panel, and a context strip under the header that carries the brief and, once known, the audience line. The marketer then still sees who the campaign goes to while reviewing copy or watching delivery, without going back. The alternative is one long page of stacked sections, which gets crowded once the phone and email previews need width.

#### Screen 1: home (`/`)

```
┌────────────────────────────────────────────────────────────────┐
│ Demo mode: no API key, replies are canned.   [Try a scenario ▾] │
├────────────────────────────────────────────────────────────────┤
│ What do you want to send?                                       │
│ ┌────────────────────────────────────────────────────────────┐ │
│ │ Son 30 günde sepetine ürün ekleyip alışveriş yapmayan       │ │
│ │ İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder │ │
│ └────────────────────────────────────────────────────────────┘ │
│ Examples: [Cart reminder] [Win-back]          [Find audience →] │
│ Nothing is sent until you approve.                              │
│                                                                 │
│ Your campaigns                                                  │
│ ● Sending            Son 30 günde…   ▓▓▓░░ 312 of 781 sent  2m  │
│ ● Awaiting approval  Welcome offer for new…                 1h  │
│ ● Completed          Weekend flash sale…  775 sent · 6 failed   │
│ ○ Draft              Loyal customers in Ankara…                 │
└────────────────────────────────────────────────────────────────┘
```

- **Brief box first, list below.** The marketer usually comes here to start something, and the one-line promise under the box sets the trust model early.
- **One fact per list row.** The row shows the status label, the brief and the age. Only sending and completed campaigns add a number: progress, or sent and failed.
- **"Sent", not "delivered".** The provider only confirms it accepted a message; there are no delivery receipts.

**States:** with campaigns, empty first visit, loading, list failed to load, submitting, submit failed (the text is kept), brief too long, demo banner on or off.

**Open choices**

1. **Campaign name.** Recommend none: the truncated brief is the title everywhere. A typed name adds a field to the first step, and a Claude-written title adds an output to validate.
2. **After submit.** Recommend creating the campaign and jumping straight to its page, which starts the audience call. The "reading your brief" state and the "couldn't understand, edit the brief" state then live on one screen, and a refresh keeps the campaign. The alternative is waiting on the home page until the audience is ready.
3. **A draft opened later** (after a refresh mid-call, or from the list). Recommend showing the brief, editable, with a Find audience button. Starting the call automatically on page load would spend a Claude call every time someone opens a draft.
4. **Example chips.** Recommend two or three that fill the box without submitting, the case's Turkish brief among them.
5. **Demo scenarios.** Recommend a "Try a scenario" menu inside the demo banner that inserts a brief carrying the scenario marker. A reviewer with no key can then reach the retry, failure, zero-audience and unmapped states in a couple of clicks. It appears only in demo mode.
6. **Audience size in the list for unsent campaigns.** Recommend leaving it out. It would need a stored count that drifts as the "last 30 days" window moves, and it is one click away on the campaign page.

**What the API has to return**

- `GET /health`: the LLM mode, for the banner.
- `POST /campaigns {brief}`: 201 with the draft campaign, or 400 with a validation problem (required, or over a 2,000-character limit).
- `GET /campaigns`: the newest 50, each with `id`, `brief`, `status`, `created_at` and a `delivery` object (`total`, `sent`, `failed`) that is null before sending.

Skipped: search, filters, pagination, a channel picker on the brief, cancelling from the list. Nothing was run; this is a proposal only.

## Prompt 2 (29 Nov 16:46 UTC)

Accept all

### Claude

**Next-step box**: The frame and the home screen are agreed as recommended. You now have the audience screen proposal with six open choices. Nothing is written yet: docs/API.md and the design brief wait until all five screens are agreed.

Question: Accept my recommendations for the audience screen? Buttons: Accept all.

Frame and home are settled as recommended. Next is the audience screen.

#### Screen 2: audience

This is where the most expensive mistake gets caught, so the screen answers three questions in order: how many people, who they are, and how many each channel can reach.

```
┌────────────────────────────────────────────────────────────────┐
│ ← Campaigns      ● Audience ── ○ Messages ── ○ Delivery     [⋯] │
│ "Son 30 günde sepetine ürün ekleyip alışveriş…"    [Edit brief] │
├────────────────────────────────────────────────────────────────┤
│ 472 people match                                                │
│                                                                 │
│ Who they are                                                    │
│  ✓ Live in İstanbul                                             │
│  ✓ Added to cart in the last 30 days                            │
│  ✓ Did not purchase in the last 30 days                         │
│                                                                 │
│ ┌ SMS ────────────────┐   ┌ Email ──────────────┐               │
│ │ 380 will receive    │   │ 401 will receive    │               │
│ │ 92 haven't opted in │   │ 71 haven't opted in │               │
│ └─────────────────────┘   └─────────────────────┘               │
│                                                                 │
│ ⚠ Not applied: "premium customers". This couldn't be turned     │
│   into a rule, so it is ignored.                                │
│                                                                 │
│ A few of them                                                   │
│  Ayşe · İstanbul · SMS ✓ · Email ✓                              │
│  Mehmet · İstanbul · SMS ✗ · Email ✓            (5 rows)        │
│                                                                 │
│                                        [Write the messages →]   │
└────────────────────────────────────────────────────────────────┘
```

- **Conditions as plain sentences**, written by the backend from the same rule the query is built from. The marketer approves what the system will do, not Claude's explanation of it.
- **Consent as "haven't opted in"**, per channel, so the gap between 472 and 380 explains itself.
- **Motion:** the headline counts up, the conditions fade in one after another, and a shimmer skeleton of this layout shows while Claude reads the brief.
- **Cancel campaign** sits in the `⋯` menu with a confirmation, on every step before sending.

**States**

- Reading the brief.
- Ready, with or without the "not applied" warning.
- Nobody to send to: no match, or matches but nobody opted in.
- Couldn't understand the brief after three attempts, with the reasons in plain English.
- Claude unavailable, with a retry.
- Draft opened later, and editing the brief.
- Messages being written in another tab: the button becomes a waiting note.
- Changed in another tab: any 409 swaps in the latest campaign and shows a notice.
- Cancelled, read-only.

**Open choices**

1. **While Claude reads the brief.** Recommend one honest "Reading your brief" state with the skeleton and no attempt counter. This call is not streamed, and a counter would mean turning it into a second event stream. The attempt indicator stays on the messages screen, where the wait is longer.
2. **Which numbers.** Recommend exactly the five in the sketch: people matched, then "will receive" and "haven't opted in" per channel. I'd leave out "reachable on at least one channel"; it is a sixth number that changes no decision.
3. **Sample people.** Recommend five visible rows with first name, city and the two consent ticks, and no email or phone. It is a sanity check, and contact details add nothing to it.
4. **"Not applied" warning.** Recommend it warns without blocking, sits right above the button, and repeats on the approval screen. Blocking would trap the marketer whenever Claude flags something harmless.
5. **Nobody to send to.** Recommend the campaign stays editable: Edit brief becomes the main action, "Write the messages" disappears, and the server refuses generation too. The flow diagram sends this case to cancelled, which throws away a brief that may need one word changed.
6. **Changing the audience after messages exist.** Recommend allowing Edit brief on the Messages step, with a confirmation that it discards the current messages and returns to this screen. The alternative is cancel and start over. This changes item 5's wording, which today allows re-deriving only before content exists.

**What the API has to return**

- `POST /campaigns/{id}/audience`, optional `{brief}`: 200 with the campaign. It answers 422 with `problems[]` when the brief can't become a rule, 502 when Claude is unreachable, and 409 with the current campaign when the status forbids it or a generation is running.
- The campaign gains `rule` (`conditions[]`, each with its structured fields and a readable `text`, plus `unmapped[]`) and `audience` (`matched`, `sms` and `email` each with `reachable` and `no_consent`, and `sample[]`).
- Audience numbers are recounted on every `GET /campaigns/{id}` until approval, so the screen is always current and nothing stored can drift as the 30-day window moves. After approval they are the real message counts.
- `POST /campaigns/{id}/cancel`: 200 with the campaign, 409 from sending onward.

A failed attempt is not stored, so a refresh after "couldn't understand" shows the plain draft with its Find audience button.

Skipped: editing conditions directly (a rule builder), a reshuffle of the sample, the reason each sample person matched. Nothing was run; this is a proposal only.

## Prompt 3 (29 Nov 16:50 UTC)

Accept all

### Claude

**Next-step box**: The frame, home and audience screens are agreed as recommended. You now have the messages screen proposal with eight open choices. Nothing is written yet: docs/API.md and the design brief wait until all five screens are agreed.

Question: Accept my recommendations for the messages screen? Buttons: Accept all.

Audience is settled as recommended, including Edit brief from the Messages step. Next is the messages screen, the largest one.

#### Screen 3: messages

Your two previews carry the screen: the top half of a phone with the SMS as an incoming bubble, and an email-client window with From, To, Subject and the body.

```
┌──────────────────────────────────────────────────────────────────┐
│ ← Campaigns     ✓ Audience ── ● Messages ── ○ Delivery        [⋯] │
│ "Son 30 günde sepetine…" · 472 people · SMS 380 · Email 401 [Edit]│
├──────────────────────────────────────────────────────────────────┤
│ Claude is rewriting · attempt 2 of 3                      [Stop]  │
│ The SMS came out 11 characters too long.                          │
│                                                                   │
│  ╭──────────────╮    ┌ Email ──────────────── [Phone | Desktop] ┐ │
│  │    9:41      │    │ From     Your Store                      │ │
│  │  YOURSTORE   │    │ To       Ayşe                            │ │
│  │ ┌──────────┐ │    │ Subject  Sepetin için %30 indirim ▌      │ │
│  │ │ Merhaba  │ │    ├──────────────────────────────────────────┤ │
│  │ │ Ayşe,    │ │    │ Merhaba Ayşe,                            │ │
│  │ │ sepetin… │ │    │                                          │ │
│  │ └──────────┘ │    │ Sepetine eklediğin ürünler hâlâ seni…    │ │
│   (phone cut here)   └──────────────────────────────────────────┘ │
│  SMS 142 / 160 ✓       Subject 38 / 80 ✓                          │
│                                                                   │
│ [Edit] [Ask for changes…]                    [Review and send →]  │
└──────────────────────────────────────────────────────────────────┘
```

**How a generation plays**

1. **Thinking.** A typing bubble shows in the phone, skeleton lines in the email, and "Claude is writing" in the status line.
2. **Streaming.** Text fills one field at a time, in the order Claude writes it: SMS, subject, body. The page buffers the chunks and reveals them at a steady pace with a caret, so the text never jumps. With reduced motion on, text appears chunk by chunk.
3. **Check.** When the text is complete the server validates it. The caret goes and the counters land with a tick.
4. **Ready.** The three actions appear.

**States**

- Thinking, streaming, checking.
- Retrying after a failed check (attempt 2 of 3).
- Failed after three attempts; Claude declined; Claude unavailable; connection lost mid-stream.
- Ready.
- Editing, with a problem marked on a field.
- Regenerating over existing messages.
- A new version being written in another tab: a banner, actions disabled, and the page updates itself when it's done.
- Changed in another tab on save: a notice, the marketer's text is kept, and saving again overwrites knowingly.
- Cancelled, read-only.

A refresh mid-stream drops that generation and saves nothing: the page returns to the audience screen, or to the previous messages if it was a regeneration.

**Open choices**

1. **Email while it streams.** Recommend showing the draft as plain text inside the mock, then crossfading to the real server-rendered layout once it passes the check. The preview is then exactly what the worker sends. The alternative is a Vue copy of the layout that streams in place, which means two layouts to keep identical.
2. **Counters.** Recommend they appear only when the check finishes, using the server's numbers. They are counted with the longest first name in the audience, with one help line saying so. A live counter during streaming would be a second, client-side definition of length.
3. **The name in the preview.** Recommend showing the first sample person's name in place, tinted so it reads as a variable. Raw `{{first_name}}` shows only in edit mode, and there is no "preview as" switcher.
4. **Retry.** Recommend naming the problem in the marketer's words, wiping the draft and restarting with the attempt count. Keeping the rejected draft beside the new one shows text nobody will send.
5. **After three failed attempts.** Recommend two ways out: Try again, and Edit it yourself, which opens the last draft with its problems marked. The copy is usually a few characters over, and the marketer is never left with nothing.
6. **Editing.** Recommend one Edit mode for all three texts: the bubble becomes editable and the email becomes a compose form, with an "Insert first name" button and one Save that reports every problem together. The counter follows typing through a debounced server check. That costs one extra endpoint; the alternative is seeing problems only on Save.
7. **Ask for changes.** Recommend a short note that regenerates all three texts, with a warning when it would replace manual edits. If the new version fails, the previous one stays. No per-channel regeneration.
8. **Stop button.** Recommend yes. Three attempts can take a while, and it only aborts the request.

**What the API has to return**

- `POST /campaigns/{id}/content`, optional `{note}`: a stream, one JSON event per line.
  - `attempt`: number and maximum.
  - `delta`: field and text.
  - `invalid`: the problems; a new `attempt` follows.
  - `validated`: the whole campaign, now `content_ready`.
  - `failed`: a code, a message, the problems and the last draft.
  - Before streaming it answers 409 with the current campaign when a generation is running, the status forbids it, or the audience is empty.
- `PUT /campaigns/{id}/content` with the three texts and `content_version`: 200 with the campaign, 422 with `problems[]` and nothing saved, 409 on a stale version. It is also allowed straight after a failed generation, which is what makes "Edit it yourself" work.
- `POST /campaigns/{id}/content/check`: the same validation with nothing saved, for the editor's counter.
- `GET /campaigns/{id}/email-preview`: the saved email in the real layout, as HTML for a sandboxed iframe.
- The campaign gains `content`, `content_version`, `generating`, and per-field lengths with their limits.
- A problem is `field`, `code`, `message`, `limit`, `actual`.
- While a generation runs, saving and re-deriving the audience answer 409. Approve and cancel still work, and the running generation then fails its save.

One deviation from the plan's event list: I'd drop the `thinking` event. The thinking state is simply the gap between `attempt` and the first `delta`, and showing Claude's reasoning to a marketer adds noise.

Skipped: version history and undo, per-channel regeneration, a leave-page warning mid-stream, a counter for the email body (it has no limit). Nothing was run; this is a proposal only.

## Prompt 4 (29 Nov 16:56 UTC)

Accept all

### Claude

**Next-step box**: Frame, home, audience and messages are agreed as recommended. You now have the approval proposal with four open choices; the dashboard is the last screen. Nothing is written yet: docs/API.md and the design brief wait until all five are agreed.

Question: Accept my recommendations for the approval step? Buttons: Accept all.

Messages is settled as recommended. Next is approval, a small screen with one job.

#### Screen 4: approval

The marketer has just reviewed the messages; the previews are the review. What approval adds is a last statement of exactly what will happen, then one click that can't be undone.

```
      ┌ Send this campaign? ──────────────────────────────────┐
      │                                                        │
      │  SMS     380 people    92 skipped, haven't opted in    │
      │  Email   401 people    71 skipped, haven't opted in    │
      │                                                        │
      │  Going to people who                                   │
      │   ✓ Live in İstanbul                                   │
      │   ✓ Added to cart in the last 30 days                  │
      │   ✓ Did not purchase in the last 30 days               │
      │                                                        │
      │  ⚠ Not applied: "premium customers"                    │
      │                                                        │
      │  Sending starts right away and can't be stopped.       │
      │                                                        │
      │      [Back]                   [Send 781 messages]      │
      └────────────────────────────────────────────────────────┘
```

- **The button carries the number.** "Send 781 messages" says what the click does better than "Approve".
- **Fresh numbers.** Opening the dialog refetches the campaign, so the counts are current and a change made in another tab surfaces before the click, not after.
- **Skipped people are stated here**, so the consent gap on the dashboard is no surprise.
- **After the click**, the dialog closes and the page becomes Delivery.

**States**

- Opening, while the numbers refresh.
- Ready, with or without the "not applied" warning.
- Nobody to send to right now: the audience emptied since the messages were written, so Send is unavailable and the server refuses too.
- Sending in flight: the button is busy and the dialog can't be closed.
- Couldn't confirm: "We couldn't confirm that sending started. Try again; nothing is sent twice." This is true because approval is idempotent.
- Changed in another tab: the dialog closes and the page shows the latest campaign with a notice.

Review and send is hidden while the editor is open, so unsaved edits can't be approved by accident.

**Open choices**

1. **Dialog or separate step.** Recommend a confirmation dialog over the messages screen. The server status stays the only notion of "step", a refresh has nothing extra to restore, and it is what item 16 already describes. The alternative is a full Review page in the stepper, like an order summary. It gives the human checkpoint more visual weight, but costs a second read-only copy of both previews and a step the server doesn't know about.
2. **Repeat the message text in the dialog.** Recommend no. The previews sit right behind it, and the version check guarantees that what was on screen is what gets approved.
3. **Extra friction** (a checkbox, or typing the count). Recommend none. One button with the number on it is enough for a tool with no real recipients.
4. **Scheduled sending** (optional item 17). Recommend leaving it out of the design and the contract. The item excludes cancelling a scheduled campaign, and "scheduled for tomorrow, can't be cancelled" is not a state worth designing around. If item 17 gets built, it adds one date field here and the contract changes then.

**What the API has to return**

- `POST /campaigns/{id}/approve {content_version}`: 200 with the campaign, now `sending`.
  - A repeat answers 200 again, with the campaign as it is at that moment.
  - 409 with the current campaign when the version is stale, the status forbids it, or nobody is reachable.
- After approval, `audience` holds the real message counts and stops being recounted, and `delivery` appears.

One wording change for item 9: it says repeated approvals return "the same body". I'd make that "the same status and campaign", because `status` and `delivery` move as sending progresses.

Skipped: a test send to yourself, an approver name or audit trail (there is no login), a "send to SMS only" switch. Nothing was run; this is a proposal only.

## Prompt 5 (29 Nov 20:35 UTC)

Accept all

### Claude

**Next-step box**: Frame, home, audience, messages and approval are agreed as recommended. You now have the dashboard proposal, the last screen, with five open choices. Nothing is written yet: once this is settled I write docs/API.md and the design brief.

Question: Accept my recommendations for the dashboard, so I can write both documents? Buttons: Accept, write docs.

Approval is settled as a dialog. Last screen: the dashboard.

#### Screen 5: delivery

A marketer asks four things here, in this order: is it going, how far along is it, did anything go wrong, and who was left out. The screen answers those and nothing else.

```
┌──────────────────────────────────────────────────────────────────┐
│ ← Campaigns     ✓ Audience ── ✓ Messages ── ● Delivery            │
│ "Son 30 günde sepetine…" · 472 people                             │
├──────────────────────────────────────────────────────────────────┤
│ Sending · 312 of 781 messages sent          about 5 seconds left  │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓░░░░░░░░░░░░░░░░░░░░                                  │
│                                                                   │
│ ┌ SMS ──────────────────────┐  ┌ Email ────────────────────────┐  │
│ │ 156 of 380 sent           │  │ 156 of 401 sent               │  │
│ │ ▓▓▓▓▓▓▒░░░░░░░░░░         │  │ ▓▓▓▓▓▓▒░░░░░░░░░░░            │  │
│ │ Waiting 219 · Retrying 4  │  │ Waiting 243 · Retrying 2      │  │
│ │ Failed 1                  │  │ Failed 0                      │  │
│ │ about 98 a second         │  │ about 99 a second             │  │
│ │ 92 skipped, not opted in  │  │ 71 skipped, not opted in      │  │
│ └───────────────────────────┘  └───────────────────────────────┘  │
│                                                                   │
│ Couldn't be sent                                                  │
│  1 SMS · the provider rejected the phone number                   │
│                                                                   │
│ ▸ What was sent                                                   │
└──────────────────────────────────────────────────────────────────┘
```

- **One segmented bar per channel**: sent, retrying, failed, and the empty track for waiting. It reads at a glance with no chart to interpret.
- **Retrying is reassurance, not alarm**: "4 are being retried automatically". It also explains the last few seconds, when only retries are left and the headline becomes "Finishing up".
- **Skipped sits outside the bar**, because those messages were never going to be sent.
- **Motion:** bars glide between the one-second updates so progress looks continuous, numbers roll, and completion draws a tick. Reduced motion turns the rolling off.
- **Completed** is the same layout at rest: "Completed · 775 of 781 messages sent", with the retrying and speed lines gone.

**States**

- Just started (everything waiting).
- Sending, with or without retries.
- Finishing up (only retries left).
- Completed with everything sent; completed with failures and their reasons.
- Opened later (completed, no live stream).
- Reconnecting: the last numbers stay, greyed, with a small badge.

**Everywhere** (I'll write these into both documents unless you object): a loading skeleton per screen, a not-found page with a link home, a server error with a retry, the demo banner on every page, and the "changed in another tab" notice for any 409.

**Open choices**

1. **Speed.** Recommend time left as the headline and "about 98 a second" as one small line per channel while sending. Time left is what the marketer wants, and the small line shows it is moving. No throughput chart.
2. **Words for the statuses.** Recommend four: Sent, Waiting, Retrying, Failed, with Skipped apart. Queued and in-flight messages merge into Waiting, since the difference means nothing to a marketer.
3. **Failure detail.** Recommend counts by plain-English reason, with three reasons: the provider rejected the recipient, gave up after five tries, too long for this recipient. No list of failed people and no re-send button; the retry design has no manual re-drive.
4. **What was sent.** Recommend a collapsed section with both previews, read-only. This page is the campaign's permanent record, and someone returning next week wants to see the text.
5. **Times.** Recommend "Started 14:02 · took 48 seconds" on the completed state. It needs two new timestamp columns, `approved_at` and `completed_at`, which items 9 and 11 would add.

**What the API has to return**

- `GET /campaigns/{id}/events`: one snapshot a second, ending with the final one when the campaign completes.
- A snapshot holds:
  - `status`;
  - per channel, the counts by message status and `rate_per_second` over the last five seconds;
  - `failures[]` with channel, reason and count;
  - `approved_at` and `completed_at`.
- The same object sits on the campaign as `delivery`, so the first paint and a completed campaign need no stream. The home list's three numbers are a summary of it.
- Failure reasons are a fixed set of codes: `rejected`, `gave_up`, `too_long`. The worker has to store a code, not free text; that is a note for item 11.
- Time left is computed in the page from open messages and the rate.

Once this screen is settled I write `docs/API.md` and `docs/DESIGN_BRIEF.md`, then run the session-end protocol.

Skipped: a throughput chart, a list of failed recipients, a "taking longer than usual" hint when the worker is down, export of results. Nothing was run; this is a proposal only.

## Prompt 6 (29 Nov 20:44 UTC)

Accept, write docs

### Claude

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/cmd/setup/seed.sql`

**Bash**: Read env example, session export folder, Makefile and README

````bash
cat .env.example && echo --- && ls -la ai-sessions | head -30 && echo --- && cat Makefile && echo --- && cat README.md | head -40 && echo --- && git status --short && git log --oneline -1 main
````

<details><summary>Result (64 lines)</summary>

````text
# Optional. Nothing requires a .env file: `docker compose up` and `make test` work without one.
# To set a value, copy this file to .env. Compose reads it and passes the key to the api service.

# Claude API key.
ANTHROPIC_API_KEY=
---
total 744
drwxr-xr-x@  7 user  staff     224 Nov 29 19:40 .
drwxr-xr-x@ 21 user  staff     672 Nov 29 19:40 ..
-rw-r--r--@  1 user  staff  149711 Nov 29 19:40 01-planning.md
-rw-r--r--@  1 user  staff   49778 Nov 29 19:40 02-tooling.md
-rw-r--r--@  1 user  staff   93300 Nov 29 19:40 03-walking-skeleton.md
-rw-r--r--@  1 user  staff   61529 Nov 29 19:40 04-schema-seed.md
-rw-r--r--@  1 user  staff   16370 Nov 29 19:40 render.py
---
.PHONY: up down reset logs test

# Build and start everything. The app is on http://localhost:8080.
up:
	docker compose up --build

# Stop.
down:
	docker compose down

# Stop and drop the database volume. The next up seeds again.
reset:
	docker compose down --volumes

# Follow all services.
… (cut; 64 lines in total)
````

</details>

**Bash**: Count the sample texts in code points with the longest seeded name

````bash
python3 - <<'EOF'
longest = "Abdurrahman Muhammed"
def n(s, name=longest): return len(s.replace("{{first_name}}", name))
sms_ok = "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Sana özel %30 indirimle alışverişini bugün tamamla."
sms_long = "Merhaba {{first_name}}, sepetine eklediğin ürünler hâlâ seni bekliyor! Sana özel %30 indirim fırsatını kaçırma, alışverişini bu hafta sonuna kadar hemen tamamla."
subj = "Sepetindeki ürünlerde %30 indirim seni bekliyor"
brief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
for k, v in [("sms_ok", sms_ok), ("sms_long", sms_long), ("subj", subj)]:
    print(k, "raw", len(v), "longest", n(v), "ayse", n(v, "Ayşe"))
print("brief", len(brief), "longest name", len(longest))
EOF
````

<details><summary>Result (4 lines)</summary>

````text
sms_ok raw 110 longest 116 ayse 100
sms_long raw 161 longest 167 ayse 151
subj raw 47 longest 47 ayse 47
brief 137 longest name 20
````

</details>

Writing `docs/API.md` now, then the design brief.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/API.md` (451 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/DESIGN_BRIEF.md` (428 lines)

Both documents are drafted. Now running the tests in the background while I align the plan and the decisions with what we agreed.

**Bash**: Check Docker is running, read the export script's usage, see how earlier sessions merged

````bash
(docker info >/dev/null 2>&1 && echo docker-up || (orbctl start 2>&1 | tail -2; sleep 5; docker info >/dev/null 2>&1 && echo docker-up-after-start || echo docker-down)); head -40 ai-sessions/render.py; echo ---; grep -n -i -E "git (merge|push)|merged to main|fast-forward" ai-sessions/04-schema-seed.md | tail -15
````

<details><summary>Result (43 lines)</summary>

````text
docker-up
#!/usr/bin/env python3
"""Render a Claude Code session export as readable Markdown with personal data removed.

Usage:
    python3 ai-sessions/render.py EXPORT ai-sessions/NN-title.md \\
        --title "Session NN: title" --summary "What the session did." --note "What is missing." \\
        --redact WORD ...
    python3 ai-sessions/render.py --selftest

EXPORT is the zip written by the desktop app's session export, or the
transcript.jsonl inside it. Never commit the export itself: it holds the system
context, with the account's email address and connected services.

Kept: the prompts, Claude's replies and progress notes, every tool call with its
key input, the plan, answers to questions, plan reviews, the start of each tool result.

Left out: system and harness context, Claude's internal reasoning, the text of
loaded skills, images, and the content of files written to the repository.

Replaced everywhere: this machine's home directory and user name, email addresses, keys,
and every word given with --redact (words no pattern can know, such as the names of
connected services). Run it on the machine that made the export, or the home directory
will not match. Read the result before committing it.
"""
import argparse
import html
import json
import re
import sys
… (cut; 43 lines in total)
````

</details>

**Bash**: See how the previous session exported itself and merged to main

````bash
grep -n -i -E "export_transcript|render\.py|transcript\.jsonl|\.zip|git (merge|push|checkout|switch|worktree)|--ff-only|update-ref|main\b.*(merge|push)" ai-sessions/04-schema-seed.md | tail -40
````

<details><summary>Result (12 lines)</summary>

````text
7:How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.
14:The last steps (merging to main and pushing) happened after this export.
163:   - The session is exported to `ai-sessions/NN-title.md` with `python3 ai-sessions/render.py`, which removes keys and personal data. Read the page before committing it.
180:cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/*.md; git fetch -q 2>/dev/null; git log --oneline HEAD..main; git log --oneline main..HEAD | head; git worktree list
213:On 2026-11-29 two sessions each wrote a session-export script in the same minute. The planning session merged `ai-sessions/render.py` to `main` while the tooling session committed `ai-sessions/to_markdown.py` on its own branch. The fast-forward was refused and the second script was not merged.
1115:Then finish the session protocol, merge to main and push.
1127:- [ ] Merge to main and push
1213:**Bash**: Stop stack; inspect DECISIONS rows and render.py usage
1216:docker compose down >/dev/null 2>&1; grep -n "17 \|18 \|^| 2[0-9]" DECISIONS.md | head; grep -n "Status:\*\*" DECISIONS.md | sed -n 1,3p; ls ai-sessions; head -40 ai-sessions/render.py
1357:63-   - The session is exported to `ai-sessions/NN-title.md` with `python3 ai-sessions/render.py`, which removes keys and personal data. Read the page before committing it.
1385:How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.
1396:**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`
````

</details>

**Bash**: Run the full test suite in containers

````bash
make test > "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-product-screens-api-design-8ba959/63b175a1-490f-42f2-a1a1-840f78ecc35f/scratchpad/make-test.log" 2>&1; echo "exit=$?" >> "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-product-screens-api-design-8ba959/63b175a1-490f-42f2-a1a1-840f78ecc35f/scratchpad/make-test.log"
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: bpe935uwz. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-product-screens-api-design-8ba959/63b175a1-490f-42f2-a1a1-840f78ecc35f/tasks/bpe935uwz.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Read how the last session ran its export

````bash
sed -n 1380,1470p ai-sessions/04-schema-seed.md; echo ...; sed -n 1,16p ai-sessions/04-schema-seed.md
````

<details><summary>Result (33 lines)</summary>

````text
It built work item 1: four Go binaries, six Compose services, one minimal migration with 20 seeded users, and a bare Vue page that takes a brief from audience to sent messages on fake logic. It then checked the item's done-when list through nginx and in the browser, measured the nginx buffering and stale-address behaviour, ran /ponytail-review and fixed its findings.

Claude Code session, 28 Nov 2026 21:48 to 28 Nov 2026 22:23 UTC. Model `claude-fable-5-2`. 1 prompts, 114 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.
docs: export the walking skeleton session to ai-sessions
` ` ` `

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`
...
# Session 04: schema, migrations, seed (work item 2)

It answered the reviewer's question on concurrent content generation with a lease, recorded as decided under item 3. It then built work item 2: the final schema with constraints, a deterministic 5,000-user seed whose example-brief cohort is 472 users, an integration harness on a throwaway Postgres, and four integration tests. It found and fixed a seed bug where Postgres pushed a random() filter down to a VALUES list, checked the flow in the browser, ran /ponytail-review and fixed both findings.

Claude Code session, 29 Nov 2026 14:52 to 29 Nov 2026 16:19 UTC. Model `claude-opus-5-5`. 2 prompts, 50 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The 
… (cut; 33 lines in total)
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21, 27 and 28
````

With:

````text
- Why: [../DECISIONS.md](../DECISIONS.md), entries 15, 17, 21 and 27 to 34
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
It carries no email address or phone number. The previews show `sample[0].first_name` in place of `{{first_name}}`.
````

With:

````text
It carries no email address or phone number. The previews show `sample[0].first_name` in place of `{{first_name}}`. With an empty sample the variable is shown as written, in the page and in the email preview.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 3 | API contract and design brief | no | M | todo |
````

With:

````text
| 3 | API contract and design brief | no | M | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
Item 7 builds it, column included, since it owns the endpoint and regeneration.

**After this item.**
````

With:

````text
Item 7 builds it, column included, since it owns the endpoint and regeneration.

**Outcome.** The screens were agreed one at a time before either document was written; the reasons are in `DECISIONS.md` rows 28 to 34. Where that changed a later item, the item's text below was changed with it. `docs/API.md` ends with the list of differences from the skeleton and the item that applies each. Three things differ from the lists above: there is no `thinking` event, a rule that matches nobody does not cancel the campaign, and scheduled sending is in neither document.

**After this item.**
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Audience query: the count per channel after consent, and five sample users. It runs in a read-only transaction with a statement timeout.
- `POST /campaigns/{id}/audience` stores the validated rule and moves the campaign from `draft` to `audience_ready`. It can be called again in either status, optionally with an edited brief. Until item 6 it uses a canned rule.
````

With:

````text
- Audience query: the count per channel after consent, and five sample users. It runs in a read-only transaction with a statement timeout. Until approval it runs on every response that carries the campaign; nothing is stored.
- `POST /campaigns/{id}/audience` stores the validated rule and moves the campaign from `draft` to `audience_ready`. It can be called again from `draft`, `audience_ready` and `content_ready`, optionally with an edited brief. From `content_ready` it discards the content. On an error nothing is saved. Until item 6 it uses a canned rule.
- The error envelope and the problem shape from `docs/API.md` replace the skeleton's `{"error": "text"}`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
  - Demo fake for no-key mode: plausible canned output with delays. A marker in the brief selects a scenario: invalid then valid, three failures, zero audience, unmapped warning.
````

With:

````text
  - Demo fake for no-key mode: plausible canned output with delays. A marker in the brief selects a scenario: invalid then valid, three failures, zero audience, unmapped warning. `/health` lists the scenarios as a label and a ready-made brief, for the demo banner's menu.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- The generation lease from item 3: one generation per campaign at a time, a second POST answers 409.
- `PUT /campaigns/{id}/content` saves a manual edit, returns the validation result and increments `content_version`.
````

With:

````text
- The generation lease from item 3: one generation per campaign at a time, a second POST answers 409. While it is live, deriving the audience and saving content answer 409 too.
- `PUT /campaigns/{id}/content` saves a manual edit and increments `content_version`. An invalid edit is refused with every problem and nothing is saved. It is allowed in `audience_ready` too, so the last draft of a failed generation can be fixed by hand.
- `POST /campaigns/{id}/content/check`: the same validation with nothing saved, for the editor's counters.
- A campaign with nobody reachable answers 409 `audience_empty` on all three.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
  1. A conditional UPDATE from `content_ready` to `sending`, with the version check.
  2. `INSERT … SELECT` from the compiled rule for both channels, as `pending` or `skipped` by consent, with `ON CONFLICT DO NOTHING`.
- The first call and any repeat return the same 200 body.
````

With:

````text
  1. A conditional UPDATE from `content_ready` to `sending`, with the version check. It sets `approved_at`.
  2. `INSERT … SELECT` from the compiled rule for both channels, as `pending` or `skipped` by consent, with `ON CONFLICT DO NOTHING`.
- If no `pending` row would be inserted, the transaction rolls back and the answer is 409 `audience_empty`.
- The first call and any repeat return 200 with the campaign. `status` and `delivery` move as sending progresses, so repeats are the same campaign, not the same bytes.
- From approval on, the campaign's `audience` is read from its message rows.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Twenty concurrent approvals: one transition, a row count equal to audience times channels, identical responses.
````

With:

````text
- Twenty concurrent approvals: one transition, a row count equal to audience times channels, and every response a 200 for the same campaign and `content_version`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- The campaign moves to `completed` when no open rows remain.
- Graceful shutdown on SIGTERM.
````

With:

````text
- The campaign moves to `completed` when no open rows remain, and `completed_at` is set.
- A failed row stores its reason in `last_error` as one of the codes in `docs/API.md`: `rejected`, `gave_up`, `too_long`.
- Graceful shutdown on SIGTERM.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- `GET /campaigns/{id}/events`: one snapshot per second from a single GROUP BY query, in the shape defined in `docs/API.md`. The stream ends when the campaign completes.
````

With:

````text
- `GET /campaigns/{id}/events`: one snapshot per second from a single GROUP BY query, in the shape defined in `docs/API.md`. The stream ends when the campaign completes.
- The same `delivery` object on `GET /campaigns/{id}`, and its three totals on each row of the list, which becomes summaries of the newest 50.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**Not in this item.** Cancelling a scheduled campaign, and recipient time zones.
````

With:

````text
**Not in this item.** Cancelling a scheduled campaign, and recipient time zones.

**Note from item 3.** Scheduling is in neither the design nor the contract. Building this item adds one date field to the approval dialog, styled by hand, and changes `docs/API.md` then.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- **Diagrams:** updated for two changes. There is no `approved` state, and content generation is a POST, not a GET.
````

With:

````text
- **Diagrams:** updated for four changes. There is no `approved` state. Content generation is a POST, not a GET. A rule that matches nobody keeps the campaign editable and does not cancel it. Editing the brief leads from `content_ready` back to `audience_ready`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- More than one email layout, and MJML.
````

With:

````text
- More than one email layout, and MJML.
- Campaign names. The brief is the title.
- Search, filters and paging in the campaign list. It shows the newest 50.
- Editing the audience's conditions directly. The brief is the only input.
- Regenerating one channel alone, and a history of earlier versions.
- A "preview as" switch between sample people.
- A list of the people whose message failed, and a button to send to them again.
- A throughput chart on the dashboard.
- A hint on the dashboard when the worker is not running.
````

</details>

**Bash**: Read the test run's result lines

````bash
L="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-product-screens-api-design-8ba959/63b175a1-490f-42f2-a1a1-840f78ecc35f/scratchpad/make-test.log"; grep -E "^(ok|FAIL|---|exit=)|Test Files|Tests |no test files" "$L" | tail -25
````

<details><summary>Result (13 lines)</summary>

````text
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.426s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
?   	github.com/bercats/smart-campaign-composer/internal/campaign	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.031s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.032s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.004s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m1 passed[39m[22m[90m (1)[39m
exit=0
````

</details>

Tests are green. Recording the decisions, then the review.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| 23 | Scheduled sending | Optional (item 17). `send_at` on approval sets the initial `next_attempt_at`. | The queue already refuses to claim a row before its time, so scheduling needs no new component. It leaves out cancelling a scheduled campaign and recipient time zones. |
````

With:

````text
| 23 | Scheduled sending | Optional (item 17). `send_at` on approval sets the initial `next_attempt_at`. It is in neither the design nor the contract. | The queue already refuses to claim a row before its time, so scheduling needs no new component. It leaves out cancelling a scheduled campaign and recipient time zones. A schedule that cannot be cancelled is not a state worth designing, so item 3 left it out; building it adds one date field to the approval dialog. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
A second generation answers 409. Planned for items 3 and 7. | One paid Claude call per campaign at a time. A `generating` status would be a lock that stays stuck after a crash; a lease is a lock with a timer, visible to every tab, and the queue already uses the same claim pattern. |
````

With:

````text
A second generation answers 409, and so do deriving the audience and saving content while it runs. Approve and cancel are not blocked: the running generation then finds the status changed and saves nothing. Written down in `docs/API.md` (item 3), built in item 7. | One paid Claude call per campaign at a time. A `generating` status would be a lock that stays stuck after a crash; a lease is a lock with a timer, visible to every tab, and the queue already uses the same claim pattern. Blocking approve would let an abandoned tab hold up a send. |
| 28 | Screens follow the server status | The campaign page shows the step its status dictates: Audience, Messages, Delivery. There is no client-side step. Approval is a dialog over the messages, not a page, and its button carries the number of 
… (cut; 8 lines in total)
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: List the session's changes and locate the lines under review

````bash
git status --short && git diff --stat && grep -n "rate_per_second\` is\|Time left is computed\|measured when the content was saved" docs/API.md && grep -n "D1 |\|D3 |\|H1 |\|^| Sending | The brief above\|^| Draft | Remind" docs/DESIGN_BRIEF.md
````

<details><summary>Result (15 lines)</summary>

````text
M DECISIONS.md
 M docs/PLAN.md
?? docs/API.md
?? docs/DESIGN_BRIEF.md
 DECISIONS.md | 11 +++++++++--
 docs/PLAN.md | 41 ++++++++++++++++++++++++++++++-----------
 2 files changed, 39 insertions(+), 13 deletions(-)
142:| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is not listed. |
185:- `rate_per_second` is the messages sent on that channel in the last five seconds, divided by five and rounded. It is 0 once the campaign completes.
194:The UI's words for the message statuses: `pending` and `sending` together are "Waiting", `retry` is "Retrying", `sent` is "Sent", `failed` is "Failed", `skipped` is "Skipped". Time left is computed in the page: for each channel, open messages (`pending + sending + retry`) divided by `rate_per_second`, and the larger of the two.
126:| H1 | With campaigns | The box and a list with one row of each status. Demo banner on. |
282:| D1 | Just started | "Sending · 0 of 781 messages sent". Both bars empty. Everything is Waiting. |
284:| D3 | Finishing up | The headline becomes "Finishing up · 778 of 781 messages sent". Only retries are left: "3 are being retried automatically." No speed line. |
409:| Sending | The brief above | 312 of 781 sent | 2 minutes ago |
412:| Draft | Remind people in Antalya who haven't purchased in the last 60 days that we miss them. | | yesterday |
````

</details>

#### Review of this session's changes

What this change does: It adds two documents, `docs/API.md` (the shapes the frontend and backend exchange) and `docs/DESIGN_BRIEF.md` (the text you paste into Claude Design). It also updates `docs/PLAN.md` and `DECISIONS.md` so later work items agree with what we decided. No code changed. I assumed the stated load: one marketer, a few thousand recipients.

**Should fix**

1. **The speed number is wrong for short campaigns** (`docs/API.md:185`)
   - **What this is:** `rate_per_second` is the "about 98 a second" line on the dashboard.
   - **Problem:** It divides the last five seconds of sends by five. The sample campaign finishes in about four seconds, so the number never gets above roughly 76, and it starts near 20. The brief shows 98 for that same campaign.
   - **Fix:** Divide by the real window: five seconds, or the time since approval when that is shorter. One clause.
   - **If we skip it:** The rate limit looks broken to a reviewer, and time left is overestimated up to five times.

2. **Time left divides by zero** (`docs/API.md:194`, `docs/DESIGN_BRIEF.md:282`)
   - **What this is:** The page computes time left as open messages divided by the rate.
   - **Problem:** The rate is 0 in the first snapshot after approval, and again when only retries are waiting. The page would show "Infinity seconds left".
   - **Fix:** Say it in both documents: with a rate of 0 there is no estimate, and frame D1 shows none.
   - **If we skip it:** Whoever builds item 16 finds it in the browser, or doesn't.

3. **The "finishing up" sample numbers go backwards** (`docs/DESIGN_BRIEF.md:284`)
   - **What this is:** Frames D2, D3 and D5 are one campaign at three moments.
   - **Problem:** D3 shows 778 sent and no failures. D2, earlier, already has one failure, and D5, later, has 775 sent. A sent count cannot go down. The brief tells Claude Design the numbers add up.
   - **Fix:** D3 becomes 773 sent, 4 retrying, 4 failed, which leads to D5 exactly.
   - **If we skip it:** The design comes back with frames that contradict each other, and item 13's review has to catch it.

**Nice to have**

4. **H1 asks for a row of every status, the sample has five** (`docs/DESIGN_BRIEF.md:126`)
   - **What this is:** The home list's sample rows.
   - **Problem:** There is no "Audience ready" row, so Claude Design has to invent one.
   - **Fix:** Add one row to the sample table.
   - **If we skip it:** One invented row with made-up text.

5. **A counter can go stale, and the contract doesn't say so** (`docs/API.md:142`)
   - **What this is:** `lengths` is measured when the messages are saved.
   - **Problem:** If someone with a longer name joins the audience afterwards, the counter still says it fits. The worker already catches this per person and fails that one message as `too_long`, but the contract doesn't connect the two.
   - **Fix:** One sentence under `lengths`.
   - **If we skip it:** Someone "fixes" it later by re-validating on every read.

Verdict: fix 1, 2 and 3 first.
Not checked: whether Claude Design accepts a brief this long in one paste, and the exact wording Claude will use in `problems[].message`, which items 5 and 7 write.

Fixing all five now.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
- `rate_per_second` is the messages sent on that channel in the last five seconds, divided by five and rounded. It is 0 once the campaign completes.
````

With:

````text
- `rate_per_second` is the messages sent on that channel in the last five seconds, divided by the length of that window and rounded. The window is five seconds, or the time since `approved_at` when that is shorter, so a campaign that takes four seconds still shows its true rate. It is 0 once the campaign completes.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
divided by `rate_per_second`, and the larger of the two.
````

With:

````text
divided by `rate_per_second`, and the larger of the two. A channel with a rate of 0 and open messages has no estimate, and then the page shows none: this is the first snapshot after approval, and the end, when only retries are waiting.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
measured when the content was saved, with the limit. `email_body` has no limit and is not listed. |
````

With:

````text
measured when the content was saved, with the limit. `email_body` has no limit and is not listed. It is not measured again on read: if a person with a longer name joins the audience later, the worker's check at send fails that one message as `too_long`. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/DESIGN_BRIEF.md`

<details><summary>Change</summary>

Replaced:

````text
| D1 | Just started | "Sending · 0 of 781 messages sent". Both bars empty. Everything is Waiting. |
````

With:

````text
| D1 | Just started | "Sending · 0 of 781 messages sent". Both bars empty. Everything is Waiting. No time left and no speed line yet: there is nothing to estimate from. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/DESIGN_BRIEF.md`

<details><summary>Change</summary>

Replaced:

````text
| D3 | Finishing up | The headline becomes "Finishing up · 778 of 781 messages sent". Only retries are left: "3 are being retried automatically." No speed line. |
````

With:

````text
| D3 | Finishing up | The headline becomes "Finishing up · 773 of 781 messages sent". Nothing is Waiting; only retries are left: "4 are being retried automatically." No time left and no speed line. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/DESIGN_BRIEF.md`

<details><summary>Change</summary>

Replaced:

````text
**Delivery, completed with failures** (D5):
````

With:

````text
**Delivery, finishing up** (D3), the same campaign a moment later:

| | Sent | Waiting | Retrying | Failed | To send |
|---|---|---|---|---|---|
| SMS | 377 | 0 | 2 | 1 | 380 |
| Email | 396 | 0 | 2 | 3 | 401 |
| Total | 773 | | 4 | 4 | 781 |

**Delivery, completed with failures** (D5), the same campaign at the end:
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/docs/DESIGN_BRIEF.md`

<details><summary>Change</summary>

Replaced:

````text
| Completed | Bursa'da son 7 günde
````

With:

````text
| Audience ready | İzmir'de son 7 günde alışveriş yapanlara yeni sezon ürünlerini tanıt. | | 3 hours ago |
| Completed | Bursa'da son 7 günde
````

</details>

**Bash**: Check that every sample number in both documents adds up

````bash
python3 - <<'EOF'
# The brief promises its numbers add up: check every sample row.
rows = {
 "D2 sms":   (156+219+4+1, 380), "D2 email": (156+243+2+0, 401), "D2 sent": (156+156, 312),
 "D3 sms":   (377+0+2+1, 380),   "D3 email": (396+0+2+3, 401),   "D3 sent": (377+396, 773),
 "D3 retry": (2+2, 4), "D3 failed": (1+3, 4),
 "D5 sms":   (378+2, 380),       "D5 email": (397+4, 401),       "D5 sent": (378+397, 775), "D5 failed": (2+4, 6),
 "reasons":  (1+1+3+1, 6),
 "audience sms": (380+92, 472),  "audience email": (401+71, 472), "messages": (380+401, 781),
 "api sms":  (200+19+4+156+1, 380), "api email": (223+20+2+156+0, 401),
}
bad = {k: v for k, v in rows.items() if v[0] != v[1]}
assert not bad, bad
# D3 -> D5 must be reachable: sent and failed only grow, retries resolve.
assert 378-377 + 2-1 == 2 and 397-396 + 4-3 == 2
… (cut; 18 lines in total)
````

<details><summary>Result (4 lines)</summary>

````text
all 18 sample sums hold
docs/DESIGN_BRIEF.md:437
docs/API.md:451
      57
````

</details>

**Bash**: Check main for parallel work, then commit the two documents and the plan changes

````bash
git fetch -q 2>/dev/null; echo "main ahead of this branch:"; git log --oneline HEAD..main; echo "origin/main ahead of main:"; git log --oneline main..origin/main 2>/dev/null; git worktree list && git add docs/API.md docs/DESIGN_BRIEF.md docs/PLAN.md && git commit -q -F - <<'EOF'
docs: API contract and design brief (work item 3)

docs/API.md fixes the shapes the frontend and the backend exchange:
conventions, the campaign resource, the state table, the generation
lease, every endpoint, the content-stream events, the delivery
snapshot, and the differences from the skeleton with the item that
applies each.

docs/DESIGN_BRIEF.md is the text for Claude Design: five screens,
57 named frames, the words to use, motion, the email layout, and
sample data whose numbers add up.

The screens were agreed one at a time first. Where that changed a
later item, docs/PLAN.md changes with it: re-deriving the audience
… (cut; 22 lines in total)
````

<details><summary>Result (9 lines)</summary>

````text
main ahead of this branch:
origin/main ahead of main:
~/projects/smart-campaign-composer                                                      38a2150 [main]
~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30     c9c6d29 [claude/case-study-architecture-2d3d30]
~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def 38a2150 [claude/concurrent-campaign-content-f67def]
~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6       df42329 [claude/ponytail-docs-tooling-ffbec6]
~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959  38a2150 [claude/product-screens-api-design-8ba959]
~/projects/smart-campaign-composer/.claude/worktrees/wizardly-joliot-db5f91             3326f77 [claude/project-setup-bb31ea]
3eb89a6 docs: API contract and design brief (work item 3)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** planned. The skeleton's bare page (item 1) already follows the projection rule. **Evidence.** To fill: the review verdict and its reasons. From item 1
````

With:

````text
**Status:** planned. The contract and the brief are written (item 3), and the skeleton's bare page (item 1) already follows the projection rule. **Evidence.** To fill: the review verdict and its reasons. From item 3 (`3eb89a6`): the screens were agreed one at a time before either document was written, and rows 28 to 34 record what was decided. `docs/API.md` defines 12 endpoints, 5 stream events and 11 error codes, and ends with the differences from the skeleton and the item that applies each. `docs/DESIGN_BRIEF.md` asks for 57 named frames; a script checked 18 sums in its sample data. `/ponytail-review` found five problems in the two documents, all fixed before the commit. Two would have reached the screen: a speed figure that could never show the rate cap on a four-second campaign, and a 
… (cut; 1 lines in total)
````

</details>

**Bash**: Commit the decisions

````bash
git add DECISIONS.md && git commit -q -F - <<'EOF'
docs: item 3 done; screen decisions recorded

DECISIONS rows 28 to 34 record what was agreed screen by screen:
the page follows the server status and approval is a dialog, audience
numbers are counted and never stored, the brief can be edited on any
step before sending, the editor's counter comes from a server check,
the dashboard's words, the five stream events, and demo scenarios
served by /health. Rows 23 and 27 and entry 21 are amended.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -3 && git status --short
````

<details><summary>Result (3 lines)</summary>

````text
291ee01 docs: item 3 done; screen decisions recorded
3eb89a6 docs: API contract and design brief (work item 3)
38a2150 docs: export the schema and seed session to ai-sessions
````

</details>

**export_transcript** `{"session_id": "self"}`
