# Design brief: Smart Campaign Composer

This brief is complete on its own: paste it into Claude Design as it is. Names in `code` are fields of the app's API. They say what data exists on a screen. They are never shown to the user.

## 1. The product

A web app for a marketer. They describe a campaign in a sentence or two. Claude proposes who should receive it and writes an SMS and an email. The marketer checks both, edits if they want, and approves. The app then sends the messages and shows delivery live.

The five steps:

1. **Brief.** The marketer writes what they want.
2. **Audience.** Claude turns the brief into a rule. The app shows who matches and how many each channel can reach.
3. **Messages.** Claude writes an SMS and an email, streamed onto the screen. The marketer can edit them or ask for changes.
4. **Approval.** A last confirmation of exactly what will be sent to whom.
5. **Delivery.** Live progress while the messages go out, then a permanent record.

**The user** is a marketer, not a programmer or a statistician. Every number on a screen answers a question they would ask: how many people, how far along, what went wrong. There is no jargon.

**The promise** is that nothing is sent until a person approves. Claude proposes and the marketer decides. The audience check, the message check and the final confirmation should feel deliberate.

## 2. What we want back

- One frame for every state in the checklist in section 13, named with its code (H1, A3, …).
- The design tokens, listed: colours (including one for each delivery status), type scale, spacing, radii, shadows, motion durations and easings.
- Self-contained assets: no CDN, no remote font, no remote image. A system font stack, or font files in the handoff.
- The email layout as standalone HTML (section 11).
- A motion note for each animated element (section 10). A prototype of the streaming and of the delivery bars would help, but frames with notes are enough.

## 3. Constraints

- **Built by hand in Vue 3 with plain CSS.** There is no component library. Keep to parts that are simple to build: buttons, inputs, a dialog, a menu, a banner, cards, a stepper, a segmented progress bar.
- **English UI.** Campaign text follows the brief's language, and the samples are Turkish. Type must render İ, ı, ş, ğ, ç, ö and ü well.
- **Desktop first** at 1280 wide, usable at tablet width, 768. Side-by-side areas stack on tablet.
- **Light theme only.**
- **Accessibility.** A visible focus state on every control, WCAG AA contrast, and a status is never shown by colour alone: it has a word or an icon too. Every animation has a reduced-motion form.
- **Only the data in this brief exists.** No avatars, open rates, click rates, maps, approver names, schedules, search or filters.
- **No charts.** The only data graphic is a progress bar.
- **Text arrives in pieces.** Areas that stream must grow without the layout jumping.
- **All text is plain text.** The brief, the SMS and the email body are shown as written. There is no rich text and no markdown.
- **Sizes to allow for.** A brief is up to 2,000 characters. Counts go to five digits ("9,400 messages"). A first name can be 20 characters ("Abdurrahman Muhammed").

## 4. Words

Use these words everywhere. They are the marketer's vocabulary.

| Thing | Say | Never say |
|---|---|---|
| Recipients | people | users, records |
| Sends | messages | jobs, rows |
| Accepted by the provider | sent | delivered (there are no delivery receipts) |
| No consent for a channel | haven't opted in | no consent, suppressed |
| Part of the brief Claude could not use | not applied | unmapped |
| Automatic retry | being retried automatically | backoff, attempt 3 of 5 |
| The SMS and the email together | messages | content, copy, payload |

Campaign status labels, from `status`:

| `status` | Label |
|---|---|
| `draft` | Draft |
| `audience_ready` | Audience ready |
| `content_ready` | Awaiting approval |
| `sending` | Sending |
| `completed` | Completed |
| `cancelled` | Cancelled |

Message status words on the delivery screen: **Sent**, **Waiting**, **Retrying**, **Failed**, and **Skipped** shown apart.

## 5. Page shell

There are two pages: Home, and one campaign.

**The campaign page always shows the step its `status` dictates.** A refresh, a second tab and a pasted link all show the same thing.

| `status` | Step shown |
|---|---|
| `draft`, `audience_ready` | Audience |
| `content_ready` | Messages |
| `sending`, `completed` | Delivery |
| `cancelled` | A read-only view of whatever existed |

Shell elements on the campaign page:

- **Header.** A link back to "Campaigns", and the status label.
- **Stepper.** Three steps: Audience, Messages, Delivery. It shows progress and is not navigation; steps cannot be clicked.
- **`⋯` menu.** One item, "Cancel campaign", present on every step before sending and gone from Delivery.
- **Context strip.** Under the header on every step: the brief, truncated to two lines and expandable, with "Edit brief" before sending. Once the audience is known it adds one line: "472 people · SMS 380 · Email 401". The marketer always sees who the campaign goes to without going back.

