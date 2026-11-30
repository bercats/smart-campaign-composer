# Smart Campaign Composer: design handoff

Canvas: https://claude.ai/artifact/W3WmcyrJJ7ZcZcjAEuDdBP

Open README.html for the readable version. This file is the plain-text copy.

## Contents

- `frames/` one standalone HTML file per frame (no runtime, no network), named with its code
- `tokens.css` every token as a CSS custom property
- `motion.css` shared state rules, keyframes and their reduced-motion form
- `email/email-layout.html` with `%%SUBJECT%%` and `%%PARAGRAPH%%`; `email/email-sample.html` filled with the sample

## Frames

### Foundations

- **Tokens** : `frames/Main.html`
- **Shell** campaign page, 1280: `frames/Shell.html`
- **Shell** campaign page, 768: `frames/Shell-tablet.html`
- **Shell** every state: `frames/Shell-states.html`

### Home

- **H1** With campaigns: `frames/H1.html`
- **H2** First visit: `frames/H2.html`
- **H3** Loading: `frames/H3.html`
- **H4** List failed to load: `frames/H4.html`
- **H5** Submitting: `frames/H5.html`
- **H6** Submit failed: `frames/H6.html`
- **H7** Brief too long: `frames/H7.html`
- **H8** Scenario menu open: `frames/H8.html`

### Audience

- **A1** Reading the brief: `frames/A1.html`
- **A2** Ready: `frames/A2.html`
- **A3** Ready, with "not applied": `frames/A3.html`
- **A4** Nobody matches: `frames/A4.html`
- **A5** Matches, nobody opted in: `frames/A5.html`
- **A6** Couldn't understand the brief: `frames/A6.html`
- **A7** Claude unavailable: `frames/A7.html`
- **A8** Draft opened later: `frames/A8.html`
- **A9** Editing the brief: `frames/A9.html`
- **A10** Messages being written in another tab: `frames/A10.html`
- **A11** Cancel confirmation: `frames/A11.html`
- **A12** Cancelled: `frames/A12.html`

### Messages

- **M1** Thinking: `frames/M1.html`
- **M2** Streaming the SMS: `frames/M2.html`
- **M3** Streaming the email: `frames/M3.html`
- **M4** Ready: `frames/M4.html`
- **M5** Retrying: `frames/M5.html`
- **M6** Failed after three attempts: `frames/M6.html`
- **M7** Claude declined: `frames/M7.html`
- **M8** Claude unavailable, or connection lost: `frames/M8.html`, `frames/M8-dropped.html`
- **M9** Editing: `frames/M9.html`
- **M10** Editing, with problems: `frames/M10.html`
- **M11** Ask for changes: `frames/M11.html`
- **M12** Rewriting over existing messages: `frames/M12.html`, `frames/M12-failed.html`
- **M13** New version being written in another tab: `frames/M13.html`
- **M14** Changed in another tab, on save: `frames/M14.html`
- **M15** Edit brief confirmation: `frames/M15.html`
- **M16** Email at phone width: `frames/M16.html`
- **M17** Cancelled: `frames/M17.html`
- **M18** Tablet width: `frames/M18.html`

### Approval

- **P1** Opening: `frames/P1.html`
- **P2** Ready: `frames/P2.html`
- **P3** Ready, with "not applied": `frames/P3.html`
- **P4** Nobody to send to right now: `frames/P4.html`
- **P5** Sending in flight: `frames/P5.html`
- **P6** Couldn't confirm: `frames/P6.html`

### Delivery

- **D1** Just started: `frames/D1.html`
- **D2** Sending: `frames/D2.html`
- **D3** Finishing up: `frames/D3.html`
- **D4** Completed, everything sent: `frames/D4.html`
- **D5** Completed, with failures: `frames/D5.html`
- **D6** "What was sent" open: `frames/D6.html`
- **D7** Reconnecting: `frames/D7.html`
- **D8** Loading: `frames/D8.html`
- **D9** Tablet width: `frames/D9.html`

### Shared

- **S1** Campaign not found: `frames/S1.html`
- **S2** Something went wrong: `frames/S2.html`
- **S3** Changed in another tab: `frames/S3.html`
- **S4** Campaign page loading: `frames/S4.html`

