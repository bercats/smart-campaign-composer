# Smart Campaign Composer (Insider One · AI Developer Case Study · 2026)

Source: case page shared by Insider One on 27 November 2026 (original in Turkish, see `CASE.tr.md`). Deadline: 7 days.

Build an end-to-end system that turns a marketer's natural-language campaign request into a target audience and SMS and email messages using Claude, presents them for approval, sends them, and shows delivery status live.

- Frontend: Vue.js
- Backend: Go or PHP
- LLM: Claude API

## Business context

Insider One customers send SMS and email to millions of people every day. Preparing a campaign means defining the audience, writing copy for each channel and staying within character limits. The marketer only writes what they want, Claude proposes the rest, a human makes the final decision.

## User flow

Example brief (Turkish, as a marketer would write it): "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
(Send a 30% discount reminder to users in Istanbul who added items to their cart in the last 30 days but did not purchase. Friendly but short.)

1. Audience is derived: Claude produces a segment rule from the brief, the UI shows how many people it will reach.
2. Messages are generated: SMS and email content streams onto the screen.
3. Human approves: the marketer previews, edits if needed and approves.
4. Sent: messages go through a queue to a mock provider.
5. Monitored live: a dashboard shows delivery status.

No real person receives anything. Recipients are fake users we create, sending goes to a mock provider we write.

## Functional requirements

Audience
- The segment rule produced by Claude is validated in the backend; LLM output is never executed directly as SQL.
- A user without consent for a channel never receives a message on that channel.

Content
- Must respect channel limits: SMS at most 160 characters, email subject at most 80 characters.
- Personalization variables such as `{{first_name}}` are supported.

Sending
- Asynchronous queue, at most 100 messages per second per channel.
- The same message never reaches the same person twice. The retry strategy is ours to design.

Tracking
- Live delivery status, metrics and health check endpoints.

## AI requirements (the most important part)

Calling Claude is not enough; its output must be made reliable.
- Validation: Claude's output must be structured (JSON) and checked in the backend.
- Testability: tests must run without a real API key, against a mock LLM.

## Resources

- The app reads the key from `ANTHROPIC_API_KEY` in `.env`; add a `.env.example` to the repo. Development can use a mock LLM.
- Fake user data: a seed of a few thousand users. Fields are our choice (name, email, phone, city, purchase history, channel consents, etc.).
- Mock SMS/email provider: a simple service imitating a real one. To really exercise retry and rate limiting it should occasionally return errors, delays and 429.

## Technology

Frontend Vue.js, backend Go or PHP. Database, queue and libraries are our choice.

## Deliverables

- GitHub or GitLab repository
- One-command setup with `docker compose up` (including seed data and mock provider)
- Tests runnable with `make test`
- `README.md`: setup and short architecture summary
- `DECISIONS.md`: important decisions and their reasons
- `ai-sessions/`: exports of Claude sessions

Scope note: a solid core flow is preferred over doing everything. List what was not finished in the README.

## Bonus (optional)

Scheduled sending, A/B variants, content in the user's language, CI pipeline.

## AI tool usage

Claude Code, Cursor etc. are allowed and expected; what matters is understanding and owning the generated code. Add exports of all Claude sessions to `ai-sessions/` (`/export` in Claude Code, share links for claude.ai), with API keys and personal data removed. Sessions are not scored by how much AI was used, but by how the problem was approached and how AI output was verified.

## Evaluation weights

LLM integration 25% · Architecture and decisions 20% · Backend reliability 20% · Frontend 20% · Tests and code quality 15%

## Additional expectations from the email (summary)

- How the problem is given to and structured for the AI, how the AI is steered, how suggestions are questioned, how generated code is understood and verified
- Architecture choices fit the problem, clear responsibilities, security, scalability, maintainability, no unnecessary complexity, trade-offs considered; DECISIONS.md explains why, not only what
- Beyond the happy path: correctness and safe handling of AI output, data validation and permissions, concurrent and repeated requests, errors, retries and resilience, reliable message delivery
- Positive and negative test scenarios; installable by following the README with no extra steps; testable with mocks and no API key; frontend and backend work together end to end
- Project structure and docs usable by another developer or AI coding agent; CLAUDE.md, rules, skills and hooks only if they genuinely help
- Unfinished or deliberately out-of-scope items and known limitations stated in the README
- Other AI tools used should be mentioned along with their records
- If positive: a 30-minute review call about architecture, AI workflow and problems solved