Shell elements on every page:

- **Demo banner.** Shown when the app runs without a Claude key (`llm` is `fake`): "Demo mode: no Claude API key is set, so replies are canned." On Home it has a "Try a scenario" menu. Each item is a label from `scenarios[].label`; choosing one fills the brief box with `scenarios[].brief`.
- **"Changed in another tab" notice.** A dismissible notice: "This campaign changed in another tab. Showing the latest." It appears whenever an action finds the campaign in a different state.

## 6. Screen 1: Home

**Purpose.** Start a campaign, and find earlier ones.

**Layout.** The brief box comes first, as the hero. The campaign list sits below it.

**Brief box**

- Heading: "What do you want to send?"
- A large text area. Placeholder: "Example: Send a 30% discount reminder to people in İstanbul who added to cart in the last 30 days but didn't buy. Friendly and short."
- Two or three example chips. Choosing one fills the box and does not submit.
- Helper line: "Say who should get it, what the offer is, and the tone. Nothing is sent until you approve."
- A character counter that appears near the 2,000 limit.
- Primary button: "Find audience". Disabled while the box is empty.

**Campaign list**

Heading: "Your campaigns". Newest first, at most 50 rows, no paging. A row opens the campaign. Each row shows:

- the status label (`status`)
- the brief, truncated (`brief`)
- its age, such as "2 minutes ago" (`created_at`)
- one fact, only for two statuses:
  - Sending: a small progress bar and "312 of 781 sent" (`delivery.sent`, `delivery.total`)
  - Completed: "775 sent · 6 failed" (`delivery.sent`, `delivery.failed`)

Other statuses show no number. A cancelled row is muted.

**Actions.** Submit the brief. That creates the campaign, opens its page, and starts finding the audience there.

| Code | State | What it shows |
|---|---|---|
| H1 | With campaigns | The box and a list with one row of each status. Demo banner on. |
| H2 | First visit | The box, and "No campaigns yet. They will appear here." |
| H3 | Loading | The box ready to use, skeleton rows below. |
| H4 | List failed to load | The box ready to use. Below: "Couldn't load your campaigns." with Retry. |
| H5 | Submitting | The button busy, the box locked. |
| H6 | Submit failed | "Couldn't create the campaign. Your text is still here." with the text kept. |
| H7 | Brief too long | The counter in the error colour, "2,113 / 2,000", the button disabled. |
| H8 | Scenario menu open | The demo banner's menu showing four labels. |

## 7. Screen 2: Audience

**Purpose.** Catch the wrong audience before anything is written. The screen answers, in order: how many people, who they are, and how many each channel can reach.

**Layout,** top to bottom:

1. **Headline number.** "472 people match" (`audience.matched`).
2. **Who they are.** The conditions as a short list under "People who …", one line each, from `rule.conditions[].text`: "Live in İstanbul", "Added to cart in the last 30 days", "Did not purchase in the last 30 days".
3. **Two channel cards,** SMS and Email. Each shows "380 will receive" (`audience.sms.reachable`) and "92 haven't opted in" (`audience.sms.no_consent`).
4. **"Not applied" warning,** only when `rule.unmapped` is not empty: "Not applied: "premium kullanıcılar". This part of your brief couldn't be turned into a rule, so the audience is wider than it describes." It warns and does not block. The sentence holds for a part the audience leaves out and for a district, where the audience is the city it is in (changed on 2026-12-01; the frames A3 and P3 still carry "so the audience ignores it"). It sits right above the main button.
5. **"A few of them."** Up to five rows from `audience.sample`: first name, city, and a tick or cross for SMS and for Email. No email address and no phone number.
6. **Primary button:** "Write the messages".

**Actions**

- **Write the messages.** Moves to the Messages screen and starts the stream.
- **Edit brief** (context strip). The brief becomes editable in place with "Find audience again" and "Never mind".
- **Cancel campaign** (`⋯` menu). Asks first: "Cancel this campaign? Nothing has been sent. It stays in your list as cancelled." Buttons: "Keep campaign", "Cancel campaign".