### Email

- **Email** 600 and 320: `frames/Email.html`

## Motion

| Where | Motion | Duration | Easing | Runs | Reduced motion | In frames |
|---|---|---|---|---|---|---|
| Skeletons | Shimmer sweeps left | --dur-shimmer (1800ms) | --ease-in-out | loop | Static | .sk |
| Spinner | Rotates | 800ms | --ease-linear | loop | Static | .spin |
| Audience headline number | Counts up from 0 to the value | --dur-count (600ms) | --ease-out | once, when the audience arrives | The number appears | not built in the frames |
| Audience conditions | Each line fades in and rises 4px, 80ms apart; cards and sample follow at 320ms | --dur-base (200ms) | --ease-out | once | They appear together | .rise |
| Thinking dots | Three dots brighten in turn, 200ms apart | --dur-pulse (1600ms) | --ease-in-out | loop | Static dots | .dot |
| Streaming text | Revealed at a steady pace (about 40 characters a second) from a buffer; bubble and body grow by height over --dur-fast | per character | --ease-linear | while streaming | Text appears in pieces as it arrives | JS |
| Caret | Blinks in steps | --dur-caret (1000ms) | steps | loop | No blink | .caret |
| Retry | Rejected text fades out (--dur-base, --ease-in); the bubble edge takes --warning-fill for 1200ms then fades over --dur-slow; new text streams in. No shaking | --dur-base, --dur-slow | --ease-in, --ease-out | once per retry | Text is replaced at once | JS |
| Check passed | Counters fade in (--dur-base); ticks draw (--dur-slow after --dur-base); email body crossfades from plain text to the layout; status line folds away | --dur-base, --dur-slow | --ease-out, --ease-in-out | once | They appear | .draw |
| Edit counters | Number dims to --ink-3 while the server answers (about 300ms after the last key), never blanks | --dur-fast | --ease-out | per keystroke burst | Same, no fade | JS |
| Phone | Desktop switch | Body width eases between 320 and 600 | --dur-slow (320ms) | --ease-in-out | on toggle | Jumps | CSS transition |
| Dialogs | Scrim fades; panel fades and rises 8px. Out over --dur-base, --ease-in. Focus opens on the safe button | --dur-slow (320ms) | --ease-out | once | Appears | .fade, .pop |
| Notices and banners | Fade in and rise 4px; dismiss over --dur-base, --ease-in | --dur-base (200ms) | --ease-out | once | Appear and go at once | .rise |
| Delivery bars | Every segment and the overall bar glide to the new value between one-second updates | --dur-tick (1000ms) | --ease-linear | each update | Bars jump | CSS transition on width |
| Retrying segment | Opacity pulses to 55% and back | --dur-pulse (1600ms) | --ease-in-out | loop | No pulse | .pulse |
| Retry line icon | Turns slowly; stops while reconnecting | --dur-flight (2400ms) | --ease-linear | loop | Static | .turn |
| Delivery numbers | Digits roll to the new value, tabular figures | --dur-count (600ms) | --ease-out | each update | Numbers change | JS |
| Sending paper plane | Takes off to the upper right, fades, returns from the lower left. On the headline and on every Sending label; still and grey while reconnecting | --dur-flight (2400ms) | --ease-in-out | loop | Static plane | .fly |
| Finishing up hourglass | Turns over | --dur-flight (2400ms) | --ease-in-out | loop | Static | .flip |
| Completion | Bars settle full; the tick draws once; legend items at zero fade out | --dur-tick, --dur-slow | --ease-out | once | The tick appears | .draw |
| Reconnecting | Numbers and bars dim and hold their last value | --dur-base (200ms) | --ease-out | once | Dims at once | CSS transition |
| "What was sent" | Opens by height | --dur-slow (320ms) | --ease-out | on toggle | Opens at once | CSS transition |

## Parts to build

