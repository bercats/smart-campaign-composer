# AI sessions

Every session that planned, built or reviewed this project, in order. Sessions 16 to 18 overlapped: 16 and 18 started together, and 17 ran beside 18.

| # | Session | Work item | Date (UTC) |
|---|---|---|---|
| 01 | [Planning and decisions](01-planning.md) | before any code | 27 to 28 Nov |
| 02 | [Docs and tooling](02-tooling.md) | Ponytail, before item 1 | 28 Nov |
| 03 | [Walking skeleton](03-walking-skeleton.md) | 1 | 28 Nov |
| 04 | [Schema, migrations, seed](04-schema-seed.md) | 2 | 29 Nov |
| 05 | [API contract and design brief](05-api-contract-design-brief.md) | 3 | 29 Nov |
| 06 | [Claude Design session](06-claude-design-session.md) | the design handoff | between 05 and 07 |
| 07 | [Design handoff review](07-design-handoff-review.md) | 13 | 30 Nov |
| 08 | [Verification rails](08-verification-rails.md) | 4 | 30 Nov |
| 09 | [Segment rule and audience](09-segment-audience.md) | 5 | 30 Nov |
| 10 | [LLM layer and validation loop](10-llm-layer.md) | 6 | 30 Nov |
| 11 | [The invented rule for a city nobody lives in](11-phantom-rule-unknown-cities.md) | bug fix | 1 Dec |
| 12 | [Content validator, generation, editing](12-content.md) | 7 | 1 Dec |
| 13 | [Evals and model defaults](13-evals-model-defaults.md) | 8 | 1 Dec |
| 14 | [Approval and materialization](14-approval-materialization.md) | 9 | 1 Dec |
| 15 | [Mock provider](15-mock-provider.md) | 10 | 1 Dec |
| 16 | [Frontend foundation, brief, audience](16-frontend-foundation-audience.md) | 14 | 2 Dec |
| 17 | [Frontend content screen and email layout](17-frontend-content-screen.md) | 15 | 2 Dec |
| 18 | [Worker](18-worker.md) | 11 | 2 Dec |
| 19 | [Dashboard stream, metrics, health](19-dashboard-metrics-health.md) | 12 | 2 Dec |
| 20 | [Frontend approval, dashboard, states](20-frontend-approval-dashboard.md) | 16 | 2 Dec |
| 21 | [Changes after testing the finished flow](21-after-testing.md) | after testing | 3 to 4 Dec |
| 22 | [Audit before submission](22-audit-before-submission.md) | audit | 4 Dec |
| 23 | [Submission](23-submission.md) | 18 | 4 Dec |

Work item 17, scheduled sending, was optional and was skipped, so it has no session.

## The Claude Design session

The design session could not be exported. Its artifact is shared here:

https://claude.ai/artifact/W3WmcyrJJ7ZcZcjAEuDdBP#page-dcb81aee8d83

The handoff it produced is in [design/](../design/README.md), as delivered. Session 07 reviews it against the API contract and the design brief.

## Tools

- **Claude Code** in the Claude desktop app, for every session but 06. The model is in each file's header: `claude-fable-5-2`, and `claude-opus-5-5` for session 04.
- **Claude Design**, for the screens (session 06).
- **The `spec-writer` subagent** (`.claude/agents/spec-writer.md`), which writes the locked spec tests from a package's contract and cannot read the repository.
- **The Ponytail plugin**, whose `/ponytail-review` ends each session and whose `/ponytail-audit` is session 22.
- **The Claude API** is also part of the product: Haiku 5.5 derives the audience rule and Sonnet 5.5 writes the copy.

## How the files were made

The app's session export is a raw transcript, and [render.py](render.py) turns it into a page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, images, and the content of files written to the repository. The full changes are in the commits.
- Removed: home directory paths, the local user name, email addresses, keys and a few private words.

Where the human's review changed what the agent had built is collected in [DECISIONS.md](../DECISIONS.md), "Where the human changed the agent's call".