| Code | State | What it shows |
|---|---|---|
| A1 | Reading the brief | "Reading your brief…" over a skeleton of this layout. This takes a few seconds. There is no attempt counter. |
| A2 | Ready | The full layout. |
| A3 | Ready, with "not applied" | A2 plus the warning. |
| A4 | Nobody matches | "No one matches." The conditions stay visible so the marketer can see why. "Edit brief" is the main action. There is no "Write the messages". |
| A5 | Matches, nobody opted in | "3 people match, but none of them has opted in to SMS or email." Same actions as A4. |
| A6 | Couldn't understand the brief | "We couldn't turn this brief into an audience." Then the reasons as a list (`problems[].message`), such as "The brief does not say who should receive the campaign." Then a hint: "You can choose people by city, by who added to cart, and by who purchased, within a number of days." The brief is editable, with "Find audience". |
| A7 | Claude unavailable | "Claude can't be reached right now. Nothing was changed." with "Try again". |
| A8 | Draft opened later | The brief, editable, with "Find audience". Nothing starts by itself. |
| A9 | Editing the brief | The context strip in edit mode over A2. |
| A10 | Messages being written in another tab | A2 with the main button replaced by a waiting note: "The messages are being written in another tab. This page will follow when they're ready." |
| A11 | Cancel confirmation | The `⋯` menu's dialog. |
| A12 | Cancelled | Read-only A2 with a "Cancelled. Nothing was sent." banner, no actions, and the stepper stopped where it was. |

## 8. Screen 3: Messages

**Purpose.** Watch Claude write, check both messages as the recipient will see them, fix what needs fixing.

**Layout.** Two previews side by side, then one row of actions. On tablet the previews stack.

**SMS preview: the top half of a phone**

- A phone frame cut off halfway down. The lower half is not needed.
- A status bar, a sender name ("YOURSTORE"), and the SMS as one incoming bubble (`content.sms`).
- Under the phone: a counter, "116 / 160", with a small meter and a tick (`lengths.sms.length`, `lengths.sms.limit`).

**Email preview: an email-client window**

- Header rows: From "Your Store", To "Ayşe", Subject (`content.email_subject`).
- The body below, in the real email layout (section 11).
- A "Phone | Desktop" switch that sets the body's width to 320 or 600.
- Under it: a counter for the subject, "47 / 80" (`lengths.email_subject`). The body has no limit and no counter.

**One help line** near the counters: "Counted with the longest first name in your audience, so it fits everyone."

**The name in the previews.** Where the text has `{{first_name}}`, the preview shows a real sample name, "Ayşe" (`audience.sample[0].first_name`), tinted so it reads as something that changes per person. The raw `{{first_name}}` appears only in edit mode. If there is no sample person, show the variable as a small labelled pill.

**Status line.** Above the previews while Claude works: what is happening, the attempt count when it is past the first, and a "Stop" button.

**Actions when ready**

- **Edit.** One edit mode for all three texts. The SMS bubble becomes editable. The email window becomes a compose form with a subject input and a body text area. An "Insert first name" button puts `{{first_name}}` at the cursor. The counters follow the typing with a short delay, because they come from the server. One "Save" and one "Discard". Saving reports every problem at once, each at its field.
- **Ask for changes.** A short note field, up to 500 characters, placeholder "Shorter, and say the discount ends on Sunday". One line under it: "This writes all three texts again and replaces the current ones." Button: "Rewrite".
- **Review and send.** Opens the approval dialog. Hidden while the editor is open.
- **Edit brief** (context strip). Asks first: "Change the brief? The audience will be found again and the current messages will be discarded." Buttons: "Keep messages", "Change brief".

**How a generation plays**

1. **Thinking.** Before any text: a typing indicator in the phone bubble, skeleton lines in the email, "Claude is writing…" in the status line.
2. **Streaming.** Text fills one field at a time: the SMS, then the subject, then the body. A caret marks where text is arriving. The counters are not shown yet.
3. **Check.** When the text is complete the server validates it. The caret goes and the counters appear with a tick.
4. **Final email.** While streaming, the email body is plain text inside the window. Once it passes the check it crossfades to the real layout.