- **Button**: primary, secondary, quiet, danger; busy and disabled; 44px, 36px in strips. See Main, H5, A11.
- **Text area and input**: brief box, strip editor, compose form, note field; error border and message. See H1, H7, A9, M9, M10, M11.
- **Status label**: six campaign statuses, word and icon. See Main, H1.
- **Stepper**: done, current, not started, stopped; a list, not navigation. See Shell-states.
- **Menu**: the ⋯ menu and "Try a scenario". See Shell-states, H8.
- **Banner and notice**: demo, changed in another tab, warning, error, cancelled, waiting. See Shell-states, A3, A10, A12, M6, M13, M14.
- **Context strip**: collapsed, expanded, edit mode, read-only. See Shell-states, A9.
- **Card**: channel card, sample table, message card, list. See A2, A7, H1.
- **Dialog**: cancel, change brief, approval. See A11, M15, P1 to P6.
- **Phone preview**: top half of a phone, bubble, typing dots, editable bubble. See M1, M4, M9.
- **Email window**: header rows, Phone | Desktop switch, skeleton, plain text, final layout, compose form. See M1, M3, M4, M9, M16.
- **Counter**: meter, number, tick or alert. See M4, M6, M10.
- **Progress bar**: overall bar, segmented bar with legend, small list bar. See D2, H1, Main.
- **Skeleton**: lines, pills, cards. See H3, A1, D8, S4.

## Decisions beyond the brief

- System font stack only; no font files. Campaign text carries lang="tr".
- The primary button is ink, not blue. Blue is kept for links, focus and "sent" progress.
- Failed is hatched red in bars, so it differs from Sent by pattern as well as colour. Skipped never appears in a bar.
- Character counters appear at 90% of the limit (1,800 of 2,000 in the brief box; 450 of 500 in the note field). See --counter-show-at.
- Home: chip labels ("Cart reminder in İstanbul", "Thank recent buyers", "Win back after 60 days"), the "Try an example" label and the "Smart Campaign Composer" top bar are additions. The busy button keeps its label and gains a spinner.
- H7 and the truncated context strip use an extended sample brief (extra instructions and a pasted product list) to reach 2,113 characters.
- Audience: the "not applied" warning sits after "A few of them", right above the main button.
- A6 and A8: the context strip opens in edit mode with a single "Find audience" button. A8 reuses the A6 hint line below it.
- A6 uses the sample brief without its "who" part. A4 and A5 show "0 people · SMS 0 · Email 0" and "3 people · SMS 0 · Email 0" in the strip.
- A9: "Write the messages" stays active while the brief is being edited.
- Cancel campaign is the only red button. "Change brief" (M15) is ink.
- While messages are being written (M1 to M3, M5 to M8) the status label reads "Audience ready" and the stepper is on Messages, because status only changes once the messages pass the check.
- M5: a retry rewrites all three texts, so the email returns to a skeleton while the SMS streams.
- M10 SMS error text: "7 characters too long for the longest first name in your audience." M12 partial text is invented to match the sample note.
- M7 and M8 replace the previews with one message card. M8 has two variants; M12 has a failed variant (separate files in frames/).
- "Insert first name" is one button for all three fields, in the Save / Discard row. The note field (M11) opens below the action row; "Rewrite" is disabled while it is empty.
- The status line closes when writing ends, so the previews move up one row between M3 and M4.
- P1: the Send button is disabled with a skeleton number. P4: no rows, "Send 0 messages" disabled. P5: Back is disabled too. P6: "Try again" replaces Send.
- Delivery: the retry reassurance line shows in D2 as well as D3. Failure reasons in D2 and D3 are "provider rejected"; "gave up after five tries" appears only in D5. Zero counts stay visible while sending and go on completion.
- D5 keeps the tick: the campaign completed, only some messages could not be sent. D7: the "Reconnecting…" badge replaces the time left.
- Sending uses a paper plane, animated; Finishing up uses an hourglass.
- S1 has only the Campaigns link in the header. S4 shows every step as not started and a skeleton status label.
- Email: padding is 24px at every width (no media queries, since the layout cannot depend on a style block). email-layout.html has no lang attribute; set it on the html element when filling. An Outlook-only wrapper table holds the 600px width.
- The dialog scrim is --scrim.

## Not verified

- The frames were generated and published without a visual check in a browser; heights were estimated.
- The email files have not been tested in real mail clients (Gmail, Outlook, Apple Mail).
- The audience count-up and the streaming, retry and digit-roll motions are specified, not prototyped.