| Code | State | What it shows |
|---|---|---|
| M1 | Thinking | Typing indicator, skeleton email, "Claude is writing…", Stop. |
| M2 | Streaming the SMS | The bubble half filled with a caret. The email still a skeleton. |
| M3 | Streaming the email | The SMS complete. The subject complete, the body arriving with a caret. |
| M4 | Ready | Both previews final, both counters with ticks, the three actions. |
| M5 | Retrying | The status line reads: "The SMS came out 7 characters too long. Claude is rewriting it. Attempt 2 of 3." The rejected text is wiped and the new text streams in. |
| M6 | Failed after three attempts | "Claude couldn't fit the limits in three attempts." The last draft stays visible with its problem marked on the SMS: "167 / 160". Buttons: "Try again" and "Edit it yourself". |
| M7 | Claude declined | "Claude declined to write these messages. Try changing the brief." with "Edit brief". |
| M8 | Claude unavailable, or connection lost | "Claude can't be reached right now. Nothing was saved." or "The connection dropped while writing. Nothing was saved." with "Try again". |
| M9 | Editing | The editable bubble and the compose form, live counters, "Insert first name", Save, Discard. |
| M10 | Editing, with problems | Two problems at once: the SMS at "167 / 160" with its message, and in the body "{{last_name}} is not a variable you can use. Only {{first_name}} is available." |
| M11 | Ask for changes | The note field open over M4. |
| M12 | Rewriting over existing messages | The previous texts wiped, new text streaming, Stop. If it fails, the previous messages come back with: "Couldn't write a new version. Your previous messages are unchanged." |
| M13 | New version being written in another tab | M4 with a banner, "A new version is being written in another tab. This page will update when it's ready.", and the actions disabled. |
| M14 | Changed in another tab, on save | The editor stays open with the marketer's text and a notice: "The messages changed in another tab. Save again to replace that version." |
| M15 | Edit brief confirmation | The dialog described above. |
| M16 | Email at phone width | M4 with the switch on "Phone". |
| M17 | Cancelled | Read-only M4 with the "Cancelled. Nothing was sent." banner and no actions. |
| M18 | Tablet width | M4 stacked. |

## 9. Screen 4: Approval, and Screen 5: Delivery

### Approval

**Purpose.** One last statement of what will happen, then one click that cannot be undone.

**It is a dialog over the Messages screen,** not a page. The previews stay visible behind it.

Contents, top to bottom:

1. Title: "Send this campaign?"
2. Two rows. "SMS · 380 people · 92 skipped, haven't opted in" and "Email · 401 people · 71 skipped, haven't opted in" (`audience.sms`, `audience.email`).
3. "Going to people who", then the conditions (`rule.conditions[].text`).
4. The "not applied" warning again, when there is one.
5. One line: "Sending starts right away and can't be stopped."
6. Buttons: "Back", and the primary, which carries the number: "Send 781 messages" (`audience.sms.reachable + audience.email.reachable`).

There is no checkbox and nothing to type. The message text is not repeated in the dialog.

| Code | State | What it shows |
|---|---|---|
| P1 | Opening | The dialog with its numbers as skeletons for a moment. It refreshes the counts when it opens. |
| P2 | Ready | As described. |
| P3 | Ready, with "not applied" | P2 plus the warning. |
| P4 | Nobody to send to right now | "There is nobody to send to right now. The audience has changed since these messages were written." The primary button is unavailable. "Back" stays. |
| P5 | Sending in flight | The primary button busy, "Queuing 781 messages…". The dialog cannot be closed. |
| P6 | Couldn't confirm | "We couldn't confirm that sending started. Try again; nothing is sent twice." with "Try again". |

After a successful click the dialog closes and the page becomes Delivery.

### Delivery

**Purpose.** Answer four questions in this order: is it going, how far along is it, did anything go wrong, who was left out. While sending it is live, updated every second. Afterwards it is the campaign's permanent record.

**Layout,** top to bottom:

1. **Headline.** "Sending · 312 of 781 messages sent" (`delivery.sent`, `delivery.total`) with "about 3 seconds left" at the side, and one overall progress bar.
2. **Two channel cards,** SMS and Email. Each has:
   - "156 of 380 sent"
   - one segmented bar: sent, retrying, failed, and the empty track for waiting
   - a legend with numbers: Waiting 219 · Retrying 4 · Failed 1
   - while sending, one small line: "about 98 a second" (`rate_per_second`)
   - apart from the bar, in a quiet style: "92 skipped, haven't opted in"
3. **"Couldn't be sent,"** only when something failed. One line per reason and channel, with a count (`delivery.failures`):
   - `rejected`: "the provider rejected the phone number" for SMS, "the provider rejected the email address" for email
   - `gave_up`: "gave up after repeated tries; it may still have arrived" (changed on 2026-12-02: the worker tries eight times since item 11, and a message it gave up on may have reached the person; the frame D5 still carries "gave up after five tries")
   - `too_long`: "too long for this person's name"
4. **"What was sent."** Collapsed by default. Opens to both previews from the Messages screen, read-only.

There is no list of failed people and no button to send again. Retrying is reassurance: "4 are being retried automatically."

| Code | State | What it shows |
|---|---|---|
| D1 | Just started | "Sending · 0 of 781 messages sent". Both bars empty. Everything is Waiting. No time left and no speed line yet: there is nothing to estimate from. |
| D2 | Sending | The layout above, with retries and one failure. |
| D3 | Finishing up | The headline becomes "Finishing up · 773 of 781 messages sent". Nothing is Waiting; only retries are left: "4 are being retried automatically." No time left and no speed line. |
| D4 | Completed, everything sent | "Completed · 781 of 781 messages sent" with a tick, then "Started 14:02 · took 9 seconds" (`approved_at`, `completed_at`). Bars full. No Waiting, no Retrying, no speed. |
| D5 | Completed, with failures | "Completed · 775 of 781 messages sent", "Started 14:02 · took 19 seconds", and "Couldn't be sent" with its reasons. |
| D6 | "What was sent" open | D5 with the section open. |
| D7 | Reconnecting | D2 with the numbers greyed and a small "Reconnecting…" badge. The last numbers stay on screen. |
| D8 | Loading | A skeleton of this layout. |
| D9 | Tablet width | D2 stacked. |

## 10. Shared states and motion

**Shared states**

| Code | State | What it shows |
|---|---|---|
| S1 | Campaign not found | "This campaign doesn't exist." with a link to Campaigns. |
| S2 | Something went wrong | "Something went wrong on our side." with "Try again". It replaces the step's content and keeps the shell. |
| S3 | Changed in another tab | The notice from section 5, shown over the Messages screen. |
| S4 | Campaign page loading | The shell with a skeleton step. |

**Motion.** Motion shows that something is alive or has just changed. Nothing is decorative. Give each a duration and an easing as tokens, and a reduced-motion form.

| Where | Motion | Reduced motion |
|---|---|---|
| Skeletons | A slow shimmer. | Static. |
| Audience headline | The number counts up when the audience arrives. | The number appears. |
| Audience conditions | They fade in one after another. | They appear together. |
| Thinking | A typing indicator, three dots. | Static dots. |
| Streaming text | Text is revealed at a steady pace with a blinking caret, however unevenly it arrives. The bubble and the body grow smoothly. | Text appears in pieces as it arrives, no caret blink. |
| Retry | The rejected text fades out, the field's edge takes the warning colour briefly, new text streams in. No shaking. | Text is replaced at once. |
| Check passed | The counters fade in and the tick draws. The email body crossfades from plain text to the final layout. | They appear. |
| Delivery bars | Each bar glides to its new value over the one second between updates, so progress looks continuous. The retrying segment pulses softly. | Bars jump to the new value, no pulse. |
| Delivery numbers | Digits roll to the new value. | Numbers change. |
| Completion | The bars settle full and a tick draws once. | The tick appears. |

## 11. The email layout

Return the email as standalone HTML, apart from the app's frames. Our server fills it with the subject and the paragraphs and sends it, so it has to work in real email clients.

- **Table layout** with `role="presentation"`. No flexbox and no grid.
- **Inline CSS.** The layout must not depend on a `<style>` block.
- **One column,** fluid up to 600 pixels: `width:100%; max-width:600px`.
- **System fonts** only.
- **No script, no external resource, no image that is required.** A text wordmark, "Your Store", stands in for a logo.
- **No button and no link.** Claude writes text only.
- **A quiet footer** with the store name. No unsubscribe link and no legal text.
- It must look right at 320 and at 600 wide.

Two placeholders, written exactly like this so we can find them:

- `%%SUBJECT%%` in the `<title>`. The subject is not repeated in the body.
- `%%PARAGRAPH%%` inside one paragraph block. Mark the block with `<!-- paragraph:start -->` and `<!-- paragraph:end -->`. Our code repeats it once for each paragraph.

Return two files: `email-layout.html` with the placeholders, and `email-sample.html` filled with the sample email from section 12.

## 12. Sample data

Use this data in the frames. The numbers add up; please keep them as they are.

**The brief** (Turkish, as a marketer writes it):

> Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.

It means: send a 30% discount reminder to people in İstanbul who added to cart in the last 30 days and did not buy; friendly but short.

**Audience**

- 472 people match.
- Conditions: "Live in İstanbul", "Added to cart in the last 30 days", "Did not purchase in the last 30 days".
- SMS: 380 will receive, 92 haven't opted in.
- Email: 401 will receive, 71 haven't opted in.
- Messages in total: 781.
- "Not applied" example: "premium kullanıcılar".

| First name | City | SMS | Email |
|---|---|---|---|
| Ayşe | İstanbul | ✓ | ✓ |
| Mehmet | İstanbul | ✗ | ✓ |
| Zeynep | İstanbul | ✓ | ✓ |
| Abdurrahman Muhammed | İstanbul | ✓ | ✗ |
| Çağrı | İstanbul | ✓ | ✓ |

**SMS** (116 of 160 with the longest name):

> Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Sana özel %30 indirimle alışverişini bugün tamamla.

**SMS that is too long**, for the retry and failure frames (167 of 160 with the longest name, though only 151 for "Ayşe"):

> Merhaba {{first_name}}, sepetine eklediğin ürünler hâlâ seni bekliyor! Sana özel %30 indirim fırsatını kaçırma, alışverişini bu hafta sonuna kadar hemen tamamla.

**Email subject** (47 of 80):

> Sepetindeki ürünlerde %30 indirim seni bekliyor

**Email body** (three paragraphs):

> Merhaba {{first_name}},
>
> Sepetine eklediğin ürünler hâlâ seni bekliyor. Alışverişini tamamlaman için sana özel %30 indirim tanımladık.
>
> Görüşmek üzere!

**Senders in the previews:** SMS from "YOURSTORE". Email from "Your Store", to "Ayşe".

**Delivery, mid-send** (D2):

| | Sent | Waiting | Retrying | Failed | To send | Skipped | Speed |
|---|---|---|---|---|---|---|---|
| SMS | 156 | 219 | 4 | 1 | 380 | 92 | about 98 a second |
| Email | 156 | 243 | 2 | 0 | 401 | 71 | about 99 a second |
| Total | 312 | | | 1 | 781 | | about 3 seconds left |

**Delivery, finishing up** (D3), the same campaign a moment later:

| | Sent | Waiting | Retrying | Failed | To send |
|---|---|---|---|---|---|
| SMS | 377 | 0 | 2 | 1 | 380 |
| Email | 396 | 0 | 2 | 3 | 401 |
| Total | 773 | | 4 | 4 | 781 |

**Delivery, completed with failures** (D5), the same campaign at the end:

| | Sent | Failed | To send | Skipped |
|---|---|---|---|---|
| SMS | 378 | 2 | 380 | 92 |
| Email | 397 | 4 | 401 | 71 |
| Total | 775 | 6 | 781 | |

"Couldn't be sent": 1 SMS, the provider rejected the phone number. 1 SMS, gave up after repeated tries; it may still have arrived. 3 emails, the provider rejected the email address. 1 email, gave up after repeated tries; it may still have arrived.

**Home list** (H1), newest first:

| Status | Brief | Fact | Age |
|---|---|---|---|
| Sending | The brief above | 312 of 781 sent | 2 minutes ago |
| Awaiting approval | Thank people in Ankara and İzmir who purchased in the last 14 days, and offer 10% off their next order. | | 1 hour ago |
| Audience ready | İzmir'de son 7 günde alışveriş yapanlara yeni sezon ürünlerini tanıt. | | 3 hours ago |
| Completed | Bursa'da son 7 günde sepetine ürün ekleyenlere hafta sonu indirimi duyurusu gönder. | 1,204 sent · 9 failed | yesterday |
| Draft | Remind people in Antalya who haven't purchased in the last 60 days that we miss them. | | yesterday |
| Cancelled | Adana'daki kullanıcılara yeni mağaza açılışını duyur. | | 2 days ago |

**Demo scenarios** (H8): "Messages need a second attempt", "Messages fail three times", "Nobody to send to", "Part of the brief can't be applied".

## 13. Frame checklist

Return one frame for each code.

- **Home:** H1, H2, H3, H4, H5, H6, H7, H8
- **Audience:** A1, A2, A3, A4, A5, A6, A7, A8, A9, A10, A11, A12
- **Messages:** M1, M2, M3, M4, M5, M6, M7, M8, M9, M10, M11, M12, M13, M14, M15, M16, M17, M18
- **Approval:** P1, P2, P3, P4, P5, P6
- **Delivery:** D1, D2, D3, D4, D5, D6, D7, D8, D9
- **Shared:** S1, S2, S3, S4
- **Email:** `email-layout.html`, `email-sample.html`
- **Tokens:** the list from section 2
