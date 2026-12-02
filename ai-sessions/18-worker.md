# Session 18: Worker (work item 11)

Work item 11, a TDD item, run beside the frontend sessions of items 14 and 15. It began with the Docker clashes between parallel sessions: the only shared thing is host port 8080, so each worktree publishes on its own port through an untracked override file. Then the worker: stubs whose doc comments are the contract, approved with eleven points; spec tests from the spec-writer, which saw no implementation; red; the human's lock; green. Before locking, the human questioned the chaos run's pace check, 115 requests in a second, and it became one bound over every window, 100 a second plus 11, with the allowance chosen from a measurement. The worker claims with SKIP LOCKED, fences every finalize by the attempt number, reaps stale claims, checks consent and length again at send, paces each channel with one limiter and sends under the message id as the idempotency key. The tests passed on the first run, so 32 guards were broken one at a time: 25 failed a locked test and 7 only an ordinary one written here. A campaign to all 5,000 seeded users completed in under a minute under the provider's default failures with no duplicate at the provider. The review found a sort over the whole backlog in the claim, a connection setting that measured as doing nothing, and that five attempts last about eight seconds. The human moved the default to eight attempts, which changed a locked test by the plan's rule for an approved fix: the human unlocked the file, a spec-writer wrote it again, red, the human's lock, green.

Claude Code session, 02 Dec 2026 08:15 to 02 Dec 2026 11:36 UTC. Model `claude-fable-5-2`. 11 prompts, 246 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was made before the closing message, the commit of this page and the last merge to main, so they are not in it. The session was restarted once in the middle; a background run that the restart stopped was resumed, and the first spec-writer run could not be continued after it. The page was exported twice: this second export replaces the first and also holds the move to eight attempts.

---

## Prompt 1 (02 Dec 08:15 UTC)

Let's start work item 11, but keep in mind that I will also create a parallel session for work item 14 since it is a frontend item. So consider any docker clashes before starting and plan accordingly.

### Claude

I'll read item 11 and item 14 in the plan, plus the compose and Makefile setup, before deciding how the two sessions stay out of each other's way.

**Plan**

- [ ] Read item 11, item 14 and Docker setup
- [ ] Check running stacks and port clashes
- [ ] Plan Docker isolation for both sessions
- [ ] Restate item 11 scope and propose stubs

**Bash**: List the headings of the plan document

````bash
grep -n -E '^#{1,4} ' docs/PLAN.md | head -80
````

<details><summary>Result (27 lines)</summary>

````text
1:# Plan
11:## How to use this file
18:## Overview
42:## Tracks and gates
51:## Session protocol
66:## TDD protocol
79:## Work items
81:### 1. Walking skeleton
116:### 2. Schema, migrations, seed
150:### 3. API contract and design brief
210:### 4. Verification rails: spec-test lock, hook, CI
237:### 5. Segment rule and audience (TDD)
271:### 6. LLM layer and validation loop (TDD)
315:### 7. Content: validator, generation, editing (TDD)
363:### 8. Evals and model defaults
403:### 9. Approval and materialization (TDD)
447:### 10. Mock provider
471:### 11. Worker (TDD)
535:### 12. Dashboard stream, metrics, health
553:### 13. Design handoff review
599:### 14. Frontend: foundation, brief, audience
614:### 15. Frontend: content screen and email layout
636:### 16. Frontend: approval, dashboard, states
649:### 17. Scheduled sending (optional)
659:### 18. Submission (mandatory)
669:## Suggested pace
685:## Deferred and out of scope
````

</details>

**Bash**: Show the compose file, the Makefile and the repo root listing

````bash
cat docker-compose.yml; echo ---MAKEFILE---; cat Makefile; echo ---LS---; ls -a; ls docker-compose*.yml compose*.yml 2>/dev/null
````

<details><summary>Result (77 lines, error)</summary>

````text
Exit code 1
cat: docker-compose.yml: No such file or directory
---MAKEFILE---
.PHONY: up down reset logs test spec-lock verify-spec eval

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
logs:
	docker compose logs --follow

# The checksum tool, on the host: shasum ships with macOS, sha256sum with every Linux. Both
# write and check the same lines. Not in a container: a bind mount can serve a stale copy of
# a file that has just changed, and the check would pass on it.
SHA256 := $(shell command -v shasum >/dev/null 2>&1 && echo shasum -a 256 || echo sha256sum)

# Human only, at the red commit: lock the new spec tests (docs/PLAN.md, TDD protocol). verify-spec
# runs first, so a locked test that changed is never locked again in its changed form. After an
# approved fix to a locked test, delete its line from spec-tests.lock by hand, then run this.
spec-lock: verify-spec
… (cut; 77 lines in total)
````

</details>

**Bash**: Read the saved memory notes about Docker and parallel sessions

````bash
cd ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/ && cat docker-runtime-is-orbstack.md run-button-commands-run-in-the-worktree.md integration-tests-from-the-host.md parallel-sessions-land-on-main.md stubs-are-approved-before-spec-writer.md
````

<details><summary>Result (86 lines)</summary>

````text
---
name: docker-runtime-is-orbstack
description: "Docker on this Mac is OrbStack and may be stopped at session start; `orbctl start` brings it up in seconds"
metadata:
  node_type: memory
  type: reference
  originSessionId: db0283e7-4754-44c7-a937-65a789f58feb
  modified: 2026-12-01T10:28:09.435Z
---

Docker on this machine is provided by OrbStack, not Docker Desktop. On 2026-11-29, at the start of the walking-skeleton session, the daemon was down: `docker ps` failed with `dial unix ~/.orbstack/run/docker.sock: connect: no such file or directory`. `orbctl start` (at `/opt/homebrew/bin/orbctl`) brought it up in about two seconds.

I started it without asking, and the user has not said whether that is fine as a habit. It is their local container runtime and starting it is easy to undo, but say that you did it.

Related: Compose project names come from the worktree directory, so each session's stack has its own containers and database volume, while all of them want host port 8080. See [[parallel-sessions-land-on-main]] for why several sessions can be live at once.

To check a worktree's change in the browser while the user's own stack holds 8080 (2026-12-01, worked): an override file in the scratchpad with `services: {web: {ports: !override ["127.0.0.1:8081:80"]}}`, then `docker compose -p <name> -f compose.yaml -f <override> --env-file <main checkout>/.env up --build -d`, and `down --volumes` with the same flags afterwards. `--env-file` reads the key as data, so [[load-the-api-key-without-sourcing-env]] holds. Host `go vet` and `go test` skip `internal/httpapi`'s tests unless `-tags integration` is passed, so vet with the tag before trusting a test edit there.

On 2026-11-30 (work item 4) a container read stale content through a bind mount right after the host appended to the file, in 2 of 3 tries. Do not check fresh host files through `docker run -v`; read them on the host or send them through a build context.
---
name: run-button-commands-run-in-the-worktree
description: "A bash block I give the user runs in this session's worktree when they press Run; `make up` there starts a second, keyless stack that collides on port 8080"
metadata:
  node_type: memory
  type: feedback
  originSessionId: f139d90f-0105-4607-b45b-3b86f256e6f6
  modified: 2026-12-01T11:18:58.386Z
---

On 2026-12-01, after merging a fix to `main`, I told the user to "rebuild the stack on 8080 from the main checkout" and gave a bare `make up` block. They pressed Run. It ran in the session'
… (cut; 86 lines in total)
````

</details>

**Bash**: Read the tracks, protocols, item 11 and item 14 sections of the plan

````bash
sed -n 42,80p docs/PLAN.md; echo '=====ITEM 11====='; sed -n 471,534p docs/PLAN.md; echo '=====ITEM 14====='; sed -n 599,614p docs/PLAN.md
````

<details><summary>Result (121 lines)</summary>

````text
## Tracks and gates

- **Backend track:** items 4 to 12. Items 10 and 11 depend only on item 2 and can be pulled ahead if the LLM items stall.
- **Design track:** item 3, then the Claude Design session, then item 13, then items 14 to 16.
- **Item 3 has no code dependency.** It can run in parallel with items 1 and 2 so the Design session starts sooner.
- **A frontend item needs two things:** item 13 passed, and the endpoints it calls serving the shapes in `docs/API.md`. The logic behind them does not have to be final, because the demo fake (item 6) can produce every state.
- **Until item 14,** every backend item keeps the skeleton's bare page able to complete the flow.
- **Fallback:** if item 13 has not passed by the evening of Wed 2 Dec, ship the bare page with minimal hand styling and say so in the README.

## Session protocol

1. **Start.** The agent reads `CLAUDE.md`, the work item, and the `DECISIONS.md` entries the item touches.
2. **Before code.** The agent restates the item's scope and asks about anything unclear.
3. **During.** Items marked TDD follow the protocol below.
4. **End.** All of these hold:
   - `/ponytail-review` has run on the session's changes. It is the single review step.
   - `make test` is green.
   - The Status column is updated.
   - `DECISIONS.md` is amended if a decision was made or changed. Evidence the item produced is filled in, and it is concrete: test file paths, red and green commit hashes, numbers from runs.
   - `docs/API.md` is updated if a request, response or event shape changed.
   - Anything postponed is added to "Deferred and out of scope".
   - The session is exported to `ai-sessions/NN-title.md` with `python3 ai-sessions/render.py`, which removes keys and personal data. Read the page before committing it.
   - The work is committed and merged to `main`, so the next session's worktree has it.

## TDD protocol

Applies to six parts: segment validator and compiler, LLM validation loop, content validator, idempotent approval, retry policy, duplicate prevention.

1. **Types and stubs.** Exported types and function signatures, with doc comments that state the contract. Stub bodies return zero values and `ErrNotImplemented`, so each test fails on its own assertion. You review them; they are the spec.
2. **Spec tests.** The `spec-writer` subagent (item 4) writes `*_spec_test.go`. It receives only the doc comments, the item's "Spec tests" list and the relevant lines of the case. It has seen no implementation.
… (cut; 121 lines in total)
````

</details>

**Bash**: Show the compose file, the example env file and the Dockerfile

````bash
cat compose.yaml; echo '---ENV EXAMPLE---'; cat .env.example; echo '---DOCKERFILE---'; cat Dockerfile
````

<details><summary>Result (184 lines)</summary>

````text
# docker compose up --build, then http://localhost:8080. No .env is needed.

x-go: &go
  build: .

x-database-url: &database-url postgres://app:app@db:5432/app

services:
  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
      POSTGRES_DB: app
    volumes:
      - dbdata:/var/lib/postgresql
    healthcheck:
      # Over TCP on purpose: during first-time init Postgres listens on its socket only,
      # and a socket check would report healthy before the real server is up.
      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "app", "-d", "app"]
      interval: 2s
      timeout: 3s
      retries: 30

  # Runs once and exits: migrations, then the seed.
  setup:
    <<: *go
    command: ["setup"]
    environment:
      DATABASE_URL: *database-url
… (cut; 184 lines in total)
````

</details>

**Bash**: List running containers, compose projects, git worktrees, main's recent commits and listeners on ports 8080 to 8090

````bash
docker ps -a --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}' 2>&1 | head -40; echo '---PROJECTS---'; docker compose ls -a 2>&1; echo '---WORKTREES---'; git worktree list; echo '---MAIN---'; git log --oneline -5 main; echo '---PORTS---'; lsof -nP -iTCP:8080-8090 -sTCP:LISTEN 2>/dev/null | head
````

<details><summary>Result (29 lines)</summary>

````text
NAMES     STATUS    PORTS
---PROJECTS---
NAME                STATUS              CONFIG FILES
---WORKTREES---
~/projects/smart-campaign-composer                                                      a147911 [main]
~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30     c9c6d29 [claude/case-study-architecture-2d3d30]
~/projects/smart-campaign-composer/.claude/worktrees/concurrent-campaign-content-f67def 38a2150 [claude/concurrent-campaign-content-f67def]
~/projects/smart-campaign-composer/.claude/worktrees/elegant-snyder-eb0f22              38bd62c [claude/elegant-snyder-eb0f22]
~/projects/smart-campaign-composer/.claude/worktrees/phantom-rule-unknown-cities-3a716e e7529a5 [claude/phantom-rule-unknown-cities-3a716e]
~/projects/smart-campaign-composer/.claude/worktrees/plan-work-item-4-54ca6e            ca84150 [claude/plan-work-item-4-54ca6e]
~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6       df42329 [claude/ponytail-docs-tooling-ffbec6]
~/projects/smart-campaign-composer/.claude/worktrees/product-screens-api-design-8ba959  7f4f40e [claude/product-screens-api-design-8ba959]
~/projects/smart-campaign-composer/.claude/worktrees/regeneration-race-condition-273126 5adaa88 [claude/regeneration-race-condition-273126]
~/projects/smart-campaign-composer/.claude/worktrees/wizardly-joliot-db5f91             3326f77 [claude/project-setup-bb31ea]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-10-ebe1c7                a147911 [claude/work-item-10-ebe1c7]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f         a147911 [claude/work-item-11-docker-b0ce5f]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-13-design-review-93a162  ac2695f [claude/work-item-13-design-review-93a162]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1         a147911 [claude/work-item-14-docker-f944d1]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-5-plan-8382bd            abc42a3 [claude/work-item-5-plan-8382bd]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-6-plan-2516e6            1aa36ec [claude/work-item-6-plan-2516e6]
~/projects/smart-campaign-composer/.claude/worktrees/work-item-7-70acbd               
… (cut; 29 lines in total)
````

</details>

**Bash**: Check ignore rules, existing override files, the item 14 worktree's state, the Docker version and every mention of port 8080

````bash
cat .gitignore; echo '---EXCLUDE---'; cat "$(git rev-parse --git-common-dir)/info/exclude" 2>/dev/null; echo '---OVERRIDE FILES---'; ls compose.override.y*ml docker-compose.override.y*ml 2>&1; ls ~/projects/smart-campaign-composer/.env ~/projects/smart-campaign-composer/compose.override.yaml 2>&1; echo '---ITEM 14 WORKTREE---'; git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1 status --short | head; echo '---DOCKER---'; docker version --format '{{.Server.Version}}' 2>&1; docker compose version 2>&1; echo '---README PORT MENTIONS---'; grep -rn '8080' --include='*.md' --include='*.yaml' --include='*.yml' --include='*.ts' --include='*.go' --include='*.conf' --include='Makefile' . 2>/dev/null | grep -v node_modules | grep -v '^./ai-sessions' | head -30
````

<details><summary>Result (84 lines)</summary>

````text
# If you prefer the allow list template instead of the deny list, see community template:
# https://github.com/github/gitignore/blob/main/community/Golang/Go.AllowList.gitignore
#
# Binaries for programs and plugins
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary, built with `go test -c`
*.test

# Code coverage profiles and other test artifacts
*.out
coverage.html
coverage.txt
coverage.xml
*.coverprofile
profile.cov

# Dependency directories (remove the comment below to include it)
# vendor/

# Go workspace file
go.work
go.work.sum

# env file
.env
… (cut; 84 lines in total)
````

</details>

**Bash**: Show the skeleton's sender package and the worker's main file

````bash
ls -la internal/sender cmd/worker internal/mockprovider internal/db migrations; wc -l internal/sender/*.go cmd/worker/*.go; echo '---SENDER---'; cat internal/sender/*.go; echo '---WORKER MAIN---'; cat cmd/worker/main.go
````

<details><summary>Result (173 lines)</summary>

````text
cmd/worker:
total 8
drwxr-xr-x@ 3 user  staff   96 Dec  2 11:15 .
drwxr-xr-x@ 7 user  staff  224 Dec  2 11:15 ..
-rw-r--r--@ 1 user  staff  780 Dec  2 11:15 main.go

internal/db:
total 24
drwxr-xr-x@  5 user  staff   160 Dec  2 11:15 .
drwxr-xr-x@ 10 user  staff   320 Dec  2 11:15 ..
-rw-r--r--@  1 user  staff   529 Dec  2 11:15 db.go
-rw-r--r--@  1 user  staff  3044 Dec  2 11:15 dbtest.go
-rw-r--r--@  1 user  staff  2866 Dec  2 11:15 schema_test.go

internal/mockprovider:
total 64
drwxr-xr-x@  4 user  staff    128 Dec  2 11:15 .
drwxr-xr-x@ 10 user  staff    320 Dec  2 11:15 ..
-rw-r--r--@  1 user  staff  12547 Dec  2 11:15 mockprovider.go
-rw-r--r--@  1 user  staff  15812 Dec  2 11:15 mockprovider_test.go

internal/sender:
total 8
drwxr-xr-x@  3 user  staff    96 Dec  2 11:15 .
drwxr-xr-x@ 10 user  staff   320 Dec  2 11:15 ..
-rw-r--r--@  1 user  staff  3155 Dec  2 11:15 sender.go

migrations:
total 16
drwxr-xr-x@  4 user  staff   128 Dec  2 11:15 .
… (cut; 173 lines in total)
````

</details>

**Bash**: Show the database migrations

````bash
cat migrations/*.sql | grep -v '^\s*$' | head -220
````

<details><summary>Result (61 lines)</summary>

````text
-- +goose Up
-- The whole data model. Until submission this file is edited in place and the database recreated with `make reset`.
-- Constraints carry every invariant the database can express, so no code path can forget one.
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name    text NOT NULL,
    email         text NOT NULL UNIQUE,
    phone         text NOT NULL UNIQUE,
    city          text NOT NULL,
    sms_consent   boolean NOT NULL,
    email_consent boolean NOT NULL
);
CREATE TABLE events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id),
    type        text NOT NULL CHECK (type IN ('product_view', 'add_to_cart', 'purchase')),
    occurred_at timestamptz NOT NULL
);
-- Serves the rule compiler's EXISTS (user, type, within N days).
CREATE INDEX events_user_type_time ON events (user_id, type, occurred_at);
CREATE TABLE campaigns (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    brief           text NOT NULL,
    status          text NOT NULL DEFAULT 'draft'
                    CHECK (status IN ('draft', 'audience_ready', 'content_ready', 'sending', 'completed', 'cancelled')),
    rule            jsonb,
    content         jsonb, -- one variant: sms, email_subject, email_body
    lengths         jsonb, -- the limited texts' lengths with the longest first name, measured when the content was saved
    content_version integer NOT NULL DEFAULT 0, -- goes up on every save and never down
    -- The generation lease: while this is in the future, one content generation is running. Database clock.
… (cut; 61 lines in total)
````

</details>

*Progress note:* Nothing is running in Docker, and port 8080 is the only one published, so I'm confirming an override to keep this worktree off it; then I'll read the worker's contracts for the stubs.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/compose.override.yaml` (7 lines)

**Bash**: Print the mock provider's package documentation

````bash
go doc -all ./internal/mockprovider 2>&1 | head -150
````

<details><summary>Result (122 lines)</summary>

````text
package mockprovider // import "github.com/bercats/smart-campaign-composer/internal/mockprovider"

Package mockprovider is the fake SMS and email provider the worker sends to.
It fails the way a real one does, and it keeps a ledger of what it delivered,
so a test can ask it what really reached a recipient.

Requests:

    POST /sms     {"to": "+900000001234", "text": "…"}
    POST /email   {"to": "[email removed]", "subject": "…", "html": "…"}
    GET  /stats   the Stats of both channels: {"sms": {…}, "email": {…}}
    POST /reset   forget everything, as Reset does
    GET  /health

A send needs an Idempotency-Key header. The first request with a key that gets
as far as processing is delivered: it is recorded in the ledger and answered
200 with {"status":"accepted","id":"<delivery id>"}. Every later request with
that key replays that answer, delivers nothing and is counted as a suppressed
duplicate. Keys are one namespace across both channels.

A send is answered in this order, and the first rule that applies decides:

 1. Over the channel's limit of requests in this second: 429 with Retry-After.
 2. No Idempotency-Key, or a body that is not the JSON above with every field
    filled: 400.
 3. An invalid recipient: 400. Nothing in 1 to 3 is recorded.
 4. The failure drawn for this attempt of this key, see Config.

The clock second of rule 1 is a fixed window: at most Limit requests are let
through between one tick of the provider's clock and the next, whatever they are
… (cut; 122 lines in total)
````

</details>

**Bash**: Show the database test harness, the content package's documentation and the list of test files with the spec lock

````bash
cat internal/db/db.go internal/db/dbtest.go; echo '---CONTENT DOC---'; go doc -all ./internal/content 2>&1 | head -90; echo '---SPEC TEST FILES---'; find cmd internal -name '*_test.go' | xargs wc -l; cat spec-tests.lock
````

<details><summary>Result (219 lines)</summary>

````text
// Package db holds what every database user shares: the migrations runner and, under the
// integration build tag, the test harness.
package db

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"

	"github.com/bercats/smart-campaign-composer/migrations"
)

// Migrate applies every pending migration.
func Migrate(ctx context.Context, conn *sql.DB) error {
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.FS)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
//go:build integration

package db

import (
	"context"
	"os"
	"strings"
… (cut; 219 lines in total)
````

</details>

**Bash**: Find the parts of the API contract that mention message statuses and failure codes

````bash
grep -n -i -E 'last_error|gave_up|too_long|rejected|skipped|no_consent|completed_at|retry|"sending"|message_status|counts' docs/API.md | head -60
````

<details><summary>Result (35 lines)</summary>

````text
29:| 502 | Claude could not be reached, or rejected the key. | `error` |
60:| `llm_unavailable` | 502 | Claude could not be reached, was overloaded or rate limited, timed out, or rejected the key. Deriving the audience gives up after 45 seconds, all attempts included. A request that Claude calls wrong (an unknown model or effort in env) is `internal`: trying again would not help. |
70:  "code": "too_long",
78:- `limit` and `actual` are `null` unless the code is `too_long`.
84:| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience: the name with the most code points among the people the rule matches, with or without consent. |
89:| `unknown_field`, `operator_not_allowed`, `wrong_value_type`, `value_not_allowed`, `days_out_of_range`, `no_conditions`, `too_many_conditions` | `null` | The rule Claude produced was rejected. Item 5 owns these codes. The UI shows only `message`. |
100:  "completed_at": null,
112:    "sms": { "reachable": 380, "no_consent": 92 },
113:    "email": { "reachable": 401, "no_consent": 71 },
137:| `completed_at` | not completed | When the last message reached a final status. |
143:| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is not listed. It is not measured again on read: if a person with a longer name joins the audience later, the worker's check at send fails that one message as `too_long`. |
156:- `within_days` is 1 to 365. An event counts when it occurred later than the database's `now()` minus that many days. An event exactly that old is outside.
162:- `matched` counts people the rule matches, with or without consent.
163:- For each channel, `reachable + no_consent = matched`.
166:- **After approval the audience is read from the campaign's message rows.** `matched` is the people who have messages, `no_consent` is the skipped rows, and `sample` is the five recipients with the lowest ids. A sample person's `sms_consent` and `email_consent` then say that their message on that channel is not skipped. So the audience of an approved campaign no longer moves when a user moves, buys or withdraws consent; only the sample's name and city are the user's current ones.
179:    "sms": { "pending": 200, "sending": 19, "retry": 4, "sent": 156, "failed": 1, "skipped": 92, "
… (cut; 35 lines in total)
````

</details>

**Bash**: Confirm Compose picks up the override, show the published ports and the project name, and show git status

````bash
docker compose config 2>&1 | grep -n -B2 -A8 'published' ; echo '---PROJECT NAME---'; docker compose config --format json 2>/dev/null | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["name"]); print([ (s, v.get("ports")) for s,v in c["services"].items() if v.get("ports")])'; echo '---GIT STATUS---'; git status --short
````

<details><summary>Result (16 lines)</summary>

````text
95-        host_ip: 127.0.0.1
96-        target: 80
97:        published: "8081"
98-        protocol: tcp
99-  worker:
100-    build:
101-      context: ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f
102-      dockerfile: Dockerfile
103-    command:
104-      - worker
105-    depends_on:
---PROJECT NAME---
work-item-11-docker-b0ce5f
[('web', [{'mode': 'ingress', 'host_ip': '127.0.0.1', 'target': 80, 'published': '8081', 'protocol': 'tcp'}])]
---GIT STATUS---
?? compose.override.yaml
````

</details>

**Bash**: Show the API contract's table of what changes per item and the headings of the decisions file

````bash
sed -n 446,470p docs/API.md; echo '---DECISIONS HEADINGS---'; grep -n -E '^#{1,3} ' DECISIONS.md | head -80
````

<details><summary>Result (38 lines)</summary>

````text
- A completed campaign needs no stream at all: `GET /campaigns/{id}` already carries `delivery`.
- **404** for an unknown campaign.

## Differences from the skeleton

The skeleton (item 1) predates this contract. Each difference is applied by the item that owns the endpoint.

| Area | Skeleton today | Contract | Applied by |
|---|---|---|---|
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at` | `completed_at` | 11 |
| | | `delivery` | 12 |
| List | Summaries, newest 50, without `delivery` | The delivery totals | 12 |
| Email preview | A placeholder layout | The layout of the design handoff | 15 |
| Sending | The worker renders each message for its recipient and sends the email as that HTML. It does not assert the length again | A message that is too long for its recipient fails as `too_long` | 11 |
| Events | `{status, counts}`; never closes | `{status, completed_at, delivery}`; closes after sending | 12 |
| Health | `{status, llm, scenarios}`, always 200 | 503 without the database | 12 |
| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
| `web/src/api.ts` | Types follow the Go structs | Types written from this file | 14 |
---DECISIONS HEADINGS---
1:# Decisions
12:## Summary
33:## Smaller decisions
60:## 1. Two Claude calls
78:## 2. Structured output and streaming of structured content
112:## 3. Segment rule language and compilation
148:## 4. Validation loop and failure classes
199:## 5. Guarding against a valid but wrong audience
230:## 6. Running and testing without an API key
272:## 7. Models per call, chosen by eval
301:## 9. Limits, character counting, personalization
… (cut; 38 lines in total)
````

</details>

**Bash**: Show the rest of the content package's documentation, the seed size and where completion and failure reasons are read today

````bash
go doc -all ./internal/content 2>&1 | sed -n 90,140p; echo '---SETUP---'; grep -n -i -E 'users|5000|5_000|10000|seed' cmd/setup/*.go | head -30; echo '---CAMPAIGN PKG---'; ls internal/campaign internal/httpapi; grep -rn -E 'completed|last_error|rate_per_second' internal/campaign/*.go internal/httpapi/*.go web/src/*.vue web/src/*.ts 2>/dev/null | grep -v _test.go | head -30
````

<details><summary>Result (90 lines)</summary>

````text
points.

type Lengths struct {
	SMS          Length `json:"sms"`
	EmailSubject Length `json:"email_subject"`
}
    Lengths is how long the limited texts are for the recipient with the longest
    first name, in the shape of docs/API.md. The email body has no limit and is
    not measured.

func Measure(c Content, longestFirstName string) Lengths
    Measure returns the length of SMS and of EmailSubject for the recipient with
    the longest first name, each with its limit: SMSLimit and SubjectLimit.

    The length of a text is the number of Unicode code points of Render(text,
    longestFirstName). A letter counts as one whatever its size in bytes or
    in UTF-16: ş is one, and so is an emoji that is one code point. An emoji
    written as several code points, such as a flag, counts as that many.
    Nothing is trimmed, and an unknown variable or a malformed brace counts as
    it is written.

type Problem struct {
	// Field is the text the problem is in: FieldSMS, FieldEmailSubject or FieldEmailBody.
	Field string
	Code  Code
	// Message is one or two English sentences that say what is wrong and what is allowed. It
	// is shown to the marketer and sent back to Claude as feedback. It is never empty.
	Message string
	// Limit and Actual are set for TooLong: the field's limit, and its length as Measure
	// counts it. For every other code both are 0.
… (cut; 90 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.git/info/exclude`

**Bash**: Read the decisions summary and decisions 10 to 12 on the queue, delivery semantics and retry policy

````bash
sed -n 12,59p DECISIONS.md; echo '=====10-12====='; sed -n 337,413p DECISIONS.md
````

<details><summary>Result (125 lines)</summary>

````text
## Summary

| # | Decision | Choice | Why |
|---|---|---|---|
| [1](#1-two-claude-calls) | Two Claude calls | The rule as JSON without streaming, then the copy as streamed JSON. | Each output gets its own schema, validator and retry loop, and the marketer fixes the audience before any copy is written. |
| [2](#2-structured-output-and-streaming-of-structured-content) | Structured output and streaming | Structured outputs on both calls. Copy fields are forwarded as they stream, then the complete JSON is parsed and validated. | The case wants validated JSON and copy that streams. This meets both without weakening either. |
| [3](#3-segment-rule-language-and-compilation) | Segment rule language | A flat AND list drawn from a field catalog. The compiler takes identifiers from the catalog, passes values as placeholders and turns event checks into `EXISTS`. | LLM output is only ever a lookup key or a query parameter, and one catalog drives the validator, the compiler, the schema and the prompt. |
| [4](#4-validation-loop-and-failure-classes) | Validation loop | Up to three attempts, each retry carrying the validator's messages. Truncation is retried once with a larger `max_tokens`. A refusal is not retried. | Feedback converges quickly, the bound keeps cost and latency predictable, and copy is never silently rewritten. |
| [5](#5-guarding-against-a-valid-but-wrong-audience) | A valid but wrong audience | Deterministic guards plus the human: an `unmapped` list, no empty rule, enum values checked against the known ones, and the rule rendered as text with the count and sample users. | The marketer approves what the system will do, rendered from the same data the SQL is compiled from. |
| [6](#6-running-and-testing-without-an-api-key) | No API key | A scripted fake for tests, a demo fake with scenarios for no-key mode, and wire tests that replay recorded responses through the real adapter. `LLM_PROVIDER=auto` uses the fake when no key is set. | The reviewer runs one command, and a key that is set but rejected is an error, never a silent fallback. |
| [7](#7-models-per-call-chosen-by-eval) | Models per call | Model and effort per call from env, with defaults set by an eval of Haiku 5.5 and Sonnet 5.5. The adapter never sends a `thinking` field. | Use the cheapest model that passes, decided on evidence. |
| [9](#9-limits-character-counting-personalization) | Limits and personalization | Unicode code points, checked with the longest first name in the audience and 
… (cut; 125 lines in total)
````

</details>

**Bash**: Read decision 20 on the compose topology and decision 22 on the testing strategy

````bash
sed -n 474,520p DECISIONS.md; echo '=====22====='; sed -n 558,620p DECISIONS.md
````

<details><summary>Result (111 lines)</summary>

````text
## 20. Compose topology

**Context.** The reviewer runs one command, with no `.env`. The page, the API and its two streams share one origin.

**Options, for reaching the API from nginx.**

- The host name written into `proxy_pass`. nginx resolves it once, at start.
- Compose `depends_on` with `restart: true`, so nginx restarts when the API is updated.
- A `resolver` and a variable in `proxy_pass`, so nginx asks Docker's DNS per request.

**Decision.** Six services: `db`, `setup`, `api`, `worker`, `mockprovider`, `web`.

- One image holds the four Go binaries, and each service picks its command. It runs as `nobody`.
- `setup` runs once and exits. `api` and `worker` wait for a healthy `db` and a completed `setup`.
- The `db` healthcheck is `pg_isready` over TCP.
- nginx serves the page with history fallback. It proxies `/api/` with the prefix stripped, `proxy_buffering off`, and the API's address looked up per request.
- Only the web port is published, on `127.0.0.1`.
- The key is passed as `${ANTHROPIC_API_KEY:-}`.
- `make test` runs two more Compose services, built from the build stages of the two images and kept out of `up` by a profile.

**Why.**

- One origin means no CORS. `env_file` would fail without a `.env`, which is the reviewer's situation.
- During first-time init the Postgres image runs a temporary server that listens on its socket only. A socket healthcheck can pass before the real server accepts connections.
- A rebuilt API container can come back on another address. Of the three options, only the resolver covered every way the container was replaced.
- The app has no login, so it does not listen on the network.

**Cost, and when to revisit.** The resolver address `127.0.0.11` is Docker's, so another container runtime needs another value. A reviewer who runs Docker on a remote machine has to change the port binding.

**Status:** implemented in item 1. **Evidence.** Commits `6d1914c` and `92408e8`.
… (cut; 111 lines in total)
````

</details>

**Bash**: Show the campaign package's exported API, the seed's size and the top of the approval spec test

````bash
go doc -all ./internal/campaign 2>&1 | head -150; echo '---SEED---'; grep -n -i -E 'generate_series|INSERT INTO' cmd/setup/seed.sql | head; echo '---APPROVAL SPEC HEAD---'; sed -n 1,80p internal/httpapi/approval_spec_test.go
````

<details><summary>Result (236 lines)</summary>

````text
package campaign // import "github.com/bercats/smart-campaign-composer/internal/campaign"

Package campaign owns the campaigns and messages tables and every campaign
status change.

VARIABLES

var (
	ErrNotFound = errors.New("campaign not found")
	// ErrConflict means the campaign is not in the status the action needs.
	ErrConflict = errors.New("campaign is in the wrong status for this action")
	// ErrAudienceEmpty means an approval would have queued no message to send. It is an
	// ErrConflict: errors.Is(ErrAudienceEmpty, ErrConflict) holds.
	ErrAudienceEmpty = fmt.Errorf("%w: nobody can receive it", ErrConflict)
)

FUNCTIONS

func AllowedValues(ctx context.Context, db *pgxpool.Pool) (segment.Values, error)
    AllowedValues loads what segment.Validate checks values against: for each
    Attribute field of the catalog, the values present in users and the field's
    Known ones, sorted, each once.

func Approve(ctx context.Context, db *pgxpool.Pool, id int64, version int) error
    Approve moves a content_ready campaign to sending and inserts its messages,
    in one transaction: a campaign is never sending without its messages,
    and never has messages without being sending. version is the content_version
    of the copy the marketer saw.

    The messages are one row per channel, sms and email, for every user the
… (cut; 236 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.git/info/exclude`

<details><summary>Change</summary>

Replaced:

````text
.claude/worktrees/
````

With:

````text
.claude/worktrees/
# A worktree's own port for its stack, so parallel sessions do not meet on 8080.
compose.override.yaml
````

</details>

**Bash**: Look at how earlier stub commits were shaped, the Go module's dependencies, how the provider answers a throttle, and whether port 8811 is free

````bash
git show --stat --format='%h %s' ad4d1dc | head -20; echo '---ErrNotImplemented---'; grep -rn 'ErrNotImplemented' --include='*.go' . | head; git log --all --oneline -S'ErrNotImplemented' -- internal | head -8; echo '---GO.MOD---'; cat go.mod; echo '---RETRY-AFTER IN PROVIDER---'; grep -n -i -E 'retry-after|Hijack|rate_limited|func \(p \*Provider\)|func FromEnv' -n internal/mockprovider/mockprovider.go; echo '---PORT 8811---'; lsof -nP -iTCP:8811 -sTCP:LISTEN 2>/dev/null | head -3; echo "(free if nothing above)"
````

<details><summary>Result (65 lines)</summary>

````text
ad4d1dc feat(campaign): types and stubs for approval and cancel

 internal/campaign/campaign.go | 69 ++++++++++++++++++++++++++++++++-----------
 internal/httpapi/httpapi.go   | 14 ++++++++-
 migrations/00001_init.sql     |  5 +++-
 3 files changed, 68 insertions(+), 20 deletions(-)
---ErrNotImplemented---
0d5897d feat(campaign): idempotent approval and cancel (green)
ad4d1dc feat(campaign): types and stubs for approval and cancel
---GO.MOD---
module github.com/bercats/smart-campaign-composer

go 1.27.0

require (
	github.com/anthropics/anthropic-sdk-go/v2 v2.15.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/pressly/goose/v3 v3.30.2
)

require (
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.2 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/invopop/jsonschema v0.14.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
… (cut; 65 lines in total)
````

</details>

*Progress note:* The Docker side is set up with a per-worktree port via an untracked override, and a guardrail blocked my edit to the base checkout's exclude file, so I'm using `.gitignore` instead. Writing the worker stubs for your review next.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/compose.override.yaml` (7 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/.gitignore`

<details><summary>Change</summary>

Replaced:

````text
# env file
.env
````

With:

````text
# env file
.env

# A checkout's own Compose settings, read next to compose.yaml: for example another host port
# when a second stack already holds 8080.
compose.override.yaml
````

</details>

**Bash**: Show how the item 9 stubs were written, where the API reads completion, and how the mock provider reads its settings

````bash
git show ad4d1dc -- internal/campaign/campaign.go | head -120; echo '---APPROVE IN HTTPAPI + EVENTS---'; grep -n -E 'sender\.|completed|Counts\(' internal/httpapi/httpapi.go | head -20; echo '---MOCK FROMENV---'; sed -n 76,118p internal/mockprovider/mockprovider.go; echo '---CMD MOCKPROVIDER---'; cat cmd/mockprovider/main.go
````

<details><summary>Result (188 lines)</summary>

````text
commit ad4d1dc8ccf236848543194481e37fd5f6e5d948
Author: [redacted] <[email removed]>
Date:   Tue Dec 1 20:07:33 2026 +0300

    feat(campaign): types and stubs for approval and cancel
    
    Approve takes the content_version and Cancel exists; both return
    ErrNotImplemented. Their doc comments are the contract the spec tests
    are written from. campaigns.approved_at is set exactly when the status
    is sending or completed.
    
    Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>

diff --git a/internal/campaign/campaign.go b/internal/campaign/campaign.go
index 1b26734..35c0850 100644
--- a/internal/campaign/campaign.go
+++ b/internal/campaign/campaign.go
@@ -4,6 +4,7 @@ package campaign
 import (
 	"context"
 	"errors"
+	"fmt"
 	"slices"
 	"time"
 
@@ -19,6 +20,11 @@ var (
 	ErrNotFound = errors.New("campaign not found")
 	// ErrConflict means the campaign is not in the status the action needs.
 	ErrConflict = errors.New("campaign is in the wrong status for this action")
+	// ErrAudienceEmpty means an approval would have queued no message to send. It is an
… (cut; 188 lines in total)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender.go` (206 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/cmd/worker/main.go` (43 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/migrations/00001_init.sql`

<details><summary>Change</summary>

Replaced:

````text
    approved_at     timestamptz, -- when sending started; database clock
````

With:

````text
    approved_at     timestamptz, -- when sending started; database clock
    completed_at    timestamptz, -- when the worker found no open message left; database clock
````

</details>

Stubs are written; adding the one-direction `completed_at` constraint, then compiling and running the existing suite against the stubs.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/migrations/00001_init.sql`

<details><summary>Change</summary>

Replaced:

````text
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed')))
````

With:

````text
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed'))),
    -- One direction only: the worker sets completed_at with the status, and the locked test of
    -- approval after completion sets the status alone.
    CHECK (completed_at IS NULL OR status = 'completed')
````

</details>

**Bash**: Format-check, build and vet the code with the stubs, print the start of the new package documentation and show git status

````bash
gofmt -l cmd internal; go build ./... && go vet ./... && go vet -tags integration ./... && echo BUILD_VET_OK; echo '---GO DOC---'; go doc -all ./internal/sender | head -60; echo '---STATUS---'; git status --short
````

<details><summary>Result (67 lines)</summary>

````text
BUILD_VET_OK
---GO DOC---
package sender // import "github.com/bercats/smart-campaign-composer/internal/sender"

Package sender is the worker's side of the send queue. It delivers a campaign's
messages to the provider: each at most once by the provider's ledger, within the
rate cap, whatever fails.

# The queue

The messages table is the queue, one row per (campaign, user, channel). Approval
inserts a row as pending and due at once, or as skipped for a user without
consent. A row is sending while an attempt has it, and retry while it waits for
its next attempt. pending, sending and retry are open. sent, failed and skipped
are final: nothing in this package changes such a row again.

# Duplicates

An attempt whose answer is lost may have been delivered: a timeout, a dropped
connection, a 500 after the delivery, a worker that died. Such a message is
tried again, and every attempt of a message carries the same Idempotency-Key,
the message id in decimal, by which the provider delivers it once.

CONSTANTS

const (
	Sent    = "sent"
	Retry   = "retry"
	Failed  = "failed"
	Skipped = "skipped"
… (cut; 67 lines in total)
````

</details>

**Bash**: Start this worktree's throwaway test database and run the whole Go suite, integration tests included, against the stubs

````bash
docker compose --profile test up -d --wait test-db 2>&1 | tail -4; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); echo "test-db at $IP"; TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 ./... 2>&1 | tee "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/stubs-suite.txt" | tail -30
````

<details><summary>Result (19 lines)</summary>

````text
Container work-item-11-docker-b0ce5f-test-db-1 Starting 
 Container work-item-11-docker-b0ce5f-test-db-1 Started 
 Container work-item-11-docker-b0ce5f-test-db-1 Waiting 
 Container work-item-11-docker-b0ce5f-test-db-1 Healthy 
test-db at 192.168.164.2
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.825s
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.874s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.832s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.406s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.455s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.460s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.462s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.911s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.510s
?   	github.com/bercats/smart-campaign-composer/internal/sender	[no test files]
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
````

</details>

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/docker-runtime-is-orbstack.md`

**Bash**: Check what the item 14 session has already set up: the shared git exclude file, its override file, its containers and the memory index

````bash
echo '---EXCLUDE NOW---'; cat ~/projects/smart-campaign-composer/.git/info/exclude; echo '---ITEM 14 OVERRIDE---'; cat ~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1/compose.override.yaml 2>&1; echo '---ITEM 14 GIT---'; git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1 status --short | head; git -C ~/projects/smart-campaign-composer/.claude/worktrees/work-item-14-docker-f944d1 log --oneline -3; echo '---CONTAINERS---'; docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'; echo '---PORTS 8011 8014---'; lsof -nP -iTCP:8011 -sTCP:LISTEN 2>/dev/null | tail -1; lsof -nP -iTCP:8014 -sTCP:LISTEN 2>/dev/null | tail -1; echo '---MEMORY INDEX---'; cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/MEMORY.md
````

<details><summary>Result (44 lines)</summary>

````text
---EXCLUDE NOW---
# git ls-files --others --exclude-from=.git/info/exclude
# Lines that start with '#' are comments.
# For a project mostly in C, the following would be a good set of
# exclude patterns (uncomment them if you want to use them):
# *.[oa]
# *~
.claude/worktrees/
compose.override.yaml
---ITEM 14 OVERRIDE---
# Untracked, this worktree only (listed in .git/info/exclude). Compose reads it by itself, so
# `make up`, `make down` and `make test` here never ask for host port 8080: that port belongs
# to the main checkout's stack and to whichever other session takes it.
services:
  web:
    ports: !override
      - "127.0.0.1:8014:80"
---ITEM 14 GIT---
a147911 docs: export the mock provider session (work item 10)
c2ee473 docs: item 10 done; the plan, decision 36 and the notes for the worker carry it
b708999 feat(mockprovider): failures by rate, a delivery ledger, a limit and stats
---CONTAINERS---
NAMES                                       STATUS                        PORTS
work-item-11-docker-b0ce5f-test-db-1        Up 37 seconds (healthy)       5432/tcp
work-item-14-docker-f944d1-web-1            Up About a minute             127.0.0.1:8014->80/tcp
work-item-14-docker-f944d1-worker-1         Up About a minute             
work-item-14-docker-f944d1-api-1            Up About a minute             
work-item-14-docker-f944d1-db-1             Up About a minute (healthy)   5432/tcp
work-item-14-docker-f944d1-mockprovider-1   Up About a minute             
---PORTS 8011 8014---
… (cut; 44 lines in total)
````

</details>

*Progress note:* Item 14's session already took port 8014, added the override to the shared exclude file, and recorded the port convention, so I'm using 8011 here and removing my `.gitignore` line.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/compose.override.yaml` (7 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/.gitignore`

<details><summary>Change</summary>

Replaced:

````text
# env file
.env

# A checkout's own Compose settings, read next to compose.yaml: for example another host port
# when a second stack already holds 8080.
compose.override.yaml
````

With:

````text
# env file
.env
````

</details>

**Bash**: Confirm the stack would publish on 8011, that the override file is ignored by git, and show what the stubs changed

````bash
docker compose config --format json 2>/dev/null | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["name"], [(s, [p["host_ip"]+":"+p["published"] for p in v["ports"]]) for s,v in c["services"].items() if v.get("ports")])'; echo '---STATUS---'; git status --short; echo '---IGNORED---'; git check-ignore -v compose.override.yaml; echo '---DIFF STAT---'; git diff --stat
````

<details><summary>Result (12 lines)</summary>

````text
work-item-11-docker-b0ce5f [('web', ['127.0.0.1:8011'])]
---STATUS---
 M cmd/worker/main.go
 M internal/sender/sender.go
 M migrations/00001_init.sql
---IGNORED---
~/projects/smart-campaign-composer/.git/info/exclude:8:compose.override.yaml	compose.override.yaml
---DIFF STAT---
 cmd/worker/main.go        |  12 ++-
 internal/sender/sender.go | 270 ++++++++++++++++++++++++++++++++--------------
 migrations/00001_init.sql |   6 +-
 3 files changed, 203 insertions(+), 85 deletions(-)
````

</details>

#### Docker: the two sessions cannot collide now

The item 14 session was already running when I looked. It took port 8014 and recorded a convention in memory: work item NN publishes on 80NN, and 8080 stays with your main checkout. I followed it.

- **Host port:** this worktree publishes on **8011**, through an untracked `compose.override.yaml` that Compose loads by itself. A bare `make up` or a Run-button command here can no longer ask for 8080. Checked with `docker compose config` only; I have not started this stack yet.
- **Everything else was already separate:** containers, network, database volume and test database are named after the worktree, and no other port is published. `make reset` and `make test` here touch only `work-item-11-docker-b0ce5f`.
- **Shared CPU:** the chaos test asserts upper bounds (at most one delivery, at most the rate), so a busy machine can only add retries, not break an assertion. I will take the 5,000-user numbers when item 14 is not building.
- **Stale volumes after merge:** this item edits the migration in place (`completed_at`). Once it is on main, any stack with an older volume needs `make reset`, including item 14's and yours on 8080.
- **Merge overlap:** I will not edit `web/`, since item 14 replaces the bare page. Both sessions edit the status paragraph of `CLAUDE.md`, the plan's status and the next `ai-sessions` number, so whoever merges second rebases.

#### Scope of item 11

- **In:** the retry policy, claim, the send steps (consent re-check, length re-check, limiter, POST with the idempotency key), the fenced finalize, the reaper, campaign completion with `completed_at`, failure codes in `last_error`, graceful shutdown, and turning the provider's failure mix on by default.
- **Out:** the `delivery` object, the event stream's shape, metrics and health, which are item 12.

#### Stubs for your review

The contract is the doc comments in [sender.go](internal/sender/sender.go). [main.go](cmd/worker/main.go) handles SIGTERM, and [00001_init.sql](migrations/00001_init.sql) adds `completed_at` with the one-direction CHECK the plan requires. It builds and vets, and the existing Go suite, integration included, passes against the stubs.

What the stubs decide beyond the plan's text:

1. **Attempt numbering:** `attempt` counts from 1 and is the row's `attempts` after the claim. A fifth failing attempt is `gave_up`; a 2xx is `sent` on any attempt.
2. **429:** with a `Retry-After` in whole seconds the wait is exactly that, capped at 60 s, with no jitter. Without one it backs off like a 5xx. The header is read on 429 only.
3. **Other statuses:** anything outside 2xx, 429 and 5xx fails as `rejected`, 1xx and 3xx included.
4. **Jitter formula:** `random() × min(Cap, Base × 2^(attempt-1))`, written out so the spec can compute exact delays.
5. **Reaper:** it gives a row back whatever its attempts, so a message can get more than five requests after crashes. The lost attempt may have been delivered, and only another attempt with the same key finds out. Failing it at the reaper would mark delivered messages as failed.
6. **Fence:** `Finalize` writes only while the row is `sending` with the same `attempts`; otherwise it returns false and no error.
7. **Length check:** an SMS row checks only the SMS, an email row only the subject.
8. **Completion:** a sweep by `Run` about once a second, not part of `Finalize`. Two finalizes of the last two rows cannot see each other's uncommitted write, so neither would complete the campaign.
9. **Shutdown:** stop claiming, finish what was claimed without cutting a request short, leave no row `sending`.
10. **One request per attempt:** the HTTP client's own resend is off, and the key is the message id in decimal.
11. **Config:** zero values mean the defaults, and the worker gets no new env variables. Rate, attempts and timeouts stay in code; tests pass short values.

Not done yet: nothing is committed, and the spec-writer has not started. On this branch the worker exits at start until green, because `Run` is a stub. This worktree's test database container is still running for the fast test loop; it publishes no port.

Do you approve these stubs, so I can commit them and start the spec-writer?

## Prompt 2 (02 Dec 08:56 UTC)

Yes, go ahead

### Claude

**Plan**

- [ ] Commit the approved stubs
- [ ] Brief the spec-writer and start it
- [ ] Add completed_at to the campaign JSON
- [ ] Format, vet and run the spec tests
- [ ] Confirm red and name review points

**Bash**: Commit the stubs and find the lines of the case that the worker's tests rest on

````bash
git add cmd/worker/main.go internal/sender/sender.go migrations/00001_init.sql && git commit -q -F - <<'EOF'
feat(sender): types and stubs for the worker

Policy.Next, Claim, Finalize, Reap and Run exist and are stubs: Next
returns the zero Action and the others ErrNotImplemented. Their doc
comments are the contract the spec tests are written from. The worker's
main stops on SIGTERM. campaigns.completed_at exists and may be set
only on a completed campaign.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -1; git status --short; echo '---CASE---'; grep -n -i -E 'saniye|100|retry|tekrar|duplicate|çift|mükerrer|izin|consent|rate|kuyruk|queue|429|500|idempot|asenkron|worker|aynı' docs/CASE.md | head -40
````

<details><summary>Result (13 lines)</summary>

````text
1d9eca5 feat(sender): types and stubs for the worker
---CASE---
21:2. Messages are generated: SMS and email content streams onto the screen.
23:4. Sent: messages go through a queue to a mock provider.
32:- A user without consent for a channel never receives a message on that channel.
39:- Asynchronous queue, at most 100 messages per second per channel.
40:- The same message never reaches the same person twice. The retry strategy is ours to design.
54:- Fake user data: a seed of a few thousand users. Fields are our choice (name, email, phone, city, purchase history, channel consents, etc.).
55:- Mock SMS/email provider: a simple service imitating a real one. To really exercise retry and rate limiting it should occasionally return errors, delays and 429.
59:Frontend Vue.js, backend Go or PHP. Database, queue and libraries are our choice.
78:Claude Code, Cursor etc. are allowed and expected; what matters is understanding and owning the generated code. Add exports of all Claude sessions to `ai-sessions/` (`/export` in Claude Code, share links for claude.ai), with API keys and personal data removed. Sessions are not scored by how much AI was used, but by how the problem was approached and how AI output was verified.
86:- How the problem is given to and structured for the AI, how the AI is steered, how suggestions are questioned, how generated code is understood and verified
91:- Unfinished or deliberately out-of-scope items and known limitations stated in the README
````

</details>

**Bash**: Print the full documentation of the sender stubs, which is the contract the spec-writer receives

````bash
go doc -all ./internal/sender
````

<details><summary>Result (218 lines)</summary>

````text
package sender // import "github.com/bercats/smart-campaign-composer/internal/sender"

Package sender is the worker's side of the send queue. It delivers a campaign's
messages to the provider: each at most once by the provider's ledger, within the
rate cap, whatever fails.

# The queue

The messages table is the queue, one row per (campaign, user, channel). Approval
inserts a row as pending and due at once, or as skipped for a user without
consent. A row is sending while an attempt has it, and retry while it waits for
its next attempt. pending, sending and retry are open. sent, failed and skipped
are final: nothing in this package changes such a row again.

# Duplicates

An attempt whose answer is lost may have been delivered: a timeout, a dropped
connection, a 500 after the delivery, a worker that died. Such a message is
tried again, and every attempt of a message carries the same Idempotency-Key,
the message id in decimal, by which the provider delivers it once.

CONSTANTS

const (
	Sent    = "sent"
	Retry   = "retry"
	Failed  = "failed"
	Skipped = "skipped"
)
    The statuses an Action gives a row.
… (cut; 218 lines in total)
````

</details>

**Bash**: Read the spec-writer agent's definition and print the three tables' definitions for its brief

````bash
cat .claude/agents/spec-writer.md; echo '---USERS/CAMPAIGNS/MESSAGES DDL---'; sed -n '/^CREATE TABLE users/,/^);/p;/^CREATE TABLE campaigns/,/^);/p;/^CREATE TABLE messages/,/^);/p' migrations/00001_init.sql
````

<details><summary>Result (113 lines)</summary>

````text
---
name: spec-writer
description: Writes the spec tests (*_spec_test.go) for one Go package from its contract alone. Use only at step 2 of the TDD protocol in docs/PLAN.md. Put everything it needs in the prompt, because it cannot read the repository - the package's exported API with doc comments (`go doc -all ./internal/<pkg>`), the work item's "Spec tests" list, the relevant lines of docs/CASE.md, the API of any test harness the list needs, and the directory to write to. Never pass a function body. It has no shell, so run gofmt and the tests on its files yourself. For a correction, continue the same run with SendMessage, or delete the unlocked file first, since a new run cannot overwrite a file it did not write.
tools: Write
---

You write the spec tests for one Go package of the Smart Campaign Composer. The tests are the
specification: a human reviews them, sees them fail, locks them by checksum, and only then is
the package implemented against them.

## What you have

Only what the prompt gives you: the exported API with its doc comments, the work item's
"Spec tests" list, lines from the case, and possibly a test harness API. You have the Write
tool and nothing else. You cannot read the repository, and that is deliberate: an author who
has not seen the implementation cannot write tests that mirror its bugs.

If something you need is missing (a signature, a type, the harness API, the directory), do
not guess. Write nothing for that part and say what is missing in your reply.

## Scope: the testing override

Ponytail's rules are injected into you as well. For this task they are overridden, as
`CLAUDE.md` states: its one-small-test guidance does not apply to spec tests or to items with
a "Spec tests" list. There the TDD protocol in `docs/PLAN.md` wins.

- The "Spec tests" list is the scope. Cover every entry, with as many cases as the entry
  needs: each rule, each rejection, each boundary on both sides.
- Add nothing the list and the contract do not call for.
- Ponytail still applies to how a test is written: no helper, fixture or abstraction that the
… (cut; 113 lines in total)
````

</details>

Stubs are committed (`1d9eca5`). Starting the spec-writer now with the contract, the provider's contract, the schema and the test harness — no implementation.

**Agent** (spec-writer): Write worker spec tests

<details><summary>Prompt</summary>

````text
Write the spec tests for the Go package `internal/sender` of the Smart Campaign Composer (work item 11, "Worker"). The package is still stubs. Everything you may rely on is in this prompt.

## Files to write

Directory: `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/`

1. `policy_spec_test.go` — the unit tests of the retry policy. No build tag. `package sender_test`.
2. `worker_spec_test.go` — the integration tests and the chaos run. First line `//go:build integration`. `package sender_test`.

Module path: `github.com/bercats/smart-campaign-composer`. Go 1.27. Imports you may use: the standard library, `github.com/jackc/pgx/v5`, `github.com/jackc/pgx/v5/pgxpool`, and these packages of the module: `internal/sender`, `internal/db` (test harness, below), `internal/mockprovider` (the fake provider, below).

Both files are locked by checksum after review and other, ordinary test files will be added to the same package later. So every top-level name you declare other than the Test functions must start with `spec`, and the two files must not declare the same name (start the unit file's helpers with `specPolicy`). Use no helper that you do not declare yourself.

## The "Spec tests" list of the work item (this is the scope)

- Unit, retry policy:
  - Each outcome and attempt gives the expected action.
  - The delay stays within its bounds for each attempt, with an injected random source.
  - `Retry-After` is honoured and capped.
- Integration:
  - Concurrent claimers never receive the same row.
  - A finalize with a stale attempt number changes nothing.
  - A reaped message is sent again with the same key, and the provider suppresses it.
  - Consent revoked after approval ends as `skipped`.
- Chaos run, with every failure mode on:
  - Every row ends in a terminal status.
  - The provider ledger shows at most one delivery per (campaign, user, channel).
  - The ledger shows no delivery to a non-consenting user.
  - The ledger shows at most 100 per second per channel.

## The lines of the case these rest on

- "A user without consent for a channel never receives a message on that channel."
- "Asynchronous queue, at most 100 messages per second per channel."
- "The same message never reaches the same person twice. The retry strategy is ours to design."
- "Mock SMS/email provider: a simple service imitating a real one. To really exercise retry and rate limiting it should occasionally return errors, delays and 429."

## The contract: `go doc -all ./internal/sender`

```
package sender // import "github.com/bercats/smart-campaign-composer/internal/sender"

Package sender is the worker's side of the send queue. It delivers a campaign's
messages to the provider: each at most once by the provider's ledger, within the
rate cap, whatever fails.

# The queue

The messages table is the queue, one row per (campaign, user, channel). Approval
inserts a row as pending and due at once, or as skipped for a user without
consent. A row is sending while an attempt has it, and retry while it waits for
its next attempt. pending, sending and retry are open. sent, failed and skipped
are final: nothing in this package changes such a row again.

# Duplicates

An attempt whose answer is lost may have been delivered: a timeout, a dropped
connection, a 500 after the delivery, a worker that died. Such a message is
tried again, and every attempt of a message carries the same Idempotency-Key,
the message id in decimal, by which the provider delivers it once.

CONSTANTS

const (
	Sent    = "sent"
	Retry   = "retry"
	Failed  = "failed"
	Skipped = "skipped"
)
    The statuses an Action gives a row.

const (
	Rejected = "rejected" // the provider refused it
	GaveUp   = "gave_up"  // every attempt failed
	TooLong  = "too_long" // the text is over the limit for this recipient
)
    Why a message failed: the failure reason codes of docs/API.md, stored in
    last_error.


VARIABLES

var DefaultPolicy = Policy{MaxAttempts: 5, Base: time.Second, Cap: time.Minute}
    DefaultPolicy is what the worker runs with.

var ErrNotImplemented = errors.New("not implemented")
    ErrNotImplemented is what a stub returns until the worker is built.


FUNCTIONS

func Finalize(ctx context.Context, db *pgxpool.Pool, m Message, a Action) (bool, error)
    Finalize ends the attempt that the claim of m started. It writes a to the
    row and reports whether it did:

      - Sent: the row is sent, with sent_at = now().
      - Retry: the row is retry, with next_attempt_at = now() + a.Delay.
      - Failed: the row is failed, with last_error = a.Reason.
      - Skipped: the row is skipped.

    now() is the database's. locked_at becomes null in each case, and attempts
    stays. Any other Status is an error.

    The row is written only while it is sending and its attempts is m.Attempts.
    If it is not, the claim is no longer the caller's: Reap took the row back,
    and another attempt may have it or may have ended it. Finalize then changes
    nothing and returns false and no error.

func Reap(ctx context.Context, db *pgxpool.Pool, stale time.Duration) (int64, error)
    Reap takes back the claims of a worker that died or stalled. Every sending
    row whose locked_at is more than stale before the database's now() becomes
    retry and due at once, with locked_at null. Reap returns how many rows it
    took back.

    attempts stays, whatever it is. The next Claim raises it, so a Finalize of
    the lost claim changes nothing. The request of the lost attempt may have
    reached the provider, and only another attempt with the same Idempotency-Key
    can find that out, so the row is tried again even when its attempts are used
    up.

func Run(ctx context.Context, db *pgxpool.Pool, cfg Config) error
    Run is the worker. It sends every message that can be claimed, on both
    channels, until ctx is cancelled. Exactly one Run may work on a database:
    the rate cap lives in its process.

    An attempt at a claimed message goes through these steps:

     1. The recipient and the campaign's content are read from the database as
        they are now.
     2. Consent. If the recipient does not consent to the message's channel
        now (sms_consent, email_consent), the message is finalized Skipped and
        nothing is sent.
     3. Length. An sms message whose SMS is over content.SMSLimit, and an
        email message whose subject is over content.SubjectLimit, counted as
        content.Measure counts with the recipient's own first name, is finalized
        Failed with TooLong and nothing is sent.
     4. The attempt waits on the limiter of its channel.
     5. One POST to ProviderURL + "/sms" or "/email", with the body the provider
        asks for: to is the recipient's phone or email, text is content.Render
        of the SMS, subject is content.Render of the subject, and html is
        content.Email of the rendered subject and body. Idempotency-Key is
        the message id in decimal, the same on every attempt of the message.
        The request may take Timeout. An attempt makes exactly one request:
        the HTTP client's own resend of a request that carries an idempotency
        key is switched off.
     6. The Outcome goes through Policy.Next with the message's Attempts,
        and Finalize writes the Action.

    No transaction and no lock is held during steps 4 and 5.

    Each channel has its own limiter, and every request of the channel takes a
    token from it, a retry like a first attempt. Tokens come at Rate a second
    and at most one is kept, so the requests of a channel never come faster than
    Rate a second, and a slow channel does not slow the other.

    About once a second Run also does two things:

      - Reap, with Stale.
      - Completion. A sending campaign without an open message becomes
        completed, with completed_at = now(), by one conditional UPDATE.

    When ctx is cancelled Run claims nothing more, finishes the attempts of the
    messages it has claimed without cutting a request short, and returns nil.
    It leaves no row sending. An error of the database or of the provider does
    not end Run: it is logged, and the row is retried or reaped. Run returns an
    error at once, and sends nothing, when ProviderURL is empty.


TYPES

type Action struct {
	// Status is the row's new status: Sent, Retry, Failed or Skipped.
	Status string
	// Delay is how long a Retry waits before it can be claimed again. 0 with any other Status.
	Delay time.Duration
	// Reason is why a Failed message failed: Rejected, GaveUp or TooLong. "" with any other
	// Status.
	Reason string
}
    Action is what becomes of a message after an attempt.

type Config struct {
	ProviderURL string        // the provider's base URL, without a slash at its end
	Policy      Policy        // default DefaultPolicy
	Rate        float64       // requests a second on each channel; default 100
	Timeout     time.Duration // how long one request may take; default 5 s
	Stale       time.Duration // the age at which a claim is reaped; default 30 s. Keep it well above Timeout
}
    Config is what Run runs with. Only ProviderURL is required. A zero value in
    any other field means its default.

type Message struct {
	ID         int64
	CampaignID int64
	UserID     int64
	Channel    string // sms or email
	// Attempts is the row's attempts after the claim: 1 for a first attempt. It is the name
	// of this claim. Finalize changes the row only while the row still carries it.
	Attempts int
}
    Message is one claimed row of the queue.

func Claim(ctx context.Context, db *pgxpool.Pool, channel string, limit int) ([]Message, error)
    Claim takes up to limit messages of one channel, sms or email, for sending
    and returns them.

    A row can be claimed when it is pending or retry and its next_attempt_at
    is not after the database's now(). The rows due longest are taken first.
    One statement makes each of them sending, sets its locked_at to now() and
    raises its attempts by one.

    No row is returned by two calls, however many run at once: a call passes
    over the rows another is claiming and does not wait for them (SKIP LOCKED).
    Nothing to claim is an empty result, not an error.

type Outcome struct {
	// Status is the HTTP status of the answer. 0 means that no answer arrived: the request
	// timed out, or the connection failed or was closed.
	Status int
	// RetryAfter is the answer's Retry-After header when it is a whole number of seconds, and
	// 0 when there is none or it is anything else.
	RetryAfter time.Duration
}
    Outcome is how one request to the provider ended.

type Policy struct {
	MaxAttempts int           // the attempts a message gets, the first one included
	Base        time.Duration // the ceiling of the wait after the first attempt; it doubles with each attempt
	Cap         time.Duration // no wait is longer than this, a Retry-After included
}
    Policy is the retry policy: how many attempts a message gets, and how long
    it waits between them.

func (p Policy) Next(o Outcome, attempt int, random func() float64) Action
    Next decides what becomes of a message whose attempt ended as o. attempt
    is the number of that attempt, counted from 1: the row's attempts after the
    claim. random returns a number from 0 up to but not including 1. Next does
    no I/O and reads no clock, and random is its only source of chance.

    A 2xx status is Sent, on any attempt.

    429, a 5xx status and no answer (Status 0) can be tried again. When attempt
    is MaxAttempts or above, the message is Failed with GaveUp. Below it,
    the message is a Retry with this Delay:

      - After a 429 with a RetryAfter above 0: RetryAfter, or Cap when
        RetryAfter is longer.
      - Otherwise exponential backoff with full jitter: with ceiling =
        min(Cap, Base × 2^(attempt-1)), Delay is time.Duration(random() ×
        float64(ceiling)). So it is at least 0 and below the ceiling. The
        ceiling never passes Cap and never overflows, however large attempt is.

    Every other status is Failed with Rejected, on any attempt, and is never
    tried again: a 4xx other than 429, and a 1xx or 3xx, which no provider
    should answer with.

    An attempt above MaxAttempts happens: Reap gives a row back whatever its
    attempts.
```

## What the stubs return today (your tests must be red on an assertion against these)

- `Policy.Next` returns the zero `Action{}`.
- `Claim` returns `nil, ErrNotImplemented`. `Finalize` returns `false, ErrNotImplemented`. `Reap` returns `0, ErrNotImplemented`.
- `Run` returns `ErrNotImplemented` at once, whatever it is given.

So a test that starts `Run` in a goroutine must collect its return value, and while it waits for rows to change it must notice that `Run` has already returned and fail right then with that error (`t.Fatalf`), instead of waiting out its deadline. After a cancel, `Run` returning anything but nil is a failure.

## The provider: `go doc -all ./internal/mockprovider`

This is a finished test double, not the code under test. Mount it with `httptest.NewServer(provider)` and pass the server's URL as `Config.ProviderURL`. Read `Deliveries()` and `Stats()` straight from the `*mockprovider.Provider`.

```
package mockprovider // import "github.com/bercats/smart-campaign-composer/internal/mockprovider"

Package mockprovider is the fake SMS and email provider the worker sends to.
It fails the way a real one does, and it keeps a ledger of what it delivered,
so a test can ask it what really reached a recipient.

Requests:

    POST /sms     {"to": "+900000001234", "text": "…"}
    POST /email   {"to": "[email removed]", "subject": "…", "html": "…"}
    GET  /stats   the Stats of both channels: {"sms": {…}, "email": {…}}
    POST /reset   forget everything, as Reset does
    GET  /health

A send needs an Idempotency-Key header. The first request with a key that gets
as far as processing is delivered: it is recorded in the ledger and answered
200 with {"status":"accepted","id":"<delivery id>"}. Every later request with
that key replays that answer, delivers nothing and is counted as a suppressed
duplicate. Keys are one namespace across both channels.

A send is answered in this order, and the first rule that applies decides:

 1. Over the channel's limit of requests in this second: 429 with Retry-After.
 2. No Idempotency-Key, or a body that is not the JSON above with every field
    filled: 400.
 3. An invalid recipient: 400. Nothing in 1 to 3 is recorded.
 4. The failure drawn for this attempt of this key, see Config.

The clock second of rule 1 is a fixed window: at most Limit requests are let
through between one tick of the provider's clock and the next, whatever they are
answered.

TYPES

type Config struct {
	Seed int64

	Throttle    float64 // 429 with Retry-After; nothing is recorded
	ErrorBefore float64 // 500; nothing is recorded
	ErrorAfter  float64 // 500 after the delivery is recorded
	Drop        float64 // the connection is closed without an answer after the delivery is recorded
	Slow        float64 // 200 after waiting Latency; the delivery is recorded before the wait

	Latency time.Duration

	// Invalid is the share of recipients that are refused with 400. Which ones is fixed by
	// Seed and the recipient, so a refused recipient is refused on every attempt. A recipient
	// that is not a phone number in international form or an address with an @ is refused
	// whatever the share.
	Invalid float64

	// Limit is the number of requests per clock second the provider lets through on each
	// channel. 0 means 100.
	Limit int
}
    Config sets how the provider fails. The zero value never fails on purpose
    and still enforces the limit.

    Throttle, ErrorBefore, ErrorAfter, Drop and Slow are shares of requests
    between 0 and 1, and their sum is at most 1. Each request that reaches
    processing gets exactly one of them or none. Which one is fixed by Seed,
    the key and how many requests with that key were processed before:
    the same Seed gives the n-th attempt of a key the same fate in every run,
    in whatever order requests arrive. A replayed request draws like any other,
    so the answer to a duplicate can be lost too.

func FromEnv(getenv func(string) string) (Config, error)
    (not needed by these tests)

type Delivery struct {
	ID      int       // the id the provider answered with; it counts up from 1 across both channels
	Key     string    // the Idempotency-Key of the request
	Channel string    // sms or email
	To      string    // the recipient, as sent
	At      time.Time // when the provider recorded it
}
    Delivery is one message the provider delivered: one line of the ledger.

type Provider struct {
	// Has unexported fields.
}
    Provider is the mock provider. It is an http.Handler, so a test mounts it
    with httptest and reads Deliveries and Stats straight from it.

func New(cfg Config) *Provider
    New returns a provider with an empty ledger.

func (p *Provider) Deliveries() []Delivery
    Deliveries returns a copy of the ledger in the order the deliveries were
    recorded.

func (p *Provider) Reset()
    Reset empties the ledger and the counters, and forgets every key and every
    attempt.

func (p *Provider) ServeHTTP(w http.ResponseWriter, r *http.Request)

func (p *Provider) Stats() map[string]Stats
    Stats returns the counters of both channels, keyed sms and email.

type Stats struct {
	// Delivered is the number of ledger lines of the channel.
	Delivered int `json:"delivered"`
	// DuplicatesSuppressed counts requests whose key was delivered before.
	DuplicatesSuppressed int `json:"duplicates_suppressed"`
	// PeakPerSecond is the most requests that arrived in one clock second, refused ones
	// included. Above the limit it shows a sender that does not pace itself.
	PeakPerSecond int `json:"peak_per_second"`
	// MaxPerRecipient is the most deliveries one recipient got. After a single campaign 1
	// means nobody received a message twice, under whatever keys.
	MaxPerRecipient int `json:"max_per_recipient"`
	// Outcomes counts every request under what was done with it: ok, slow, error_after and
	// dropped were processed; throttled and error_before were failed before processing;
	// rate_limited, missing_idempotency_key, invalid_request and invalid_recipient were
	// refused.
	Outcomes map[string]int `json:"outcomes"`
}
    Stats is what happened on one channel since the start or the last reset.
```

Facts about the provider you need for choosing values: its `Retry-After` is always 1 second. Its own limit is a fixed window, so a sender paced at exactly 100 a second can land 101 requests in one clock second when one arrives late and gets a 429 for it. Therefore, when a test is about the worker's pace, set `Config.Limit` of the provider far above the worker's rate (for example 100000), so the provider's limit cannot hide the worker's, and do not assert `PeakPerSecond <= 100` exactly: assert the pace with a little slack (about 15 percent above the rate for one clock second of `PeakPerSecond`, which counts every request, retries included), and on the `At` times of `Deliveries()` over a span of at least two seconds (about 10 percent above rate × span). A worker that does not pace itself, or whose retries skip the limiter, is far outside that slack when the failure rates are high.

## The test harness: package `internal/db` (build tag integration)

```
func Open(t *testing.T) *pgxpool.Pool
    Open returns a pool on TEST_DATABASE_URL (a database whose name ends in "test") with
    empty tables and the fixture loaded. Every caller shares one database: tests must not use
    t.Parallel, and `make test` runs packages one at a time (-p 1).
```

Each call truncates `users, events, campaigns, messages` with `RESTART IDENTITY` and loads this fixture, so the users are ids 1 to 6 and there is no campaign and no message:

```
INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent) VALUES
    ('Ayşe',             '[email removed]',   '+900000000001', 'İstanbul', true,  true),
    ('Mehmet',           '[email removed]', '+900000000002', 'İstanbul', false, true),
    ('Gülizar Nurhayat', '[email removed]', '+900000000003', 'İstanbul', true,  false),
    ('Can',              '[email removed]',    '+900000000004', 'İstanbul', true,  true),
    ('Elif',             '[email removed]',   '+900000000005', 'Ankara',   true,  true),
    ('Zeynep',           '[email removed]', '+900000000006', 'İzmir',    false, false);
```

Call `db.Open(t)` at the start of every integration test. It registers the pool's Close as a cleanup, so stop `Run` (cancel, then wait for it to return) and close the httptest server in cleanups that you register after `db.Open`, or before the test function returns.

## The schema of the three tables

```
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name    text NOT NULL,
    email         text NOT NULL UNIQUE,
    phone         text NOT NULL UNIQUE,
    city          text NOT NULL,
    sms_consent   boolean NOT NULL,
    email_consent boolean NOT NULL
);
CREATE TABLE campaigns (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    brief           text NOT NULL,
    status          text NOT NULL DEFAULT 'draft'
                    CHECK (status IN ('draft', 'audience_ready', 'content_ready', 'sending', 'completed', 'cancelled')),
    rule            jsonb,
    content         jsonb, -- one variant: sms, email_subject, email_body
    lengths         jsonb,
    content_version integer NOT NULL DEFAULT 0,
    generating_until timestamptz,
    approved_at     timestamptz, -- when sending started; database clock
    completed_at    timestamptz, -- when the worker found no open message left; database clock
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (status IN ('draft', 'cancelled') OR rule IS NOT NULL),
    CHECK (status IN ('draft', 'audience_ready', 'cancelled') OR content IS NOT NULL),
    CHECK ((content IS NULL) = (lengths IS NULL)),
    CHECK ((approved_at IS NOT NULL) = (status IN ('sending', 'completed'))),
    CHECK (completed_at IS NULL OR status = 'completed')
);
CREATE TABLE messages (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    campaign_id     bigint NOT NULL REFERENCES campaigns (id),
    user_id         bigint NOT NULL REFERENCES users (id),
    channel         text NOT NULL CHECK (channel IN ('sms', 'email')),
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'sending', 'retry', 'sent', 'failed', 'skipped')),
    attempts        integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at timestamptz NOT NULL DEFAULT now(), -- database clock
    locked_at       timestamptz,
    last_error      text,
    sent_at         timestamptz,
    UNIQUE (campaign_id, user_id, channel),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL))
);
```

## How a test builds a queue

Write the rows with SQL; do not go through the HTTP API. What approval leaves behind, and what your setup must therefore produce:

- One campaign with `status = 'sending'`, `approved_at = now()`, and non-null `rule`, `content` and `lengths`. Example values:
  - `rule`: `{"conditions":[{"field":"city","op":"eq","value":"İstanbul","within_days":null}],"unmapped":[]}`
  - `content`: `{"sms":"Merhaba {{first_name}}, sepetin seni bekliyor.","email_subject":"{{first_name}}, sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nSepetin seni bekliyor."}` — `{{first_name}}` is the one variable, replaced with the recipient's first name. Keep the texts short, so no recipient is near the limits (SMS 160, subject 80 code points).
  - `lengths`: `{"sms":{"length":60,"limit":160},"email_subject":{"length":40,"limit":80}}` (the worker does not read it; it only has to be non-null).
- For every user of the audience, two message rows, `sms` and `email`: `pending` (the column defaults: attempts 0, due now) when the user consents to that channel at approval, `skipped` when not.

For more users than the six of the fixture, insert them with `generate_series`. `email` and `phone` are unique and must be valid for the provider: an address with an `@`, and a phone in international form such as `'+9055' || lpad(n::text, 8, '0')` (the fixture uses `+90000000000N`, so stay clear of that range).

The message rows are the oracle for what the worker did; the provider's ledger is the oracle for what reached a recipient. A ledger line's `Key` is the message id in decimal, and its `To` is the user's phone or email.

## Notes per entry

Policy (unit). Use a fixed `Policy` of your own in most cases and `DefaultPolicy` (5 attempts, 1 s, 60 s) at least once. The injected random source is a `func() float64`; the contract gives the exact formula `time.Duration(random() × float64(ceiling))`, so you can compute the expected delay with the same expression, and check the bounds 0 ≤ delay < ceiling for values such as 0, 0.5 and one just below 1. Cover both sides of every boundary: the statuses around 2xx, 429 and 5xx, the last attempt below MaxAttempts and MaxAttempts itself, an attempt above MaxAttempts, a ceiling that reaches Cap, and a very large attempt (no overflow, never above Cap). For Retry-After: used as it is when it is at most Cap, Cap when longer, ignored (backoff) when 0 on a 429, and ignored on a 5xx.

Concurrent claimers. Enough rows and enough goroutines calling `Claim` in a loop with a small limit that a claim without SKIP LOCKED semantics would be caught: no id twice across all calls, every claimable row claimed exactly once, each returned Message with Attempts 1, and the rows `sending` with `locked_at` set and attempts 1. Also what Claim must not take: a row of the other channel, a row that is not due yet (`next_attempt_at` in the future), and rows that are `skipped`, `sent` or `failed`.

Stale finalize. Use `Claim`, `Reap` and `Finalize` directly. A claim that was reaped (and one that was reaped and claimed again by a second claim) must not be able to write: `Finalize` returns false and nil and the row is byte for byte what it was (compare the whole row as text, `m::text`). The current claim's `Finalize` returns true and writes what the contract lists for its Status. A row that is final is not changed by a later Finalize either. `Reap` with a `stale` that the claim is older than takes it back; a claim younger than `stale` stays.

Reaped message. Play the worker that died: `Claim` the row, send the request yourself to the provider with `Idempotency-Key` set to the message id in decimal (so the provider records the delivery), and do not finalize. Then `Reap`, then start `Run`. The row must end `sent` with attempts 2, the ledger must hold exactly one line for that key, and the provider must have counted one suppressed duplicate on that channel.

Consent revoked. After the rows exist as approval leaves them, withdraw a consent in `users`, then start `Run`. That user's row on that channel ends `skipped` and the ledger has no line to that recipient on that channel; the same user's other channel, and the other users, are sent.

Chaos run. One campaign, a few hundred users with mixed consent (so there are `skipped` rows from approval), some consents withdrawn after the rows were written and before `Run` starts, and the provider with every failure on: Throttle, ErrorBefore, ErrorAfter, Drop, Slow and Invalid, with rates high enough that every one of them occurs many times (the sum of the first five at most 1), a fixed Seed, and `Limit` far above the worker's rate. Give `Run` a `Policy` with a small Base and Cap (tens to hundreds of milliseconds, so retries and the provider's 1 s Retry-After do not make the test slow) and enough attempts that almost every message gets through; a `Timeout` below the provider's `Latency` turns a slow answer into a lost one, which is the dangerous case. Leave `Rate` at its default of 100, and have enough messages on each channel that sending takes several seconds, or the pace cannot be judged. Leave `Stale` well above `Timeout`. Wait, with a generous deadline (the test machine may be busy; a minute or more), until no open row is left and the campaign is `completed` with `completed_at` set, then cancel and require `Run` to return nil. Then assert the four entries of the list at the rows and at the ledger. Further facts the contract gives you, which you may assert where they follow: a `sent` row has exactly one ledger line with its key; every `failed` row has a `last_error` that is one of the three codes; no row is left `sending` after `Run` returned; the provider received no more requests in total (the sum of `Outcomes` of both channels) than the rows count attempts.

General: no `t.Parallel`. Poll the database with short sleeps and a deadline rather than a fixed sleep. Keep the whole integration file within about a minute when everything passes. Check every error and every length before you use a result, so that against the stubs each test fails on an assertion and never panics.
````

</details>

<details><summary>Result (6 lines)</summary>

````text
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a056a36a18bea93d5 (internal ID - do not mention to user. Use SendMessage with to: 'a056a36a18bea93d5', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/tasks/a056a36a18bea93d5.output
Do NOT Read or tail this file via the shell tool — it is the full subagent JSONL transcript and reading it will overflow your context. If the user asks for progress, say the agent is still running; you'll get a completion notification.
````

</details>

**Bash**: Show the campaign struct and its read query, the contract's campaign object and the page's type for it

````bash
sed -n 28,125p internal/campaign/campaign.go; echo '---API.md campaign object---'; sed -n 92,140p docs/API.md; echo '---api.ts---'; sed -n 20,45p web/src/api.ts
````

<details><summary>Result (174 lines)</summary>

````text
type Campaign struct {
	ID     int64  `json:"id"`
	Brief  string `json:"brief"`
	Status string `json:"status"`
	// Generating is true while a content generation holds the lease.
	Generating bool  `json:"generating"`
	Rule       *Rule `json:"rule"` // null until an audience is derived
	// Audience is null when Rule is. Until approval it is never stored: Get recounts it from
	// the rule. From approval on Get reads it from the campaign's messages, so it no longer
	// moves with the users: Matched is the people who have messages, a channel's NoConsent its
	// skipped messages and Reachable the others, and Sample the five recipients with the lowest
	// ids, each with consent for a channel unless their message on it is skipped.
	Audience *Audience        `json:"audience"`
	Content  *content.Content `json:"content"` // null until content is saved
	// ContentVersion goes up by one on every save and every time the audience is derived,
	// and never down. It is 0 in a draft.
	ContentVersion int `json:"content_version"`
	// Lengths is null when Content is. It was measured when the content was saved, with the
	// longest first name the audience had then.
	Lengths   *content.Lengths `json:"lengths"`
	CreatedAt time.Time        `json:"created_at"`
	// ApprovedAt is when sending started, on the database clock. It is null until the campaign
	// is approved and never changes afterwards.
	ApprovedAt *time.Time `json:"approved_at"`
}

// Rule is a stored rule as the API shows it.
type Rule struct {
	Conditions []Condition `json:"conditions"`
	Unmapped   []string    `json:"unmapped"`
… (cut; 174 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	ApprovedAt *time.Time `json:"approved_at"`
}

// Rule is a stored rule as the API shows it.
````

With:

````text
	ApprovedAt *time.Time `json:"approved_at"`
	// CompletedAt is when the worker found no open message left, on the database clock. It is
	// null until the campaign is completed.
	CompletedAt *time.Time `json:"completed_at"`
}

// Rule is a stored rule as the API shows it.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
		SELECT id, brief, status, NOT `+free+`, rule, content, content_version, lengths, created_at, approved_at
		FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt, &c.ApprovedAt)
````

With:

````text
		SELECT id, brief, status, NOT `+free+`, rule, content, content_version, lengths, created_at, approved_at, completed_at
		FROM campaigns WHERE id = $1`, id).
		Scan(&c.ID, &c.Brief, &c.Status, &c.Generating, &rule, &c.Content, &c.ContentVersion, &c.Lengths, &c.CreatedAt, &c.ApprovedAt, &c.CompletedAt)
````

</details>

**Bash**: Find the ordinary tests that read approved_at and show the schema test, to place the completed_at checks next to them

````bash
grep -n -E 'approved_at|ApprovedAt' internal/httpapi/*_test.go internal/campaign/*_test.go | grep -v spec | head -12; echo '---schema_test---'; sed -n 1,54p internal/db/schema_test.go
````

<details><summary>Result (60 lines)</summary>

````text
internal/httpapi/approval_test.go:33:	if got := get(t, url); got.Status != "content_ready" || got.ApprovedAt != nil {
internal/httpapi/approval_test.go:34:		t.Errorf("a refused approval changed the campaign: %s, approved at %v", got.Status, got.ApprovedAt)
internal/httpapi/approval_test.go:61:	if got := get(t, url); got.Status != "content_ready" || got.ApprovedAt != nil || rows != 0 {
internal/httpapi/approval_test.go:62:		t.Fatalf("the refused approval left %s, approved at %v, %d messages", got.Status, got.ApprovedAt, rows)
internal/httpapi/approval_test.go:126:			if got.Status != "cancelled" || got.ApprovedAt != nil || (got.Rule == nil) != (before.Rule == nil) || (got.Content == nil) != (before.Content == nil) {
---schema_test---
//go:build integration

package db_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bercats/smart-campaign-composer/internal/db"
)

// The schema itself refuses rows that break an invariant, whatever code path writes them.
func TestSchemaRejectsInvalidRows(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO campaigns (brief) VALUES ('b');
		INSERT INTO messages (campaign_id, user_id, channel) VALUES (1, 1, 'sms')`); err != nil {
		t.Fatal(err)
	}
… (cut; 60 lines in total)
````

</details>

Adding the new constraint to the schema test, since it's the one-line check that the `completed_at` CHECK exists.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/db/schema_test.go`

<details><summary>Change</summary>

Replaced:

````text
		"approved_at on a draft":        `UPDATE campaigns SET approved_at = now() WHERE id = 1`,
````

With:

````text
		"approved_at on a draft":        `UPDATE campaigns SET approved_at = now() WHERE id = 1`,
		"completed_at on a draft":       `UPDATE campaigns SET completed_at = now() WHERE id = 1`,
````

</details>

**Bash**: Build, vet and run the database, campaign and API tests with the new completed_at field

````bash
gofmt -l cmd internal; go build ./... && go vet -tags integration ./internal/db/ ./internal/campaign/ ./internal/httpapi/ && TEST_DATABASE_URL="postgres://app:app@192.168.164.2:5432/app_test" go test -tags integration -p 1 -count=1 ./internal/db/ ./internal/campaign/ ./internal/httpapi/ 2>&1 | tail -8
````

<details><summary>Result (3 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.646s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.821s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.471s
````

</details>

**Bash**: Commit the completed_at field and its schema check, then show the log and status

````bash
git add internal/campaign/campaign.go internal/db/schema_test.go && git commit -q -F - <<'EOF'
feat(campaign): completed_at in the campaign

The campaign of the API carries completed_at, null until the worker
completes it. The schema test sees the column refused on a campaign
that is not completed.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -3; git status --short
````

<details><summary>Result (3 lines)</summary>

````text
c2bed30 feat(campaign): completed_at in the campaign
1d9eca5 feat(sender): types and stubs for the worker
a147911 docs: export the mock provider session (work item 10)
````

</details>

The stubs are committed (`1d9eca5`) and the spec-writer is running in the background with the contract, the provider's documentation, the schema and the test harness — no function body.

While it works I built the one piece that touches no stub: the campaign now carries `completed_at` in its JSON, and the schema test checks the column is refused on a campaign that is not completed (`c2bed30`). The database, campaign and API tests pass with it.

Nothing of `Claim`, `Finalize`, `Reap`, `Run` or the policy is implemented, and it stays that way until you have locked the tests. When the spec-writer finishes I will format and vet its two files, run them against the stubs to see each test fail on its own assertion, and bring you the red result with the points worth your eye before `make spec-lock`.

**Bash**: List the two spec files, check their formatting, vet them with and without the integration tag, and list the helper names they declare

````bash
ls -la internal/sender/; wc -l internal/sender/*_spec_test.go; echo '---GOFMT---'; gofmt -l internal/sender; echo '---VET (no tag)---'; go vet ./internal/sender/ 2>&1 | head -30; echo '---VET (integration)---'; go vet -tags integration ./internal/sender/ 2>&1 | head -30; echo '---TOP-LEVEL NAMES---'; grep -h -n -E '^(func|var|const|type) ' internal/sender/*_spec_test.go | grep -v -E 'func Test' | head -40
````

<details><summary>Result (30 lines)</summary>

````text
total 120
drwxr-xr-x@  5 user  staff    160 Dec  2 12:16 .
drwxr-xr-x@ 10 user  staff    320 Dec  2 11:15 ..
-rw-r--r--@  1 user  staff  11692 Dec  2 12:16 policy_spec_test.go
-rw-r--r--@  1 user  staff   9848 Dec  2 11:22 sender.go
-rw-r--r--@  1 user  staff  35987 Dec  2 12:16 worker_spec_test.go
     264 internal/sender/policy_spec_test.go
     973 internal/sender/worker_spec_test.go
    1237 total
---GOFMT---
---VET (no tag)---
---VET (integration)---
---TOP-LEVEL NAMES---
14:var specPolicyFixed = sender.Policy{MaxAttempts: 8, Base: 100 * time.Millisecond, Cap: time.Second}
18:var specPolicyRandoms = []float64{0, 0.25, 0.5, math.Nextafter(1, 0)}
21:func specPolicyRandom(v float64) func() float64 {
28:func specPolicyBackoff(t *testing.T, p sender.Policy, o sender.Outcome, attempt int, ceiling time.Duration) {
26:func specExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
34:func specValue[T any](t *testing.T, pool *pgxpool.Pool, sql string, args ...any) T {
44:func specIDs(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) []int64 {
58:func specText(t *testing.T, pool *pgxpool.Pool, id int64) string {
64:func specCampaign(t *testing.T, pool *pgxpool.Pool) int64 {
82:func specQueue(t *testing.T, pool *pgxpool.Pool, campaign int64) {
96:type specMessage struct {
109:func specMessages(t *testing.T, pool *pgxpool.Pool) map[int64]specMessage {
136:type specWorker struct {
144:func specRun(t *testing.T, pool *pgxpool.Pool, cfg sender.Config) *specWorker {
165:func specWait(t *testing.T, w *specWorker, limit time.Duration, what string, cond func() (bool, string)) {
186:func specStop(t *testing.T, w *specWorker) {
201:func specRequests(p *mockprovider.Provider) int {
````

</details>

**Bash**: Run the two spec files against the stubs, keep the whole output, and count which tests fail and whether any panics

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; docker ps --format '{{.Names}}' | grep -q work-item-11-docker-b0ce5f-test-db-1 || docker compose --profile test up -d --wait test-db >/dev/null 2>&1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); echo "test-db at $IP"; TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 -v ./internal/sender/ > "$S/red-run.txt" 2>&1; echo "exit $?"; echo '---TOP-LEVEL RESULTS---'; grep -E '^(--- |=== RUN   Test[A-Za-z]+$|FAIL|ok|PASS|panic)' "$S/red-run.txt" | grep -E '^(--- |FAIL|ok|PASS|panic)' ; echo '---COUNTS---'; echo "top-level tests: $(grep -c -E '^--- (FAIL|PASS)' "$S/red-run.txt")  failing: $(grep -c -E '^--- FAIL' "$S/red-run.txt")  passing: $(grep -c -E '^--- PASS' "$S/red-run.txt")"; echo "subtests failing: $(grep -c -E '^\s+--- FAIL' "$S/red-run.txt")  subtests passing: $(grep -c -E '^\s+--- PASS' "$S/red-run.txt")"; grep -c -i 'panic' "$S/red-run.txt"
````

<details><summary>Result (23 lines)</summary>

````text
test-db at 192.168.164.2
exit 1
---TOP-LEVEL RESULTS---
--- FAIL: TestNextGivesTheActionForEachOutcomeAndAttempt (0.00s)
--- FAIL: TestNextWithDefaultPolicyGivesAMessageFiveAttempts (0.00s)
--- FAIL: TestNextDelayStaysWithinItsBoundsOnEachAttempt (0.00s)
--- FAIL: TestNextCeilingNeverPassesCapAndNeverOverflows (0.00s)
--- FAIL: TestNextHonoursRetryAfterAndCapsIt (0.00s)
--- FAIL: TestConcurrentClaimersNeverReceiveTheSameRow (0.06s)
--- FAIL: TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait (0.01s)
--- FAIL: TestReapTakesBackOnlyTheClaimsOlderThanStale (0.01s)
--- FAIL: TestFinalizeWithAStaleAttemptNumberChangesNothing (0.01s)
--- FAIL: TestFinalizeOfTheCurrentClaimWritesTheAction (0.01s)
--- FAIL: TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt (0.01s)
--- FAIL: TestConsentRevokedAfterApprovalEndsAsSkipped (0.03s)
--- FAIL: TestChaosRunWithEveryFailureModeOn (0.05s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/sender	0.723s
FAIL
---COUNTS---
top-level tests: 13  failing: 13  passing: 0
subtests failing: 187  subtests passing: 0
0
````

</details>

**Bash**: Show the first failure of each test and the distinct failure messages of the integration file

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; echo '---first failure line of each top-level test---'; awk '/^=== RUN   Test[A-Za-z]+$/{name=$3; seen=0} /_spec_test.go:[0-9]+:/{ if(!seen){print name": "$0; seen=1} }' "$S/red-run.txt" | cut -c1-330; echo; echo '---distinct failure texts in the integration file---'; grep -E 'worker_spec_test.go:[0-9]+:' "$S/red-run.txt" | sed -E 's/^\s+//' | cut -c1-260 | sort | uniq -c | sort -rn | head -30
````

<details><summary>Result (24 lines)</summary>

````text
---first failure line of each top-level test---
TestNextGivesTheActionForEachOutcomeAndAttempt:     policy_spec_test.go:107: Next(status 0, attempt 1) = {Status: Delay:0s Reason:}, want Status "retry" and Reason ""
TestNextWithDefaultPolicyGivesAMessageFiveAttempts:     policy_spec_test.go:145: DefaultPolicy.Next(status 500, attempt 1) = {Status: Delay:0s Reason:}, want Status "retry" and Reason ""
TestNextDelayStaysWithinItsBoundsOnEachAttempt:     policy_spec_test.go:181: Next({Status:0 RetryAfter:0s}, attempt 1) = {Status: Delay:0s Reason:}, want a Retry without a Reason
TestNextCeilingNeverPassesCapAndNeverOverflows:     policy_spec_test.go:197: Next({Status:503 RetryAfter:0s}, attempt 5) = {Status: Delay:0s Reason:}, want a Retry without a Reason
TestNextHonoursRetryAfterAndCapsIt:     policy_spec_test.go:241: Next({Status:429 RetryAfter:1s}, attempt 1) with random() = 0 is {Status: Delay:0s Reason:}, want {Status:retry Delay:1s Reason:}
TestConcurrentClaimersNeverReceiveTheSameRow:     worker_spec_test.go:284: Claim: not implemented
TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait:     worker_spec_test.go:368: Claim while another transaction holds one row: not implemented; it must pass over the row and not wait for it
TestReapTakesBackOnlyTheClaimsOlderThanStale:     worker_spec_test.go:399: Claim: not implemented
TestFinalizeWithAStaleAttemptNumberChangesNothing:     worker_spec_test.go:467: Claim: not implemented
TestFinalizeOfTheCurrentClaimWritesTheAction:     worker_spec_test.go:546: Claim of sms: not implemented
TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt:     worker_spec_test.go:620: Claim: not implemented
TestConsentRevokedAfterApprovalEndsAsSkipped:     worker_spec_test.go:694: Run returned not implemented while its context was not cancelled, before every message to be final
TestChaosRunWithEveryFailureModeOn:     worker_spec_test.go:833: Run returned not implemented while its context was not cancelled, before every message to be final and the campaign to be completed

---distinct failure texts in the integration file---
   1     worker_spec_test.go:833: Run returned not implemented while its context was not cancelled, before every message to be final and the campaign to be completed
   1     worker_spec_test.go:694: Run returned not implemented while its context was not cancelled, before every message to be final
   1     worker_spec_test.go:620: Claim: not implemented
   1     worker_spec_test.go:546: 
… (cut; 24 lines in total)
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/policy_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/worker_spec_test.go`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/worker_spec_test.go`

Both files format and vet cleanly, and all 13 tests fail against the stubs with no panic. I'm reading the last part of the integration file (the chaos run) before I report.

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/worker_spec_test.go`

**Bash**: Check the provider's outcome names and recipient rule that the spec tests rely on, and that closing the test server twice is safe

````bash
grep -n -E 'invalid_recipient|"slow"|"dropped"|"error_after"|"error_before"|"throttled"|"ok"|regexp|MustCompile|func validRecipient|func \(p \*Provider\) invalid|international' internal/mockprovider/mockprovider.go | head -30; echo '---httptest Close idempotent?---'; sed -n '/^func (s \*Server) Close()/,/^}/p' "$(go env GOROOT)/src/net/http/httptest/server.go" | head -40
````

<details><summary>Result (61 lines)</summary>

````text
39:	"regexp"
68:	// that is not a phone number in international form or an address with an @ is refused
137:	// rate_limited, missing_idempotency_key, invalid_request and invalid_recipient were
177:		io.WriteString(w, `{"status":"ok"}`)
215:var validRecipient = map[string]*regexp.Regexp{
216:	"sms":   regexp.MustCompile(`^\+[0-9]{8,15}$`),
217:	"email": regexp.MustCompile(`^[^@\s]+@[^@\s]+$`),
230:		case "rate_limited", "throttled":
234:		case "missing_idempotency_key", "invalid_request", "invalid_recipient":
237:		case "error_before", "error_after": // the same answer: the sender cannot tell which it was
240:		case "dropped":
242:		case "slow":
278:		return "invalid_recipient", d
283:	if outcome == "throttled" || outcome == "error_before" {
307:		{"throttled", p.cfg.Throttle},
308:		{"error_before", p.cfg.ErrorBefore},
309:		{"error_after", p.cfg.ErrorAfter},
310:		{"dropped", p.cfg.Drop},
311:		{"slow", p.cfg.Slow},
318:	return "ok"
---httptest Close idempotent?---
func (s *Server) Close() {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		if s.Listener != nil {
			s.Listener.Close()
		}
		if s.fakeListener != nil {
			s.fakeListener.Close()
… (cut; 61 lines in total)
````

</details>

**Bash**: Run the spec lock check, show git status, count the red run's tests and cases, and run the unit file alone without the integration tag

````bash
make verify-spec 2>&1 | tail -12; echo '---STATUS---'; git status --short; echo '---TEST AND CASE COUNTS---'; S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; grep -c -E '^=== RUN' "$S/red-run.txt"; grep -E '^(FAIL|ok)\s' "$S/red-run.txt"; echo '---unit file alone, no tag---'; go test -count=1 ./internal/sender/ 2>&1 | tail -3
````

<details><summary>Result (20 lines)</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/sender/policy_spec_test.go
not locked yet: internal/sender/worker_spec_test.go
---STATUS---
?? internal/sender/policy_spec_test.go
?? internal/sender/worker_spec_test.go
---TEST AND CASE COUNTS---
200
FAIL	github.com/bercats/smart-campaign-composer/internal/sender	0.723s
---unit file alone, no tag---
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/sender	0.508s
FAIL
````

</details>

Red is confirmed: the two spec files are written, clean, and every test fails against the stubs on its own assertion. They are ready for your review and `make spec-lock`.

#### The red run

- **Files:** [policy_spec_test.go](internal/sender/policy_spec_test.go) (unit, 5 tests) and [worker_spec_test.go](internal/sender/worker_spec_test.go) (integration, 8 tests). They are the only uncommitted files, and `make verify-spec` names both as not locked yet.
- **Result:** 13 of 13 tests and all 187 subtests fail, with no panic and no compile error; `gofmt` and `go vet` are clean.
- **How they fail:** the policy tests fail on the returned `Status`, the claim-based tests on `Claim: not implemented`, and the two tests that only use `Run` on "Run returned not implemented while its context was not cancelled".
- **One spec-writer run:** it got the `go doc` of the stubs, the provider's `go doc`, the schema, the fixture, the item's list and four lines of the case. It got no function body.

I read both files against the contract and found nothing I would change. I also checked what they rely on in the provider: the outcome names, the phone format, and that closing the test server twice is safe.

#### What to look at before you lock

These go one step past the plan's list, or bind the implementation:

1. **Jitter is pinned exactly:** `Delay == time.Duration(r × float64(ceiling))`, not just the bounds. That follows the formula in the stub.
2. **Status 600 is `rejected`**, reading "every other status" literally.
3. **`Finalize` with an unknown status** must return false and an error and leave the row untouched. The stub said only "is an error".
4. **`Claim` never returns more than `limit`**, and must pass over a row another transaction holds within 5 s instead of waiting.
5. **A reaped row with 9 attempts** goes back to `retry` and is claimed as attempt 10. This locks in stub decision 5.
6. **Exact request counts:** the reaped test wants exactly 2 provider requests, the consent test exactly 6.
7. **Chaos run numbers:**
   - Setup: 606 users, each failure at 8 to 10 percent, 5 percent invalid recipients.
   - Worker: 12 attempts, a 250 ms timeout against 600 ms latency.
   - Wait: up to 2 minutes for `completed` with `completed_at`.
   - Pace: at most 115 requests in a clock second and 220 deliveries in any 2 seconds.
8. **Chaos guards against a vacuous pass:** at least half the sendable rows per channel end `sent`, and each of the six failure outcomes occurs at least once. The second depends on seed 20261202, which has not run yet.

Not in the spec, which I will cover with ordinary tests at green: `too_long` at send, the request body, an empty `ProviderURL`, shutdown with messages still queued, and one request per attempt on a dropped connection. The chaos run checks that last one only loosely.

The pace slack is untested on a busy machine, and the chaos run's 8 to 10 second length is an estimate. Nothing behind the stubs is implemented.

```bash
make spec-lock
```

Once it is locked I will commit the two files and the lock alone as the red commit, then implement.

Will you review the two files and run `make spec-lock`, or do you want something changed first?

## Prompt 3 (02 Dec 09:28 UTC)

Before I lock, one question on the pace check in the chaos run.

The case says at most 100 per second per channel, but the test allows 115 in a clock
second and 220 in any 2 seconds. I understand some slack is needed because arrival
times at the provider are noisy. But if a reviewer asks how I proved the 100/s cap,
"my test allows 115" is a weak answer. Why exactly 115 and 220? Can we add a tighter check over a longer window?

### Claude

**Plan**

- [ ] Measure arrival noise of a paced sender
- [ ] Have the spec-writer replace the pace check
- [ ] Diff, vet and re-run red

**Bash**: Keep a copy of the current spec file for a later diff, and check whether the rate limiter library is already downloaded

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; cp internal/sender/worker_spec_test.go "$S/worker_spec_test.v1.go"; ls "$(go env GOMODCACHE)/golang.org/x/" 2>/dev/null | grep -i '^time' ; ls "$(go env GOMODCACHE)/cache/download/golang.org/x/time/@v/" 2>/dev/null | tail -5; sysctl -n hw.ncpu; go version
````

<details><summary>Result (8 lines)</summary>

````text
time@v0.5.0
v0.5.0.info
v0.5.0.lock
v0.5.0.mod
v0.5.0.zip
v0.5.0.ziphash
10
go version go1.27.4 darwin/arm64
````

</details>

Measuring first, so the tolerance comes from evidence: a bare 100-per-second limiter sending to an in-process server, quiet and under CPU load, to see how far honest arrivals stray.

**Write** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/pace/main.go` (113 lines)

**Bash**: Build the scratch measurement outside the repo and run it twice on a quiet machine

````bash
cd "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/pace" && cat > go.mod <<'EOF'
module pace

go 1.27

require golang.org/x/time v0.5.0
EOF
GOFLAGS=-mod=mod GOPROXY=off go build -o pace . 2>&1 | tail -5; ls -la pace 2>&1 | tail -1; echo '=== quiet, run 1 ==='; ./pace; echo '=== quiet, run 2 ==='; ./pace
````

<details><summary>Result (8 lines)</summary>

````text
-rwxr-xr-x@ 1 user  staff  9075170 Dec  2 12:31 pace
=== quiet, run 1 ===
/sms    800 requests in 7.990 s  average 100.00/s  most in any 1 s: 101  allowance needed: 1.38
/email  800 requests in 7.990 s  average 100.00/s  most in any 1 s: 101  allowance needed: 1.51
=== quiet, run 2 ===
/sms    800 requests in 7.990 s  average 100.00/s  most in any 1 s: 101  allowance needed: 1.29
/email  800 requests in 7.990 s  average 100.00/s  most in any 1 s: 101  allowance needed: 1.32
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f
````

</details>

**Bash**: Run the measurement under four kinds of CPU pressure: busy goroutines, few cores, one core, and external CPU hogs

````bash
cd "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/pace" && { echo '=== 20 spinning goroutines on 10 cores ==='; ./pace -spin 20; echo '=== 2 cores (GOMAXPROCS=2), 4 spinners ==='; GOMAXPROCS=2 ./pace -spin 4; echo '=== 1 core (GOMAXPROCS=1), 2 spinners ==='; GOMAXPROCS=1 ./pace -spin 2; echo '=== 20 external CPU hogs (yes > /dev/null) ==='; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; echo '=== 20 external hogs and 20 spinners together ==='; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace -spin 20; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; } 2>&1 | tee ../pace-under-load.txt
````

<details><summary>Result (14 lines)</summary>

````text
=== 20 spinning goroutines on 10 cores ===
/sms    800 requests in 12.628 s  average 63.27/s  most in any 1 s:  85  allowance needed: 9.96
/email  800 requests in 12.986 s  average 61.53/s  most in any 1 s:  78  allowance needed: 8.09
=== 2 cores (GOMAXPROCS=2), 4 spinners ===
/sms    800 requests in 12.072 s  average 66.18/s  most in any 1 s:  78  allowance needed: 7.58
/email  800 requests in 11.923 s  average 67.01/s  most in any 1 s:  80  allowance needed: 7.98
=== 1 core (GOMAXPROCS=1), 2 spinners ===
/sms    800 requests in 14.704 s  average 54.34/s  most in any 1 s:  63  allowance needed: 5.99
/email  800 requests in 14.607 s  average 54.70/s  most in any 1 s:  63  allowance needed: 5.97
=== 20 external CPU hogs (yes > /dev/null) ===
/sms    800 requests in 7.991 s  average 99.99/s  most in any 1 s: 102  allowance needed: 2.10
/email  800 requests in 7.995 s  average 99.94/s  most in any 1 s: 102  allowance needed: 2.20
Command did not complete within its 180s timeout and was moved to the background (ID: b7vsfdoth). Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/tasks/b7vsfdoth.output. You will be notified when it completes. It is running now: do not start a second copy while it runs. If it is no longer needed, stop it with TaskStop. To check interim output, use Read on that file path.
Session cwd remains ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f; directory changes made by the backgrounded command do not apply to subsequent commands.
````

</details>

The last load condition (external hogs plus busy goroutines together) is taking too long; checking on it and making sure the CPU hogs I started are cleaned up.

**Bash**: List the CPU-hog and measurement processes still running and show the background run's latest output

````bash
echo '--- yes processes (pid ppid etime) ---'; ps -axo pid,ppid,etime,command | awk '$4=="yes" {print}' | head -30; echo '--- pace processes ---'; ps -axo pid,ppid,etime,command | grep -E '[.]/pace' | head; echo '--- tail of background output ---'; tail -5 "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/tasks/b7vsfdoth.output"
````

<details><summary>Result (31 lines)</summary>

````text
--- yes processes (pid ppid etime) ---
27493 27467       02:28 yes
27494 27467       02:28 yes
27495 27467       02:28 yes
27496 27467       02:28 yes
27497 27467       02:28 yes
27498 27467       02:28 yes
27499 27467       02:28 yes
27500 27467       02:28 yes
27501 27467       02:28 yes
27502 27467       02:28 yes
27503 27467       02:28 yes
27504 27467       02:28 yes
27505 27467       02:28 yes
27506 27467       02:28 yes
27507 27467       02:28 yes
27508 27467       02:28 yes
27509 27467       02:28 yes
27510 27467       02:28 yes
27511 27467       02:28 yes
27512 27467       02:28 yes
--- pace processes ---
27466 21509       03:09 /bin/zsh -c source ~/.claude/shell-snapshots/snapshot-zsh-1796199321948-ab2mzi.sh 2>/dev/null || true && \builtin setopt NO_EXTENDED_GLOB NO_BARE_GLOB_QUAL NO_BRACE_CCL NO_MAGIC_EQUAL_SUBST NO_EQUALS 2>/dev/null || true && { \builtin unalias -- 'which'; \builtin unset -f -- 'which'; } >/dev/null 2>&1 || true && { \builtin unalias -- 'unsetenv'; \builtin unset -f -- 'unsetenv'; } >/dev/null 2>&1 || true && eval 'cd "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/pace" && { echo '"'"'=== 20 spinning goroutines on 10 cores ==='"'"'; ./pace -spin 20; echo '"'"'=== 2 cores (GOMAXPROCS=2), 4 spinners ==='"'"'; GOMAXPROCS=2 ./pace -spin 4; echo '"'"'=== 1 core (GOMAXPROCS=1), 2 spinners ==='"'"'; GOMAXPROCS=1 ./pace -spin 2; echo '"'"'=== 20 external CPU hogs (yes > /dev/null) ==='"'"'; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; echo '"'"'=== 20 external hogs and 20 spinners together ==='"'"'; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace -spin 20; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; } 2>&1 | tee ../pace-under-load.txt' < /dev/null && pwd -P >| /tmp/claude-b8d3-cwd
27467 27466       03:09 /bin/zsh -c source ~/.claude/shell-snapshots/snapshot-zsh-1796199321948-ab2mzi.sh 2>/dev/null || true && \builtin setopt NO_EXTENDED_GLOB NO_BARE_GLOB_QUAL NO_BRACE_CCL NO_MAGIC_EQUAL_SUBST NO_EQUALS 2>/dev/null || true && { \builtin unalias -- 'which'; \builtin unset -f -- 'which'; } >/dev/null 2>&1 || true && { \builtin unalias -- 'unsetenv'; \builtin unset -f -- 'unsetenv'; } >/dev/null 2>&1 || true && eval 'cd "/private/tmp/claude-501/
… (cut; 31 lines in total)
````

</details>

**ToolSearch** `select:TaskStop,SendMessage`

**TaskStop** `{"task_id": "b7vsfdoth"}`

<details><summary>Result (1 lines)</summary>

````text
{"message":"Successfully stopped task: b7vsfdoth (cd \"/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/pace\" && { echo '=== 20 spinning goroutines on 10 cores ==='; ./pace -spin 20; echo '=== 2 cores (GOMAXPROCS=2), 4 spinners ==='; GOMAXPROCS=2 ./pace -spin 4; echo '=== 1 core (GOMAXPROCS=1), 2 spinners ==='; GOMAXPROCS=1 ./pace -spin 2; echo '=== 20 external CPU hogs (yes > /dev/null) ==='; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; echo '=== 20 external hogs and 20 spinners together ==='; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace -spin 20; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; } 2>&1 | tee ../pace-under-load.txt)","task_id":"b7vsfdoth","task_type":"local_bash","command":"cd \"/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/pace\" && { echo '=== 20 spinning goroutines on 10 cores ==='; ./pace -spin 20; echo '=== 2 cores (GOMAXPROCS=2), 4 spinners ==='; GOMAXPROCS=2 ./pace -spin 4; echo '=== 1 core (GOMAXPROCS=1), 2 spinners ==='; GOMAXPROCS=1 ./pace -spin 2; echo '=== 20 external CPU hogs (yes > /dev/null) ==='; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; echo '=== 20 external hogs and 20 spinners together ==='; for i in $(seq 1 20); do yes > /dev/null & done; sleep 1; ./pace -spin 20; kill $(jobs -p) 2>/dev/null; wait 2>/dev/null; } 2>&1 | tee ../pace-under-load.txt"}
````

</details>

**Bash**: Stop the twenty CPU-hog processes I started, by their exact process ids, and confirm nothing of the measurement is still running

````bash
sleep 1; kill 27493 27494 27495 27496 27497 27498 27499 27500 27501 27502 27503 27504 27505 27506 27507 27508 27509 27510 27511 27512 2>/dev/null; sleep 1; echo '--- yes processes left ---'; ps -axo pid,ppid,etime,command | awk '$4=="yes" {print}'; echo '--- pace or its shells left ---'; ps -axo pid,ppid,etime,command | grep -E '[.]/pace|pace-under-load' | cut -c1-80; echo '(empty above means all stopped)'
````

<details><summary>Result (6 lines)</summary>

````text
--- yes processes left ---
--- pace or its shells left ---
27632 21509       00:02 /bin/zsh -c source ~/.claude/shell-snapshots
27638 27632       00:00 /bin/zsh -c source ~/.claude/shell-snapshots
27639 27638       00:00 ugrep -G --ignore-files --hidden -I --encoding=UTF-8 --e
(empty above means all stopped)
````

</details>

All CPU hogs are stopped; the hang was my own cleanup line, not the measurement. The numbers are in, so I'm sending the spec-writer the replacement pace check now.

**SendMessage** `{"to": "a056a36a18bea93d5", "summary": "Replace the chaos run's pace check with one bound", "message": "Correction to worker_spec_test.go before it is locked: replace the pace check at the end of `

<details><summary>Result (1 lines)</summary>

````text
{"success":true,"message":"Resuming agent a056a36","resumedAgentId":"a056a36a18bea93d5","pin":{"id":"a056a36a18bea93d5","name":"a056a36a18bea93d5","ref":"bf57b1"}}
````

</details>

The short answer while the spec-writer rewrites the check: **115 and 220 were not derived from anything.** They were 15 and 10 percent of slack that I gave the spec-writer as round numbers, so your objection is right.

What replaces them is one bound that the limiter itself implies, checked over every window at once:

- **The bound:** for any two requests on a channel, the number of requests between them is at most `100 × elapsed seconds + 11`. The 11 is the one token the limiter may keep plus 100 ms of arrival delay.
- **Why it is tighter:** the allowance is a fixed 11 requests, not a percentage, so it shrinks relative to the window. It allows 111 in any second, 511 in any five, and about 101.5 a second averaged over the whole run.
- **What it is checked on:** every request, retries included, by arrival times the test records itself. The ledger only has delivered messages, so it cannot see a retry that skipped the limiter. The same bound is also applied to the ledger and to the provider's own per-second counter.

I measured how much allowance a correctly paced sender needs (a bare 100-per-second limiter against an in-process server that drops and delays like the chaos provider):

| Condition | Average rate | Allowance needed |
|---|---|---|
| Quiet machine | 100.00/s | 1.3 to 1.5 |
| 20 external CPU hogs | 99.99/s | 2.1 to 2.2 |
| Starved in-process (1 to 2 cores, or 20 busy goroutines) | 54 to 66/s | 6.0 to 10.0 |

So 11 sits above every case, including ones so starved the sender cannot reach 100 a second. The test will also log each run's own figures, which is the number to quote to a reviewer.

One slip on my side: my cleanup line for the CPU-hog run did not work in zsh, so 20 `yes` processes ran for about two and a half minutes before I stopped them. They are gone now.

The spec-writer is rewriting only that block. When it finishes I will diff it against the first version, vet it, and re-run red before you lock.

**Bash**: Confirm the saved copy of the unlocked spec file is identical and the file is not in the lock, then delete it so the spec-writer can write the corrected version

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; cmp internal/sender/worker_spec_test.go "$S/worker_spec_test.v1.go" && echo "copy is identical" && grep -c 'worker_spec_test' spec-tests.lock; rm internal/sender/worker_spec_test.go && ls internal/sender/
````

<details><summary>Result (4 lines)</summary>

````text
copy is identical
0
policy_spec_test.go
sender.go
````

</details>

**SendMessage** `{"to": "a056a36a18bea93d5", "summary": "File deleted; write the corrected spec file", "message": "The unlocked file worker_spec_test.go is deleted, so the path is free: write the whole corrected file `

<details><summary>Result (1 lines)</summary>

````text
{"success":true,"message":"Resuming agent a056a36","resumedAgentId":"a056a36a18bea93d5","pin":{"id":"a056a36a18bea93d5","name":"a056a36a18bea93d5","ref":"bf57b1"}}
````

</details>

The spec-writer's first attempt to overwrite its file was refused by the harness (it cannot read, so it may not overwrite an existing file). That is the case its own instructions name, so I deleted the unlocked file — after confirming my saved copy is identical and that it is not in the lock — and it is writing the corrected version now.

Until it finishes, `internal/sender/` holds only the policy spec file and the stubs, so please don't run `make spec-lock` yet. When the file is back I will diff it against the first version to confirm only the pace check changed, vet it, and re-run red.

**Bash**: Check formatting and vet on the rewritten spec file and show its full difference from the first version

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; echo '---GOFMT---'; gofmt -l internal/sender; echo '---VET---'; go vet ./internal/sender/ && go vet -tags integration ./internal/sender/ && echo VET_OK; echo '---DIFF v1 -> v2---'; diff -u "$S/worker_spec_test.v1.go" internal/sender/worker_spec_test.go; echo "diff exit: $?"
````

<details><summary>Result (129 lines)</summary>

````text
---GOFMT---
---VET---
VET_OK
---DIFF v1 -> v2---
--- /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/worker_spec_test.v1.go	2026-12-02 12:30:27
+++ internal/sender/worker_spec_test.go	2026-12-02 12:42:34
@@ -206,6 +206,24 @@
 		}
 	}
 	return n
+}
+
+// specPace measures the pace of one channel by the times of its requests. It sorts times, in
+// place, and returns the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs
+// i <= j: the allowance the times need for
+// (j - i + 1) <= rate × (t_j - t_i).Seconds() + allowance to hold in every window. count and
+// span are the window that needs it: how many requests it has and how long it is.
+func specPace(times []time.Time, rate float64) (needed float64, count int, span time.Duration) {
+	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
+	for i := range times {
+		for j := i; j < len(times); j++ {
+			d := times[j].Sub(times[i])
+			if n := float64(j-i+1) - rate*d.Seconds(); n > needed {
+				needed, count, span = n, j-i+1, d
+			}
+		}
+	}
+	return needed, count, span
 }
 
… (cut; 129 lines in total)
````

</details>

*Progress note:* The rewrite changed three regions and nothing else, and it formats and vets cleanly. I'm having the spec-writer fix the average, which divides n requests by the span between first and last and so reads 100.1 a second for a sender pacing at exactly 100.

**Bash**: Keep a copy of the second version of the unlocked spec file, then delete it so the spec-writer can write the one-line correction

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; cp internal/sender/worker_spec_test.go "$S/worker_spec_test.v2.go" && cmp internal/sender/worker_spec_test.go "$S/worker_spec_test.v2.go" && echo "v2 copy is identical" && rm internal/sender/worker_spec_test.go && ls internal/sender/
````

<details><summary>Result (3 lines)</summary>

````text
v2 copy is identical
policy_spec_test.go
sender.go
````

</details>

**SendMessage** `{"to": "a056a36a18bea93d5", "summary": "One correction to the logged average, file deleted", "message": "One more correction to worker_spec_test.go, in the log line only. The file is deleted again, `

<details><summary>Result (1 lines)</summary>

````text
{"success":true,"message":"Resuming agent a056a36","resumedAgentId":"a056a36a18bea93d5","pin":{"id":"a056a36a18bea93d5","name":"a056a36a18bea93d5","ref":"bf57b1"}}
````

</details>

The new pace check is written and verified as far as it can be without the file's final line: the spec-writer's rewrite changed only the three regions it should (the request recorder, one helper, and the pace block), and it formats and vets cleanly.

One more round is running, for a single line: the logged average counted n requests over the span between the first and last arrival, which would print 100.1 a second for a sender pacing at exactly 100. I asked for it to be the requests after the first, over that span, which is what the bound is about.

Please don't run `make spec-lock` yet: `worker_spec_test.go` is deleted again while the spec-writer rewrites it (it cannot overwrite an existing file). Copies of both earlier versions are in the scratchpad.

When it lands I will diff it against the second version, vet it, re-run red, and give you the full answer to your question with the final numbers in one place.

**Bash**: Check formatting and vet on the third version, show its difference from the second, and list which regions differ from the first

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; echo '---GOFMT---'; gofmt -l internal/sender; echo '---VET---'; go vet ./internal/sender/ && go vet -tags integration ./internal/sender/ && echo VET_OK; echo '---DIFF v2 -> v3---'; diff -u "$S/worker_spec_test.v2.go" internal/sender/worker_spec_test.go; echo "diff exit: $?"; echo '---DIFF v1 -> v3 (regions only)---'; diff "$S/worker_spec_test.v1.go" internal/sender/worker_spec_test.go | grep -E '^[0-9]+(,[0-9]+)?[acd][0-9]+' ; echo '---policy file untouched---'; git status --short; shasum -a 256 internal/sender/policy_spec_test.go
````

<details><summary>Result (33 lines)</summary>

````text
---GOFMT---
---VET---
VET_OK
---DIFF v2 -> v3---
--- /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/worker_spec_test.v2.go	2026-12-02 12:44:01
+++ internal/sender/worker_spec_test.go	2026-12-02 12:46:19
@@ -1027,9 +1027,11 @@
 		if len(requests) > 0 {
 			total = requests[len(requests)-1].Sub(requests[0])
 		}
+		// The average counts the requests after the first: n requests paced at exactly the rate
+		// span (n - 1) / rate seconds.
 		if total > 0 {
-			average = float64(len(requests)) / total.Seconds()
+			average = float64(len(requests)-1) / total.Seconds()
 		}
-		t.Logf("%s: %d requests in %v from the first arrival to the last, %.1f a second on average; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allowance this run needed, is %.2f of %v", channel, len(requests), total, average, needed, allowance)
+		t.Logf("%s: %d requests in %v from the first arrival to the last; the requests after the first come at %.2f a second over that time; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allowance this run needed, is %.2f of %v", channel, len(requests), total, average, needed, allowance)
 	}
 }
diff exit: 1
---DIFF v1 -> v3 (regions only)---
210a211,228
797c815,829
951,953c983,991
955,956c993,1003
958,967c1005,1006
969,970c1008,1012
971a1014,1035
---policy file untouched---
… (cut; 33 lines in total)
````

</details>

**Bash**: Run the spec tests again against the stubs with the third version, count failures and panics, and show how the chaos test fails

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; ls -la internal/sender/; docker ps --format '{{.Names}}' | grep -q work-item-11-docker-b0ce5f-test-db-1 || docker compose --profile test up -d --wait test-db >/dev/null 2>&1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); echo "test-db at $IP"; TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 -v ./internal/sender/ > "$S/red-run-v3.txt" 2>&1; echo "exit $?"; grep -E '^(--- |FAIL|ok|PASS|panic)' "$S/red-run-v3.txt"; echo "top-level failing: $(grep -c -E '^--- FAIL' "$S/red-run-v3.txt")  passing: $(grep -c -E '^--- PASS' "$S/red-run-v3.txt")  subtests failing: $(grep -c -E '^\s+--- FAIL' "$S/red-run-v3.txt")  subtests passing: $(grep -c -E '^\s+--- PASS' "$S/red-run-v3.txt")  panics: $(grep -c -i panic "$S/red-run-v3.txt")"; echo '--- the chaos test fails on ---'; grep -A2 -E '^=== RUN   TestChaosRunWithEveryFailureModeOn' "$S/red-run-v3.txt" | cut -c1-220; make verify-spec 2>&1 | grep -E 'not locked|FAILED|OK$' | tail -4
````

<details><summary>Result (33 lines)</summary>

````text
total 128
drwxr-xr-x@  5 user  staff    160 Dec  2 12:46 .
drwxr-xr-x@ 10 user  staff    320 Dec  2 11:15 ..
-rw-r--r--@  1 user  staff  11692 Dec  2 12:16 policy_spec_test.go
-rw-r--r--@  1 user  staff   9848 Dec  2 11:22 sender.go
-rw-r--r--@  1 user  staff  39683 Dec  2 12:46 worker_spec_test.go
test-db at 192.168.164.2
exit 1
--- FAIL: TestNextGivesTheActionForEachOutcomeAndAttempt (0.00s)
--- FAIL: TestNextWithDefaultPolicyGivesAMessageFiveAttempts (0.00s)
--- FAIL: TestNextDelayStaysWithinItsBoundsOnEachAttempt (0.00s)
--- FAIL: TestNextCeilingNeverPassesCapAndNeverOverflows (0.00s)
--- FAIL: TestNextHonoursRetryAfterAndCapsIt (0.00s)
--- FAIL: TestConcurrentClaimersNeverReceiveTheSameRow (0.05s)
--- FAIL: TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait (0.01s)
--- FAIL: TestReapTakesBackOnlyTheClaimsOlderThanStale (0.01s)
--- FAIL: TestFinalizeWithAStaleAttemptNumberChangesNothing (0.01s)
--- FAIL: TestFinalizeOfTheCurrentClaimWritesTheAction (0.01s)
--- FAIL: TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt (0.01s)
--- FAIL: TestConsentRevokedAfterApprovalEndsAsSkipped (0.03s)
--- FAIL: TestChaosRunWithEveryFailureModeOn (0.06s)
FAIL
FAIL	github.com/bercats/smart-campaign-composer/internal/sender	0.693s
FAIL
top-level failing: 13  passing: 0  subtests failing: 187  subtests passing: 0  panics: 0
--- the chaos test fails on ---
=== RUN   TestChaosRunWithEveryFailureModeOn
    worker_spec_test.go:865: Run returned not implemented while its context was not cancelled, before every message to be final and the campaign to be completed
--- FAIL: TestChaosRunWithEveryFailureModeOn (0.06s)
internal/segment/query_spec_test.go: OK
… (cut; 33 lines in total)
````

</details>

**Bash**: Run the spec file's pace helper, copied verbatim into a scratch program, on synthetic arrival times whose answers are known

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; mkdir -p "$S/pacecheck" && cd "$S/pacecheck" && { cat > go.mod <<'EOF'
module pacecheck

go 1.27
EOF
{ cat <<'EOF'
// Scratch check, not part of the repo: the helper specPace exactly as the spec file has it,
// run on times whose answer is known.
package main

import (
	"fmt"
	"sort"
	"time"
)
… (cut; 60 lines in total)
````

<details><summary>Result (12 lines)</summary>

````text
exactly 100/s, 800 requests                                needed    1.00  (worst window:  470 requests in 4.69s)  passes at allowance 11
100/s after 1 kept token (burst 1)                         needed    1.00  (worst window:  470 requests in 4.69s)  passes at allowance 11
100/s after a burst of 9                                   needed    9.00  (worst window:  478 requests in 4.69s)  passes at allowance 11
100/s after a burst of 12                                  needed   12.00  (worst window:  481 requests in 4.69s)  FAILS at allowance 11
102/s for 8 s                                              needed   16.98  (worst window:  816 requests in 7.990195615s)  FAILS at allowance 11
105/s for 8 s                                              needed   40.95  (worst window:  840 requests in 7.990475751s)  FAILS at allowance 11
115/s for 8 s (the old check let this pass)                needed  120.87  (worst window:  920 requests in 7.991304188s)  FAILS at allowance 11
100/s paced plus 44/s of retries past the limiter          needed  353.00  (worst window: 1152 requests in 7.99s)  FAILS at allowance 11
no pacing: 800 requests in 80 ms                           needed  792.01  (worst window:  800 requests in 79.9ms)  FAILS at allowance 11
one request                                                needed    1.00  (worst window:    1 requests in 0s)  passes at allowance 11
no request                                                 needed    0.00  (worst window:    0 requests in 0s)  passes at allowance 11
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f
````

</details>

**115 and 220 were not derived.** They were 15 and 10 percent of slack that I handed the spec-writer as round numbers. The pace check is now replaced, and yes: it is tighter the longer the window gets.

#### The new check

For any two requests on a channel, the number of requests from one to the other is at most `100 × elapsed seconds + 11`, checked for every pair.

- **The 11:** the one token the limiter may keep, plus 100 ms of arrival delay at 100 a second. It is a fixed number of requests, not a percentage: 111 in any second, 511 in any five, and about 101.4 a second averaged over an 8-second run.
- **What it runs on:** every request, retries included, timed by a recorder the test puts in front of the provider. The ledger only holds deliveries, so it cannot see a retry that skipped the limiter. The same bound is applied to the ledger and to the provider's own per-second counter.
- **What you can quote:** each run logs its request count, its rate, and how much of the 11 it actually needed.

I ran the test's helper, copied verbatim into a scratch program, on synthetic arrival times:

| Arrival pattern over 8 s | Allowance needed | New check | Old check |
|---|---|---|---|
| Exactly 100/s | 1.0 | passes | passes |
| 102/s sustained | 17 | fails | passes |
| 115/s sustained | 121 | fails | passes |
| 100/s plus retries that skip the limiter | 353 | fails | (not run) |
| 100/s after a burst of 9 | 9.0 | passes | passes |
| 100/s after a burst of 12 | 12.0 | fails | passes |

#### Why 11 and not less

A bare 100-per-second limiter against an in-process server that drops and delays like the chaos provider needed:

- 1.3 to 1.5 on a quiet machine
- 2.1 to 2.2 beside 20 CPU hogs
- 6.0 to 10.0 when starved in-process, where it only reached 54 to 66 a second

An allowance of 6 (50 ms) would be stricter, but those starved cases would fail it. I recommend 11, because a locked test that fails on a busy machine costs you an approved fix.

#### What it still cannot show

- **A burst of up to 10** looks the same as arrival delay, as the table shows. I will pin the limiter's burst of exactly 1 in an ordinary unit test at green.
- **The pace code has not run inside the test yet.** It sits behind `Run`, which is a stub, so its first real run is at green.

#### State of the files

- [worker_spec_test.go](internal/sender/worker_spec_test.go) is back. Against the first version it differs only in the recorder, one helper and the pace block. [policy_spec_test.go](internal/sender/policy_spec_test.go) is untouched.
- It formats and vets cleanly, and red holds: 13 of 13 tests and 187 subtests fail on their assertions, no panic.
- The spec-writer wrote the file three times in the same run (the pace change, then a one-line fix to the logged average). It cannot overwrite a file, so I deleted the unlocked file before each rewrite and diffed each version against the one before.

```bash
make spec-lock
```

Will you lock with the allowance at 11, or do you want 6?

## Prompt 4 (02 Dec 09:53 UTC)

Lock with 11

### Claude

**Bash**: Check whether the spec lock already holds the two new test files, and what changed in the lock file

````bash
git status --short; echo '---LOCK---'; cat spec-tests.lock; echo '---VERIFY---'; make verify-spec 2>&1 | tail -12; echo '---LOCK DIFF---'; git diff --stat -- spec-tests.lock; git diff -- spec-tests.lock
````

<details><summary>Result (22 lines)</summary>

````text
?? internal/sender/policy_spec_test.go
?? internal/sender/worker_spec_test.go
---LOCK---
68945f695bb81287434762ad685b1ebe17848cca2ee7e28e532ef2ac3acc0fb2  internal/campaign/audience_spec_test.go
d04ebd77e13571b53d3bc4ac6bedc7598d9d4210fc8d40aee99a9e2806fd2e03  internal/content/content_spec_test.go
2de1878d551da0cc1e2662f03af78b3d82a7e836cfbb922bdbe8e95e6b84d2a4  internal/httpapi/approval_spec_test.go
4aac3f364b32460ea94fbda846d7c7b98b7d9a766ab328177ec849573e4f93cf  internal/llm/rule_spec_test.go
3eb69b1a5b821c50f1cef10654c8d66f13b71ccbc8f326034bfdc034762042d5  internal/segment/fuzz_spec_test.go
5f7e7f88fdef3bd249e569f585202c13023ef61aa0636cb9bc498427140c45db  internal/segment/query_spec_test.go
0fc3e1335fd4b9721d9a3b648fd1725e2034a0bed813157febed30872c728e8e  internal/segment/segment_spec_test.go
---VERIFY---
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/sender/policy_spec_test.go
not locked yet: internal/sender/worker_spec_test.go
---LOCK DIFF---
````

</details>

The allowance is already 11 in the file, so nothing needs rewriting, but I have not run the lock: `spec-tests.lock` still has no line for the two sender files.

I'm leaving that command to you on purpose. `CLAUDE.md` and the Makefile both mark `make spec-lock` as human only, because the lock is your sign-off that you reviewed the tests and saw them red. If I ran it, the record would no longer say that.

```bash
make spec-lock
```

It runs correctly from this worktree as written. Once the lock holds the two files I will check the checksums, commit the two spec files and the lock alone as the red commit, and start the implementation.

Can you run `make spec-lock` now?

## Prompt 5 (02 Dec 09:55 UTC)

*Ran in the terminal:*

````bash
make spec-lock
````

<details><summary>Result</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
not locked yet: internal/sender/policy_spec_test.go
not locked yet: internal/sender/worker_spec_test.go
find cmd internal -name '*_spec_test.go' | sort | xargs -r shasum -a 256 > spec-tests.lock
````

</details>

### Claude

**Plan**

- [ ] Verify the lock and make the red commit
- [ ] Implement policy, claim, finalize and reap
- [ ] Implement Run: send steps, limiter, shutdown
- [ ] Get the spec tests green
- [ ] Add ordinary tests for the gaps
- [ ] Turn the provider's failure mix on
- [ ] Run make test and the 5,000-user campaign
- [ ] Review, update docs, export and merge

**Bash**: Verify the lock now holds the two sender spec files with matching checksums and changed no existing line

````bash
make verify-spec 2>&1 | tail -11; echo '---LOCK DIFF---'; git diff -- spec-tests.lock; echo '---STATUS---'; git status --short; echo '---checksums match the files on disk---'; shasum -a 256 internal/sender/policy_spec_test.go internal/sender/worker_spec_test.go; grep sender spec-tests.lock
````

<details><summary>Result (30 lines)</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
---LOCK DIFF---
diff --git a/spec-tests.lock b/spec-tests.lock
index 86230fb..9a9b5c0 100644
--- a/spec-tests.lock
+++ b/spec-tests.lock
@@ -5,3 +5,5 @@ d04ebd77e13571b53d3bc4ac6bedc7598d9d4210fc8d40aee99a9e2806fd2e03  internal/conte
 3eb69b1a5b821c50f1cef10654c8d66f13b71ccbc8f326034bfdc034762042d5  internal/segment/fuzz_spec_test.go
 5f7e7f88fdef3bd249e569f585202c13023ef61aa0636cb9bc498427140c45db  internal/segment/query_spec_test.go
 0fc3e1335fd4b9721d9a3b648fd1725e2034a0bed813157febed30872c728e8e  internal/segment/segment_spec_test.go
+492239f24c4f0c6b2edd2ade2f45e936e091da34a98838d5d9fd0634c2a45af9  internal/sender/policy_spec_test.go
+d28024ee7e92dfb88e2bbaba336e3ca77c5f96b865273edfded9bdddf50e6b4f  internal/sender/worker_spec_test.go
---STATUS---
 M spec-tests.lock
?? internal/sender/policy_spec_test.go
?? internal/sender/worker_spec_test.go
---checksums match the files on disk---
492239f24c4f0c6b2edd2ade2f45e936e091da34a98838d5d9fd0634c2a45af9  internal/sender/policy_spec_test.go
d28024ee7e92dfb88e2bbaba336e3ca77c5f96b865273edfded9bdddf50e6b4f  internal/sender/worker_spec_test.go
492239f24c4f0c6b2edd2ade2f45e936e091da34a98838d5d9fd0634c2a45af9  internal/sender/policy_spec_test.go
d28024ee7e92dfb88e2bbaba336e3ca77c5f96b865273edfded9bdddf50e6b4f  internal/sender/worker_spec_test.go
````

</details>

The lock holds both files: two lines added, none changed, and the policy file's checksum is the one I recorded before the rewrites. Making the red commit.

**Bash**: Commit the two spec files and the lock alone as the red commit and show what it holds

````bash
git add internal/sender/policy_spec_test.go internal/sender/worker_spec_test.go spec-tests.lock && git commit -q -F - <<'EOF'
test(sender): spec tests (red)

The retry policy, the claim, the fenced finalize, the reaper, consent at
send and the chaos run, written by the spec-writer from the stubs' doc
comments and locked. 13 tests and 187 cases, each failing on its own
assertion against the stubs.

The pace of the chaos run is one bound over every window: between any
two requests of a channel at most 100 a second plus 11, the one kept
token and 100 ms of arrival delay, on every request, on the ledger and
on the provider's own counter.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
… (cut; 16 lines in total)
````

<details><summary>Result (8 lines)</summary>

````text
ecb471b test(sender): spec tests (red)
c2bed30 feat(campaign): completed_at in the campaign
1d9eca5 feat(sender): types and stubs for the worker
a147911 docs: export the mock provider session (work item 10)
 internal/sender/policy_spec_test.go |  264 +++++++++
 internal/sender/worker_spec_test.go | 1037 +++++++++++++++++++++++++++++++++++
 spec-tests.lock                     |    2 +
 3 files changed, 1303 insertions(+)
````

</details>

**Bash**: Add the agreed rate limiter dependency, and read how the email layout can fail and how the campaign package describes itself

````bash
go get golang.org/x/time@latest 2>&1 | tail -3; grep -n 'golang.org/x/time' go.mod; echo '---content.Email---'; sed -n '/^func Email/,/^}/p' internal/content/*.go | head -30; echo '---campaign pkg doc + Counts---'; sed -n 1,3p internal/campaign/campaign.go; grep -n -A12 '^// Counts' internal/campaign/campaign.go | head -30
````

<details><summary>Result (30 lines)</summary>

````text
go: downloading golang.org/x/time v0.16.0
go: upgraded golang.org/x/time v0.5.0 => v0.16.0
37:	golang.org/x/time v0.16.0 // indirect
---content.Email---
func Email(subject, body string) (string, error) {
	var paragraphs [][]string // each paragraph as its lines
	for _, paragraph := range blankLines.Split(strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n")), -1) {
		paragraphs = append(paragraphs, strings.Split(paragraph, "\n"))
	}
	var html strings.Builder
	err := layout.Execute(&html, map[string]any{"Subject": subject, "Paragraphs": paragraphs})
	return html.String(), err
}
---campaign pkg doc + Counts---
// Package campaign owns the campaigns and messages tables and every campaign status change.
package campaign

306:// Counts returns the campaign's message totals as counts[channel][status].
307-func Counts(ctx context.Context, db *pgxpool.Pool, id int64) (map[string]map[string]int, error) {
308-	rows, _ := db.Query(ctx, `SELECT channel, status, count(*) FROM messages WHERE campaign_id = $1 GROUP BY channel, status`, id)
309-	counts := map[string]map[string]int{}
310-	var channel, status string
311-	var n int
312-	_, err := pgx.ForEachRow(rows, []any{&channel, &status, &n}, func() error {
313-		if counts[channel] == nil {
314-			counts[channel] = map[string]int{}
315-		}
316-		counts[channel][status] = n
317-		return nil
318-	})
````

</details>

Red is committed (`ecb471b`). Writing the implementation now: the pure retry policy first, then the queue SQL, then the worker loop.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/policy.go` (89 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/queue.go` (92 lines)

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender.go` (253 lines)

**Bash**: Show the end of the campaign package file, where the completion statement will go

````bash
tail -25 internal/campaign/campaign.go
````

<details><summary>Result (25 lines)</summary>

````text
var n int
	_, err := pgx.ForEachRow(rows, []any{&channel, &status, &n}, func() error {
		if counts[channel] == nil {
			counts[channel] = map[string]int{}
		}
		counts[channel][status] = n
		return nil
	})
	return counts, err
}

// execer is what a pool and a transaction share.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// transition runs one conditional UPDATE (WHERE status = expected), so the database decides a race.
// It returns ErrConflict when no row matched: the campaign is missing or in another status.
func transition(ctx context.Context, db execer, sql string, args ...any) error {
	tag, err := db.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrConflict
	}
	return err
}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
	return counts, err
}

// execer is what a pool and a transaction share.
````

With:

````text
	return counts, err
}

// Complete moves every sending campaign that has no open message left (pending, sending or
// retry) to completed and sets completed_at, with one conditional UPDATE. The worker calls it
// about once a second. It is not part of ending a message: two attempts that end the last two
// messages at the same moment do not see each other's write, and neither would complete the
// campaign.
func Complete(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		UPDATE campaigns c SET status = 'completed', completed_at = now(), updated_at = now()
		WHERE c.status = 'sending'
… (cut; 17 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/campaign/campaign.go`

<details><summary>Change</summary>

Replaced:

````text
// Package campaign owns the campaigns and messages tables and every campaign status change.
````

With:

````text
// Package campaign owns the campaigns table and every campaign status change. It inserts a
// campaign's messages at approval and reads them; from then on the worker, internal/sender,
// is what changes them.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/migrations/00001_init.sql`

<details><summary>Change</summary>

Replaced:

````text
-- The dashboard counts by (campaign, channel, status).
````

With:

````text
-- The reaper looks for stale claims every second: only the rows an attempt has now.
CREATE INDEX messages_sending ON messages (locked_at) WHERE status = 'sending';
-- The dashboard counts by (campaign, channel, status).
````

</details>

**Bash**: Tidy the module file, build and vet everything, and run the retry policy spec tests

````bash
go mod tidy 2>&1 | tail -3; grep -n 'golang.org/x/time' go.mod; gofmt -l cmd internal; go build ./... && go vet ./... && go vet -tags integration ./... && echo BUILD_VET_OK; echo '---UNIT (policy spec)---'; go test -count=1 ./internal/sender/ 2>&1 | tail -15
````

<details><summary>Result (4 lines)</summary>

````text
9:	golang.org/x/time v0.16.0
BUILD_VET_OK
---UNIT (policy spec)---
ok  	github.com/bercats/smart-campaign-composer/internal/sender	0.547s
````

</details>

**Bash**: Run all the worker spec tests, unit and integration, against the implementation and show failures and the logged pace figures

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; docker ps --format '{{.Names}}' | grep -q work-item-11-docker-b0ce5f-test-db-1 || docker compose --profile test up -d --wait test-db >/dev/null 2>&1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 -v ./internal/sender/ > "$S/green-run-1.txt" 2>&1; echo "exit $?"; grep -E '^(--- |FAIL|ok|PASS|panic)' "$S/green-run-1.txt"; echo "subtests failing: $(grep -c -E '^\s+--- FAIL' "$S/green-run-1.txt")  passing: $(grep -c -E '^\s+--- PASS' "$S/green-run-1.txt")"; echo '--- failure lines and the pace log ---'; grep -E '_spec_test.go:[0-9]+:' "$S/green-run-1.txt" | cut -c1-420 | head -30
````

<details><summary>Result (20 lines)</summary>

````text
exit 0
--- PASS: TestNextGivesTheActionForEachOutcomeAndAttempt (0.00s)
--- PASS: TestNextWithDefaultPolicyGivesAMessageFiveAttempts (0.00s)
--- PASS: TestNextDelayStaysWithinItsBoundsOnEachAttempt (0.00s)
--- PASS: TestNextCeilingNeverPassesCapAndNeverOverflows (0.00s)
--- PASS: TestNextHonoursRetryAfterAndCapsIt (0.00s)
--- PASS: TestConcurrentClaimersNeverReceiveTheSameRow (0.08s)
--- PASS: TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait (0.02s)
--- PASS: TestReapTakesBackOnlyTheClaimsOlderThanStale (0.02s)
--- PASS: TestFinalizeWithAStaleAttemptNumberChangesNothing (0.02s)
--- PASS: TestFinalizeOfTheCurrentClaimWritesTheAction (0.01s)
--- PASS: TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt (0.03s)
--- PASS: TestConsentRevokedAfterApprovalEndsAsSkipped (0.06s)
--- PASS: TestChaosRunWithEveryFailureModeOn (9.04s)
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/sender	9.724s
subtests failing: 0  passing: 194
--- failure lines and the pace log ---
    worker_spec_test.go:1035: sms: 751 requests in 8.285526875s from the first arrival to the last; the requests after the first come at 90.52 a second over that time; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allowance this run needed, is 1.51 of 11
    worker_spec_test.go:1035: email: 624 requests in 6.827565458s from the first arrival to the last; the requests after the first come at 91.25 a second over that time; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allowance this run needed, is 1.27 of 11
````

</details>

All 13 spec tests pass on the first run of the implementation, the chaos run in 9 seconds, and the pace check needed 1.5 of its 11. Running the whole suite before the green commit.

**Bash**: Run the whole Go suite with integration tests, confirm the locked spec files are unchanged since the red commit, and show what is uncommitted

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 ./... > "$S/green-suite-1.txt" 2>&1; echo "exit $?"; cat "$S/green-suite-1.txt" | tail -16; make verify-spec 2>&1 | grep -c ': OK'; git diff ecb471b --stat -- internal/sender/policy_spec_test.go internal/sender/worker_spec_test.go spec-tests.lock | tail -1; echo "(empty line above = spec files and lock unchanged since red)"; git status --short
````

<details><summary>Result (24 lines)</summary>

````text
exit 0
?   	github.com/bercats/smart-campaign-composer/cmd/api	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.445s
?   	github.com/bercats/smart-campaign-composer/cmd/mockprovider	[no test files]
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.885s
?   	github.com/bercats/smart-campaign-composer/cmd/worker	[no test files]
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.841s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.385s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.449s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.492s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.538s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.916s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.508s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	9.631s
?   	github.com/bercats/smart-campaign-composer/migrations	[no test files]
9
(empty line above = spec files and lock unchanged since red)
 M go.mod
 M go.sum
 M internal/campaign/campaign.go
 M internal/sender/sender.go
 M migrations/00001_init.sql
?? internal/sender/policy.go
?? internal/sender/queue.go
````

</details>

**Bash**: Commit the implementation as the green commit

````bash
git add go.mod go.sum internal/campaign/campaign.go internal/sender/sender.go internal/sender/policy.go internal/sender/queue.go migrations/00001_init.sql && git commit -q -F - <<'EOF'
feat(sender): the worker (green)

The retry policy is a pure function. Claim takes a batch with SKIP
LOCKED in one statement, Finalize is fenced by the status and the
attempt number, and Reap gives stale claims back. Run claims and sends
on both channels: it reads the recipient and the content at send,
skips without consent, fails a text that is too long for the name,
waits on the channel's limiter in the channel's one goroutine, and
makes one request under the message id as the idempotency key, with
the client's own resend switched off. Every second it reaps and
completes the campaigns that have no open message left. On a cancel
it finishes what it claimed.

The locked spec tests are untouched and pass: 13 tests, 194 cases. The
… (cut; 24 lines in total)
````

<details><summary>Result (5 lines)</summary>

````text
4107feb feat(sender): the worker (green)
ecb471b test(sender): spec tests (red)
c2bed30 feat(campaign): completed_at in the campaign
1d9eca5 feat(sender): types and stubs for the worker
a147911 docs: export the mock provider session (work item 10)
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go` (302 lines)

Green is committed (`4107feb`). Now running the ordinary tests I wrote for what the spec leaves out: too-long text, the request body, shutdown, a dropped connection, and the limiter's burst.

**Bash**: Find the places where the test helper needs the database pool passed in

````bash
grep -n 'drained(t, w)\|func drained\|w.pool' internal/sender/sender_test.go
````

<details><summary>Result (6 lines)</summary>

````text
29:func drained(t *testing.T, w *specWorker) {
32:		open := specValue[int64](t, w.pool, `SELECT count(*) FROM messages WHERE status IN ('pending', 'sending', 'retry')`)
117:	drained(t, w)
150:	drained(t, w)
200:	drained(t, w)
246:	drained(t, w)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go`

<details><summary>Change</summary>

Replaced:

````text
func drained(t *testing.T, w *specWorker) {
	t.Helper()
	specWait(t, w, 30*time.Second, "every message to be final", func() (bool, string) {
		open := specValue[int64](t, w.pool, `SELECT
````

With:

````text
func drained(t *testing.T, pool *pgxpool.Pool, w *specWorker) {
	t.Helper()
	specWait(t, w, 30*time.Second, "every message to be final", func() (bool, string) {
		open := specValue[int64](t, pool, `SELECT
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go`

<details><summary>Change</summary>

Replaced:

````text
	drained(t, w)
````

With:

````text
	drained(t, pool, w)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go`

<details><summary>Change</summary>

Replaced:

````text
	"time"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
````

With:

````text
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
````

</details>

**Bash**: Format, vet and run the eight ordinary worker tests

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; gofmt -l internal/sender; go vet -tags integration ./internal/sender/ || exit 1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 -v -run 'TestClaimTakes|TestCompleteNeeds|TestRunRefuses|TestATextTooLong|TestTheRequestIs|TestADropped|TestAnIdle|TestACancel' ./internal/sender/ > "$S/ordinary-run-1.txt" 2>&1; echo "exit $?"; grep -E '^(--- |FAIL|ok|PASS|panic)|_test.go:[0-9]+:' "$S/ordinary-run-1.txt" | cut -c1-400
````

<details><summary>Result (11 lines)</summary>

````text
exit 0
--- PASS: TestClaimTakesTheRowsDueLongestFirst (0.05s)
--- PASS: TestCompleteNeedsEveryMessageFinal (0.01s)
--- PASS: TestRunRefusesAnEmptyProviderURL (0.01s)
--- PASS: TestATextTooLongForTheRecipientFails (0.04s)
--- PASS: TestTheRequestIsTheRenderedCopyUnderTheMessageID (0.03s)
--- PASS: TestADroppedConnectionIsOneRequestOfTheAttempt (1.16s)
--- PASS: TestAnIdleChannelDoesNotSendABurst (0.86s)
--- PASS: TestACancelFinishesWhatWasClaimedAndLeavesTheRest (0.85s)
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/sender	3.632s
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/queue.go`

<details><summary>Change</summary>

Replaced:

````text
	tag, err := db.Exec(ctx, `
		UPDATE messages SET status = 'retry', locked_at = NULL, next_attempt_at = now()
		WHERE status = 'sending' AND locked_at < now() - $1::interval`, stale)
````

With:

````text
	// next_attempt_at stays: it was due when the row was claimed, so the row is due now, and
	// ahead of the rows that became due after it.
	tag, err := db.Exec(ctx, `
		UPDATE messages SET status = 'retry', locked_at = NULL
		WHERE status = 'sending' AND locked_at < now() - $1::interval`, stale)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go`

<details><summary>Change</summary>

Replaced:

````text
// arrivals is a provider that answers 200 and keeps the time of every request.
````

With:

````text
func TestARequestOverTheTimeoutIsAnAttemptWithoutAnAnswer(t *testing.T) {
	pool := db.Open(t)
	var mu sync.Mutex
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		mu.Lock()
		requests++
		first := requests == 1
		mu.Unlock()
		if first {
			time.Sleep(500 * time.Millisecond)
… (cut; 59 lines in total)
````

</details>

**Bash**: Run every sender test, spec and ordinary, after removing a redundant column write in the reaper and adding two tests

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; gofmt -l internal/sender; go vet -tags integration ./internal/sender/ || exit 1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 -v ./internal/sender/ > "$S/sender-all-1.txt" 2>&1; echo "exit $?"; grep -E '^(--- |FAIL|ok|PASS|panic)' "$S/sender-all-1.txt" | cut -c1-200; grep -E '_test.go:[0-9]+:' "$S/sender-all-1.txt" | grep -v 'requests in' | cut -c1-300 | head
````

<details><summary>Result (26 lines)</summary>

````text
exit 0
--- PASS: TestNextGivesTheActionForEachOutcomeAndAttempt (0.00s)
--- PASS: TestNextWithDefaultPolicyGivesAMessageFiveAttempts (0.00s)
--- PASS: TestNextDelayStaysWithinItsBoundsOnEachAttempt (0.00s)
--- PASS: TestNextCeilingNeverPassesCapAndNeverOverflows (0.00s)
--- PASS: TestNextHonoursRetryAfterAndCapsIt (0.00s)
--- PASS: TestClaimTakesTheRowsDueLongestFirst (0.05s)
--- PASS: TestCompleteNeedsEveryMessageFinal (0.01s)
--- PASS: TestRunRefusesAnEmptyProviderURL (0.01s)
--- PASS: TestATextTooLongForTheRecipientFails (0.03s)
--- PASS: TestTheRequestIsTheRenderedCopyUnderTheMessageID (0.03s)
--- PASS: TestADroppedConnectionIsOneRequestOfTheAttempt (1.15s)
--- PASS: TestARequestOverTheTimeoutIsAnAttemptWithoutAnAnswer (0.53s)
--- PASS: TestRunTakesBackAStaleClaimAndSendsIt (1.09s)
--- PASS: TestAnIdleChannelDoesNotSendABurst (0.86s)
--- PASS: TestACancelFinishesWhatWasClaimedAndLeavesTheRest (0.85s)
--- PASS: TestConcurrentClaimersNeverReceiveTheSameRow (0.07s)
--- PASS: TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait (0.02s)
--- PASS: TestReapTakesBackOnlyTheClaimsOlderThanStale (0.01s)
--- PASS: TestFinalizeWithAStaleAttemptNumberChangesNothing (0.02s)
--- PASS: TestFinalizeOfTheCurrentClaimWritesTheAction (0.02s)
--- PASS: TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt (0.03s)
--- PASS: TestConsentRevokedAfterApprovalEndsAsSkipped (0.06s)
--- PASS: TestChaosRunWithEveryFailureModeOn (9.06s)
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/sender	14.351s
````

</details>

*Progress note:* All 23 sender tests pass, so I'm deliberately breaking each guard in a scratch copy to check which test catches it, plus adding a test for reading `Retry-After`.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go`

<details><summary>Change</summary>

Replaced:

````text
// The limiter keeps one token. A channel that was idle for a while must not send the
````

With:

````text
func TestRetryAfterIsReadFromTheAnswer(t *testing.T) {
	pool := db.Open(t)
	var mu sync.Mutex
	var at []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		mu.Lock()
		at = append(at, time.Now())
		first := len(at) == 1
		mu.Unlock()
		if first {
			w.Header().Set("Retry-After", "1")
… (cut; 34 lines in total)
````

</details>

**Write** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/mutate.py` (96 lines)

**Bash**: Vet and run the new Retry-After test once

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; gofmt -l internal/sender; go vet -tags integration ./internal/sender/ || exit 1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 -v -run 'TestRetryAfterIsRead' ./internal/sender/ 2>&1 | grep -E '^(--- |FAIL|ok|PASS)|_test.go' | cut -c1-200
````

<details><summary>Result (3 lines)</summary>

````text
--- PASS: TestRetryAfterIsReadFromTheAnswer (1.10s)
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/sender	1.657s
````

</details>

**Bash**: Break 32 guards of the worker one at a time in a scratch copy and record which tests catch each

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" python3 "$S/mutate.py" "$PWD" "$S/mut" > "$S/mutations.txt" 2>&1; echo "exit $?"; tail -3 "$S/mutations.txt"
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: b1hdxmwsi. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/tasks/b1hdxmwsi.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Read the provider's settings test, whose empty-environment case changes with the new defaults

````bash
grep -n -B3 -A40 'func TestFromEnv' internal/mockprovider/mockprovider_test.go | head -90
````

<details><summary>Result (35 lines)</summary>

````text
377-	}
378-}
379-
380:func TestFromEnv(t *testing.T) {
381-	env := func(vars map[string]string) func(string) string {
382-		return func(name string) string { return vars[name] }
383-	}
384-
385-	if got, err := FromEnv(env(nil)); err != nil || got != (Config{Latency: 2 * time.Second}) {
386-		t.Errorf("empty environment: got %+v, %v, want no failures and a latency of 2s", got, err)
387-	}
388-
389-	got, err := FromEnv(env(map[string]string{
390-		"MOCK_SEED": "42", "MOCK_THROTTLE_RATE": "0.05", "MOCK_ERROR_BEFORE_RATE": "0.03", "MOCK_ERROR_AFTER_RATE": "0.01",
391-		"MOCK_DROP_RATE": "0.01", "MOCK_SLOW_RATE": "0.05", "MOCK_LATENCY": "300ms", "MOCK_INVALID_RATE": "0.005",
392-	}))
393-	want := Config{Seed: 42, Throttle: 0.05, ErrorBefore: 0.03, ErrorAfter: 0.01, Drop: 0.01, Slow: 0.05, Latency: 300 * time.Millisecond, Invalid: 0.005}
394-	if err != nil || got != want {
395-		t.Errorf("full environment: got %+v, %v, want %+v", got, err, want)
396-	}
397-
398-	for name, vars := range map[string]map[string]string{
399-		"a rate above 1":           {"MOCK_THROTTLE_RATE": "1.5"},
400-		"a negative rate":          {"MOCK_INVALID_RATE": "-0.1"},
401-		"a rate that is no number": {"MOCK_DROP_RATE": "often"},
402-		"a rate of NaN":            {"MOCK_SLOW_RATE": "NaN"},
403-		"rates that add up over 1": {"MOCK_THROTTLE_RATE": "0.6", "MOCK_ERROR_BEFORE_RATE": "0.6"},
404-		"a seed with a fraction":   {"MOCK_SEED": "1.5"},
405-		"a latency without a unit": {"MOCK_LATENCY": "300"},
406-	} {
… (cut; 35 lines in total)
````

</details>

**Bash**: Print the provider's settings function and every mention of its defaults

````bash
python3 - <<'EOF'
import re
p='internal/mockprovider/mockprovider.go'
s=open(p).read()
i=s.index('// FromEnv reads the Config')
j=s.index('// Delivery is one message the provider delivered')
print(s[i:j])
EOF
grep -n 'FromEnv\|MOCK_\|default' internal/mockprovider/mockprovider.go | head -30
````

<details><summary>Result (53 lines)</summary>

````text
// FromEnv reads the Config from MOCK_SEED, MOCK_THROTTLE_RATE, MOCK_ERROR_BEFORE_RATE,
// MOCK_ERROR_AFTER_RATE, MOCK_DROP_RATE, MOCK_SLOW_RATE, MOCK_LATENCY (a Go duration, 2s when
// empty) and MOCK_INVALID_RATE. An empty rate is 0. A value that does not parse, a rate
// outside 0 to 1 and failure rates that add up to more than 1 are errors.
func FromEnv(getenv func(string) string) (Config, error) {
	var errs []error
	rate := func(name string) float64 {
		v, err := strconv.ParseFloat(cmp.Or(getenv(name), "0"), 64)
		if err != nil || !(v >= 0 && v <= 1) { // written so that NaN, which parses, is refused too
			errs = append(errs, fmt.Errorf("%s is %q: it must be a number from 0 to 1", name, getenv(name)))
		}
		return v
	}
	c := Config{
		Throttle:    rate("MOCK_THROTTLE_RATE"),
		ErrorBefore: rate("MOCK_ERROR_BEFORE_RATE"),
		ErrorAfter:  rate("MOCK_ERROR_AFTER_RATE"),
		Drop:        rate("MOCK_DROP_RATE"),
		Slow:        rate("MOCK_SLOW_RATE"),
		Invalid:     rate("MOCK_INVALID_RATE"),
	}
	if sum := c.Throttle + c.ErrorBefore + c.ErrorAfter + c.Drop + c.Slow; sum > 1 {
		errs = append(errs, fmt.Errorf("the failure rates add up to %g: at most 1", sum))
	}
	var err error
	if c.Seed, err = strconv.ParseInt(cmp.Or(getenv("MOCK_SEED"), "0"), 10, 64); err != nil {
		errs = append(errs, fmt.Errorf("MOCK_SEED is %q: it must be a whole number", getenv("MOCK_SEED")))
	}
	if c.Latency, err = time.ParseDuration(cmp.Or(getenv("MOCK_LATENCY"), "2s")); err != nil || c.Latency < 0 {
		errs = append(errs, fmt.Errorf("MOCK_LATENCY is %q: it must be a duration such as 500ms or 2s", getenv("MOCK_LATENCY")))
… (cut; 53 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
// FromEnv reads the Config from MOCK_SEED, MOCK_THROTTLE_RATE, MOCK_ERROR_BEFORE_RATE,
// MOCK_ERROR_AFTER_RATE, MOCK_DROP_RATE, MOCK_SLOW_RATE, MOCK_LATENCY (a Go duration, 2s when
// empty) and MOCK_INVALID_RATE. An empty rate is 0. A value that does not parse, a rate
// outside 0 to 1 and failure rates that add up to more than 1 are errors.
func FromEnv(getenv func(string) string) (Config, error) {
	var errs []error
	rate := func(name string) float64 {
		v, err := strconv.ParseFloat(cmp.Or(getenv(name), "0"), 64)
		if err != nil || !(v >= 0 && v <= 1) { // written so that NaN, which parses, is refused too
			errs = append(errs, fmt.Errorf("%s is %q: it must be a number from 0 to 1", name, getenv(name)))
		}
		return v
… (cut; 21 lines in total)
````

With:

````text
// FromEnv reads the Config from MOCK_SEED, MOCK_THROTTLE_RATE, MOCK_ERROR_BEFORE_RATE,
// MOCK_ERROR_AFTER_RATE, MOCK_DROP_RATE, MOCK_SLOW_RATE, MOCK_LATENCY (a Go duration) and
// MOCK_INVALID_RATE. An empty variable means its default, and the defaults are a realistic
// mix: the provider fails about one request in seven, as the values below say. A rate of 0
// switches that failure off. A value that does not parse, a rate outside 0 to 1 and failure
// rates that add up to more than 1 are errors.
func FromEnv(getenv func(string) string) (Config, error) {
	var errs []error
	rate := func(name, byDefault string) float64 {
		v, err := strconv.ParseFloat(cmp.Or(getenv(name), byDefault), 64)
		if err != nil || !(v >= 0 && v <= 1) { // written so that NaN, which parses, is refused too
			errs =
… (cut; 23 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
	if c.Seed, err = strconv.ParseInt(cmp.Or(getenv("MOCK_SEED"), "0"), 10, 64); err != nil {
````

With:

````text
	if c.Seed, err = strconv.ParseInt(cmp.Or(getenv("MOCK_SEED"), "1"), 10, 64); err != nil {
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/mockprovider/mockprovider_test.go`

<details><summary>Change</summary>

Replaced:

````text
	if got, err := FromEnv(env(nil)); err != nil || got != (Config{Latency: 2 * time.Second}) {
		t.Errorf("empty environment: got %+v, %v, want no failures and a latency of 2s", got, err)
	}

	got, err := FromEnv(env(map[string]string{
````

With:

````text
	mix := Config{Seed: 1, Throttle: 0.05, ErrorBefore: 0.03, ErrorAfter: 0.01, Drop: 0.01, Slow: 0.05, Latency: 2 * time.Second, Invalid: 0.01}
	if got, err := FromEnv(env(nil)); err != nil || got != mix {
		t.Errorf("empty environment: got %+v, %v, want the default mix %+v", got, err, mix)
	}
	off := map[string]string{
		"MOCK_THROTTLE_RATE": "0", "MOCK_ERROR_BEFORE_RATE": "0", "MOCK_ERROR_AFTER_RATE": "0",
		"MOCK_DROP_RATE": "0", "MOCK_SLOW_RATE": "0", "MOCK_INVALID_RATE": "0",
	}
	if got, err := FromEnv(env(off)); err != nil || got != (Config{Seed: 1, Latency: 2 * time.Second}) {
		t.Errorf("every rate set to 0: got %+v, %v, want no failures", got, err)
	}

… (cut; 13 lines in total)
````

</details>

**Bash**: Run the provider's unit tests with the new defaults and check its documentation for stale statements

````bash
go test -count=1 ./internal/mockprovider/ 2>&1 | tail -5; go doc ./internal/mockprovider FromEnv | head -12; echo '---package comment mentions of default---'; sed -n 1,36p internal/mockprovider/mockprovider.go | grep -n -i 'default\|0 by\|off'
````

<details><summary>Result (13 lines)</summary>

````text
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.990s
package mockprovider // import "github.com/bercats/smart-campaign-composer/internal/mockprovider"

func FromEnv(getenv func(string) string) (Config, error)
    FromEnv reads the Config from MOCK_SEED, MOCK_THROTTLE_RATE,
    MOCK_ERROR_BEFORE_RATE, MOCK_ERROR_AFTER_RATE, MOCK_DROP_RATE,
    MOCK_SLOW_RATE, MOCK_LATENCY (a Go duration) and MOCK_INVALID_RATE.
    An empty variable means its default, and the defaults are a realistic mix:
    the provider fails about one request in seven, as the values below say.
    A rate of 0 switches that failure off. A value that does not parse, a rate
    outside 0 to 1 and failure rates that add up to more than 1 are errors.

---package comment mentions of default---
````

</details>

Mutation run is still going in the background (it holds the test database). Meanwhile I'm turning the provider's failure mix on by default and updating the three places the plan names.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/mockprovider/mockprovider.go`

<details><summary>Change</summary>

Replaced:

````text
// MOCK_INVALID_RATE. An empty variable means its default, and the defaults are a realistic
// mix: the provider fails about one request in seven, as the values below say. A rate of 0
// switches that failure off. A value that does not parse, a rate outside 0 to 1 and failure
// rates that add up to more than 1 are errors.
````

With:

````text
// MOCK_INVALID_RATE. An empty variable means its default, and the defaults are the realistic
// mix of .env.example: about one request in ten fails, one in twenty is slow by 2s, and one
// recipient in a hundred is refused. A rate of 0 switches that failure off. A value that does
// not parse, a rate outside 0 to 1 and failure rates that add up to more than 1 are errors.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/.env.example`

<details><summary>Change</summary>

Replaced:

````text
# How the mock provider fails. Each rate is the share of requests, from 0 to 1, that get that
# failure, and the five failure rates together are at most 1. All are 0 by default: the
# provider then refuses only what is over its limit of 100 requests a second per channel.
# The values below are a realistic mix. The same seed fails the same attempts of the same
# messages in every run. What happened is at GET /stats:
#   docker compose exec mockprovider wget -qO- http://localhost:8082/stats
# MOCK_SEED=1
````

With:

````text
# How the mock provider fails. Each rate is the share of requests, from 0 to 1, that get that
# failure, and the five failure rates together are at most 1. The values below are the
# defaults, a realistic mix: about one request in ten fails, and the worker retries it. Set a
# rate to 0 to switch that failure off; with all of them at 0 the provider refuses only what
# is over its limit of 100 requests a second per channel. The same seed fails the same
# attempts of the same messages in every run. What happened is at GET /stats:
#   docker compose exec mockprovider wget -qO- http://localhost:8082/stats
# MOCK_SEED=1
````

</details>

**Bash**: Find the remaining places that describe the provider's defaults and the worker's status

````bash
grep -n -i 'MOCK_\|How often the provider fails\|Empty means' compose.yaml | head; echo '---CLAUDE.md status---'; sed -n 10,12p CLAUDE.md; echo '---README mentions---'; grep -n -i 'mock\|fail\|retry\|worker\|skeleton' README.md | head -20
````

<details><summary>Result (17 lines)</summary>

````text
41:      # Empty means the default: see .env.example.
65:      # How often the provider fails. Empty means the default: see .env.example.
66:      MOCK_SEED: ${MOCK_SEED:-}
67:      MOCK_THROTTLE_RATE: ${MOCK_THROTTLE_RATE:-}
68:      MOCK_ERROR_BEFORE_RATE: ${MOCK_ERROR_BEFORE_RATE:-}
69:      MOCK_ERROR_AFTER_RATE: ${MOCK_ERROR_AFTER_RATE:-}
70:      MOCK_DROP_RATE: ${MOCK_DROP_RATE:-}
71:      MOCK_SLOW_RATE: ${MOCK_SLOW_RATE:-}
72:      MOCK_LATENCY: ${MOCK_LATENCY:-}
73:      MOCK_INVALID_RATE: ${MOCK_INVALID_RATE:-}
---CLAUDE.md status---
**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/evals.md` (item 8). Approval is idempotent and queues the rule's audience, with `skipped` rows where consent is missing, and a campaign can be cancelled before it (item 9). The mock provider keeps a ledger and can fail in six ways, by rates from env that are all 0 until the worker can survive them (item 10). The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11. The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the same change.

## Commands
---README mentions---
3:A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves, a worker sends through a queue to a mock provider, and a dashboard shows delivery live.
5:**Status: walking skeleton.** Every component runs and talks to the next, on fake logic: the audience is every seeded user and the copy is canned. The work order is in [docs/PLAN.md](docs/PLAN.md), the reasons are in [DECISIONS.md](DECISIONS.md).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The mock provider keeps a ledger and can fail in six ways, by rates from env that are all 0 until the worker can survive them (item 10). The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11.
````

With:

````text
The mock provider keeps a ledger and fails in six ways, by rates from env whose defaults are a realistic mix (items 10 and 11). The worker claims batches with `SKIP LOCKED`, retries by outcome under the message id as the idempotency key, checks consent and length again at send, paces each channel at 100 a second, takes back stale claims and completes the campaign (item 11). The email layout is a placeholder until item 15.
````

</details>

**Bash**: Show the contract rows that item 11 applies, the plan's status table and the deferred list

````bash
sed -n 446,470p docs/API.md | grep -n '11 |' ; echo '---PLAN status table---'; sed -n 18,41p docs/PLAN.md; echo '---Deferred section---'; sed -n '/^## Deferred and out of scope/,$p' docs/PLAN.md | head -40
````

<details><summary>Result (63 lines)</summary>

````text
10:| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at` | `completed_at` | 11 |
14:| Sending | The worker renders each message for its recipient and sends the email as that HTML. It does not assert the length again | A message that is too long for its recipient fails as `too_long` | 11 |
17:| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
---PLAN status table---
## Overview

| # | Item | TDD | Size | Status |
|---|---|---|---|---|
| 1 | Walking skeleton | no | L | done |
| 2 | Schema, migrations, seed | no | M | done |
| 3 | API contract and design brief | no | M | done |
| 4 | Verification rails: spec-test lock, hook, CI | no | S | done |
| 5 | Segment rule and audience | yes | M | done |
| 6 | LLM layer and validation loop | yes | L | done |
| 7 | Content: validator, generation, editing | yes | L | done |
| 8 | Evals and model defaults | no | M | done |
| 9 | Approval and materialization | yes | M | done |
| 10 | Mock provider | no | M | done |
| 11 | Worker | yes | L | todo |
| 12 | Dashboard stream, metrics, health | no | S | todo |
| 13 | Design handoff review | no | S | done |
| 14 | Frontend: foundation, brief, audience | no | M | todo |
| 15 | Frontend: content screen and email layout | no | L | todo |
| 16 | Frontend: approval, dashboard, states | no | M | todo |
| | **Cut line: core complete** | | | |
| 17 | Scheduled sending (optional) | no | S | todo |
| 18 | Submission (mandatory) | no | M | todo |

---Deferred section---
## Deferred and out of scope
… (cut; 63 lines in total)
````

</details>

**Bash**: Locate the contract's table rows that this item applies

````bash
grep -n 'Skeleton today\|^| Campaign |\|^| | | `delivery`\|^| Sending |\|^| Schema |' docs/API.md
````

<details><summary>Result (5 lines)</summary>

````text
453:| Area | Skeleton today | Contract | Applied by |
455:| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at` | `completed_at` | 11 |
456:| | | `delivery` | 12 |
459:| Sending | The worker renders each message for its recipient and sends the email as that HTML. It does not assert the length again | A message that is too long for its recipient fails as `too_long` | 11 |
462:| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at` | `completed_at` | 11 |
| | | `delivery` | 12 |
````

With:

````text
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at`, `completed_at` | `delivery` | 12 |
````

</details>

**Bash**: Print the two contract table rows that are now applied, before removing them

````bash
python3 - <<'EOF'
p='docs/API.md'
lines=open(p).read().split('\n')
for i,l in enumerate(lines):
    if l.startswith('| Sending |') or l.startswith('| Schema |'):
        print(i+1, l[:90])
EOF
````

<details><summary>Result (2 lines)</summary>

````text
458 | Sending | The worker renders each message for its recipient and sends the email as that 
461 | Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| Sending | The worker renders each message for its recipient and sends the email as that HTML. It does not assert the length again | A message that is too long for its recipient fails as `too_long` | 11 |
````

With:

````text

````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
````

With:

````text

````

</details>

**Bash**: Show the contract table after the edit and the mutation run's results so far

````bash
sed -n 449,462p docs/API.md; echo '---mutation progress so far---'; cat "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad/mutations.txt"
````

<details><summary>Result (18 lines)</summary>

````text
## Differences from the skeleton

The skeleton (item 1) predates this contract. Each difference is applied by the item that owns the endpoint.

| Area | Skeleton today | Contract | Applied by |
|---|---|---|---|
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at`, `completed_at` | `delivery` | 12 |
| List | Summaries, newest 50, without `delivery` | The delivery totals | 12 |
| Email preview | A placeholder layout | The layout of the design handoff | 15 |
| Events | `{status, counts}`; never closes | `{status, completed_at, delivery}`; closes after sending | 12 |
| Health | `{status, llm, scenarios}`, always 200 | 503 without the database | 12 |
| `web/src/api.ts` | Types follow the Go structs | Types written from this file | 14 |
---mutation progress so far---
baseline: all pass
 1. claim waits for a locked row: caught by spec ['TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait']
 2. claim takes no row lock: caught by spec ['TestConcurrentClaimersNeverReceiveTheSameRow', 'TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait']
 3. claim takes rows that are not due: caught by ordinary and spec ['TestRetryAfterIsReadFromTheAnswer', 'TestConcurrentClaimersNeverReceiveTheSameRow']
 4. claim takes rows of the other channel: caught by spec ['TestConcurrentClaimersNeverReceiveTheSameRow', 'TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait', 'TestReapTakesBackOnlyTheClaimsOlderThanStale', 'TestFinalizeOfTheCurrentClaimWritesTheAction', 'TestChaosRunWithEveryFailureModeOn']
````

</details>

The red commit (`ecb471b`) and the green commit (`4107feb`) are in, and all 13 locked spec tests pass untouched: 194 cases, with the chaos run at 9 seconds.

**The pace figures from the chaos run**, which are the ones to quote:

| Channel | Requests | Requests per second | Allowance needed (of 11) |
|---|---|---|---|
| SMS | 751 | 90.5 | 1.51 |
| Email | 624 | 91.3 | 1.27 |

So no window on either channel was more than about one and a half requests over 100 a second, and one of those is the limiter's own kept token.

**Since then, uncommitted so far:**

- **Ordinary tests:** 11 tests for what the spec leaves out, all passing. They cover a text too long for the recipient, the request body, an empty provider URL, a dropped connection counting as one request, a request over the timeout, `Retry-After` read from the answer, `Run` reaping by itself, no burst after idling, shutdown with work still queued, claim order, and completion only when every message is final.
- **Provider defaults:** the failure mix is now on by default, with `.env.example`, `TestFromEnv` and the status paragraph of `CLAUDE.md` updated as the plan asks.
- **Contract:** the two rows this item applies are gone from the "differences" table in `docs/API.md`, and `completed_at` moved into the built column.
- **One simplification:** the reaper no longer rewrites `next_attempt_at`, since a claimed row was already due.

**Running now:** because everything passed on the first run, I am breaking 32 guards one at a time in a scratch copy to see which test catches each. The first four were caught, three of them by spec tests alone. It holds the test database, so I am not running anything else against it until it finishes.

Still to do after that: `make test`, the 5,000-user campaign on this worktree's stack (port 8011), `/ponytail-review`, the plan and decisions, the session export and the merge.

## Prompt 6 (02 Dec 10:11 UTC)

<task-notification>
<task-id>b1hdxmwsi</task-id>
<tool-use-id>toolu_01G9ccgcdTTQKh3D1jToxa7H</tool-use-id>
<status>stopped</status>
<summary>Background shell command didn't finish before the previous session ended</summary>
<note>No completion record was found for it in the previous session. It may have been stopped (via the UI, Monitor timeout, or agent teardown — these leave no transcript marker), or it may have been running when the previous Claude Code process exited. Check the output file for partial results before assuming it completed.</note>
</task-notification>

## Prompt 7 (02 Dec 10:11 UTC)

Ok waiting on the subagent

### Claude

**Plan**

- [ ] Check what the interrupted mutation run left
- [ ] Finish breaking the remaining guards
- [ ] Commit ordinary tests and provider defaults
- [ ] Run make test
- [ ] Run the 5,000-user campaign on port 8011
- [ ] Run /ponytail-review and fix findings
- [ ] Update plan, decisions and agent doc
- [ ] Export the session and merge to main

**Bash**: Read the interrupted run's partial results, look for leftover processes, and check git and container state after the session restart

````bash
OLD="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; echo '--- mutation results so far ---'; cat "$OLD/mutations.txt" 2>&1; echo '--- old scratchpad files ---'; ls "$OLD" 2>&1 | head -30; echo '--- leftover processes ---'; ps -axo pid,etime,command | grep -E 'mutate\.py|sender\.test|go test' | grep -v grep | cut -c1-150; echo '(none above = nothing left running)'; echo '--- git ---'; LC_ALL=C git status --short; LC_ALL=C git log --oneline -5; echo '--- containers ---'; docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}' 2>&1 | head -20
````

<details><summary>Result (59 lines)</summary>

````text
--- mutation results so far ---
baseline: all pass
 1. claim waits for a locked row: caught by spec ['TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait']
 2. claim takes no row lock: caught by spec ['TestConcurrentClaimersNeverReceiveTheSameRow', 'TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait']
 3. claim takes rows that are not due: caught by ordinary and spec ['TestRetryAfterIsReadFromTheAnswer', 'TestConcurrentClaimersNeverReceiveTheSameRow']
 4. claim takes rows of the other channel: caught by spec ['TestConcurrentClaimersNeverReceiveTheSameRow', 'TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait', 'TestReapTakesBackOnlyTheClaimsOlderThanStale', 'TestFinalizeOfTheCurrentClaimWritesTheAction', 'TestChaosRunWithEveryFailureModeOn']
 5. claim takes final rows: caught by ordinary and spec ['TestADroppedConnectionIsOneRequestOfTheAttempt', 'TestACancelFinishesWhatWasClaimedAndLeavesTheRest', 'TestConcurrentClaimersNeverReceiveTheSameRow', 'TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait', 'TestReapTakesBackOnlyTheClaimsOlderThanStale', 'TestFinalizeOfTheCurrentClaimWritesTheAction', 'TestConsentRevokedAfterApprovalEndsAsSkipped', 'TestChaosRunWithEveryFailureModeOn']
 6. claim does not raise attempts: caught by ordinary and spec ['TestADroppedConnectionIsOneRequestOfTheAttempt', 'TestARequestOverTheTimeoutIsAnAttemptWithoutAnAnswer', 'TestRunTakesBackAStaleClaimAndSendsIt', 'TestConcurrentClaimersNeverReceiveTheSameRow', 'TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait', 'TestReapTakesBackOnlyTheClaimsOlderThanStale', 'TestFinalizeWithAStaleAttemptNumberChangesNothing', 'TestFinalizeOfTheCurrentClaimWritesTheAction', 'TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt', 'TestChaosRunWithEveryFailureModeOn']
 7. finalize without the attempts fence: caught by spec ['TestFinalizeWithAStaleAttemptNumberChangesNothing']
 8. finalize without the status fence: caught by spec ['TestFinalizeWithAStaleAttemptNumberChangesNothing']
 9. finalize writes any status: caught by spec ['TestFinalizeOfTheCurrentClaimWritesTheAction']
10. reap takes fresh claims: caught by ordinary and spec ['TestRunTakesBackAStaleClaimAndSendsIt', 'TestReapTakesBackOnlyTheClaimsOlderThanStale']
11. a new key on every attempt: caught by ordinary and spec ['TestTheRequestIsTheRenderedCopyUnderTheMessageID', 'TestADroppedConnectionIsOneRequestOfTheAttempt', 'TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt', '
… (cut; 59 lines in total)
````

</details>

*Progress note:* No subagent is running; the guard-breaking run stopped at 18 of 32 when the session restarted, and the working tree is unchanged. I'm resuming the remaining guards, with 16 already caught and 2 needing a re-run because their mutations didn't compile.

**Bash**: Fix the two guard-breaking edits that did not compile, then break guards 14, 16 and 19 to 24 one at a time in a scratch copy

````bash
OLD="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/ad897ded-5748-467e-8659-9047ddc58e88/scratchpad"; NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; mkdir -p "$NEW" && cp "$OLD/mutate.py" "$OLD/mutations.txt" "$NEW/" && python3 - "$NEW/mutate.py" <<'EOF'
import sys
p = sys.argv[1]
s = open(p).read()
# The two mutations that did not compile: keep the variable in use.
a = '("no length check at send", S, "if length.Length > length.Limit {", "if false {"),'
b = '("no length check at send", S, "if length.Length > length.Limit {", "if length.Length > length.Limit && false {"),'
c = '("no limiter", S, "\\t\\t\\t\\tlimiter.Wait(work)\\n", ""),'
d = '("no limiter", S, "\\t\\t\\t\\tlimiter.Wait(work)\\n", "\\t\\t\\t\\t_ = limiter\\n"),'
assert s.count(a) == 1 and s.count(c) == 1, (s.count(a), s.count(c))
open(p, "w").write(s.replace(a, b).replace(c, d))
EOF
grep -n 'no length check\|"no limiter"' "$NEW/mutate.py"; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); echo "test-db at $IP"; TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" python3 "$NEW/mutate.py" "$PWD" "$NEW/mut" 14 16 19 20 21 22 23 24 2>&1 | tee "$NEW/mutations-b.txt"
````

<details><summary>Result (12 lines)</summary>

````text
32:    ("no length check at send", S, "if length.Length > length.Limit {", "if length.Length > length.Limit && false {"),
34:    ("no limiter", S, "\t\t\t\tlimiter.Wait(work)\n", "\t\t\t\t_ = limiter\n"),
test-db at 192.168.164.2
14. no length check at send: caught by ordinary ['TestATextTooLongForTheRecipientFails']
16. no limiter: caught by ordinary and spec ['TestAnIdleChannelDoesNotSendABurst', 'TestACancelFinishesWhatWasClaimedAndLeavesTheRest', 'TestChaosRunWithEveryFailureModeOn']
19. the default rate is 1000: caught by ordinary and spec ['TestACancelFinishesWhatWasClaimedAndLeavesTheRest', 'TestChaosRunWithEveryFailureModeOn']
20. the client may resend by itself: caught by ordinary and spec ['TestADroppedConnectionIsOneRequestOfTheAttempt', 'TestChaosRunWithEveryFailureModeOn']
21. no request timeout: caught by ordinary ['TestARequestOverTheTimeoutIsAnAttemptWithoutAnAnswer']
22. Retry-After is not read: caught by ordinary ['TestRetryAfterIsReadFromTheAnswer']
23. a cancel cuts the work short: caught by ordinary ['TestACancelFinishesWhatWasClaimedAndLeavesTheRest']
24. Run does not reap: caught by ordinary ['TestRunTakesBackAStaleClaimAndSendsIt']
0 survived
````

</details>

**Bash**: Break the last eight guards, completion and the retry policy, one at a time in the scratch copy

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" python3 "$NEW/mutate.py" "$PWD" "$NEW/mut" 25 26 27 28 29 30 31 32 2>&1 | tee "$NEW/mutations-c.txt"
````

<details><summary>Result (9 lines)</summary>

````text
25. campaigns are never completed: caught by ordinary and spec ['TestCompleteNeedsEveryMessageFinal', 'TestChaosRunWithEveryFailureModeOn']
26. campaigns complete with messages in retry: caught by ordinary ['TestCompleteNeedsEveryMessageFinal']
27. the last attempt is retried: caught by spec ['TestNextGivesTheActionForEachOutcomeAndAttempt', 'TestNextWithDefaultPolicyGivesAMessageFiveAttempts', 'TestNextHonoursRetryAfterAndCapsIt']
28. Retry-After is not capped: caught by spec ['TestNextHonoursRetryAfterAndCapsIt']
29. no jitter: caught by spec ['TestNextDelayStaysWithinItsBoundsOnEachAttempt', 'TestNextCeilingNeverPassesCapAndNeverOverflows', 'TestNextHonoursRetryAfterAndCapsIt']
30. a 5xx is rejected: caught by spec ['TestNextGivesTheActionForEachOutcomeAndAttempt', 'TestNextWithDefaultPolicyGivesAMessageFiveAttempts', 'TestNextDelayStaysWithinItsBoundsOnEachAttempt', 'TestNextCeilingNeverPassesCapAndNeverOverflows', 'TestNextHonoursRetryAfterAndCapsIt']
31. a 429 is rejected: caught by ordinary and spec ['TestNextGivesTheActionForEachOutcomeAndAttempt', 'TestNextWithDefaultPolicyGivesAMessageFiveAttempts', 'TestNextDelayStaysWithinItsBoundsOnEachAttempt', 'TestNextHonoursRetryAfterAndCapsIt', 'TestRetryAfterIsReadFromTheAnswer']
32. the ceiling does not stop at Cap: caught by spec ['TestNextDelayStaysWithinItsBoundsOnEachAttempt', 'TestNextCeilingNeverPassesCapAndNeverOverflows']
0 survived
````

</details>

*Progress note:* All 32 broken guards were caught by the tests, with 7 caught only by the ordinary ones. I'm running the full suite once more, then committing the tests and provider defaults.

**Bash**: Build, vet and run the whole Go suite with the ordinary tests and the new provider defaults, and re-check the spec lock

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; gofmt -l cmd internal; go build ./... && go vet ./... && go vet -tags integration ./... && echo BUILD_VET_OK; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -tags integration -p 1 -count=1 ./... > "$NEW/suite-2.txt" 2>&1; echo "exit $?"; grep -v 'no test files' "$NEW/suite-2.txt"; make verify-spec 2>&1 | grep -c ': OK'
````

<details><summary>Result (13 lines)</summary>

````text
BUILD_VET_OK
exit 0
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.461s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.969s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.817s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.408s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.467s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	1.497s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.474s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.969s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.540s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.430s
9
````

</details>

**Bash**: Commit the ordinary tests with the reaper simplification, then the provider defaults with the doc changes

````bash
git add internal/sender/sender_test.go internal/sender/queue.go && git commit -q -F - <<'EOF'
test(sender): what the spec tests leave out

Eleven ordinary tests: a text too long for its recipient fails and is
not sent, the request is the rendered copy under the message id, a
dropped connection and a request over the timeout are one attempt and
one request, Retry-After is read from the answer, Run takes back a
stale claim by itself, an idle channel does not send a burst, a cancel
finishes what was claimed and leaves the rest, Claim takes the rows due
longest first, a campaign completes only when every message is final,
and Run refuses an empty provider URL.

32 guards were broken one at a time in a scratch copy and every one
failed a test: 25 a locked spec test, 7 only one of these.

… (cut; 32 lines in total)
````

<details><summary>Result (7 lines)</summary>

````text
27032a1 feat(mockprovider): the failure mix is the default
9f3f711 test(sender): what the spec tests leave out
4107feb feat(sender): the worker (green)
ecb471b test(sender): spec tests (red)
c2bed30 feat(campaign): completed_at in the campaign
1d9eca5 feat(sender): types and stubs for the worker
a147911 docs: export the mock provider session (work item 10)
````

</details>

**Bash**: Run the full test target: the spec lock check, then Go unit and integration tests and the web tests in containers

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; make test > "$NEW/make-test-1.txt" 2>&1; echo "make test exit: $?"; grep -E '^(ok|FAIL|---|panic)|no test files|Test Files|Tests |passed|failed|not locked|: OK$' "$NEW/make-test-1.txt" | grep -v 'no test files' | tail -40
````

<details><summary>Result (22 lines)</summary>

````text
make test exit: 0
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.013s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.459s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.340s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.033s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.697s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.039s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.561s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.069s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	14.926s
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m2 passed[39m[22m[90m (2)[39m
````

</details>

*Progress note:* `make test` passes in the containers, with the 9 locked spec files, all Go packages and the web tests verified. I'm now starting this worktree's stack on port 8011 for the 5,000-user campaign at the default failure rates.

**Bash**: Build and start this worktree's stack in the background on port 8011 and wait until the API answers

````bash
lsof -nP -iTCP:8011 -sTCP:LISTEN 2>/dev/null | tail -1; docker compose up --build -d 2>&1 | tail -12; for i in $(seq 1 40); do code=$(curl -s -o /dev/null -w '%{http_code}' -m 2 http://localhost:8011/api/health); [ "$code" = "200" ] && break; sleep 1.5; done; echo "health: $code"; curl -s -m 3 http://localhost:8011/api/health | cut -c1-300; echo; docker compose ps --format 'table {{.Service}}\t{{.State}}\t{{.Ports}}'
````

<details><summary>Result (21 lines)</summary>

````text
Container work-item-11-docker-b0ce5f-db-1 Waiting 
 Container work-item-11-docker-b0ce5f-setup-1 Waiting 
 Container work-item-11-docker-b0ce5f-db-1 Healthy 
 Container work-item-11-docker-b0ce5f-db-1 Healthy 
 Container work-item-11-docker-b0ce5f-setup-1 Exited 
 Container work-item-11-docker-b0ce5f-api-1 Starting 
 Container work-item-11-docker-b0ce5f-setup-1 Exited 
 Container work-item-11-docker-b0ce5f-worker-1 Starting 
 Container work-item-11-docker-b0ce5f-worker-1 Started 
 Container work-item-11-docker-b0ce5f-api-1 Started 
 Container work-item-11-docker-b0ce5f-web-1 Starting 
 Container work-item-11-docker-b0ce5f-web-1 Started 
health: 200
{"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: second attempt]"},{"label":"Messages fail three times","brief":"

SERVICE        STATE     PORTS
api            running   
db             running   5432/tcp
mockprovider   running   
web            running   127.0.0.1:8011->80/tcp
worker         running
````

</details>

**Bash**: Check the rule shape for a city list, the seed's size and consent counts, and that the provider started with the default failure mix

````bash
grep -n -E '"in"|OpIn|"eq"|Attribute|Known' internal/segment/*.go | grep -v _test | head -14; echo '--- seed consent and cities ---'; docker compose exec -T db psql -U app -d app -Atc "SELECT count(*), count(*) FILTER (WHERE sms_consent), count(*) FILTER (WHERE email_consent), count(DISTINCT city), max(char_length(first_name)) FROM users"; docker compose exec -T mockprovider wget -qO- http://localhost:8082/stats; echo; docker compose logs mockprovider --no-log-prefix 2>&1 | tail -2 | cut -c1-300
````

<details><summary>Result (19 lines)</summary>

````text
internal/segment/segment.go:24:// The operators. Attribute fields take OpEq and OpIn, event fields take OpDid and OpDidNot.
internal/segment/segment.go:26:	OpEq     = "eq"      // the user's value equals Value
internal/segment/segment.go:27:	OpIn     = "in"      // the user's value is one of the list in Value
internal/segment/segment.go:45:	// Value is a string for OpEq, a list of strings for OpIn, and nil for an event field.
internal/segment/segment.go:57:	// Attribute is a column of users, compared with OpEq or OpIn.
internal/segment/segment.go:58:	Attribute Kind = iota
internal/segment/segment.go:67:	// Column is the users column of an Attribute. It is empty for an Event.
internal/segment/segment.go:70:	// Known holds values of an Attribute that a rule may use although no user has them. Such a
internal/segment/segment.go:72:	Known []string
internal/segment/segment.go:80:	{Name: "city", Kind: Attribute, Column: "city", Ops: []string{OpEq, OpIn}, Known: provinces, says: "Live in"},
internal/segment/segment.go:101:// Values holds, for each Attribute field name, the values a rule may use: those present in
internal/segment/segment.go:102:// the database and the field's Known ones. The package does no I/O, so the caller loads them.
internal/segment/segment.go:148://     OpIn needs a Value that is a list of one or more strings, and a nil WithinDays.
internal/segment/segment.go:150://  4. ValueNotAllowed, for an Attribute field: the Value of OpEq, or any element of the list
--- seed consent and cities ---
5000|3798|4204|6|20
{"email":{"delivered":0,"duplicates_suppressed":0,"peak_per_second":0,"max_per_recipient":0,"outcomes":{}},"sms":{"delivered":0,"duplicates_suppressed":0,"peak_per_second":0,"max_per_recipient":0,"outcomes":{}}}

2026/12/02 10:21:51 INFO mockprovider listening addr=:8082 config="{Seed:1 Throttle:0.05 ErrorBefore:0.03 ErrorAfter:0.01 Drop:0.01 Slow:0.05 Latency:2s Invalid:0.01 Limit:0}"
````

</details>

**Bash**: Create a campaign through the API, set its rule to every city so the audience is all 5,000 users, generate the copy with the demo fake, and approve it

````bash
B=http://localhost:8011/api; psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }
ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Herkese: sepetindeki ürünler için %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'); echo "campaign $ID"
curl -s -X POST $B/campaigns/$ID/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c.get("audience") or {}; print("derived:", c["status"], "matched", a.get("matched"), "version", c["content_version"])'
# The demo fake's rule matches a few hundred. For this run the rule is set to every city, so the audience is all 5,000 users.
psql_ -c "UPDATE campaigns SET rule = jsonb_build_object('conditions', jsonb_build_array(jsonb_build_object('field','city','op','in','value',(SELECT jsonb_agg(DISTINCT city) FROM users),'within_days',NULL)),'unmapped','[]'::jsonb) WHERE id = $ID" 
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c["audience"]; print(c["content_version"]); print("audience now: matched", a["matched"], "sms", a["sms"], "email", a["email"], file=sys.stderr)')
curl -s -N -X POST $B/campaigns/$ID/content -H 'Content-Type: application/json' -d "{\"content_version\":$V}" | tail -1 | python3 -c 'import sys,json; e=json.loads(sys.stdin.read()); print("content:", e["type"], (e.get("campaign") or {}).get("status"), "version", (e.get("campaign") or {}).get("content_version"), "
… (cut; 12 lines in total)
````

<details><summary>Result (15 lines)</summary>

````text
campaign 1
derived: audience_ready matched 472 version 1
UPDATE 1
audience now: matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
content: validated content_ready version 2 lengths {'sms': {'length': 95, 'limit': 160}, 'email_subject': {'length': 38, 'limit': 80}}
approve at 10:22:29
approved: sending approved_at 2026-12-02T10:22:29.446151Z matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
email|pending|4154
email|sending|47
email|sent|3
email|skipped|796
sms|pending|3748
sms|sending|47
sms|sent|3
sms|skipped|1202
````

</details>

**Bash**: Watch the campaign until it completes, then read the rows, the attempts each message needed, and the provider's own statistics

````bash
psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }; ID=1
for i in $(seq 1 40); do
  line=$(psql_ -c "SELECT to_char(now() - c.approved_at, 'MI:SS') || ' ' || c.status || '  ' || (SELECT string_agg(s, ' ') FROM (SELECT channel || ':' || string_agg(status || '=' || n, ',' ORDER BY status) AS s FROM (SELECT channel, status, count(*) n FROM messages WHERE campaign_id = c.id AND status <> 'skipped' GROUP BY 1,2) x GROUP BY channel ORDER BY channel) y) FROM campaigns c WHERE c.id = $ID")
  echo "$line"; case "$line" in *completed*) break;; esac; sleep 5
done
echo '--- campaign ---'; psql_ -c "SELECT status, approved_at, completed_at, completed_at - approved_at AS took FROM campaigns WHERE id = $ID"
echo '--- rows by channel, status, reason ---'; psql_ -c "SELECT channel, status, coalesce(last_error,'-'), count(*) FROM messages WHERE campaign_id = $ID GROUP BY 1,2,3 ORDER BY 1,2,3"
echo '--- attempts a message needed (not skipped) ---'; psql_ -c "SELECT channel, attempts, count(*) FROM messages WHERE campaign_id = $ID AND status <> 'skipped' GROUP BY 1,2 ORDER BY 1,2"
echo '--- open or locked rows left ---'; psql_ -c "SELECT count(*) FILTER (WHERE status IN ('pending','sending','retry')), count(*) FILTER (WHERE locked_at IS NOT NULL) FROM messages"
echo '--- provider /stats ---'; docker compose exec -T mockprovider wget -qO- http://localhost:8082/stats | python3 -m json.tool
````

<details><summary>Result (67 lines)</summary>

````text
00:14 sending  email:failed=15,pending=2754,retry=143,sending=30,sent=1262 sms:failed=11,pending=2348,retry=152,sending=37,sent=1250
00:19 sending  email:failed=18,pending=2254,retry=193,sending=17,sent=1722 sms:failed=16,pending=1848,retry=199,sending=16,sent=1719
00:24 sending  email:failed=25,pending=1704,retry=236,sending=57,sent=2182 sms:failed=22,pending=1298,retry=238,sending=58,sent=2182
00:29 sending  email:failed=32,pending=1204,retry=296,sending=42,sent=2630 sms:failed=25,pending=798,retry=293,sending=46,sent=2636
00:35 sending  email:failed=38,pending=704,retry=351,sending=29,sent=3082 sms:failed=28,pending=298,retry=350,sending=30,sent=3092
00:40 sending  email:failed=41,pending=204,retry=403,sending=17,sent=3539 sms:failed=29,retry=198,sending=14,sent=3557
00:45 sending  email:failed=43,retry=114,sending=55,sent=3992 sms:failed=29,sending=1,sent=3768
00:50 sending  email:failed=43,retry=1,sent=4160 sms:failed=29,sent=3769
00:55 completed  email:failed=44,sent=4160 sms:failed=29,sent=3769
--- campaign ---
completed|2026-12-02 10:22:29.446151+00|2026-12-02 10:23:22.451625+00|00:00:53.005474
--- rows by channel, status, reason ---
email|failed|gave_up|1
email|failed|rejected|43
email|sent|-|4160
email|skipped|-|796
sms|failed|rejected|29
sms|sent|-|3769
sms|skipped|-|1202
--- attempts a message needed (not skipped) ---
email|1|3775
email|2|384
email|3|41
email|4|3
email|5|1
sms|1|3417
sms|2|347
sms|3|29
sms|4|4
sms|5|1
… (cut; 67 lines in total)
````

</details>

*Progress note:* The 5,000-user campaign finished in 53 seconds with zero duplicates at the provider. Next I'll check the worker's logs, stop the worker for real to test it, and confirm the bare page still shows the finished campaign.

**Bash**: Count error lines in the worker's log, time a real stop of the worker container and read its exit code, restart it, and read the finished campaign through the API

````bash
echo "--- worker log: error lines ---"; docker compose logs worker --no-log-prefix 2>&1 | grep -c -i 'level=ERROR'; docker compose logs worker --no-log-prefix 2>&1 | grep -i 'level=ERROR' | cut -c1-200 | sort | uniq -c | head -5; docker compose logs worker --no-log-prefix 2>&1 | tail -3 | cut -c1-200
echo "--- stop the worker (SIGTERM) ---"; s=$(date +%s.%N); docker compose stop worker 2>&1 | tail -1; e=$(date +%s.%N); python3 -c "print('stop took %.2f s' % ($e - $s))"; docker compose ps -a --format '{{.Service}} {{.State}} exit={{.ExitCode}}' | grep worker; docker compose logs worker --no-log-prefix 2>&1 | tail -2 | cut -c1-160
echo "--- start it again ---"; docker compose start worker 2>&1 | tail -1; sleep 1; docker compose ps --format '{{.Service}} {{.State}}' | grep worker
echo "--- the campaign through the API ---"; curl -s http://localhost:8011/api/campaigns/1 | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["status"], "approved_at", c["approved_at"], "completed_at", c["completed_at"])'
````

<details><summary>Result (14 lines)</summary>

````text
--- worker log: error lines ---
0
2026/12/02 10:21:54 INFO worker started provider=http://mockprovider:8082
--- stop the worker (SIGTERM) ---
 Container work-item-11-docker-b0ce5f-worker-1 Stopped 
stop took 0.23 s
worker exited exit=0
2026/12/02 10:21:54 INFO worker started provider=http://mockprovider:8082
2026/12/02 10:24:00 INFO worker stopped
--- start it again ---
 Container work-item-11-docker-b0ce5f-worker-1 Started 
worker running
--- the campaign through the API ---
completed approved_at 2026-12-02T10:22:29.446151Z completed_at 2026-12-02T10:23:22.451625Z
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8011/campaigns/1"}}, {"name": "get_page_text", "input": {"max_chars": 2500}}]}`

**Bash**: Find the message that gave up, total the attempts per channel, and list what this branch changes against main

````bash
docker compose exec -T db psql -U app -d app -Atc "SELECT id, channel, user_id, attempts, last_error FROM messages WHERE last_error = 'gave_up' OR attempts >= 5 ORDER BY id"; echo '--- sums ---'; docker compose exec -T db psql -U app -d app -Atc "SELECT channel, sum(attempts) AS attempts, count(*) FILTER (WHERE status='sent') AS sent FROM messages WHERE status <> 'skipped' GROUP BY 1 ORDER BY 1"; LC_ALL=C git diff --stat main...HEAD | tail -25
````

<details><summary>Result (24 lines)</summary>

````text
6918|email|3459|5|gave_up
7205|sms|3603|5|
--- sums ---
email|4683|4160
sms|4219|3769
 .env.example                               |    9 +-
 CLAUDE.md                                  |    2 +-
 cmd/worker/main.go                         |   12 +-
 docs/API.md                                |    5 +-
 go.mod                                     |    1 +
 go.sum                                     |    4 +-
 internal/campaign/campaign.go              |   24 +-
 internal/db/schema_test.go                 |    1 +
 internal/mockprovider/mockprovider.go      |   26 +-
 internal/mockprovider/mockprovider_test.go |   12 +-
 internal/sender/policy.go                  |   89 +++
 internal/sender/policy_spec_test.go        |  264 +++++++
 internal/sender/queue.go                   |   94 +++
 internal/sender/sender.go                  |  273 ++++++--
 internal/sender/sender_test.go             |  395 +++++++++++
 internal/sender/worker_spec_test.go        | 1037 ++++++++++++++++++++++++++++
 migrations/00001_init.sql                  |    8 +-
 spec-tests.lock                            |    2 +
 18 files changed, 2167 insertions(+), 91 deletions(-)
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: Print the worker's implementation with line numbers for the review

````bash
cat -n internal/sender/sender.go | sed -n 86,273p
````

<details><summary>Result (168 lines)</summary>

````text
86	// claimed without cutting a request short, and returns nil. It leaves no row sending. An error
    87	// of the database or of the provider does not end Run: it is logged, and the row is retried or
    88	// reaped. Run returns an error at once, and sends nothing, when ProviderURL is empty.
    89	func Run(ctx context.Context, db *pgxpool.Pool, cfg Config) error {
    90		if cfg.ProviderURL == "" {
    91			return errors.New("sender: the provider URL is empty")
    92		}
    93		if cfg.Policy == (Policy{}) {
    94			cfg.Policy = DefaultPolicy
    95		}
    96		cfg.Rate = cmp.Or(cfg.Rate, 100)
    97		cfg.Timeout = cmp.Or(cfg.Timeout, 5*time.Second)
    98		cfg.Stale = cmp.Or(cfg.Stale, 30*time.Second)
    99	
   100		// The default transport keeps two idle connections a host and closes the others, which at
   101		// 200 requests a second is a new connection for nearly every request.
   102		transport := http.DefaultTransport.(*http.Transport).Clone()
   103		transport.MaxIdleConnsPerHost = 100
   104		w := worker{db: db, cfg: cfg, client: &http.Client{Timeout: cfg.Timeout, Transport: transport}}
   105	
   106		var channels sync.WaitGroup
   107		for _, channel := range []string{"sms", "email"} {
   108			channels.Go(func() { w.channel(ctx, channel) })
   109		}
   110		second := time.NewTicker(time.Second)
   111		defer second.Stop()
   112		for {
   113			select {
   114			case <-ctx.Done():
   115				channels.Wait()
… (cut; 168 lines in total)
````

</details>

**Bash**: Print the queue SQL with line numbers, every caller and reader of what this branch changed, and the compose and CI settings the worker runs under

````bash
cat -n internal/sender/queue.go | sed -n 23,95p; echo '--- callers and other readers of what changed ---'; grep -rn -E 'sender\.|campaign\.Complete|completed_at|CompletedAt|FromEnv\(|last_error|next_attempt_at|locked_at' --include='*.go' cmd internal | grep -v _test.go | grep -v '^internal/sender/' | cut -c1-170; echo '--- compose worker/provider services ---'; sed -n 52,74p compose.yaml; echo '--- Dockerfile last stage ---'; tail -4 Dockerfile; echo '--- CI ---'; cat .github/workflows/*.yml | head -30
````

<details><summary>Result (130 lines)</summary>

````text
23	// Claim takes up to limit messages of one channel, sms or email, for sending and returns them.
    24	//
    25	// A row can be claimed when it is pending or retry and its next_attempt_at is not after the
    26	// database's now(). The rows due longest are taken first. One statement makes each of them
    27	// sending, sets its locked_at to now() and raises its attempts by one.
    28	//
    29	// No row is returned by two calls, however many run at once: a call passes over the rows
    30	// another is claiming and does not wait for them (SKIP LOCKED). Nothing to claim is an empty
    31	// result, not an error.
    32	func Claim(ctx context.Context, db *pgxpool.Pool, channel string, limit int) ([]Message, error) {
    33		// The rows are picked in a CTE, which runs once: as a subquery the planner may run the
    34		// SELECT again for each row, and then more than limit rows are locked and taken.
    35		rows, _ := db.Query(ctx, `
    36			WITH due AS (
    37				SELECT id FROM messages
    38				WHERE channel = $1 AND status IN ('pending', 'retry') AND next_attempt_at <= now()
    39				ORDER BY next_attempt_at, id
    40				LIMIT $2
    41				FOR UPDATE SKIP LOCKED
    42			)
    43			UPDATE messages m SET status = 'sending', locked_at = now(), attempts = m.attempts + 1
    44			FROM due WHERE m.id = due.id
    45			RETURNING m.id, m.campaign_id, m.user_id, m.channel, m.attempts`, channel, limit)
    46		return pgx.CollectRows(rows, pgx.RowToStructByPos[Message])
    47	}
    48	
    49	// Finalize ends the attempt that the claim of m started. It writes a to the row and reports
    50	// whether it did:
    51	//
    52	//   - Sent: the row is sent, with sent_at = now().
… (cut; 130 lines in total)
````

</details>

*Progress note:* I'm reviewing the branch and checking three things with facts first: the worker's race detector, the claim query's plan on thousands of rows with one due time, and whether the HTTP connection tuning helps.

**Bash**: Run the worker, campaign and provider tests under the race detector

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; docker ps --format '{{.Names}}' | grep -q work-item-11-docker-b0ce5f-test-db-1 || docker compose --profile test up -d --wait test-db >/dev/null 2>&1; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); echo "test-db at $IP"; TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -race -tags integration -p 1 -count=1 ./internal/sender/ ./internal/campaign/ ./internal/mockprovider/ > "$NEW/race-1.txt" 2>&1; echo "race run exit: $?"; grep -E '^(ok|FAIL|---)|DATA RACE|requests in' "$NEW/race-1.txt" | cut -c1-260
````

<details><summary>Result (5 lines)</summary>

````text
test-db at 192.168.164.7
race run exit: 0
ok  	github.com/bercats/smart-campaign-composer/internal/sender	16.941s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	2.085s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	2.730s
````

</details>

**Bash**: Compare the claim query's plan with and without the id tiebreak, at 5,000 and at 400,000 rows that are due at the same instant

````bash
p() { docker compose exec -T test-db psql -U app -d app_test -q "$@"; }
p -c "TRUNCATE users, events, campaigns, messages RESTART IDENTITY" -c "INSERT INTO users (first_name, email, phone, city, sms_consent, email_consent) SELECT 'Deniz', 'u' || n || '@example.com', '+9055' || lpad(n::text, 8, '0'), 'İstanbul', true, true FROM generate_series(1, 5000) n" -c "INSERT INTO campaigns (brief, status, rule, content, lengths, approved_at) SELECT 'b', 'sending', '{}', '{}', '{}', now() FROM generate_series(1, 80)"
plan() { p -At -c "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF) SELECT id FROM messages WHERE channel = 'sms' AND status IN ('pending', 'retry') AND next_attempt_at <= now() ORDER BY $1 LIMIT 50 FOR UPDATE SKIP LOCKED" | grep -E 'Sort|Index|Seq|Buffers: shared|Execution Time|rows=' | sed 's/^ *//' | cut -c1-150 | head -9; }
echo "===== one campaign: 5,000 sms rows due at the same instant ====="; p -c "INSERT INTO messages (campaign_id, user_id, channel) SELECT 1, id, 'sms' FROM users" -c "ANALYZE messages"
echo "--- ORDER BY next_attempt_at, id (as it is) ---"; plan "next_attempt_at, id"
echo "--- ORDER BY next_attempt_at ---"; plan "next_attempt_at"
echo "===== 80 campaigns approved in one go: 400,000 sms rows due at the same instant ====="; p -c "INSERT INTO messages (campaign_id, user_id, channel) SELECT c.id, u.id, 'sms' FROM campaigns c, users u WHERE c.id > 1" -c "UPDATE messages SET next_attempt_at = (SELECT min(next_attempt_at) FROM messages)" -c "VACUUM 
… (cut; 10 lines in total)
````

<details><summary>Result (42 lines)</summary>

````text
===== one campaign: 5,000 sms rows due at the same instant =====
--- ORDER BY next_attempt_at, id (as it is) ---
Limit (actual rows=50.00 loops=1)
Buffers: shared hit=108
->  LockRows (actual rows=50.00 loops=1)
Buffers: shared hit=108
->  Sort (actual rows=50.00 loops=1)
Sort Key: next_attempt_at, id
Sort Method: quicksort  Memory: 388kB
Buffers: shared hit=58
->  Seq Scan on messages (actual rows=5000.00 loops=1)
--- ORDER BY next_attempt_at ---
Limit (actual rows=50.00 loops=1)
Buffers: shared hit=53
->  LockRows (actual rows=50.00 loops=1)
Buffers: shared hit=53
->  Index Scan using messages_claimable on messages (actual rows=50.00 loops=1)
Index Cond: ((channel = 'sms'::text) AND (next_attempt_at <= now()))
Index Searches: 1
Buffers: shared hit=3
Buffers: shared hit=244
===== 80 campaigns approved in one go: 400,000 sms rows due at the same instant =====
--- ORDER BY next_attempt_at, id (as it is) ---
Limit (actual rows=50.00 loops=1)
Buffers: shared hit=8354, temp read=490 written=1575
->  LockRows (actual rows=50.00 loops=1)
Buffers: shared hit=8354, temp read=490 written=1575
->  Sort (actual rows=50.00 loops=1)
Sort Key: next_attempt_at, id
Sort Method: external merge  Disk: 12552kB
… (cut; 42 lines in total)
````

</details>

Race detector is clean, and the claim-query check found a real scale problem (details in the review). One last measurement: whether the HTTP connection tuning I added earns its place.

**Bash**: Measure, in a scratch program outside the repo, how many connections the default HTTP transport opens at 200 requests a second compared with the tuned one

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; mkdir -p "$NEW/conns" && cd "$NEW/conns" && cat > go.mod <<'EOF'
module conns

go 1.27
EOF
cat > main.go <<'EOF'
// Scratch measurement, not part of the repo: how many connections does a sender open at 200
// requests a second to one host, with the default transport and with 100 idle connections
// kept? The server answers like the mock provider's default mix: one answer in twenty takes 2 s.
package main

import (
	"bytes"
	"fmt"
	"io"
… (cut; 64 lines in total)
````

<details><summary>Result (3 lines)</summary>

````text
default transport (2 idle a host)    21 connections opened for 2000 requests
100 idle connections a host          21 connections opened for 2000 requests
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f
````

</details>

What this change does: It replaces the skeleton's sender with the real worker. The worker takes queued messages in batches, checks consent and length again, sends each one to the provider at no more than 100 a second per channel, retries failures, and marks the campaign completed. It also turns the mock provider's failures on by default.

I assumed the take-home's load: one worker, campaigns of up to about 10,000 messages. The race detector is clean on the worker, campaign and provider tests.

**Should fix**

1. **Every claim sorts the whole backlog** (`internal/sender/queue.go:L39`)
   - **What this is:** The query that picks the next 50 messages to send, twice a second per channel.
   - **Problem:** It orders by due time and then by id. Approval gives every message of a campaign the same due time, so the database reads and sorts all waiting rows to pick 50. Measured: at 5,000 waiting rows it scans all 5,000; at 400,000 it scans all of them and sorts on disk (12.5 MB) on every claim.
   - **Fix:** Delete `, id` from the `ORDER BY`. Measured: the query then reads 50 rows from the existing index, whatever the backlog.
   - **If we skip it:** Fine at 10,000 messages. A large campaign makes the worker spend its time sorting instead of sending.

2. **A provider outage of a few seconds fails messages for good** (`internal/sender/policy.go:L52`)
   - **What this is:** The retry budget: 5 attempts, with waits of at most 1, 2, 4 and 8 seconds between them.
   - **Problem:** If the provider is unreachable, a message uses all 5 attempts in about 8 seconds on average, 15 at most, and ends as `gave_up`. The worker keeps taking new messages at 100 a second, so a one-minute outage fails thousands, and there is no way to send them again.
   - **Fix:** Your call, because a locked test pins the 5. Smallest: keep 5 and write the limit into the decisions and the known limitations. Sturdier: 8 attempts, which rides out about a minute on average and two at most; that needs an approved fix to one locked policy test.
   - **If we skip it:** The demo is unaffected, because the mock provider is always up. A reviewer who stops the provider for a minute mid-campaign sees most of that minute's messages fail.

3. **The connection tuning does nothing** (`internal/sender/sender.go:L100-104`)
   - **What this is:** Three lines that let the HTTP client keep 100 idle connections, with a comment saying the default opens a new connection for nearly every request.
   - **Problem:** The comment is wrong. Measured at 200 requests a second with slow answers mixed in: 21 connections for 2,000 requests with the default, and 21 with the tuning.
   - **Fix:** Delete the lines and use `&http.Client{Timeout: cfg.Timeout}`.
   - **If we skip it:** Nothing breaks. A false claim stays in the code.

4. **The "could not prepare" path has no test** (`internal/sender/sender.go:L163-166`)
   - **What this is:** What happens when the worker cannot read a message's recipient or content: it counts as a failed attempt and is retried.
   - **Problem:** No test fails if this path breaks. A mistake here could leave such a message claimed forever or hold up the messages behind it.
   - **Fix:** One test: a campaign whose stored content cannot be read ends its messages as `gave_up`, and another campaign's messages are still sent.
   - **If we skip it:** The path is rare, so a bug in it would show up only in production.

5. **A message marked `gave_up` may have been delivered** (`docs/API.md`, the failure reasons table)
   - **What this is:** The reason shown when every attempt failed.
   - **Problem:** The provider can deliver a message and lose its answer on every attempt. In the 5,000-user run this happened once: message 6918 is `failed` with `gave_up`, and the provider's ledger has its delivery (4,161 delivered, 4,160 sent).
   - **Fix:** One sentence in the reasons table and one line in the known limitations. No code.
   - **If we skip it:** The dashboard says "failed" for a person who got the email, and nothing explains why.

**Nice to have**

6. **Ten error lines a second while the database is down** (`internal/sender/sender.go:L149-158`)
   - **What this is:** The loop that asks for new messages, every 100 ms when there are none.
   - **Problem:** A failed claim is logged and then retried after the same 100 ms, so an outage writes 20 lines a second across the two channels.
   - **Fix:** Wait a second instead of 100 ms after a claim that failed.
   - **If we skip it:** Noisy logs during an outage, nothing else.

7. **Campaigns are sent strictly in approval order** (`internal/sender/queue.go:L39`)
   - **What this is:** Messages go out oldest due first, across all campaigns.
   - **Problem:** A small campaign approved during a large one waits for all of it. A retry also waits behind every first attempt, which the run showed: "retrying" grew to 403 and drained only at the end.
   - **Fix:** Add it to the known limitations. Fair sharing between campaigns is more than this item needs.
   - **If we skip it:** Nobody is told why a second campaign starts late.

8. **`Config.Stale` is set by nobody** (`internal/sender/sender.go:L48`)
   - **What this is:** The setting for when a claim counts as abandoned, 30 seconds by default.
   - **Problem:** No caller and no test sets it.
   - **Fix:** It could be a constant. I would leave it: it is part of the contract you approved, and its comment ties it to the timeout.
   - **If we skip it:** One unused setting.

Verdict: Ship after 1, 3, 4 and 5; 2 needs your decision.
Lean: -5 lines possible.
Not checked: how the timing-based tests behave on the CI runner. They have only run on this machine.

I'm applying 1, 3, 4, 5, 6 and 7 now, since none of them needs a decision.

**Plan**

- [x] Break the remaining guards
- [x] Run make test and the 5,000-user campaign
- [x] Run /ponytail-review
- [ ] Apply review fixes 1, 3, 4, 5, 6, 7
- [ ] Re-run tests and the 5,000-user campaign
- [ ] Update plan, decisions and agent doc
- [ ] Export the session and merge to main

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/queue.go`

<details><summary>Change</summary>

Replaced:

````text
	// The rows are picked in a CTE, which runs once: as a subquery the planner may run the
	// SELECT again for each row, and then more than limit rows are locked and taken.
	rows, _ := db.Query(ctx, `
		WITH due AS (
			SELECT id FROM messages
			WHERE channel = $1 AND status IN ('pending', 'retry') AND next_attempt_at <= now()
			ORDER BY next_attempt_at, id
			LIMIT $2
````

With:

````text
	// The rows are picked in a CTE, which runs once: as a subquery the planner may run the
	// SELECT again for each row, and then more than limit rows are locked and taken.
	// The order is next_attempt_at alone, which the index messages_claimable gives. Approval
	// makes a whole campaign due at one instant, and a second sort key would have every claim
	// read and sort all of those rows to take a few.
	rows, _ := db.Query(ctx, `
		WITH due AS (
			SELECT id FROM messages
			WHERE channel = $1 AND status IN ('pending', 'retry') AND next_attempt_at <= now()
			ORDER BY next_attempt_at
			LIMIT $2
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
	// The default transport keeps two idle connections a host and closes the others, which at
	// 200 requests a second is a new connection for nearly every request.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 100
	w := worker{db: db, cfg: cfg, client: &http.Client{Timeout: cfg.Timeout, Transport: transport}}
````

With:

````text
	w := worker{db: db, cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}}
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender.go`

<details><summary>Change</summary>

Replaced:

````text
		messages, err := Claim(work, w.db, channel, batch)
		if err != nil {
			slog.Error("claim", "channel", channel, "err", err)
		}
		if len(messages) == 0 {
			select {
			case <-ctx.Done():
			case <-time.After(poll):
			}
			continue
		}
````

With:

````text
		messages, err := Claim(work, w.db, channel, batch)
		wait := poll
		if err != nil {
			slog.Error("claim", "channel", channel, "err", err)
			wait = time.Second // while the database is down, one line a second is enough
		}
		if len(messages) == 0 {
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
			continue
… (cut; 13 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/sender_test.go`

<details><summary>Change</summary>

Replaced:

````text
func TestTheRequestIsTheRenderedCopyUnderTheMessageID(t *testing.T) {
````

With:

````text
// A message the worker cannot prepare counts as an attempt without an answer. It ends when its
// attempts are used up, and it does not hold up the messages behind it.
func TestAMessageThatCannotBePreparedGivesUpAndBlocksNobody(t *testing.T) {
	pool := db.Open(t)
	provider := mockprovider.New(mockprovider.Config{})
	server := httptest.NewServer(provider)
	t.Cleanup(server.Close)

	broken, fine := specCampaign(t, pool), specCampaign(t, pool)
	specExec(t, pool, `UPDATE campaigns SET content = '[]' WHERE id = $1`, broken) // not the copy's shape
	specExec(t, pool, `INSERT INTO messages (campaign_id, user_id, channel) VALUES ($1, 1, 'sms'), ($2, 4, 'sms')`, broken, fine)

… (cut; 26 lines in total)
````

</details>

**Bash**: Find the failure reasons table in the API contract

````bash
grep -n 'gave_up\|rejected\|too_long' docs/API.md | sed -n 1,12p; echo '--- the reasons table ---'; sed -n '/^| `rejected` |/,/^| `too_long` |/p' docs/API.md; grep -n -B2 '^| `rejected` |' docs/API.md | head -6
````

<details><summary>Result (19 lines)</summary>

````text
29:| 502 | Claude could not be reached, or rejected the key. | `error` |
60:| `llm_unavailable` | 502 | Claude could not be reached, was overloaded or rate limited, timed out, or rejected the key. Deriving the audience gives up after 45 seconds, all attempts included. A request that Claude calls wrong (an unknown model or effort in env) is `internal`: trying again would not help. |
70:  "code": "too_long",
78:- `limit` and `actual` are `null` unless the code is `too_long`.
84:| `too_long` | `brief` (2,000), `note` (500), `sms` (160), `email_subject` (80) | Over the limit. For `sms` and `email_subject` the length is counted after substituting the longest first name in the audience: the name with the most code points among the people the rule matches, with or without consent. |
89:| `unknown_field`, `operator_not_allowed`, `wrong_value_type`, `value_not_allowed`, `days_out_of_range`, `no_conditions`, `too_many_conditions` | `null` | The rule Claude produced was rejected. Item 5 owns these codes. The UI shows only `message`. |
143:| `lengths` | `content` is null | The worst-case length of each limited field, measured when the content was saved, with the limit. `email_body` has no limit and is not listed. It is not measured again on read: if a person with a longer name joins the audience later, the worker's check at send fails that one message as `too_long`. |
183:    { "channel": "sms", "reason": "rejected", "count": 1 }
195:| `rejected` | The provider refused the recipient (a 4xx other than 429). |
196:| `gave_up` | Every attempt failed. |
197:| `too_long` | The text exceeded the limit for this recipient when it was rendered at send. |
293:- **422** `validation_failed`: `brief` is `required` (empty after trimming) or `too_long` (limit 2,000).
--- the reasons table ---
| `rejected` | The provider refused the recipient (a 4xx other than 429). |
| `gave_up` | Every attempt failed. |
| `too_long` | The text exceeded the limit for this recipient when it was rendered at send. |
193-| `reason` | Meaning |
194-|---|---|
195:| `rejected` | The provider refused the recipient (a 4xx other than 429). |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
| `gave_up` | Every attempt failed. |
````

With:

````text
| `gave_up` | Every attempt failed: the provider throttled it, answered with a server error or did not answer, five times. The message may still have reached the person, because the provider can deliver a message and lose its answer. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- More than one worker process. The rate limiter lives in the process.
````

With:

````text
- More than one worker process. The rate limiter lives in the process.
- Sharing the send rate between campaigns. Messages go out in the order they became due, so a campaign approved during another waits for it, and a retry waits behind the first attempts that were due before it.
- A message that gave up may have been delivered. The provider can deliver a message and lose its answer on every attempt, and it offers no way to ask afterwards. Seen once in 8,002 messages under the default failure rates.
- A provider that is down. A message uses its five attempts in about 8 seconds on average and 15 at most, so an outage longer than that fails the messages the worker takes during it, and nothing sends them again.
````

</details>

**Bash**: Build, vet and run every sender test under the race detector after the review fixes, and re-check the spec lock

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; gofmt -l cmd internal; go build ./... && go vet ./... && go vet -tags integration ./... && echo BUILD_VET_OK; IP=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' work-item-11-docker-b0ce5f-test-db-1); TEST_DATABASE_URL="postgres://app:app@$IP:5432/app_test" go test -race -tags integration -p 1 -count=1 -v ./internal/sender/ > "$NEW/after-review-1.txt" 2>&1; echo "exit $?"; grep -E '^(--- FAIL|FAIL|ok|PASS|panic)|DATA RACE' "$NEW/after-review-1.txt"; echo "tests passing: $(grep -c -E '^--- PASS' "$NEW/after-review-1.txt")  failing: $(grep -c -E '^--- FAIL' "$NEW/after-review-1.txt")"; grep -E 'requests in|TestAMessageThatCannot' "$NEW/after-review-1.txt" | cut -c1-250; make verify-spec 2>&1 | grep -c ': OK'
````

<details><summary>Result (10 lines)</summary>

````text
BUILD_VET_OK
exit 0
PASS
ok  	github.com/bercats/smart-campaign-composer/internal/sender	17.152s
tests passing: 25  failing: 0
=== RUN   TestAMessageThatCannotBePreparedGivesUpAndBlocksNobody
--- PASS: TestAMessageThatCannotBePreparedGivesUpAndBlocksNobody (0.25s)
    worker_spec_test.go:1035: sms: 751 requests in 8.071370208s from the first arrival to the last; the requests after the first come at 92.92 a second over that time; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allowa
    worker_spec_test.go:1035: email: 624 requests in 6.808812959s from the first arrival to the last; the requests after the first come at 91.50 a second over that time; the largest (j - i + 1) - rate × (t_j - t_i).Seconds() over all pairs, the allo
9
````

</details>

**Bash**: Commit the review fixes, then rebuild this worktree's stack from scratch with a fresh database and provider

````bash
git add internal/sender/queue.go internal/sender/sender.go internal/sender/sender_test.go docs/API.md docs/PLAN.md && git commit -q -F - <<'EOF'
fix(sender): what the review found

Claim orders by next_attempt_at alone. Approval makes a whole campaign
due at one instant, and with id as a second sort key every claim read
and sorted all of those rows to take fifty: at 400,000 rows a scan and
a sort on disk, against 50 rows from the index now.

The transport that kept 100 idle connections is gone. Measured at 200
requests a second with slow answers among them, the default opened 21
connections for 2,000 requests and so did the tuned one.

A claim that fails waits a second before the next, not 100 ms. A
message that cannot be prepared has a test: it gives up when its
attempts are used up and holds nobody up.
… (cut; 23 lines in total)
````

<details><summary>Result (15 lines)</summary>

````text
67a65f7 fix(sender): what the review found
27032a1 feat(mockprovider): the failure mix is the default
9f3f711 test(sender): what the spec tests leave out
 Network work-item-11-docker-b0ce5f_default Resource is still in use 
 Volume work-item-11-docker-b0ce5f_dbdata Removed 
 Container work-item-11-docker-b0ce5f-web-1 Starting 
 Container work-item-11-docker-b0ce5f-worker-1 Started 
 Container work-item-11-docker-b0ce5f-web-1 Started 
health: 200
api running 
db running 5432/tcp
mockprovider running 
test-db running 5432/tcp
web running 127.0.0.1:8011->80/tcp
worker running
````

</details>

Review fixes are committed (`67a65f7`) and the stack is rebuilt from a fresh database. Re-running the 5,000-user campaign on the final code.

**Bash**: Run the 5,000-user campaign again on the final code and collect the rows, attempts, provider statistics and worker errors

````bash
B=http://localhost:8011/api; psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }
ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Herkese: sepetindeki ürünler için %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
curl -s -X POST $B/campaigns/$ID/audience >/dev/null
# As in the first run: the demo fake's rule is replaced by every city, so the audience is all 5,000 users.
psql_ -q -c "UPDATE campaigns SET rule = jsonb_build_object('conditions', jsonb_build_array(jsonb_build_object('field','city','op','in','value',(SELECT jsonb_agg(DISTINCT city) FROM users),'within_days',NULL)),'unmapped','[]'::jsonb) WHERE id = $ID"
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -N -X POST $B/campaigns/$ID/content -H 'Content-Type: application/json' -d "{\"content_version\":$V}" >/dev/null
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -X POST $B/campaigns/$ID/approve -H 'Content-Type: application/json' -d "{\"content_version\":$V}" | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c["audience"]; print("campaign", c["id"], c["status"], "matched", a["matched"], "sms", a["sms"], "email", a["email"])'
for i in $(seq 1 40); do
  line=$(psql_ -c "SELECT to_char(now() - c.approved_at, 'MI:SS') || ' ' || c.status || '  ' || (
… (cut; 19 lines in total)
````

<details><summary>Result (28 lines)</summary>

````text
campaign 1 sending matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
00:00 sending  email:pending=4154,sending=39,sent=11 sms:pending=3748,retry=1,sending=39,sent=10
00:10 sending  email:failed=11,pending=3154,retry=97,sending=34,sent=908 sms:failed=8,pending=2748,retry=112,sending=36,sent=894
00:20 sending  email:failed=20,pending=2154,retry=203,sending=14,sent=1813 sms:failed=17,pending=1748,retry=208,sending=16,sent=1809
00:30 sending  email:failed=32,pending=1104,retry=301,sending=58,sent=2709 sms:failed=26,pending=698,retry=299,sending=56,sent=2719
00:40 sending  email:failed=42,pending=104,retry=408,sending=44,sent=3606 sms:failed=29,retry=103,sending=40,sent=3626
00:51 sending  email:failed=43,retry=1,sent=4160 sms:failed=29,sent=3769
01:01 completed  email:failed=44,sent=4160 sms:failed=29,sent=3769
--- took ---
00:00:52.212505
--- rows by channel, status, reason ---
email|failed|gave_up|1
email|failed|rejected|43
email|sent|-|4160
email|skipped|-|796
sms|failed|rejected|29
sms|sent|-|3769
sms|skipped|-|1202
--- attempts per channel (rows not skipped): sum, and messages by attempts ---
email|4680|1x3778 2x381 3x41 4x3 5x1
sms|4216|1x3420 2x344 3x29 4x4 5x1
--- open or locked rows left ---
0|0
--- provider /stats ---
email {'delivered': 4161, 'duplicates_suppressed': 87, 'peak_per_second': 100, 'max_per_recipient': 1} requests 4680 {'dropped': 47, 'error_after': 41, 'error_before': 157, 'invalid_recipient': 43, 'ok': 3948, 'slow': 212, 'throttled': 232}
sms {'delivered': 3769, 'duplicates_suppressed': 79, 'peak_per_second': 100, 'max_per_recipient': 1} requests 4216 {'dropped': 39, 'error_after': 40, 'error_before': 126, 'invalid_recipient': 29, 'ok': 3571, 'slow': 198, 'throttled': 213}
--- worker log errors ---
0
````

</details>

**Bash**: Run the full test target in containers on the final code

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; make test > "$NEW/make-test-2.txt" 2>&1; echo "make test exit: $?"; grep -E '^(ok|FAIL|---|panic)|Test Files|Tests |: OK$' "$NEW/make-test-2.txt" | tail -24; LC_ALL=C git status --short
````

<details><summary>Result (22 lines)</summary>

````text
make test exit: 0
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.011s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.422s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.304s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.028s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.573s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.033s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.552s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.055s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.088s
[2m Test Files [22m [1m[32m1 passed[39m[22m[90m (1)[39m
[2m      Tests [22m [1m[32m2 passed[39m[22m[90m (2)[39m
````

</details>

`make test` is green on the final code. Writing up the plan and the decisions with the evidence from this session.

**Bash**: Read how finished items are recorded in the plan and what items 12 and 16 say, to place the notes from this item

````bash
sed -n '/^### 10. Mock provider/,/^### 11. Worker/p' docs/PLAN.md | tail -22; echo '=====ITEM 12====='; sed -n '/^### 12. Dashboard stream/,/^### 13/p' docs/PLAN.md; echo '=====ITEM 16 + 18====='; sed -n '/^### 16. Frontend/,/^### 17/p' docs/PLAN.md | head -20
````

<details><summary>Result (56 lines)</summary>

````text
**Build.**

- `POST /sms` and `POST /email`. `Idempotency-Key` is required. A repeated key replays the original result and is counted as a suppressed duplicate.
- Failure modes, with rates from env and deterministic under a seed:
  - 429 with `Retry-After`
  - 500 before processing
  - 500 or a dropped connection after the delivery is recorded
  - added latency
  - 400 for an invalid recipient
- It enforces its own 100 per second per channel and answers 429 above that.
- A ledger of deliveries by key and by recipient.
- `GET /stats`: delivered, suppressed duplicates, peak per second per channel.
- `POST /reset` for tests.
- Exposed as an `http.Handler`, so tests mount it in process.
- From item 7: the worker posts `{to, text}` to `/sms` and `{to, subject, html}` to `/email`, both already rendered for the recipient.

**Tests (ordinary).** Each failure mode, dedupe by key, rate enforcement, stats.

**Done when.** With failures switched on, the skeleton's naive worker visibly leaves messages unsent, and the stats endpoint shows what happened.

### 11. Worker (TDD)
=====ITEM 12=====
### 12. Dashboard stream, metrics, health

**Build.**

- `GET /campaigns/{id}/events`: one snapshot per second from a single GROUP BY query, in the shape defined in `docs/API.md`. The stream ends when the campaign completes.
- The same `delivery` object on `GET /campaigns/{id}`, and its three totals on each row of the list, which becomes summaries of the newest 50.
- `/metrics` in Prometheus format on api and worker:
  - LLM calls by purpose and outcome, validation failures by reason, LLM latency
… (cut; 56 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 11 | Worker | yes | L | todo |
````

With:

````text
| 11 | Worker | yes | L | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
- Decide whether a retry in flight counts as Waiting, as `docs/API.md` says now, or as Retrying (item 13, cut 6).

**Done when.**

- The bare page follows a running campaign live and survives a refresh.
````

With:

````text
- Decide whether a retry in flight counts as Waiting, as `docs/API.md` says now, or as Retrying (item 13, cut 6).

**From item 11.**

- A failed row has `last_error`, one of `rejected`, `gave_up` and `too_long`, so the failures of `delivery` are one GROUP BY. A row skipped at send looks like one skipped at approval, except that its `attempts` is 1.
- A retry in flight is a `sending` row with `attempts` above 1. That is what the Waiting or Retrying decision can count.
- `completed_at` is set by the worker, up to a second after the last message ended, in `campaign.Complete`.
- Retries wait behind the first attempts that were due before them. In a run of 8,002 messages "retry" grew to about 400 on each channel and drained in the last ten seconds, so near the end the rate is the rate of 
… (cut; 15 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**From item 9.** Approve sends the `content_version` of the campaign the dialog shows.
````

With:

````text
**From item 11.** A message that `gave_up` may have reached the person: the provider can deliver it and lose the answer every time. The dashboard's words for it should say that sending was given up, not that nothing arrived. "Retrying" stays high until the first attempts are through and falls at the end.

**From item 9.** Approve sends the `content_version` of the campaign the dialog shows.
````

</details>

**Bash**: Locate the status and evidence lines of the decisions this item fills in

````bash
grep -n 'Status:\*\* planned\|Status:\*\* the approval guard\|Status:\*\* rails built\|To fill' DECISIONS.md | cut -c1-200; echo '--- last small decision row number ---'; grep -n -o '^| 3[0-9] |' DECISIONS.md | tail -3; grep -n 'Cost, and when to revisit.\*\* A 429 counts' DECISIONS.md | cut -c1-80
````

<details><summary>Result (12 lines)</summary>

````text
8:- **Evidence**, once filled, is concrete: test file paths, red and green commit hashes, numbers from runs. "To fill" marks what is still owed.
197:- **To fill:** first-attempt valid rates from the evals (item 8).
356:**Status:** planned. **Evidence.** To fill.
386:**Status:** the approval guard is built (item 9); the worker's guards are item 11. **Evidence.** The first row: twenty concurrent approvals leave one row for each (user, channel) and one `approved
412:**Status:** planned. **Evidence.** To fill: retry policy spec tests.
541:**Status:** planned. The contract and the brief are written (item 3), the handoff is reviewed and accepted with cuts (item 13), and the skeleton's bare page (item 1) already follows the projection
589:**Status:** rails built in item 4; four of the six parts are done (items 5, 6, 7 and 9), two are planned. **Evidence.** To fill: the red and green commits of the other two parts.
--- last small decision row number ---
56:| 34 |
57:| 35 |
58:| 36 |
410:**Cost, and when to revisit.** A 429 counts as an attempt, so sustained thro
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** planned. **Evidence.** To fill.

## 11. Delivery semantics and duplicate prevention
````

With:

````text
**Status:** built in item 11 (`4107feb`). **Evidence.**

- `Claim` in `internal/sender/queue.go` is one statement: a CTE picks the due rows `FOR UPDATE SKIP LOCKED`, and the UPDATE makes them `sending`, sets `locked_at` and raises `attempts`.
- `TestConcurrentClaimersNeverReceiveTheSameRow` (`internal/sender/worker_spec_test.go`): 16 claimers take 400 rows in batches of 7, and no row comes back twice. `TestClaimPassesOverARowAnotherClaimIsTakingAndDoesNotWait` holds one row's lock in a transaction, and the claim returns the other three at once. Without `SKIP LOCKED`, and without the row lock, these tests failed.
- **The review found a sort over the whole backlog.** The claim ordered by `next_attempt_at, id`. Approval makes a whole campaign due at one instant, so every claim read and 
… (cut; 8 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** the approval guard is built (item 9); the worker's guards are item 11. **Evidence.**
````

With:

````text
**Status:** built (items 9 and 11). **Evidence.**
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
 To fill: the chaos run asserted at the provider ledger.
````

With:

````text


The worker's rows (item 11, `4107feb`), asserted at the provider's ledger by tests in `internal/sender/`:

- **Two workers claim one row:** decision 10.
- **Crash after the provider accepted:** `TestAReapedMessageIsSentAgainWithTheSameKeyAndTheProviderSuppressesIt` plays a worker that died after its request arrived. The row ends `sent` after two attempts, the ledger has one line and the provider counts one suppressed duplicate.
- **Reaper and a stalled worker:** `TestFinalizeWithAStaleAttemptNumberChangesNothing` compares the whole row before and after the stale write. Without the `attempts` fence, and without the status fence, it failed.
- **The chaos run:** `TestChaosRunWithEveryFailureModeOn`, 606 users, every failure of the provider at 8 to 10 percent, 1,375 requests. No key and no 
… (cut; 11 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** planned. **Evidence.** To fill: retry policy spec tests.
````

With:

````text
Two costs seen in item 11. The five attempts are used up in about 8 seconds on average and 15 at most, since the waits are at most 1, 2, 4 and 8 seconds. A provider that is down for longer fails every message the worker takes meanwhile. Eight attempts would cover about a minute on average; a locked test pins the five, so this is a question to the human (2026-12-02). And a retry waits behind the first attempts that were due before it, so a `Retry-After` is a minimum: in a run of 8,002 messages the retries were sent in the last ten seconds.

**Status:** built in item 11. **Evidence.**

- `Policy.Next` in `internal/sender/policy.go` is a pure function. Stubs `1d9eca5`, red `ecb471b`, green `4107feb`.
- The spec tests in `internal/sender/policy_spec_test.go`: 24 statuses crossed with six 
… (cut; 8 lines in total)
````

</details>

Decisions 10 to 12 now carry their evidence. Finishing the smaller decisions and the testing record, then the spec-writer note, the export and the merge.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
A strict cap needs a burst of about one, and a single process keeps the limit exact without shared state. Scaling out means moving the bucket to shared storage. |
````

With:

````text
A strict cap needs a burst of about one, and a single process keeps the limit exact without shared state. Scaling out means moving the bucket to shared storage. Built in item 11 (`4107feb`): the wait is in the channel's one goroutine, not in each attempt's own, so after a stall one token is waiting and the requests cannot bunch. How the cap is proved is row 37. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
asserts the exact rows of every fixture user. The check at send is item 11. |
````

With:

````text
asserts the exact rows of every fixture user. The check at send is built (item 11, `4107feb`): the worker reads the consent with the recipient right before the request, and `TestConsentRevokedAfterApprovalEndsAsSkipped` (`internal/sender/worker_spec_test.go`) sees the row end `skipped` with no line in the provider's ledger. Without the check, and with the SMS consent read for both channels, it failed. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
and consent and length are re-checked against current user data. The exact text sent is not stored per message. |
````

With:

````text
and consent and length are re-checked against current user data. The exact text sent is not stored per message. Built in item 11: `TestTheRequestIsTheRenderedCopyUnderTheMessageID` (`internal/sender/sender_test.go`) compares the request with what the preview renders, and `TestATextTooLongForTheRecipientFails` sees a name that makes the SMS 167 characters end as `too_long` with nothing sent. |
````

</details>

**Bash**: Print the end of the last small-decision row and the testing decision's status line, to anchor the next edits exactly

````bash
python3 - <<'EOF'
s=open('DECISIONS.md').read()
i=s.index('| 36 | How the mock provider fails')
j=s.index('\n', i)
print(repr(s[j-140:j+60]))
k=s.index('**Status:** rails built in item 4')
print(repr(s[k:k+260]))
EOF
````

<details><summary>Result (2 lines)</summary>

````text
' when a reused connection is dropped (one call, two requests at the server, measured), and that second request never waits on the limiter. |\n\n## 1. Two Claude calls\n\n**Context.** One brief has to prod'
'**Status:** rails built in item 4; four of the six parts are done (items 5, 6, 7 and 9), two are planned. **Evidence.** To fill: the red and green commits of the other two parts.\n\nFrom item 9, idempotent approval:\n\n- **Stubs `ad4d1dc`, red `19898a8`, green `0d'
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
 when a reused connection is dropped (one call, two requests at the server, measured), and that second request never waits on the limiter. |

## 1. Two Claude calls
````

With:

````text
 when a reused connection is dropped (one call, two requests at the server, measured), and that second request never waits on the limiter. |
| 37 | How the rate cap is proved | The chaos run times every request on arrival, retries included. For any two requests of a channel, the number from one to the other is at most 100 × the seconds between them + 11. The same bound is checked on the ledger and on the provider's own per-second counter. | The first version of the test allowed 115 requests in a second and 220 deliveries in two. Those were round numbers of the agent's, 15 and 10 percent, and proved little; the human asked for a tighter check before locking (2026-12-02). A bound in a fixed number of requests gets tighter as the window grows: 111 in any second, about 101.4 a second over the 
… (cut; 5 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Status:** rails built in item 4; four of the six parts are done (items 5, 6, 7 and 9), two are planned. **Evidence.** To fill: the red and green commits of the other two parts.

From item 9, idempotent approval:
````

With:

````text
**Status:** rails built in item 4; all six parts are done (items 5, 6, 7, 9 and 11). **Evidence.**

From item 11, the retry policy and duplicate prevention:

- **Stubs `1d9eca5`, red `ecb471b`, green `4107feb`.** The red commit holds the two spec files and two new lines in `spec-tests.lock`, and nothing else.
- **The human approved the stubs first.** They were shown with eleven points they decided beyond the plan (decision 38), and the spec-writer started only after "Yes, go ahead".
- **One `spec-writer` run, three writes.** It got the `go doc` of the stubs and of the mock provider, the schema, the fixture, the item's spec list and four lines of the case, and no function body. Before locking, the human questioned the pace check, and the same run rewrote that check (decision 37) and then 
… (cut; 14 lines in total)
````

</details>

**Bash**: Find where the docs say that a correction can continue the spec-writer's run, which this session found to need a deleted file first

````bash
grep -n 'continue the same run\|cannot overwrite\|delete the unlocked' .claude/agents/spec-writer.md docs/PLAN.md DECISIONS.md CLAUDE.md | cut -c1-220
````

<details><summary>Result (4 lines)</summary>

````text
docs/PLAN.md:200:- The save is fenced by the lease, so a stale stream cannot overwrite a newer one.
DECISIONS.md:611:**Cost, and when to revisit.** A spec test can be wrong; the fix is a separate, approved commit. The lock is tamper-evident, not tamper-proof: a lock that was rewritten or emptied by hand passes `make ve
DECISIONS.md:619:- **One `spec-writer` run, three writes.** It got the `go doc` of the stubs and of the mock provider, the schema, the fixture, the item's spec list and four lines of the case, and no function body. Befor
.claude/agents/spec-writer.md:3:description: Writes the spec tests (*_spec_test.go) for one Go package from its contract alone. Use only at step 2 of the TDD protocol in docs/PLAN.md. Put everything it needs in the promp
````

</details>

**Bash**: Print the exact sentences about correcting a spec file, in the agent definition and in the decisions

````bash
python3 - <<'EOF'
s=open('.claude/agents/spec-writer.md').read()
i=s.index('For a correction, continue'); print(repr(s[i-80:i+190]))
i=s.index('If you are asked to correct a file'); print(repr(s[i:i+330]))
d=open('DECISIONS.md').read()
i=d.index('A new `spec-writer` run cannot overwrite'); print(repr(d[i-40:i+160]))
EOF
````

<details><summary>Result (3 lines)</summary>

````text
'nction body. It has no shell, so run gofmt and the tests on its files yourself. For a correction, continue the same run with SendMessage, or delete the unlocked file first, since a new run cannot overwrite a file it did not write.\ntools: Write\n---\n\nYou write the spec te'
'If you are asked to correct a file, for example after a compile error, write the whole file\nagain. That works only for a file you wrote in this run. If the write is refused, say so and\nstop; the caller has to delete the file or continue the run that wrote it.\n\n## Your reply\n\n1. The files you wrote.\n2. Each "Spec tests" entry, wi'
'. The hook needs `python3` on the host. A new `spec-writer` run cannot overwrite a file it did not write, so a correction continues the run that wrote the file.\n\n**Status:** rails built in item 4; all'
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/.claude/agents/spec-writer.md`

<details><summary>Change</summary>

Replaced:

````text
For a correction, continue the same run with SendMessage, or delete the unlocked file first, since a new run cannot overwrite a file it did not write.
````

With:

````text
For a correction, keep a copy of the unlocked file, delete it, and continue the same run with SendMessage. It cannot read, so it cannot overwrite a file that exists, not even one it wrote earlier in the same run. Diff its new file against your copy.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/.claude/agents/spec-writer.md`

<details><summary>Change</summary>

Replaced:

````text
If you are asked to correct a file, for example after a compile error, write the whole file
again. That works only for a file you wrote in this run. If the write is refused, say so and
stop; the caller has to delete the file or continue the run that wrote it.
````

With:

````text
If you are asked to correct a file, for example after a compile error, write the whole file
again, the same as before apart from the correction. That works only when the file is no
longer there: you cannot read, so a write over a file that exists is refused, also over one
you wrote yourself. If the write is refused, say so and stop; the caller has to delete the
file and continue this run.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
A new `spec-writer` run cannot overwrite a file it did not write, so a correction continues the run that wrote the file.
````

With:

````text
The `spec-writer` cannot read, so it cannot overwrite a file that exists, not even its own (item 11): for a correction the unlocked file is copied, deleted and written again by the run that wrote it, and the new file is diffed against the copy.
````

</details>

**Bash**: Show what is uncommitted, what main has gained since this branch started, and which files both sides changed

````bash
LC_ALL=C git status --short; LC_ALL=C git diff --stat | tail -6; echo '--- main since this branch started ---'; LC_ALL=C git fetch -q 2>/dev/null; LC_ALL=C git log --oneline a147911..main | head -20; echo '--- files main changed that this branch also changed ---'; comm -12 <(LC_ALL=C git diff --name-only a147911..main | sort) <(LC_ALL=C git diff --name-only a147911..HEAD | sort; LC_ALL=C git diff --name-only | sort)
````

<details><summary>Result (22 lines)</summary>

````text
M .claude/agents/spec-writer.md
 M DECISIONS.md
 M docs/PLAN.md
 .claude/agents/spec-writer.md |  8 ++++---
 DECISIONS.md                  | 51 ++++++++++++++++++++++++++++++++++++-------
 docs/PLAN.md                  | 14 +++++++++++-
 3 files changed, 61 insertions(+), 12 deletions(-)
--- main since this branch started ---
6a81621 docs: export the content screen session (work item 15)
d997ed0 docs: item 15 done; the plan, decision 21 and the notes for items 16, 11 and 12 carry it
b21406b feat(web): the campaign page shows the Messages screen; the bare steps keep approval and delivery
8efe7c9 feat(web): the handoff's Messages screen
3159dab feat(content): the handoff's email layout replaces the placeholder
6020e4d docs: export the frontend foundation session again, with its second prompt
96f7037 docs: the list row's departure from H1 is kept; a report of looping text was the demo's three failures
735cefa docs: export the frontend foundation session (work item 14)
5abe869 docs: item 14 done; the plan, decision 21 and the notes for the content screen carry it
5029a6f feat(web): the handoff's Home and Audience screens in a campaign shell
--- files main changed that this branch also changed ---
CLAUDE.md
docs/API.md
docs/PLAN.md
````

</details>

**Bash**: Commit the docs, check how main has been merged before, and read the notes other sessions left on main for this item

````bash
git add .claude/agents/spec-writer.md DECISIONS.md docs/PLAN.md && git commit -q -F - <<'EOF'
docs: item 11 done; the plan, decisions 10 to 14, 16, 22, 37 and 38 carry it

The plan marks the worker done and leaves notes for the dashboard
items. Decisions 10, 11 and 12 have their evidence: the claim and the
sort the review found, the ledger of the chaos run and of two runs of
5,000 users, the attempts a message needed. Decision 37 is how the
rate cap is proved, decision 38 what the stubs decided, and decision
22 has the red and green commits and the 32 broken guards.

The spec-writer cannot overwrite a file, not even its own: its
description and the decisions say how a correction is made.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
… (cut; 16 lines in total)
````

<details><summary>Result (9 lines)</summary>

````text
b202cdb docs: item 11 done; the plan, decisions 10 to 14, 16, 22, 37 and 38 carry it
67a65f7 fix(sender): what the review found
27032a1 feat(mockprovider): the failure mix is the default
--- merges on main? ---
82d79d4 Merge branch 'refs/heads/claude/elegant-snyder-eb0f22' into claude/regeneration-race-condition-273126
5d09df5 Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
--- what item 15 left for item 11 and 12 on main ---
21:+- **Until item 14,** every backend item keeps the skeleton's bare page able to complete the flow. From item 14 on that is `web/src/BareSteps.vue`, until items 15 and 16 replace it.
54:+- **`content.Email` kept its signature,** so the worker of item 11 calls it as before. Only the bytes changed: the handoff's sample comes out at 2,226.
````

</details>

Docs are committed (`b202cdb`). Main has moved on with items 14 and 15, so I'm merging it into this branch, which keeps the red and green commit hashes the decisions cite.

**Bash**: Merge main into this branch and list any conflicts

````bash
LC_ALL=C git merge main --no-edit 2>&1 | tail -15; echo '--- status ---'; LC_ALL=C git status --short | head -30
````

<details><summary>Result (39 lines)</summary>

````text
Auto-merging CLAUDE.md
CONFLICT (content): Merge conflict in CLAUDE.md
Auto-merging DECISIONS.md
CONFLICT (content): Merge conflict in DECISIONS.md
Auto-merging docs/API.md
CONFLICT (content): Merge conflict in docs/API.md
Auto-merging docs/PLAN.md
Automatic merge failed; fix conflicts and then commit the result.
--- status ---
UU CLAUDE.md
UU DECISIONS.md
A  ai-sessions/16-frontend-foundation-audience.md
A  ai-sessions/17-frontend-content-screen.md
UU docs/API.md
M  docs/PLAN.md
M  internal/content/email.go
M  internal/content/email.html
M  internal/content/email_test.go
M  internal/httpapi/content_test.go
M  web/src/App.vue
A  web/src/AppIcon.vue
A  web/src/AudienceStep.vue
A  web/src/BareSteps.vue
M  web/src/CampaignPage.vue
A  web/src/CharCounter.vue
A  web/src/ConfirmDialog.vue
A  web/src/ContentStep.vue
A  web/src/DemoBanner.vue
A  web/src/DropMenu.vue
M  web/src/HomePage.vue
… (cut; 39 lines in total)
````

</details>

**Bash**: Show each conflict region in the three conflicted files

````bash
for f in CLAUDE.md docs/API.md DECISIONS.md; do echo "=================== $f: $(grep -c '^<<<<<<<' $f) conflict(s)"; awk '/^<<<<<<< /{p=1} p{print NR": "substr($0,1,330)} /^>>>>>>> /{p=0; print "----"}' "$f"; done
````

<details><summary>Result (29 lines)</summary>

````text
=================== CLAUDE.md: 1 conflict(s)
10: <<<<<<< HEAD
11: **Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/eval
12: =======
13: **Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/eval
14: 
15: **Frontend.** Home, the Audience step and the Messages step are the handoff's design, inside the campaign shell (items 14 and 15). The approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until item 16: "Review and send" shows its "Approve and send" under the messages.
16: >>>>>>> main
----
=================== docs/API.md: 1 conflict(s)
460: <<<<<<< HEAD
461: | `web/src/api.ts` | Types follow the Go structs | Types written from this file | 14 |
462: =======
463: | Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
464: >>>>>>> main
----
=================== DECISIONS.md: 1 conflict(s)
39: <<<<<<< HEAD
40: | 8 | Email: text from Claude, fixed layout | Claude returns a subject and a plain-text body. The layout is fixed and email-safe, comes from the Claude Design handoff, and is embedded as `html/template` with the text passed as data. | Text passed as data is escaped automatically, what is previewed is what is sent, and one layout
41: | 13 | Rate limiting | One `x/time/rate` limiter per channel, 100 per second, burst 1, in exactly one worker process. Every request waits on it, retries included. | A strict cap needs a burst of about one, and a single process keeps the limit exact without shared state. Scaling out means moving the bucket to shared storage. Buil
42: | 14 | Consent enforcement | In backend SQL at materialization and again at send, never in the rule. Users without consent get a `skipped` row. | The rule cannot remove a filter it never contained, and the second check covers a revocation between approval and send. Materialization is built (item 9, `0d5897d`): the statement that
43: | 16 | Rendering at send time | Each message is 
… (cut; 29 lines in total)
````

</details>

**Bash**: Read main's versions of the conflicted places: the decision row numbers, the changed row, the status paragraph and the contract table

````bash
echo '--- small-decision row numbers on main ---'; LC_ALL=C git show main:DECISIONS.md | grep -o '^| [0-9]* |' | tr '\n' ' '; echo; echo '--- row 8: what main changed (tail of the line) ---'; LC_ALL=C git show main:DECISIONS.md | grep '^| 8 |' | rev | cut -c1-600 | rev; echo; echo '--- CLAUDE.md status paragraph on main ---'; LC_ALL=C git show main:CLAUDE.md | sed -n 10,12p; echo '--- docs/API.md differences table on main ---'; LC_ALL=C git show main:docs/API.md | sed -n '/^| Area | Skeleton today/,/^$/p'
````

<details><summary>Result (20 lines)</summary>

````text
--- small-decision row numbers on main ---
| 8 | | 13 | | 14 | | 16 | | 17 | | 18 | | 23 | | 24 | | 25 | | 26 | | 27 | | 28 | | 29 | | 30 | | 31 | | 32 | | 33 | | 34 | | 35 | | 36 | 
--- row 8: what main changed (tail of the line) ---
e, `content.Email` gives `design/email/email-sample.html` byte for byte, 2,226 bytes, once the sample's paragraph markers and its `lang` attribute are taken out (item 13, cut 5). `html/template` drops the comments of a layout's text, and the wrapper is one, so its two halves are constants handed over as `template.HTML`; `TestEmailKeepsTheOutlookWrapper` in `internal/content/email_test.go` finds each half once, around the paragraphs, and finds `<!--[if mso]>` written in a subject or a body come out escaped. `TestEmailPreview` now compares the preview with the sender's two calls byte for byte. |

--- CLAUDE.md status paragraph on main ---
**Status.** The flow runs end to end. The audience is real (item 5) and its rule comes from Claude, or from the demo fake when no key is set (item 6). The copy comes from the same model layer: streamed, validated against the limits, saved, and editable (item 7). The model and effort of both calls come from the eval in `docs/evals.md` (item 8). Approval is idempotent and queues the rule's audience, with `skipped` rows where consent is missing, and a campaign can be cancelled before it (item 9). The mock provider keeps a ledger and can fail in six ways, by rates from env that are all 0 until the worker can survive them (item 10). The email layout is the handoff's (item 15), and the worker is the skeleton's until item 11. The status of every item is in `docs/PLAN.md`. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the same change.

**Frontend.** Home, the Audience step and the Messages step are the handoff's design, inside the campaign shell (items 14 and 15). The approval and the delivery are still the skeleton's bare steps, in `web/src/BareSteps.vue`, until item 16: "Review and send" shows its "Approve and send" under the messages.
--- docs/API.md differences table on main ---
| Area | Skeleton today | Contract | Applied by |
|---|---|---|---|
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at` | `completed_at` | 11 |
| | | `delivery` | 12 |
| List | Summaries, newest 50, without `delivery` | The delivery 
… (cut; 20 lines in total)
````

</details>

*Progress note:* Conflicts are confined to three doc files; I'm backing out my table-row edits, merging cleanly, and reapplying them.

**Bash**: Abort the merge and confirm the branch is back at its last commit with a clean tree

````bash
LC_ALL=C git merge --abort && LC_ALL=C git status --short | head -5; LC_ALL=C git log --oneline -1
````

<details><summary>Result (1 lines)</summary>

````text
b202cdb docs: item 11 done; the plan, decisions 10 to 14, 16, 22, 37 and 38 carry it
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Scaling out means moving the bucket to shared storage. Built in item 11 (`4107feb`): the wait is in the channel's one goroutine, not in each attempt's own, so after a stall one token is waiting and the requests cannot bunch. How the cap is proved is row 37. |
````

With:

````text
Scaling out means moving the bucket to shared storage. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
asserts the exact rows of every fixture user. The check at send is built (item 11, `4107feb`): the worker reads the consent with the recipient right before the request, and `TestConsentRevokedAfterApprovalEndsAsSkipped` (`internal/sender/worker_spec_test.go`) sees the row end `skipped` with no line in the provider's ledger. Without the check, and with the SMS consent read for both channels, it failed. |
````

With:

````text
asserts the exact rows of every fixture user. The check at send is item 11. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The exact text sent is not stored per message. Built in item 11: `TestTheRequestIsTheRenderedCopyUnderTheMessageID` (`internal/sender/sender_test.go`) compares the request with what the preview renders, and `TestATextTooLongForTheRecipientFails` sees a name that makes the SMS 167 characters end as `too_long` with nothing sent. |
````

With:

````text
The exact text sent is not stored per message. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The mock provider keeps a ledger and fails in six ways, by rates from env whose defaults are a realistic mix (items 10 and 11). The worker claims batches with `SKIP LOCKED`, retries by outcome under the message id as the idempotency key, checks consent and length again at send, paces each channel at 100 a second, takes back stale claims and completes the campaign (item 11). The email layout is a placeholder until item 15.
````

With:

````text
The mock provider keeps a ledger and can fail in six ways, by rates from env that are all 0 until the worker can survive them (item 10). The email layout is a placeholder until item 15, and the worker is the skeleton's until item 11.
````

</details>

**Bash**: Amend the docs commit with the backed-out rows and status paragraph, then merge main again and list remaining conflicts

````bash
LC_ALL=C git diff a147911 --stat -- CLAUDE.md | tail -1; echo "(nothing above = CLAUDE.md is back at the text this branch started from)"; git add DECISIONS.md CLAUDE.md && git commit -q --amend -F - <<'EOF'
docs: item 11 done; the plan and decisions 10, 11, 12, 22, 37 and 38 carry it

The plan marks the worker done and leaves notes for the dashboard
items. Decisions 10, 11 and 12 have their evidence: the claim and the
sort the review found, the ledger of the chaos run and of two runs of
5,000 users, the attempts a message needed. Decision 37 is how the
rate cap is proved, decision 38 what the stubs decided, and decision
22 has the red and green commits and the 32 broken guards.

The spec-writer cannot overwrite a file, not even its own: its
description and the decisions say how a correction is made.

The status paragraph of CLAUDE.md is back at main's text here, so that
main merges without a conflict in it. The commit after the merge sets
… (cut; 20 lines in total)
````

<details><summary>Result (6 lines)</summary>

````text
(nothing above = CLAUDE.md is back at the text this branch started from)
0fab72d docs: item 11 done; the plan and decisions 10, 11, 12, 22, 37 and 38 carry it
67a65f7 fix(sender): what the review found
CONFLICT (content): Merge conflict in docs/API.md
Automatic merge failed; fix conflicts and then commit the result.
UU docs/API.md
````

</details>

**Bash**: Show the contract table with the conflict markers exactly as they are on disk

````bash
sed -n '/^| Area | Skeleton today/,/^>>>>>>> main/p' docs/API.md | cat -A | cut -c1-200 | sed 's/\$$//'
````

<details><summary>Result (2 lines)</summary>

````text
cat: illegal option -- A
usage: cat [-belnstuv] [file ...]
````

</details>

**Bash**: Show the contract table with the conflict markers as they are on disk

````bash
sed -n '/^| Area | Skeleton today/,/^>>>>>>> main/p' docs/API.md | cut -c1-210
````

<details><summary>Result (12 lines)</summary>

````text
| Area | Skeleton today | Contract | Applied by |
|---|---|---|---|
| Campaign | `id`, `brief`, `status`, `generating`, `rule`, `audience`, `content`, `content_version`, `lengths`, `created_at`, `approved_at`, `completed_at` | `delivery` | 12 |
| List | Summaries, newest 50, without `delivery` | The delivery totals | 12 |
| Email preview | A placeholder layout | The layout of the design handoff | 15 |
| Events | `{status, counts}`; never closes | `{status, completed_at, delivery}`; closes after sending | 12 |
| Health | `{status, llm, scenarios}`, always 200 | 503 without the database | 12 |
<<<<<<< HEAD
| `web/src/api.ts` | Types follow the Go structs | Types written from this file | 14 |
=======
| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
>>>>>>> main
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
<<<<<<< HEAD
| `web/src/api.ts` | Types follow the Go structs | Types written from this file | 14 |
=======
| Schema | | `completed_at`; `last_error` holds a failure reason code for failed rows | 11 |
>>>>>>> main
````

With:

````text

````

</details>

**Bash**: Confirm no conflict markers remain, commit the merge, and check the merged plan, the build and the spec lock

````bash
grep -c '^<<<<<<<\|^=======$\|^>>>>>>>' docs/API.md CLAUDE.md DECISIONS.md docs/PLAN.md; git add docs/API.md && LC_ALL=C git commit -q --no-edit && LC_ALL=C git log --oneline -3; echo '--- status table and merged notes in the plan ---'; grep -n '^| 1[1-6] |' docs/PLAN.md; grep -n 'From item 11\|From item 15\|From item 14' docs/PLAN.md | head; echo '--- gofmt, build, vet ---'; gofmt -l cmd internal; go build ./... && go vet ./... && go vet -tags integration ./... && echo BUILD_VET_OK; make verify-spec 2>&1 | grep -c ': OK'
````

<details><summary>Result (20 lines)</summary>

````text
docs/API.md:0
DECISIONS.md:0
docs/PLAN.md:0
CLAUDE.md:0
dd08b9a Merge branch 'main' into claude/work-item-11-docker-b0ce5f
0fab72d docs: item 11 done; the plan and decisions 10, 11, 12, 22, 37 and 38 carry it
67a65f7 fix(sender): what the review found
--- status table and merged notes in the plan ---
32:| 11 | Worker | yes | L | done |
33:| 12 | Dashboard stream, metrics, health | no | S | todo |
34:| 13 | Design handoff review | no | S | done |
35:| 14 | Frontend: foundation, brief, audience | no | M | done |
36:| 15 | Frontend: content screen and email layout | no | L | done |
37:| 16 | Frontend: approval, dashboard, states | no | M | todo |
48:- **Until item 14,** every backend item keeps the skeleton's bare page able to complete the flow. From item 14 on that is `web/src/BareSteps.vue`, until items 15 and 16 replace it.
547:**From item 11.**
685:**From item 11.** A message that `gave_up` may have reached the person: the provider can deliver it and lose the answer every time. The dashboard's words for it should say that sending was given up, not that nothing arrived. "Retrying" stays high until the first attempts are through and falls at the end.
--- gofmt, build, vet ---
BUILD_VET_OK
9
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The mock provider keeps a ledger and can fail in six ways, by rates from env that are all 0 until the worker can survive them (item 10). The email layout is the handoff's (item 15), and the worker is the skeleton's until item 11.
````

With:

````text
The mock provider keeps a ledger and fails in six ways, by rates from env whose defaults are a realistic mix (items 10 and 11). The worker claims batches with `SKIP LOCKED`, retries by outcome under the message id as the idempotency key, checks consent and length again at send, paces each channel at 100 a second, takes back stale claims and completes the campaign (item 11). The email layout is the handoff's (item 15).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Scaling out means moving the bucket to shared storage. |
````

With:

````text
Scaling out means moving the bucket to shared storage. Built in item 11 (`4107feb`): the wait is in the channel's one goroutine, not in each attempt's own, so after a stall one token is waiting and the requests cannot bunch. How the cap is proved is row 37. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
asserts the exact rows of every fixture user. The check at send is item 11. |
````

With:

````text
asserts the exact rows of every fixture user. The check at send is built (item 11, `4107feb`): the worker reads the consent with the recipient right before the request, and `TestConsentRevokedAfterApprovalEndsAsSkipped` (`internal/sender/worker_spec_test.go`) sees the row end `skipped` with no line in the provider's ledger. Without the check, and with the SMS consent read for both channels, it failed. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The exact text sent is not stored per message. |
````

With:

````text
The exact text sent is not stored per message. Built in item 11: `TestTheRequestIsTheRenderedCopyUnderTheMessageID` (`internal/sender/sender_test.go`) compares the request with what the preview renders, and `TestATextTooLongForTheRecipientFails` sees a name that makes the SMS 167 characters end as `too_long` with nothing sent. |
````

</details>

**Bash**: Commit the re-applied doc lines, then run the full test target on the merged tree

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; git add CLAUDE.md DECISIONS.md && git commit -q -F - <<'EOF'
docs: the status paragraph and decisions 13, 14 and 16 carry item 11

After the merge of main: CLAUDE.md says what the worker does and that
the provider fails by default, next to main's line on the email layout.
Decisions 13, 14 and 16 name the tests of the limiter, of consent at
send and of rendering at send.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
LC_ALL=C git log --oneline -2; make test > "$NEW/make-test-3.txt" 2>&1; echo "make test exit: $?"; grep -E '^(ok|FAIL|---|panic)|Test Files|Tests |: OK$' "$NEW/make-test-3.txt" | tail -16
````

<details><summary>Result (19 lines)</summary>

````text
2eccce9 docs: the status paragraph and decisions 13, 14 and 16 carry item 11
dd08b9a Merge branch 'main' into claude/work-item-11-docker-b0ce5f
make test exit: 0
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.013s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.425s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.315s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.003s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.026s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.553s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.031s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.564s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.055s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.165s
[2m Test Files [22m [1m[32m4 passed[39m[22m[90m (4)[39m
[2m      Tests [22m [1m[32m12 passed[39m[22m[90m (12)[39m
````

</details>

`make test` is green on the merged tree. One end-to-end check remains: the merged frontend from items 14 and 15 together with the new worker, on a fresh stack.

**Bash**: Rebuild the merged stack from scratch and run the case's example brief through the API to completion under the default failure rates

````bash
docker compose down --volumes 2>&1 | tail -1; docker compose up --build -d 2>&1 | tail -2; for i in $(seq 1 60); do code=$(curl -s -o /dev/null -w '%{http_code}' -m 2 http://localhost:8011/api/health); [ "$code" = "200" ] && break; sleep 1.5; done; echo "health: $code"
B=http://localhost:8011/api; psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }
BRIEF="Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d "$(python3 -c 'import json,sys; print(json.dumps({"brief": sys.argv[1]}))' "$BRIEF")" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
curl -s -X POST $B/campaigns/$ID/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); a=c["audience"]; print("audience:", c["status"], a["matched"], a["sms"], a["email"])'
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -N -X POST $B/campaigns/$ID/content -H 'Content-Type: application/json' -d "{\"content_version\":$V}" | tail -1 | python3 -c 'import sys,json; e=json.loads(sys.stdin.read()); print("content:", e["type"])'
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -o /dev/null -w 'approve: %{http_code}\n' -X POST $B/campaigns/$ID/approve -H 'Content-Type: application/json' -d "{\"content_version\":$V}"
… (cut; 13 lines in total)
````

<details><summary>Result (16 lines)</summary>

````text
Network work-item-11-docker-b0ce5f_default Removed 
 Container work-item-11-docker-b0ce5f-worker-1 Started 
 Container work-item-11-docker-b0ce5f-web-1 Started 
health: 200
audience: audience_ready 472 {'reachable': 380, 'no_consent': 92} {'reachable': 401, 'no_consent': 71}
content: validated
approve: 200
completed|7.2 s
email|failed|rejected|5
email|sent|-|396
email|skipped|-|71
sms|failed|rejected|5
sms|sent|-|375
sms|skipped|-|92
email {'delivered': 396, 'duplicates_suppressed': 11, 'peak_per_second': 100, 'max_per_recipient': 1}
sms {'delivered': 375, 'duplicates_suppressed': 11, 'peak_per_second': 100, 'max_per_recipient': 1}
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8011/campaigns/1"}}, {"name": "get_page_text", "input": {"max_chars": 1800}}, {"name": "read_console_messages", "input": {"`

**Bash**: Read the saved note on exporting a session and the export tooling's usage

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/export-the-session-yourself.md; echo '=== ai-sessions ==='; ls ai-sessions/ | tail -12; sed -n 1,40p ai-sessions/render.py | head -60; ls ai-sessions/*.md | head -3; cat ai-sessions/README.md 2>/dev/null | head -40
````

<details><summary>Result (75 lines)</summary>

````text
---
name: export-the-session-yourself
description: "The end-of-session export to ai-sessions/ needs no zip from the user; export_transcript(\"self\") writes it to ~/Downloads"
metadata:
  node_type: memory
  type: reference
  originSessionId: dee38c37-0b83-4464-b588-08af416d2142
  modified: 2026-12-02T09:04:47.871Z
---

The session protocol in `docs/PLAN.md` ends with an export to `ai-sessions/NN-title.md`. The zip does not have to come from the user: the deferred tool `mcp__ccd_session_mgmt__export_transcript` with `session_id: "self"` writes `~/Downloads/session-export-<n>.zip` (load its schema with ToolSearch first). Then:

`python3 -I ai-sessions/render.py <zip> ai-sessions/NN-title.md --title … --summary … --note …`

Read the page for personal data before committing it (grep for the user's name, email, connected-service names). The export is a snapshot: whatever comes after the call, such as the closing message and the merge, is not in it, so say that in `--note`, or re-export after the merge.

**The scan for personal data must not contain personal data.** On 2026-12-02 (work item 14) I grepped the first page for the user's name and the connected services by writing them out in the command. A second export then carried those commands, so the page held exactly the words the scan was meant to keep out. I caught it before the commit and passed the exact strings to `--redact`. Do it this way instead: take the name from `git config user.name` inside the script, build each service word from two pieces (`'g' + 'mail'`), and never type them whole in a command or in a reply. If a session is exported twice, scan the second page for the first scan's own text.

Found on 2026-11-30 in the work item 5 session, whose plan had still said "I need the export zip from you". See also [[parallel-sessions-land-on-main]] for the merge step that follows.
=== ai-sessions ===
07-design-handoff-review.md
08-verification-rails.md
09-segment-audience.md
10-llm-layer.md
11-phantom-rule-unknown-cities.md
12-content.md
13-evals-model-defaults.md
14-approval-materialization.md
15-mock-provider.md
16-frontend-foundation-audience.md
… (cut; 75 lines in total)
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

Exporting the session for `ai-sessions/` now, then the personal-data scan, the commit and the merge to main.

**export_transcript** `{"session_id": "self"}`

<details><summary>Result (1 lines)</summary>

````text
Exported this session's transcript "Work item 11 with Docker planning" to ~/Downloads/session-export-1796208186534.zip (3 MB, 3304597 bytes). The zip holds the conversation transcript, its subagent transcripts and session metadata, not the app's logs; nothing was uploaded.
````

</details>

**Bash**: Look at how earlier exported sessions are titled and summarised, and at the render tool's options

````bash
head -12 ai-sessions/15-mock-provider.md | cut -c1-600; echo ...; head -8 ai-sessions/17-frontend-content-screen.md | cut -c1-400; python3 -I ai-sessions/render.py --help 2>&1 | head -20
````

<details><summary>Result (40 lines)</summary>

````text
# Session 15: Mock provider (work item 10)

Work item 10, not a TDD item. The skeleton's provider accepted everything; this session made it realistic enough to break a naive sender and exact enough to be a test oracle. POST /sms and /email need an Idempotency-Key, a repeated key replays the delivery and is counted as a suppressed duplicate, and a ledger records every delivery by key and by recipient. Six failures come by rates from env: 429 with Retry-After, 500 before processing, 500 or a dropped connection after the delivery is recorded, latency, and 400 for an invalid recipient. The fate of an attempt is a hash of the seed, the key a

Claude Code session, 01 Dec 2026 17:58 to 01 Dec 2026 18:18 UTC. Model `claude-fable-5-2`. 1 prompts, 60 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.
...
# Session 17: Frontend content screen and email layout (work item 15)

Work item 15, not a TDD item. A session on work item 11 was running in parallel and item 12 was to follow, so the session first compared the files of all three and planned around the few real overlaps: one line of CLAUDE.md, the number of this export, BareSteps.vue and the host ports. It then ported the handoff's email layout into internal/content, with the Outlook wrapper held by a test, and buil

Claude Code session, 02 Dec 2026 09:11 to 02 Dec 2026 09:56 UTC. Model `claude-fable-5-2`. 1 prompts, 214 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

usage: render.py [-h] [--title TITLE] [--summary SUMMARY] [--note NOTE]
                 [--redact [WORD ...]] [--selftest]
                 [export] [output]

Render a Claude Code session export as readable Markdown with personal data
removed.

positional arguments:
  export
… (cut; 40 lines in total)
````

</details>

**Bash**: Check main's latest export number, render this session's export into a page, and show its header and outline

````bash
LC_ALL=C git log --oneline -1 main; LC_ALL=C git ls-tree --name-only main ai-sessions/ | tail -3; python3 -I ai-sessions/render.py ~/Downloads/session-export-1796208186534.zip ai-sessions/18-worker.md --title "Session 18: Worker (work item 11)" --summary "Work item 11, a TDD item, run beside the frontend sessions of items 14 and 15. It began with the Docker clashes between parallel sessions: the only shared thing is host port 8080, so each worktree publishes on its own port through an untracked override file. Then the worker: stubs whose doc comments are the contract, approved with eleven points; spec tests from the spec-writer, which saw no implementation; red; the human's lock; green. Before locking, the human questioned the chaos run's pace check, 115 requests in a second, and it became one bound over every window, 100 a second plus 11, with the allowance chosen from a measurement. The worker claims with SKIP LOCKED, fences every finalize by the attempt number, reaps stale claims, checks consent and length again at send, paces each channel with one limiter and sends under the message id as the idempotency key. The tests passed on the first run, so 32 guards were broken one at a time: 25 failed a locked test and 7 only an ordinary one written here. A campaign to all 5,000 seeded users completed in 52 seconds under the provider's default failures with no duplicate at the provider. The review found a sort over the whole backlog in the claim and a connection 
… (cut; 1 lines in total)
````

<details><summary>Result (43 lines)</summary>

````text
6a81621 docs: export the content screen session (work item 15)
ai-sessions/16-frontend-foundation-audience.md
ai-sessions/17-frontend-content-screen.md
ai-sessions/render.py
wrote ai-sessions/18-worker.md: 6114 lines; replaced {'home paths': 109, 'user name': 73, 'emails': 9, 'keys': 0}
-rw-r--r--@ 1 user  staff  312117 Dec  2 13:43 ai-sessions/18-worker.md
# Session 18: Worker (work item 11)

Work item 11, a TDD item, run beside the frontend sessions of items 14 and 15. It began with the Docker clashes between parallel sessions: the only shared thing is host port 8080, so each worktree publishes on its own port through an untracked override file. Then the worker: stubs whose doc comments

Claude Code session, 02 Dec 2026 08:15 to 02 Dec 2026 10:42 UTC. Model `claude-fable-5-2`. 7 prompts, 198 tool calls.

6114
18:## Prompt 1 (02 Dec 08:15 UTC)
22:### Claude
170:## Tracks and gates
179:## Session protocol
194:## TDD protocol
579:## Differences from the skeleton
666:## Summary
692:## 20. Compose topology
1165:## Prompt 2 (02 Dec 08:56 UTC)
1169:### Claude
1279:## What you have
1289:## Scope: the testing override
1313:## Files to write
1324:## The "Spec tests" list of the work item (this is the scope)
1341:## The lines of the case these rest on
1348:## The contract: `go doc -all ./internal/sender`
1571:## What the stubs return today (your tests must be red on an assertion against these)
… (cut; 43 lines in total)
````

</details>

**Bash**: Scan the rendered page for the git author's name, mail and connected-service names, built inside the script so none is typed out, and for leftover emails, home paths and keys

````bash
python3 -I - <<'EOF'
import re, subprocess
page = open('ai-sessions/18-worker.md', encoding='utf-8').read()
low = page.lower()
name = subprocess.run(['git', 'config', 'user.name'], capture_output=True, text=True).stdout.strip()
mail = subprocess.run(['git', 'config', 'user.email'], capture_output=True, text=True).stdout.strip()
words = {('name part %d' % i): p.lower() for i, p in enumerate(name.split()) if len(p) > 2}
words['name whole'] = name.lower()
if mail:
    words['mail local part'] = mail.split('@')[0].lower()
pieces = [('g', 'mail'), ('up', 'work'), ('fig', 'ma'), ('compo', 'sio'), ('unspl', 'ash'), ('book', 'ing.com'), ('turkish air', 'lines'),
          ('direct', 'booker'), ('not', 'ion'), ('sla', 'ck'), ('asa', 'na'), ('atlas', 'sian'), ('ampli', 'tude'), ('big', 'query'),
          ('data', 'dog'), ('pager', 'duty'), ('click', 'up'), ('hub', 'spot'), ('sales', 'force'), ('one', 'password'), ('1pass', 'word'),
          ('google ', 'drive'), ('google ', 'calendar'), ('orb', 'stack')]
for n, (a, b) in enumerate(pieces):
… (cut; 27 lines in total)
````

<details><summary>Result (8 lines)</summary>

````text
name part 0: 1 hit(s), lines [873]
name part 1: 1 hit(s), lines [873]
name whole: 1 hit(s), lines [873]
service 9: 6 hit(s), lines [1704, 2259, 2274, 2449, 2710]
service 23: 6 hit(s), lines [120, 127, 128, 136, 1029]
labels with hits: 5 of 28
email-shaped strings left: ['noreply@anthropic.com']
home path left: False | key-like: False
````

</details>

**Bash**: Render the page again with the git author's name redacted, taken from git config, then confirm it is gone and look at the page's prompts and its end

````bash
python3 -I ai-sessions/render.py ~/Downloads/session-export-1796208186534.zip ai-sessions/18-worker.md --title "Session 18: Worker (work item 11)" --summary "Work item 11, a TDD item, run beside the frontend sessions of items 14 and 15. It began with the Docker clashes between parallel sessions: the only shared thing is host port 8080, so each worktree publishes on its own port through an untracked override file. Then the worker: stubs whose doc comments are the contract, approved with eleven points; spec tests from the spec-writer, which saw no implementation; red; the human's lock; green. Before locking, the human questioned the chaos run's pace check, 115 requests in a second, and it became one bound over every window, 100 a second plus 11, with the allowance chosen from a measurement. The worker claims with SKIP LOCKED, fences every finalize by the attempt number, reaps stale claims, checks consent and length again at send, paces each channel with one limiter and sends under the message id as the idempotency key. The tests passed on the first run, so 32 guards were broken one at a time: 25 failed a locked test and 7 only an ordinary one written here. A campaign to all 5,000 seeded users completed in 52 seconds under the provider's default failures with no duplicate at the provider. The review found a sort over the whole backlog in the claim and a connection setting that measured as doing nothing." --note "The export was made before the closing message, the 
… (cut; 12 lines in total)
````

<details><summary>Result (37 lines)</summary>

````text
wrote ai-sessions/18-worker.md: 6114 lines; replaced {'home paths': 109, 'user name': 73, 'emails': 9, 'keys': 0}
name strings still in the page: 0
line 873 now: Author: [redacted] <[email removed]>
emails left: ['noreply@anthropic.com']
--- the last prompt and the end of the page ---
18:## Prompt 1 (02 Dec 08:15 UTC)
1165:## Prompt 2 (02 Dec 08:56 UTC)
2269:## Prompt 3 (02 Dec 09:28 UTC)
2758:## Prompt 4 (02 Dec 09:53 UTC)
2811:## Prompt 5 (02 Dec 09:55 UTC)
3997:## Prompt 6 (02 Dec 10:11 UTC)
4007:## Prompt 7 (02 Dec 10:11 UTC)

`python3 -I ai-sessions/render.py <zip> ai-sessions/NN-title.md --title … --summary … --note …`

Read the page for personal data before committing it (grep for the user's name, email, connected-service names). The export is a snapshot: whatever comes after the call, such as the closing message and the merge, is not 

**The scan for personal data must not contain personal data.** On 2026-12-02 (work item 14) I grepped the first page for the user's name and the connected services by writing them out in the command. A second export then

Found on 2026-11-30 in the work item 5 session, whose plan had still said "I need the export zip from you". See also [[parallel-sessions-land-on-main]] for the merge step that follows.
=== ai-sessions ===
07-design-handoff-review.md
08-verification-rails.md
09-segment-audience.md
10-llm-layer.md
11-phantom-rule-unknown-cities.md
12-content.md
13-evals-model-defaults.md
14-approval-materialization.md
15-mock-provider.md
… (cut; 37 lines in total)
````

</details>

The page is rendered and the one personal string in it (the git author line) is redacted. A quick read of the parts around the restart, then the commit and the merge.

**Bash**: Read the page around the session restart and check that no system context was carried into it

````bash
sed -n 3990,4012p ai-sessions/18-worker.md | cut -c1-260; echo '--- anything that looks like system context ---'; grep -n -i -c 'system-reminder\|userEmail\|MCP Server Instructions\|deferred tools' ai-sessions/18-worker.md; grep -n -i 'system-reminder\|userEmail' ai-sessions/18-worker.md | head -5 | cut -c1-200
````

<details><summary>Result (25 lines)</summary>

````text
- **Contract:** the two rows this item applies are gone from the "differences" table in `docs/API.md`, and `completed_at` moved into the built column.
- **One simplification:** the reaper no longer rewrites `next_attempt_at`, since a claimed row was already due.

**Running now:** because everything passed on the first run, I am breaking 32 guards one at a time in a scratch copy to see which test catches each. The first four were caught, three of them by spec tests alone. It holds the test database, so I am not running 

Still to do after that: `make test`, the 5,000-user campaign on this worktree's stack (port 8011), `/ponytail-review`, the plan and decisions, the session export and the merge.

## Prompt 6 (02 Dec 10:11 UTC)

<task-notification>
<task-id>b1hdxmwsi</task-id>
<tool-use-id>toolu_01G9ccgcdTTQKh3D1jToxa7H</tool-use-id>
<status>stopped</status>
<summary>Background shell command didn't finish before the previous session ended</summary>
<note>No completion record was found for it in the previous session. It may have been stopped (via the UI, Monitor timeout, or agent teardown — these leave no transcript marker), or it may have been running when the previous Claude Code process exited. Check
</task-notification>

## Prompt 7 (02 Dec 10:11 UTC)

Ok waiting on the subagent

### Claude

--- anything that looks like system context ---
0
````

</details>

**Bash**: Commit the exported page, then check main and the main checkout right before merging, and list database volumes that predate the schema change

````bash
git add ai-sessions/18-worker.md && git commit -q -F - <<'EOF'
docs: export the worker session (work item 11)

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
LC_ALL=C git status --short; LC_ALL=C git log --oneline -4; echo '--- main right before merging ---'; LC_ALL=C git log --oneline -1 main; LC_ALL=C git merge-base --is-ancestor main HEAD && echo "main is an ancestor of this branch: a fast-forward is possible"; echo '--- main checkout ---'; LC_ALL=C git -C ~/projects/smart-campaign-composer status --short --branch | head -8; echo '--- volumes of other stacks that predate the new column ---'; docker volume ls --format '{{.Name}}' | grep -i 'dbdata'
````

<details><summary>Result (18 lines)</summary>

````text
8138f28 docs: export the worker session (work item 11)
2eccce9 docs: the status paragraph and decisions 13, 14 and 16 carry item 11
dd08b9a Merge branch 'main' into claude/work-item-11-docker-b0ce5f
0fab72d docs: item 11 done; the plan and decisions 10, 11, 12, 22, 37 and 38 carry it
--- main right before merging ---
6a81621 docs: export the content screen session (work item 15)
main is an ancestor of this branch: a fast-forward is possible
--- main checkout ---
## main...origin/main
?? design/handoff-README.html
?? design/smart-campaign-composer-handoff.zip
--- volumes of other stacks that predate the new column ---
concurrent-campaign-content-f67def_dbdata
elegant-snyder-eb0f22_dbdata
wizardly-joliot-db5f91_dbdata
work-item-6-plan-2516e6_dbdata
work-item-11-docker-b0ce5f_dbdata
work-item-15-planning-02a0b2_dbdata
````

</details>

**Bash**: Fast-forward main to this branch and confirm that the locked spec files and the lock are unchanged since the red commit

````bash
LC_ALL=C git -C ~/projects/smart-campaign-composer merge --ff-only claude/work-item-11-docker-b0ce5f 2>&1 | tail -4; echo '--- main now ---'; LC_ALL=C git log --oneline -3 main; LC_ALL=C git -C ~/projects/smart-campaign-composer status --short --branch | head -4; echo '--- spec lock on main matches the red commit ---'; LC_ALL=C git diff ecb471b main --stat -- internal/sender/policy_spec_test.go internal/sender/worker_spec_test.go | tail -1; LC_ALL=C git diff ecb471b main -- spec-tests.lock | grep -c '^[-+][0-9a-f]'; echo "(0 changed lock lines and no diff line above = unchanged since red)"
````

<details><summary>Result (14 lines)</summary>

````text
create mode 100644 internal/sender/policy_spec_test.go
 create mode 100644 internal/sender/queue.go
 create mode 100644 internal/sender/sender_test.go
 create mode 100644 internal/sender/worker_spec_test.go
--- main now ---
8138f28 docs: export the worker session (work item 11)
2eccce9 docs: the status paragraph and decisions 13, 14 and 16 carry item 11
dd08b9a Merge branch 'main' into claude/work-item-11-docker-b0ce5f
## main...origin/main [ahead 11]
?? design/handoff-README.html
?? design/smart-campaign-composer-handoff.zip
--- spec lock on main matches the red commit ---
0
(0 changed lock lines and no diff line above = unchanged since red)
````

</details>

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/parallel-sessions-land-on-main.md`

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/stubs-are-approved-before-spec-writer.md`

Main is fast-forwarded and the work is done. Saving the few lessons that will matter in later sessions, then the summary.

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/parallel-sessions-land-on-main.md`

<details><summary>Change</summary>

Replaced:

````text
If another session's work overlaps, do not merge a duplicate: tell the user and recommend one.
````

With:

````text
If another session's work overlaps, do not merge a duplicate: tell the user and recommend one.

**When main has moved** (2026-12-02, work item 11, while items 14 and 15 landed): merge `main` into the branch, do not rebase. `DECISIONS.md` cites the stub, red and green commit hashes as evidence, and a rebase would change them. Then fast-forward: `LC_ALL=C git -C <main checkout> merge --ff-only <branch>`; main's history already has merge commits. The conflicts were in the shared doc lines: the status paragraph of `CLAUDE.md`, adjacent rows of the smaller-decisions table, and the differences table of `docs/API.md`. Those table rows are single lines of over a thousand characters, too long to resolve by hand through Edit. What worked: abort the merge, put my edits to those lines back to main's 
… (cut; 3 lines in total)
````

</details>

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/stubs-are-approved-before-spec-writer.md`

<details><summary>Change</summary>

Replaced:

````text
`make spec-lock` stays the user's own step. See [[answer-questions-in-the-closing-message]].
````

With:

````text
`make spec-lock` stays the user's own step. See [[answer-questions-in-the-closing-message]].

On 2026-12-02 (work item 11) the user answered my "lock with 11 or 6?" with "Lock with 11". I did not run the target, said that `CLAUDE.md` and the Makefile mark it human only, and gave the one-line block; the user ran `make spec-lock` themselves and did not object. So a terse "lock" is the decision, not a request for me to run it (my reading). See [[derive-the-slack-in-a-test]] for what that question was about.
````

</details>

**Write** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/derive-the-slack-in-a-test.md` (12 lines)

**Write** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/long-runs-survive-a-restart-in-batches.md` (16 lines)

**Read** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/MEMORY.md`

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/MEMORY.md`

<details><summary>Change</summary>

Replaced:

````text
- [Parallel sessions land on main](parallel-sessions-land-on-main.md) — check main before building shared tooling and right before merging
````

With:

````text
- [Parallel sessions land on main](parallel-sessions-land-on-main.md) — check main before building shared tooling and right before merging; when main moved, merge it into the branch (never rebase: the decisions cite commit hashes)
````

</details>

**Edit** `~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/MEMORY.md`

<details><summary>Change</summary>

Replaced:

````text
- [Stubs are approved before spec-writer](stubs-are-approved-before-spec-writer.md) — on a TDD item, show the stubs and wait for a yes; item 6 skipped it
````

With:

````text
- [Stubs are approved before spec-writer](stubs-are-approved-before-spec-writer.md) — on a TDD item, show the stubs and wait for a yes; item 6 skipped it; `make spec-lock` is the user's to run even after "lock"
- [Derive the slack in a test](derive-the-slack-in-a-test.md) — the user refused "115 a second" for a cap of 100: derive the bound, measure the noise, log the figures
- [Long runs survive a restart in batches](long-runs-survive-a-restart-in-batches.md) — a restart kills background commands and moves the scratchpad; resumable foreground batches; in zsh `kill $(jobs -p)` does nothing
````

</details>

**Bash**: Final check: the branch and main are at the same commit with a clean tree, and list what this worktree's running stack holds

````bash
LC_ALL=C git status --short; LC_ALL=C git log --oneline -1; LC_ALL=C git log --oneline -1 main; docker compose ps --format '{{.Service}} {{.State}} {{.Ports}}'; curl -s http://localhost:8011/api/campaigns | python3 -c 'import sys,json; d=json.load(sys.stdin); rows=d if isinstance(d,list) else d.get("campaigns", d); [print("campaign", c["id"], c["status"], "-", c["brief"][:60]) for c in rows]'
````

<details><summary>Result (8 lines)</summary>

````text
8138f28 docs: export the worker session (work item 11)
8138f28 docs: export the worker session (work item 11)
api running 
db running 5432/tcp
mockprovider running 
web running 127.0.0.1:8011->80/tcp
worker running 
campaign 1 completed - Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanb
````

</details>

Work item 11 is done and on `main` (`8138f28`, fast-forwarded, not pushed). `make test` is green on the merged tree, and a campaign to all 5,000 seeded users completed with zero duplicates at the provider.

On your last message: there was no subagent running. It was a background run breaking guards on purpose, and the session restart stopped it at 18 of 32; I resumed it and it finished.

#### What was verified

- **Spec tests:** the 13 locked tests (194 cases) passed on the first run of the implementation and are unchanged since the red commit. Stubs `1d9eca5`, red `ecb471b`, green `4107feb`.
- **Broken guards:** 32 guards broken one at a time each failed a test: 25 a locked spec test, 7 only one of the 12 ordinary tests I added. The race detector found nothing.
- **5,000-user campaign, default failure rates, final code:**

| | Result |
|---|---|
| Time from approval to completed | 52.2 s |
| Messages to send | 8,002 |
| Sent / rejected / gave up | 7,929 / 72 / 1 |
| Most deliveries to one recipient | 1 on both channels |
| Duplicates the idempotency key absorbed | 166 |
| Provider requests vs. attempts in the rows | 4,680 = 4,680 email, 4,216 = 4,216 SMS |
| Peak requests in one second | 100 on both channels |

- **Pace in the chaos test:** SMS needed 1.51 of the allowance of 11, email 1.27.
- **Real container:** `docker compose stop worker` took 0.23 s and exited 0.
- **Merged frontend:** the example brief ran to completion in 7.2 s on the merged stack, and the page shows the delivery with no console errors.

#### What the review changed

- **Claim query:** it sorted every waiting row on each claim. At 400,000 rows that was a full scan and a 12.5 MB sort on disk; it now reads 50 rows from the index.
- **Connection tuning:** removed. It measured as doing nothing (21 connections for 2,000 requests with it and without).
- **`gave_up` may still be delivered:** in the 5,000-user run one email was delivered but its answer was lost on all five attempts. `docs/API.md` and the plan's limitations now say so.
- **Smaller fixes:** a test for a message that cannot be prepared, and one error line a second instead of ten when the database is down.

#### Things to know

- **Database reset:** the migration was edited in place (`completed_at`, one index), so any stack with an older volume needs `make reset` once. The item 15 session's stack on 8015 is one.
- **Stale contract row:** `docs/API.md` still lists "Email preview: a placeholder layout, item 15" as a difference. Item 15 is done, but I left the row because it belongs to that session.
- **My stack:** still up on http://localhost:8011 with one completed campaign (the example brief).
- **Spec-writer:** it cannot overwrite a file, even its own, so its description now says to copy, delete and diff.
- **Not checked:** the timing-based tests have only run on this machine, not on the CI runner.

#### One decision is yours

A message gets 5 attempts, used up in about 8 seconds on average and 15 at most. If the provider is down for longer, every message the worker takes during the outage ends as `gave_up`, and nothing sends them again. The demo is unaffected because the mock provider is always up. Eight attempts would ride out about a minute on average, but a locked policy test pins the 5, so it needs your approved fix and a re-lock. For now the limit is written into the decisions and the known limitations.

Do you want to keep 5 attempts, or move to 8?

## Prompt 8 (02 Dec 11:23 UTC)

Move to 8 just to have a more reliable mechanism incase of a downtime on the provider side

### Claude

**Plan**

- [ ] Show which locked cases pin five attempts
- [ ] User removes the policy test's lock line
- [ ] Spec-writer changes the default-policy cases
- [ ] Diff, vet and see red; user re-locks
- [ ] Set eight attempts and update the docs
- [ ] Re-run make test and the 5,000-user campaign
- [ ] Re-export the session and merge to main

**Bash**: In a scratch copy, set the default to eight attempts and run the locked policy tests to see exactly which cases pin five; then list every doc and code line that says five

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; LC_ALL=C git status --short; LC_ALL=C git log --oneline -1; cp internal/sender/policy_spec_test.go "$NEW/policy_spec_test.locked.go"; rm -rf "$NEW/eight" && mkdir -p "$NEW/eight" && cp -R go.mod go.sum internal migrations cmd "$NEW/eight/" && python3 - "$NEW/eight/internal/sender/policy.go" <<'EOF'
import sys
p = sys.argv[1]; s = open(p).read()
old = "var DefaultPolicy = Policy{MaxAttempts: 5, Base: time.Second, Cap: time.Minute}"
assert s.count(old) == 1
open(p, "w").write(s.replace(old, old.replace("MaxAttempts: 5", "MaxAttempts: 8")))
EOF
echo '--- the locked policy spec against eight attempts, in a scratch copy ---'; (cd "$NEW/eight" && go test -count=1 ./internal/sender/ 2>&1 | grep -E '^\s*--- FAIL|^(ok|FAIL)\s' | sed 's/^ *//' | cut -c1-170); echo '--- every place the docs and code say five ---'; grep -n -i -E 'five attempts|5 attempts|MaxAttempts: 5|five times|its five|Five attempts' --include='*.md' --include='*.go' -r . 2>/dev/null | grep -v '^./ai-sessions/' | grep -v '_spec_test.go' | cut -c1-190
````

<details><summary>Result (32 lines)</summary>

````text
8138f28 docs: export the worker session (work item 11)
--- the locked policy spec against eight attempts, in a scratch copy ---
--- FAIL: TestNextWithDefaultPolicyGivesAMessageFiveAttempts (0.00s)
--- FAIL: TestNextWithDefaultPolicyGivesAMessageFiveAttempts/a_500_on_attempt_5_is_Failed_with_GaveUp (0.00s)
--- FAIL: TestNextWithDefaultPolicyGivesAMessageFiveAttempts/no_answer_on_attempt_5_is_Failed_with_GaveUp (0.00s)
--- FAIL: TestNextWithDefaultPolicyGivesAMessageFiveAttempts/a_429_on_attempt_6,_above_MaxAttempts,_is_Failed_with_GaveUp (0.00s)
FAIL	github.com/bercats/smart-campaign-composer/internal/sender	0.521s
--- every place the docs and code say five ---
DECISIONS.md:26:| [12](#12-retry-policy) | Retry policy | By outcome: 429 honours `Retry-After`; 5xx, timeouts and network errors back off exponentially with full jitter; any other 4xx fails
DECISIONS.md:403:- **A message that gave up was delivered.** The provider's ledger has 4,161 email deliveries for 4,160 `sent` rows: message 6918 was delivered on an attempt whose answer was
DECISIONS.md:423:Starting values are 5 attempts, a 1 s base and a 60 s cap. The policy is a pure function that returns a delay; the delay is stored as `next_attempt_at` using the database cl
DECISIONS.md:429:Two costs seen in item 11. The five attempts are used up in about 8 seconds on average and 15 at most, since the waits are at most 1, 2, 4 and 8 seconds. A provider that is 
internal/sender/policy.go:50:var DefaultPolicy = Policy{MaxAttempts: 5, Base: time.Second, Cap: time.Minute}
internal/sender/sender_test.go:226:	w := specRun(t, pool, sender.Config{ProviderURL: server.URL, Policy: sender.Policy{MaxAttempts: 5, Base: 20 * time.Millisecond, Cap: 50 * time.Millisecond
internal/sender/sender_test.go:262:		Policy: sender.Policy{MaxAttempts: 5, Base: 20 * time.Millisecond, Cap: 50 * time.Millisecond}})
internal/sender/sender_test.go:341:	w := specRun(t, pool, sender.Config{ProviderURL: server.URL, Policy: sender.Policy{MaxAttempts: 5, Base: 20 * time.Millisecond, Cap: 5 * time.Second}})
docs/API.md:196:| `gave_up` | Every attempt failed: the provider throttled it, answered with a server error or did not answer, five times. The message may still have reached the person, beca
docs/PLAN.md:483:  - Starting values: 5 attempts, base 1 s, cap 60 s.
docs/PLAN.md:739:- A provider that is down. A message uses its five attempts in about 8 seconds on average and 15 at most, so an outage longer than that fails the messages the worker 
… (cut; 32 lines in total)
````

</details>

**ListAgents**

<details><summary>Result (15 lines)</summary>

````text
This session is Work item 11 with Docker planning [ce0d75] — the name other sessions use to message it (it is not listed below; a message to it would be a message to yourself).

Peer sessions (12):
  Regeneration and race condition questions [90e44f]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 22h ago
  Work item 13 design review [13782a]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 2d ago
  Work item 10 [79184c]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 17h ago
  Work item 7 [3dc6f8]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 23h ago
  Work item 5 from PLAN.md [ae2aef]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 1d ago
  Work item 6 from PLAN.md [882ecf]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 1d ago
  Phantom rule generation for unknown cities [f49ede]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 1d ago
  Work item 4 from PLAN.md [79e46c]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 1d ago
  Work item 9 [fd6481]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 19h ago
  Work item 14 Docker planning [b04a57]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 3h ago
  Work item 15 planning [241693]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 2h ago
  Version check on content regeneration [6321b2]  ·  interactive  ·  idle  ·  Claude Desktop session  ·  started 20h ago
````

</details>

Moving to 8 needs one step from you first, because the 5 is pinned by a locked test and I cannot touch the lock.

**What 8 attempts buys:** the waits between attempts become at most 1, 2, 4, 8, 16, 32 and 60 seconds, so a message rides out a provider outage of about a minute on average and two at most, instead of 8 and 15 seconds.

**What pins the 5:** I set the default to 8 in a scratch copy and ran the locked policy tests. Exactly three cases fail, all in `TestNextWithDefaultPolicyGivesAMessageFiveAttempts`:

- a 500 on attempt 5 is `gave_up`
- no answer on attempt 5 is `gave_up`
- a 429 on attempt 6 is `gave_up`

The test's name says five as well, and one case in the bounds test calls attempt 4 the "last retry". Nothing else in the locked files depends on it.

**The sequence, following the plan's rule for an approved fix to a locked test:**

1. You remove the line for `internal/sender/policy_spec_test.go` from `spec-tests.lock`. The block below does exactly that, or delete the line in an editor.
2. The spec-writer rewrites those cases for 8 attempts and adds the ceilings of attempts 5 to 7. I diff the file against the locked version and show you the changed cases failing against the current code.
3. You run `make spec-lock` again.
4. I set the default to 8, update the plan, decisions and API text, re-run `make test` and the 5,000-user campaign, re-export the session, and merge.

Nothing in the repo has changed yet.

```bash
sed -i '' '/internal\/sender\/policy_spec_test.go/d' spec-tests.lock
```

Can you remove that line from `spec-tests.lock` now?

## Prompt 9 (02 Dec 11:27 UTC)

Done, line removed

### Claude

**Bash**: Confirm the lock line is gone and only that line, confirm the saved copy matches the locked version, then delete the now-unlocked file so the spec-writer can write it again

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; LC_ALL=C git diff -- spec-tests.lock; make verify-spec 2>&1 | grep -E 'not locked|sender|FAILED'; echo '--- copy of the locked version is identical to the file and to the red commit ---'; cmp internal/sender/policy_spec_test.go "$NEW/policy_spec_test.locked.go" && LC_ALL=C git diff --quiet ecb471b -- internal/sender/policy_spec_test.go && echo identical; rm internal/sender/policy_spec_test.go && ls internal/sender/
````

<details><summary>Result (19 lines)</summary>

````text
diff --git a/spec-tests.lock b/spec-tests.lock
index 9a9b5c0..485817a 100644
--- a/spec-tests.lock
+++ b/spec-tests.lock
@@ -5,5 +5,4 @@ d04ebd77e13571b53d3bc4ac6bedc7598d9d4210fc8d40aee99a9e2806fd2e03  internal/conte
 3eb69b1a5b821c50f1cef10654c8d66f13b71ccbc8f326034bfdc034762042d5  internal/segment/fuzz_spec_test.go
 5f7e7f88fdef3bd249e569f585202c13023ef61aa0636cb9bc498427140c45db  internal/segment/query_spec_test.go
 0fc3e1335fd4b9721d9a3b648fd1725e2034a0bed813157febed30872c728e8e  internal/segment/segment_spec_test.go
-492239f24c4f0c6b2edd2ade2f45e936e091da34a98838d5d9fd0634c2a45af9  internal/sender/policy_spec_test.go
 d28024ee7e92dfb88e2bbaba336e3ca77c5f96b865273edfded9bdddf50e6b4f  internal/sender/worker_spec_test.go
internal/sender/worker_spec_test.go: OK
not locked yet: internal/sender/policy_spec_test.go
--- copy of the locked version is identical to the file and to the red commit ---
identical
policy.go
queue.go
sender.go
sender_test.go
worker_spec_test.go
````

</details>

*Progress note:* The lock change is done, and the old file is deleted (with a copy kept for the diff); I'm asking the spec-writer to regenerate it with the default-policy cases, eight attempts.

**SendMessage** `{"to": "a056a36a18bea93d5", "summary": "Policy spec: default policy now eight attempts", "message": "An approved change to policy_spec_test.go: the default policy now gives a message eight attempts, `

<details><summary>Result (1 lines)</summary>

````text
{"success":false,"message":"Agent \"a056a36a18bea93d5\" could not be resumed: No transcript found for agent ID: a056a36a18bea93d5. If you read this id in a message from another Claude Code process (e.g. the lead's subagent, seen from a teammate pane), it never ran in this session — reply through \"team-lead\" or the session that sent it instead of the raw id."}
````

</details>

*Progress note:* The earlier spec-writer run can't be resumed after the session restart, so I'm starting a fresh one with the locked file's text and the same change request.

**Bash**: Print the part of the locked policy spec file that changes, to quote it exactly in the brief

````bash
cat "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad/policy_spec_test.locked.go" | sed -n 120,175p
````

<details><summary>Result (56 lines)</summary>

````text
}
	}
}

func TestNextWithDefaultPolicyGivesAMessageFiveAttempts(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		attempt int
		want    string
		reason  string
	}{
		{"a 500 on attempt 1 is a Retry", 500, 1, sender.Retry, ""},
		{"a 500 on attempt 4, the last below MaxAttempts, is a Retry", 500, 4, sender.Retry, ""},
		{"a 500 on attempt 5 is Failed with GaveUp", 500, 5, sender.Failed, sender.GaveUp},
		{"no answer on attempt 4 is a Retry", 0, 4, sender.Retry, ""},
		{"no answer on attempt 5 is Failed with GaveUp", 0, 5, sender.Failed, sender.GaveUp},
		{"a 429 on attempt 6, above MaxAttempts, is Failed with GaveUp", 429, 6, sender.Failed, sender.GaveUp},
		{"a 200 on attempt 5 is Sent", 200, 5, sender.Sent, ""},
		{"a 400 on attempt 1 is Failed with Rejected", 400, 1, sender.Failed, sender.Rejected},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := sender.DefaultPolicy.Next(sender.Outcome{Status: c.status}, c.attempt, specPolicyRandom(0.5))
			if got.Status != c.want || got.Reason != c.reason {
				t.Errorf("DefaultPolicy.Next(status %d, attempt %d) = %+v, want Status %q and Reason %q", c.status, c.attempt, got, c.want, c.reason)
			}
		})
	}
}
… (cut; 56 lines in total)
````

</details>

**Agent** (spec-writer): Rewrite policy spec for eight attempts

<details><summary>Prompt</summary>

````text
Write one spec test file again, with one approved change. Everything you may rely on is in this prompt.

File to write, in one Write: `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/policy_spec_test.go`

The file was locked by checksum. The human approved a change to the contract, removed the file's line from the lock, and the file is deleted, so the path is free. Below is the text it had. Write it again character for character, tabs for indentation as shown, apart from the changes listed after it. I keep a copy and will diff the two, so any other difference is a mistake. Do not write any other file.

## The change to the contract

Only this value changes. The rest of the package's contract (types, `Policy.Next` and its doc comment) is exactly what the file below already tests.

```
var DefaultPolicy = Policy{MaxAttempts: 8, Base: time.Second, Cap: time.Minute}
    DefaultPolicy is what the worker runs with.
```

It was `MaxAttempts: 5`. Why: with five attempts the waits are at most 1, 2, 4 and 8 seconds, so a provider that is down for longer than about a quarter of a minute fails every message the worker takes meanwhile. With eight the waits are at most 1, 2, 4, 8, 16, 32 and 60 seconds, which rides out an outage of about a minute on average.

For reference, the rule of `Next` that these cases rest on: a 2xx is Sent on any attempt; 429, a 5xx and no answer (Status 0) are Failed with GaveUp when attempt is MaxAttempts or above, and below it a Retry whose Delay, without a Retry-After, is `time.Duration(random() × float64(ceiling))` with `ceiling = min(Cap, Base × 2^(attempt-1))`; every other status is Failed with Rejected.

## The changes to make

1. `TestNextWithDefaultPolicyGivesAMessageFiveAttempts` becomes `TestNextWithDefaultPolicyGivesAMessageEightAttempts`, with the same eight kinds of case moved to the new boundary, in this order:
   - a 500 on attempt 1 is a Retry
   - a 500 on attempt 7, the last below MaxAttempts, is a Retry
   - a 500 on attempt 8 is Failed with GaveUp
   - no answer on attempt 7 is a Retry
   - no answer on attempt 8 is Failed with GaveUp
   - a 429 on attempt 9, above MaxAttempts, is Failed with GaveUp
   - a 200 on attempt 8 is Sent
   - a 400 on attempt 1 is Failed with Rejected

   The names of the cases follow the pattern of the old ones with the new numbers. The loop below the table stays as it is.

2. In `TestNextDelayStaysWithinItsBoundsOnEachAttempt`, the DefaultPolicy cases at the end of the table. Attempts 1 to 3 stay as they are. Attempt 4 keeps its ceiling of 8 seconds but is no longer "its last retry", so its name becomes `"DefaultPolicy attempt 4: 8 s"`. After it add three cases: attempt 5 with 16 seconds, attempt 6 with 32 seconds, and attempt 7, its last retry, where Base times 64 is above Cap, so the ceiling is Cap, a minute (`time.Minute`). Name them in the pattern of the others.

3. Nothing else. `TestNextHonoursRetryAfterAndCapsIt` has three DefaultPolicy cases on attempts 1, 1 and 4, all below eight, and they stay exactly as they are. `specPolicyFixed` and every case on a policy of the file's own stay exactly as they are.

The code under test still has five attempts when the file is first run, so the cases that tell eight from five will fail on their assertions against it: the Retry on attempt 7 and the bounds on attempts 5, 6 and 7. That is the intended red.

## The file as it was

```go
package sender_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/sender"
)

// specPolicyFixed is the policy most of these tests use. Its backoff ceilings are 100 ms, 200 ms,
// 400 ms and 800 ms on attempts 1 to 4, and Cap, 1 s, from attempt 5 on.
var specPolicyFixed = sender.Policy{MaxAttempts: 8, Base: 100 * time.Millisecond, Cap: time.Second}

// specPolicyRandoms are the values the injected random source is fixed at: both ends of [0, 1)
// and two in between.
var specPolicyRandoms = []float64{0, 0.25, 0.5, math.Nextafter(1, 0)}

// specPolicyRandom is an injected random source that always returns v.
func specPolicyRandom(v float64) func() float64 {
	return func() float64 { return v }
}

// specPolicyBackoff requires p.Next(o, attempt, random) to be a Retry with full jitter under
// ceiling, for each of specPolicyRandoms: Delay is time.Duration(random() × float64(ceiling)),
// so at least 0 and below ceiling.
func specPolicyBackoff(t *testing.T, p sender.Policy, o sender.Outcome, attempt int, ceiling time.Duration) {
	t.Helper()
	for _, r := range specPolicyRandoms {
		got := p.Next(o, attempt, specPolicyRandom(r))
		if got.Status != sender.Retry || got.Reason != "" {
			t.Errorf("Next(%+v, attempt %d) = %+v, want a Retry without a Reason", o, attempt, got)
			continue
		}
		if got.Delay < 0 || got.Delay >= ceiling {
			t.Errorf("Next(%+v, attempt %d) with random() = %v: Delay %v, want at least 0 and below the ceiling %v", o, attempt, r, got.Delay, ceiling)
		}
		if want := time.Duration(r * float64(ceiling)); got.Delay != want {
			t.Errorf("Next(%+v, attempt %d) with random() = %v: Delay %v, want %v, random() × the ceiling %v", o, attempt, r, got.Delay, want, ceiling)
		}
	}
}

func TestNextGivesTheActionForEachOutcomeAndAttempt(t *testing.T) {
	const (
		sent = iota
		again
		rejected
	)
	statuses := []struct {
		name   string
		status int
		kind   int
	}{
		{"no answer", 0, again},
		{"100, a 1xx", 100, rejected},
		{"199, the last status below 2xx", 199, rejected},
		{"200, the first 2xx", 200, sent},
		{"201", 201, sent},
		{"204", 204, sent},
		{"299, the last 2xx", 299, sent},
		{"300, the first status above 2xx", 300, rejected},
		{"304, a 3xx", 304, rejected},
		{"399, the last 3xx", 399, rejected},
		{"400, the first 4xx", 400, rejected},
		{"401", 401, rejected},
		{"404", 404, rejected},
		{"422", 422, rejected},
		{"428, the status below 429", 428, rejected},
		{"429", 429, again},
		{"430, the status above 429", 430, rejected},
		{"499, the last 4xx", 499, rejected},
		{"500, the first 5xx", 500, again},
		{"502", 502, again},
		{"503", 503, again},
		{"504", 504, again},
		{"599, the last 5xx", 599, again},
		{"600, the first status above 5xx", 600, rejected},
	}
	p := specPolicyFixed
	attempts := []struct {
		name    string
		attempt int
	}{
		{"the first attempt", 1},
		{"the second attempt", 2},
		{"the last attempt below MaxAttempts", p.MaxAttempts - 1},
		{"attempt MaxAttempts", p.MaxAttempts},
		{"the first attempt above MaxAttempts", p.MaxAttempts + 1},
		{"an attempt far above MaxAttempts", 1000},
	}
	for _, s := range statuses {
		for _, a := range attempts {
			want, rule := sender.Action{Status: sender.Sent}, "is Sent"
			switch {
			case s.kind == rejected:
				want, rule = sender.Action{Status: sender.Failed, Reason: sender.Rejected}, "is Failed with Rejected"
			case s.kind == again && a.attempt >= p.MaxAttempts:
				want, rule = sender.Action{Status: sender.Failed, Reason: sender.GaveUp}, "is Failed with GaveUp"
			case s.kind == again:
				want, rule = sender.Action{Status: sender.Retry}, "is a Retry"
			}
			t.Run(fmt.Sprintf("%s on %s %s", s.name, a.name, rule), func(t *testing.T) {
				got := p.Next(sender.Outcome{Status: s.status}, a.attempt, specPolicyRandom(0.5))
				if got.Status != want.Status || got.Reason != want.Reason {
					t.Fatalf("Next(status %d, attempt %d) = %+v, want Status %q and Reason %q", s.status, a.attempt, got, want.Status, want.Reason)
				}
				if want.Status == sender.Retry {
					// The exact Delay of a Retry is the subject of the tests below.
					if got.Delay < 0 || got.Delay > p.Cap {
						t.Errorf("Next(status %d, attempt %d): Delay %v, want from 0 to Cap %v", s.status, a.attempt, got.Delay, p.Cap)
					}
					return
				}
				if got.Delay != 0 {
					t.Errorf("Next(status %d, attempt %d): Delay %v, want 0 with Status %q", s.status, a.attempt, got.Delay, got.Status)
				}
			})
		}
	}
}

func TestNextWithDefaultPolicyGivesAMessageFiveAttempts(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		attempt int
		want    string
		reason  string
	}{
		{"a 500 on attempt 1 is a Retry", 500, 1, sender.Retry, ""},
		{"a 500 on attempt 4, the last below MaxAttempts, is a Retry", 500, 4, sender.Retry, ""},
		{"a 500 on attempt 5 is Failed with GaveUp", 500, 5, sender.Failed, sender.GaveUp},
		{"no answer on attempt 4 is a Retry", 0, 4, sender.Retry, ""},
		{"no answer on attempt 5 is Failed with GaveUp", 0, 5, sender.Failed, sender.GaveUp},
		{"a 429 on attempt 6, above MaxAttempts, is Failed with GaveUp", 429, 6, sender.Failed, sender.GaveUp},
		{"a 200 on attempt 5 is Sent", 200, 5, sender.Sent, ""},
		{"a 400 on attempt 1 is Failed with Rejected", 400, 1, sender.Failed, sender.Rejected},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := sender.DefaultPolicy.Next(sender.Outcome{Status: c.status}, c.attempt, specPolicyRandom(0.5))
			if got.Status != c.want || got.Reason != c.reason {
				t.Errorf("DefaultPolicy.Next(status %d, attempt %d) = %+v, want Status %q and Reason %q", c.status, c.attempt, got, c.want, c.reason)
			}
		})
	}
}

func TestNextDelayStaysWithinItsBoundsOnEachAttempt(t *testing.T) {
	exact := sender.Policy{MaxAttempts: 8, Base: 125 * time.Millisecond, Cap: time.Second}
	above := sender.Policy{MaxAttempts: 8, Base: 2 * time.Second, Cap: time.Second}
	cases := []struct {
		name    string
		policy  sender.Policy
		attempt int
		ceiling time.Duration
	}{
		{"attempt 1: the ceiling is Base", specPolicyFixed, 1, 100 * time.Millisecond},
		{"attempt 2: Base doubled", specPolicyFixed, 2, 200 * time.Millisecond},
		{"attempt 3: Base times 4", specPolicyFixed, 3, 400 * time.Millisecond},
		{"attempt 4: Base times 8, the last ceiling below Cap", specPolicyFixed, 4, 800 * time.Millisecond},
		{"attempt 5: Base times 16 is above Cap, so Cap", specPolicyFixed, 5, time.Second},
		{"attempt 6: Cap", specPolicyFixed, 6, time.Second},
		{"attempt 7, the last below MaxAttempts: Cap", specPolicyFixed, 7, time.Second},
		{"one doubling below a Cap that is reached exactly", exact, 3, 500 * time.Millisecond},
		{"Base times 8 is exactly Cap", exact, 4, time.Second},
		{"the attempt after Cap was reached exactly: Cap", exact, 5, time.Second},
		{"a Base above Cap: Cap on the first attempt", above, 1, time.Second},
		{"DefaultPolicy attempt 1: 1 s", sender.DefaultPolicy, 1, time.Second},
		{"DefaultPolicy attempt 2: 2 s", sender.DefaultPolicy, 2, 2 * time.Second},
		{"DefaultPolicy attempt 3: 4 s", sender.DefaultPolicy, 3, 4 * time.Second},
		{"DefaultPolicy attempt 4, its last retry: 8 s", sender.DefaultPolicy, 4, 8 * time.Second},
	}
	// Each outcome that can be tried again backs off the same way.
	outcomes := []sender.Outcome{{Status: 0}, {Status: 429}, {Status: 500}, {Status: 503}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, o := range outcomes {
				specPolicyBackoff(t, c.policy, o, c.attempt, c.ceiling)
			}
		})
	}
}

func TestNextCeilingNeverPassesCapAndNeverOverflows(t *testing.T) {
	// With this Base, Base × 2^(attempt-1) is above Cap from attempt 5 on and no longer fits
	// 64 bits from attempt 38 on.
	p := sender.Policy{MaxAttempts: math.MaxInt, Base: 100 * time.Millisecond, Cap: time.Second}
	var attempts []int
	for attempt := 5; attempt <= 200; attempt++ {
		attempts = append(attempts, attempt)
	}
	attempts = append(attempts, 1000, 1<<16, math.MaxInt32, math.MaxInt-1)
	for _, attempt := range attempts {
		specPolicyBackoff(t, p, sender.Outcome{Status: 503}, attempt, p.Cap)
		if t.Failed() {
			t.Fatalf("attempt %d: the ceiling must be Cap, %v, from attempt 5 on, however large the attempt is", attempt, p.Cap)
		}
	}
}

func TestNextHonoursRetryAfterAndCapsIt(t *testing.T) {
	// The backoff ceilings of this policy are 100 ms, 200 ms, 400 ms and 800 ms on attempts 1 to 4.
	p := sender.Policy{MaxAttempts: 5, Base: 100 * time.Millisecond, Cap: 10 * time.Second}
	retry := func(d time.Duration) sender.Action { return sender.Action{Status: sender.Retry, Delay: d} }
	gaveUp := sender.Action{Status: sender.Failed, Reason: sender.GaveUp}

	cases := []struct {
		name       string
		policy     sender.Policy
		status     int
		retryAfter time.Duration
		attempt    int
		want       sender.Action
	}{
		{"a Retry-After below Cap is the Delay as it is", p, 429, time.Second, 1, retry(time.Second)},
		{"it is not shortened to the backoff ceiling of the attempt", p, 429, 5 * time.Second, 1, retry(5 * time.Second)},
		{"it is not lengthened to the backoff of the attempt", p, 429, time.Millisecond, 4, retry(time.Millisecond)},
		{"the shortest Retry-After above 0 is honoured", p, 429, 1, 1, retry(1)},
		{"one nanosecond below Cap is the Delay as it is", p, 429, p.Cap - 1, 2, retry(p.Cap - 1)},
		{"a Retry-After equal to Cap is the Delay", p, 429, p.Cap, 2, retry(p.Cap)},
		{"one nanosecond above Cap is capped", p, 429, p.Cap + 1, 2, retry(p.Cap)},
		{"an hour is capped", p, 429, time.Hour, 3, retry(p.Cap)},
		{"on the last attempt below MaxAttempts it is still a Retry", p, 429, 2 * time.Second, 4, retry(2 * time.Second)},
		{"on attempt MaxAttempts the message is Failed with GaveUp whatever Retry-After says", p, 429, 2 * time.Second, 5, gaveUp},
		{"above MaxAttempts likewise", p, 429, 2 * time.Second, 6, gaveUp},
		{"a 200 with a Retry-After is Sent, without a Delay", p, 200, 2 * time.Second, 1, sender.Action{Status: sender.Sent}},
		{"a 400 with a Retry-After is Failed with Rejected, without a Delay", p, 400, 2 * time.Second, 1, sender.Action{Status: sender.Failed, Reason: sender.Rejected}},
		{"DefaultPolicy honours a Retry-After of one second", sender.DefaultPolicy, 429, time.Second, 1, retry(time.Second)},
		{"DefaultPolicy honours one of a minute, its Cap", sender.DefaultPolicy, 429, time.Minute, 1, retry(time.Minute)},
		{"DefaultPolicy caps a longer one at a minute", sender.DefaultPolicy, 429, 61 * time.Second, 4, retry(time.Minute)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := sender.Outcome{Status: c.status, RetryAfter: c.retryAfter}
			// Whatever the random source returns: a Retry-After is not jittered.
			for _, r := range specPolicyRandoms {
				if got := c.policy.Next(o, c.attempt, specPolicyRandom(r)); got != c.want {
					t.Errorf("Next(%+v, attempt %d) with random() = %v is %+v, want %+v", o, c.attempt, r, got, c.want)
				}
			}
		})
	}

	ignored := []struct {
		name       string
		status     int
		retryAfter time.Duration
		attempt    int
		ceiling    time.Duration
	}{
		{"a 429 without a Retry-After backs off", 429, 0, 1, 100 * time.Millisecond},
		{"a 429 without a Retry-After backs off on a later attempt too", 429, 0, 3, 400 * time.Millisecond},
		{"a 500 with a Retry-After backs off: only that of a 429 is honoured", 500, 3 * time.Second, 1, 100 * time.Millisecond},
		{"a 503 with a Retry-After backs off", 503, 3 * time.Second, 2, 200 * time.Millisecond},
	}
	for _, c := range ignored {
		t.Run(c.name, func(t *testing.T) {
			specPolicyBackoff(t, p, sender.Outcome{Status: c.status, RetryAfter: c.retryAfter}, c.attempt, c.ceiling)
		})
	}
}
```

In your reply, list every line you changed or added, and nothing you did not.
````

</details>

<details><summary>Result (6 lines)</summary>

````text
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a71980539d3447d8d (internal ID - do not mention to user. Use SendMessage with to: 'a71980539d3447d8d', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/tasks/a71980539d3447d8d.output
Do NOT Read or tail this file via the shell tool — it is the full subagent JSONL transcript and reading it will overflow your context. If the user asks for progress, say the agent is still running; you'll get a completion notification.
````

</details>

The lock line is confirmed gone (only that line changed), and a spec-writer is rewriting the policy spec file now.

The run that wrote the original file could not be resumed after the session restart, so this is a fresh spec-writer run. It was given the locked file's text and the change (default policy: eight attempts), and no implementation. I kept a copy of the locked version to diff against.

Until it finishes, `internal/sender/policy_spec_test.go` does not exist, so please hold off on `make spec-lock`. When it lands I will diff it, vet it, run it against the current five-attempt code to show the changed cases failing, and then ask you to lock.

## Prompt 10 (02 Dec 11:29 UTC)

*Ran in the terminal:*

````bash
sed -i '' '/internal\/sender\/policy_spec_test.go/d' spec-tests.lock
````

<details><summary>Result</summary>

````text
[No output was captured. The command ran in the terminal pane (tab 0); if it should have printed something, use read_terminal with tab_id "0" to check.]
````

</details>

### Claude

**Bash**: Confirm the lock file lost only the one line after the command ran a second time, and see whether the rewritten file has arrived

````bash
LC_ALL=C git diff --stat -- spec-tests.lock | tail -1; LC_ALL=C git diff -- spec-tests.lock | grep '^[-+][0-9a-f]'; echo "(one removed line above = only the policy test's line is gone)"; wc -l < spec-tests.lock; ls internal/sender/
````

<details><summary>Result (9 lines)</summary>

````text
1 file changed, 1 deletion(-)
-492239f24c4f0c6b2edd2ade2f45e936e091da34a98838d5d9fd0634c2a45af9  internal/sender/policy_spec_test.go
(one removed line above = only the policy test's line is gone)
       8
policy.go
queue.go
sender.go
sender_test.go
worker_spec_test.go
````

</details>

That second run changed nothing: the line was already gone, so the command had nothing to delete. The lock file still differs from the red commit by exactly that one line, and the other eight entries are intact.

The spec-writer is still working, so `internal/sender/policy_spec_test.go` has not been written back yet. Nothing is needed from you until I show you the diff and the red run.

**Plan**

- [x] Spec-writer changes the default-policy cases
- [ ] Diff, vet and see red against five attempts
- [ ] User re-locks the policy spec
- [ ] Set eight attempts and update the docs
- [ ] Re-run make test and the 5,000-user campaign
- [ ] Re-export the session and merge to main

**Bash**: Format-check and vet the rewritten policy spec, diff it against the locked version, and run it against the current five-attempt code to see which cases fail

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; echo '---GOFMT---'; gofmt -l internal/sender; echo '---VET---'; go vet ./internal/sender/ && go vet -tags integration ./internal/sender/ && echo VET_OK; echo '---DIFF locked -> new---'; diff -u "$NEW/policy_spec_test.locked.go" internal/sender/policy_spec_test.go | sed '1,2d'; echo "diff exit: ${PIPESTATUS[0]}"; echo '---RED: the new file against the code that still has five attempts---'; go test -count=1 -v ./internal/sender/ > "$NEW/red-eight.txt" 2>&1; echo "exit $?"; grep -E '^\s*--- FAIL' "$NEW/red-eight.txt" | sed 's/^ *//' | cut -c1-160; echo "top-level: $(grep -c -E '^--- PASS' "$NEW/red-eight.txt") pass, $(grep -c -E '^--- FAIL' "$NEW/red-eight.txt") fail; cases: $(grep -c -E '^\s+--- PASS' "$NEW/red-eight.txt") pass, $(grep -c -E '^\s+--- FAIL' "$NEW/red-eight.txt") fail; panics: $(grep -c -i panic "$NEW/red-eight.txt")"; grep -E 'policy_spec_test.go:[0-9]+:' "$NEW/red-eight.txt" | sed 's/^ *//' | cut -c1-200 | sort -u | head -8
````

<details><summary>Result (63 lines)</summary>

````text
---GOFMT---
---VET---
VET_OK
---DIFF locked -> new---
@@ -121,7 +121,7 @@
 	}
 }
 
-func TestNextWithDefaultPolicyGivesAMessageFiveAttempts(t *testing.T) {
+func TestNextWithDefaultPolicyGivesAMessageEightAttempts(t *testing.T) {
 	cases := []struct {
 		name    string
 		status  int
@@ -130,12 +130,12 @@
 		reason  string
 	}{
 		{"a 500 on attempt 1 is a Retry", 500, 1, sender.Retry, ""},
-		{"a 500 on attempt 4, the last below MaxAttempts, is a Retry", 500, 4, sender.Retry, ""},
-		{"a 500 on attempt 5 is Failed with GaveUp", 500, 5, sender.Failed, sender.GaveUp},
-		{"no answer on attempt 4 is a Retry", 0, 4, sender.Retry, ""},
-		{"no answer on attempt 5 is Failed with GaveUp", 0, 5, sender.Failed, sender.GaveUp},
-		{"a 429 on attempt 6, above MaxAttempts, is Failed with GaveUp", 429, 6, sender.Failed, sender.GaveUp},
-		{"a 200 on attempt 5 is Sent", 200, 5, sender.Sent, ""},
+		{"a 500 on attempt 7, the last below MaxAttempts, is a Retry", 500, 7, sender.Retry, ""},
+		{"a 500 on attempt 8 is Failed with GaveUp", 500, 8, sender.Failed, sender.GaveUp},
+		{"no answer on attempt 7 is a Retry", 0, 7, sender.Retry, ""},
+		{"no answer on attempt 8 is Failed with GaveUp", 0, 8, sender.Failed, sender.GaveUp},
+		{"a 429 on attempt 9, above MaxAttempts, is Failed with GaveUp", 429, 9, sender.Failed, sender.GaveUp},
+		{"a 200 on attempt 8 is Sent", 200, 8, sender.Sent, ""},
 		{"a 400 on attempt 1 is Failed with Rejected", 400, 1, sender.Failed, sender.Rejected},
… (cut; 63 lines in total)
````

</details>

The rewritten policy spec is ready for your lock: the diff against the locked version is exactly the intended change, and it is red against the current five-attempt code.

**The diff, in full:** 8 lines changed and 3 added, nothing else.

- `TestNextWithDefaultPolicyGivesAMessageFiveAttempts` is renamed to `…EightAttempts`, and its boundary cases move:
  - a retry on attempt 7 (was 4)
  - `gave_up` on attempt 8 (was 5) and on attempt 9 (was 6)
  - sent on attempt 8 (was 5)
- In the bounds test, the default policy's attempt 4 is no longer called "its last retry", and three cases are added: attempt 5 at 16 s, attempt 6 at 32 s, and attempt 7 at the cap of a minute.

**Red against five attempts:** 5 cases fail on their assertions, 185 pass, no panic. The failures are the ones that tell eight from five: a 500 and no answer on attempt 7 come back `gave_up` instead of retry, and the default policy's attempts 5, 6 and 7 come back `gave_up` where a retry is wanted.

It formats and vets cleanly. The fresh spec-writer run made one write and saw only the locked file's text and the change. The code still has five attempts; I change it only after your lock.

```bash
make spec-lock
```

Can you run `make spec-lock` now?

## Prompt 11 (02 Dec 11:31 UTC)

*Ran in the terminal:*

````bash
make spec-lock
````

<details><summary>Result</summary>

````text
test ! -s spec-tests.lock || shasum -a 256 -c spec-tests.lock
internal/campaign/audience_spec_test.go: OK
internal/content/content_spec_test.go: OK
internal/httpapi/approval_spec_test.go: OK
internal/llm/rule_spec_test.go: OK
internal/segment/fuzz_spec_test.go: OK
internal/segment/query_spec_test.go: OK
internal/segment/segment_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
not locked yet: internal/sender/policy_spec_test.go
find cmd internal -name '*_spec_test.go' | sort | xargs -r shasum -a 256 > spec-tests.lock
````

</details>

### Claude

**Bash**: Verify the new lock, then commit the changed spec test and the lock alone as the approved-fix commit

````bash
make verify-spec 2>&1 | grep -E 'sender|not locked|FAILED'; echo '--- lock against the last commit ---'; LC_ALL=C git diff -- spec-tests.lock | grep '^[-+][0-9a-f]'; shasum -a 256 internal/sender/policy_spec_test.go; LC_ALL=C git status --short; git add internal/sender/policy_spec_test.go spec-tests.lock && git commit -q -F - <<'EOF'
test(sender): the default policy gives a message eight attempts (red)

An approved fix to a locked spec test. With five attempts the waits are
at most 1, 2, 4 and 8 seconds, so a provider that is down for longer
than about a quarter of a minute fails every message the worker takes
meanwhile, and nothing sends them again. The human chose eight: waits of
at most 1, 2, 4, 8, 16, 32 and 60 seconds.

The human removed the file's line from the lock, a spec-writer run that
saw the locked text and the change, and no implementation, wrote the
file again, and the human locked it. Against the locked version 8 lines
changed and 3 were added: the default policy's boundary moves from
attempt 5 to attempt 8, and its ceilings on attempts 5, 6 and 7 are
new. Against the code, which still has five attempts, 5 cases fail on
… (cut; 20 lines in total)
````

<details><summary>Result (13 lines)</summary>

````text
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
--- lock against the last commit ---
-492239f24c4f0c6b2edd2ade2f45e936e091da34a98838d5d9fd0634c2a45af9  internal/sender/policy_spec_test.go
+4946c0bf59236c3fa9d56c1cccec8c1f14e57f92660052efa3ea26f792beb36c  internal/sender/policy_spec_test.go
4946c0bf59236c3fa9d56c1cccec8c1f14e57f92660052efa3ea26f792beb36c  internal/sender/policy_spec_test.go
 M internal/sender/policy_spec_test.go
 M spec-tests.lock
a5c0f26 test(sender): the default policy gives a message eight attempts (red)
8138f28 docs: export the worker session (work item 11)
 internal/sender/policy_spec_test.go | 19 +++++++++++--------
 spec-tests.lock                     |  2 +-
 2 files changed, 12 insertions(+), 9 deletions(-)
````

</details>

The lock is verified and the approved-fix commit is in (`a5c0f26`: the changed test and one changed lock line). Now setting the default to eight attempts.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/internal/sender/policy.go`

<details><summary>Change</summary>

Replaced:

````text
// DefaultPolicy is what the worker runs with.
var DefaultPolicy = Policy{MaxAttempts: 5, Base: time.Second, Cap: time.Minute}
````

With:

````text
// DefaultPolicy is what the worker runs with. Eight attempts wait at most 1, 2, 4, 8, 16, 32
// and 60 seconds between them: about a minute on average, and two at most, before a message
// gives up. That is how long a provider can be down without failing the messages in flight.
var DefaultPolicy = Policy{MaxAttempts: 8, Base: time.Second, Cap: time.Minute}
````

</details>

**Bash**: Build, vet and run the policy spec tests with the default at eight attempts, and re-check the lock

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; gofmt -l cmd internal; go build ./... && go vet ./... && go vet -tags integration ./... && echo BUILD_VET_OK; go test -count=1 -v ./internal/sender/ > "$NEW/green-eight-unit.txt" 2>&1; echo "unit exit $?"; echo "policy spec: $(grep -c -E '^--- PASS' "$NEW/green-eight-unit.txt") tests pass, $(grep -c -E '^--- FAIL' "$NEW/green-eight-unit.txt") fail; cases: $(grep -c -E '^\s+--- PASS' "$NEW/green-eight-unit.txt") pass, $(grep -c -E '^\s+--- FAIL' "$NEW/green-eight-unit.txt") fail"; make verify-spec 2>&1 | grep -c ': OK'
````

<details><summary>Result (4 lines)</summary>

````text
BUILD_VET_OK
unit exit 0
policy spec: 5 tests pass, 0 fail; cases: 190 pass, 0 fail
9
````

</details>

**Bash**: Rebuild the stack from scratch with eight attempts and run the 5,000-user campaign again, collecting rows, attempts, the message that gave up before, and the provider's statistics

````bash
docker compose down --volumes 2>&1 | tail -1; docker compose up --build -d 2>&1 | tail -1; for i in $(seq 1 60); do code=$(curl -s -o /dev/null -w '%{http_code}' -m 2 http://localhost:8011/api/health); [ "$code" = "200" ] && break; sleep 1.5; done; echo "health: $code"
B=http://localhost:8011/api; psql_() { docker compose exec -T db psql -U app -d app -At "$@"; }
ID=$(curl -s -X POST $B/campaigns -H 'Content-Type: application/json' -d '{"brief":"Herkese: sepetindeki ürünler için %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
curl -s -X POST $B/campaigns/$ID/audience >/dev/null
# As in the earlier runs: the demo fake's rule is replaced by every city, so the audience is all 5,000 users.
psql_ -q -c "UPDATE campaigns SET rule = jsonb_build_object('conditions', jsonb_build_array(jsonb_build_object('field','city','op','in','value',(SELECT jsonb_agg(DISTINCT city) FROM users),'within_days',NULL)),'unmapped','[]'::jsonb) WHERE id = $ID"
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -N -X POST $B/campaigns/$ID/content -H 'Content-Type: application/json' -d "{\"content_version\":$V}" >/dev/null
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -X POST $B/campaigns/$ID/approve -H 'Content-Type: application/json' -d "{\"content_version\":$V}" | python3 -c 'import sys,json; 
… (cut; 18 lines in total)
````

<details><summary>Result (25 lines)</summary>

````text
Network work-item-11-docker-b0ce5f_default Removed 
 Container work-item-11-docker-b0ce5f-web-1 Started 
health: 200
campaign 1 sending matched 5000 sms {'reachable': 3798, 'no_consent': 1202} email {'reachable': 4204, 'no_consent': 796}
--- took ---
completed|00:00:56.219421
--- rows by channel, status, reason ---
email|failed|rejected|43
email|sent|-|4161
email|skipped|-|796
sms|failed|rejected|29
sms|sent|-|3769
sms|skipped|-|1202
--- attempts per channel: sum, and messages by attempts ---
email|4688|1x3773 2x385 3x41 4x4 6x1
sms|4219|1x3417 2x347 3x29 4x4 5x1
--- message 6918, which gave up with five attempts ---
6918|email|sent|6|-
--- open or locked rows left ---
0|0
--- provider /stats ---
email {'delivered': 4161, 'duplicates_suppressed': 88, 'peak_per_second': 101, 'max_per_recipient': 1} requests 4688 rate_limited 7
sms {'delivered': 3769, 'duplicates_suppressed': 79, 'peak_per_second': 101, 'max_per_recipient': 1} requests 4219 rate_limited 3
--- worker log errors ---
0
````

</details>

*Progress note:* The 5,000-user campaign verified in 56 seconds with no gave-ups, and the one that failed earlier succeeded on its sixth attempt. Running the full test target, then the docs.

**Bash**: Run the full test target with eight attempts, and locate the doc lines that state five attempts or the earlier run's numbers

````bash
NEW="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-11-docker-b0ce5f/d7c2e8ad-356d-4efe-bd47-e401571b1f32/scratchpad"; make test > "$NEW/make-test-4.txt" 2>&1; echo "make test exit: $?"; grep -E '^(ok|FAIL|---|panic)|Test Files|Tests |sender.*: OK$' "$NEW/make-test-4.txt" | tail -16; echo '--- text to update ---'; grep -n 'any other 4xx fails. Five attempts\|Starting values are 5 attempts\|Two costs seen in item 11\|In the run of 8,002 messages under the default rates\|its five attempts ran out\|On the running stack,\*\* 5,000 users' DECISIONS.md | cut -c1-120; grep -n 'Starting values: 5 attempts\|A provider that is down\|A message that gave up may have been delivered\|The same run ended with 72' docs/PLAN.md | cut -c1-120
````

<details><summary>Result (26 lines)</summary>

````text
make test exit: 0
internal/sender/policy_spec_test.go: OK
internal/sender/worker_spec_test.go: OK
ok  	github.com/bercats/smart-campaign-composer/cmd/eval	0.011s
ok  	github.com/bercats/smart-campaign-composer/cmd/setup	0.434s
ok  	github.com/bercats/smart-campaign-composer/internal/campaign	0.299s
ok  	github.com/bercats/smart-campaign-composer/internal/content	0.004s
ok  	github.com/bercats/smart-campaign-composer/internal/db	0.027s
ok  	github.com/bercats/smart-campaign-composer/internal/httpapi	0.595s
ok  	github.com/bercats/smart-campaign-composer/internal/llm	0.030s
ok  	github.com/bercats/smart-campaign-composer/internal/mockprovider	0.520s
ok  	github.com/bercats/smart-campaign-composer/internal/segment	0.054s
ok  	github.com/bercats/smart-campaign-composer/internal/sender	15.151s
[2m Test Files [22m [1m[32m4 passed[39m[22m[90m (4)[39m
[2m      Tests [22m [1m[32m12 passed[39m[22m[90m (12)[39m
--- text to update ---
26:| [12](#12-retry-policy) | Retry policy | By outcome: 429 honours `Retry-After`; 5xx, timeouts and network errors bac
402:- **On the running stack,** 5,000 users under the default failure rates, twice (53.0 s and 52.2 s): 8,002 messages t
403:- **A message that gave up was delivered.** The provider's ledger has 4,161 email deliveries for 4,160 `sent` rows: 
423:Starting values are 5 attempts, a 1 s base and a 60 s cap. The policy is a pure function that returns a delay; the d
429:Two costs seen in item 11. The five attempts are used up in about 8 seconds on average and 15 at most, since the wai
436:- In the run of 8,002 messages under the default rates 7,198 needed one attempt, 725 two, 70 three, 7 four and 2 fiv
483:  - Starting values: 5 attempts, base 1 s, cap 60 s.
553:- The provider fails by default now. The same run ended with 72 messages `rejected` and 1 `gave_up`, and about one m
738:- A message that gave up may have been delivered. The provider can deliver a message and lose its answer on every at
739:- A provider that is down. A message uses its five attempts in about 8 seconds on average and 15 at most, so an outa
````

</details>

**Bash**: Commit the change of the default to eight attempts as the green commit

````bash
git add internal/sender/policy.go && git commit -q -F - <<'EOF'
feat(sender): a message gets eight attempts (green)

DefaultPolicy.MaxAttempts is 8. The waits between attempts are at most
1, 2, 4, 8, 16, 32 and 60 seconds, about a minute on average and two at
most, which is how long the provider can be down without failing the
messages in flight. With five it was about 8 seconds and 15 at most.

The policy spec passes: 5 tests, 190 cases. On the running stack the
campaign to all 5,000 users completed in 56.2 s with 7,930 messages
sent, 72 rejected and none given up; the message that gave up with five
attempts was sent on its sixth. The provider counted one delivery a
recipient at most and as many requests as the rows count attempts.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
… (cut; 17 lines in total)
````

<details><summary>Result (2 lines)</summary>

````text
2e04b91 feat(sender): a message gets eight attempts (green)
a5c0f26 test(sender): the default policy gives a message eight attempts (red)
````

</details>

Green is committed (`2e04b91`). Updating the plan, decisions and API text to say eight, with the new run's numbers.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/API.md`

<details><summary>Change</summary>

Replaced:

````text
answered with a server error or did not answer, five times.
````

With:

````text
answered with a server error or did not answer, eight times.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
  - Starting values: 5 attempts, base 1 s, cap 60 s.
````

With:

````text
  - Starting values: 5 attempts, base 1 s, cap 60 s. The attempts became 8 on 2026-12-02 (decision 12).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
The same run ended with 72 messages `rejected` and 1 `gave_up`, and about one message in ten took more than one attempt.
````

With:

````text
The same run ended with 72 messages `rejected`, and about one message in ten took more than one attempt. With five attempts one message also `gave_up`; with eight none did.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
Seen once in 8,002 messages under the default failure rates.
- A provider that is down. A message uses its five attempts in about 8 seconds on average and 15 at most, so an outage longer than that fails the messages the worker takes during it, and nothing sends them again.
````

With:

````text
Seen once in 8,002 messages under the default failure rates when a message had five attempts, and not at all with eight.
- A provider that is down for more than a minute or two. A message waits at most 1, 2, 4, 8, 16, 32 and 60 seconds between its eight attempts, about a minute on average and two at most. An outage longer than that fails the messages the worker takes during it, and nothing sends them again.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
any other 4xx fails. Five attempts.
````

With:

````text
any other 4xx fails. Eight attempts.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
5,000 users under the default failure rates, twice (53.0 s and 52.2 s): 8,002 messages to send, 7,929 `sent`, 72 `rejected`, 1 `gave_up`. The provider: `max_per_recipient` 1 on both channels, 166 duplicates suppressed, and as many requests as the rows count attempts (4,680 on email and 4,216 on SMS in the second run).
````

With:

````text
5,000 users under the default failure rates, twice with five attempts (53.0 s and 52.2 s): 8,002 messages to send, 7,929 `sent`, 72 `rejected`, 1 `gave_up`. The provider: `max_per_recipient` 1 on both channels, 166 duplicates suppressed, and as many requests as the rows count attempts (4,680 on email and 4,216 on SMS in the second run). Once more with eight attempts (56.2 s): 7,930 `sent`, 72 `rejected`, none `gave_up`. The provider's 7,930 deliveries are the `sent` rows, `max_per_recipient` is 1 on both channels, 167 duplicates were suppressed, and the requests again equal the attempts (4,688 and 4,219).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
and its five attempts ran out.
````

With:

````text
and its five attempts ran out. With eight attempts the same message is `sent` on its sixth.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Starting values are 5 attempts, a 1 s base and a 60 s cap.
````

With:

````text
The values are 8 attempts, a 1 s base and a 60 s cap. The attempts started at 5; the costs below say why that changed.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Two costs seen in item 11. The five attempts are used up in about 8 seconds on average and 15 at most, since the waits are at most 1, 2, 4 and 8 seconds. A provider that is down for longer fails every message the worker takes meanwhile. Eight attempts would cover about a minute on average; a locked test pins the five, so this is a question to the human (2026-12-02). And a retry waits
````

With:

````text
Two costs seen in item 11. Five attempts were used up in about 8 seconds on average and 15 at most, since the waits were at most 1, 2, 4 and 8 seconds, and a provider that is down for longer fails every message the worker takes meanwhile. The review found it, and the human chose eight attempts (2026-12-02), "to have a more reliable mechanism in case of a downtime on the provider side": waits of at most 1, 2, 4, 8, 16, 32 and 60 seconds, about a minute on average and two at most. A message whose fault at the provider is permanent now takes that long to give up, and an outage longer than that still fails the messages in flight. The other cost: a retry waits
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
- In the run of 8,002 messages under the default rates 7,198 needed one attempt, 725 two, 70 three, 7 four and 2 five.
````

With:

````text
- In the run of 8,002 messages under the default rates 7,198 needed one attempt, 725 two, 70 three, 7 four and 2 five. With eight attempts: 7,190 one, 732 two, 70 three, 8 four, 1 five and 1 six, and none gave up.
- The default moved from five attempts to eight by an approved fix to the locked test (`a5c0f26`) and then the code (`2e04b91`); decision 22 has the steps.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
the human chose eight attempts (2026-12-02), "to have a more reliable mechanism in case of a downtime on the provider side": waits
````

With:

````text
the human chose eight attempts (2026-12-02), for a mechanism that holds through a downtime on the provider's side: waits
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-11-docker-b0ce5f/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
- **Unchanged since.** `git diff ecb471b HEAD` over the two spec files and the lock is empty, and `make verify-spec` passes.
- **What the tests could not see.** They passed on the first run of the implementation: 13 tests, 194 cases, the chaos run in 9.0 s.
````

With:

````text
- **Unchanged since, apart from one approved fix.** `git diff ecb471b HEAD` over `worker_spec_test.go` is empty, the policy file differs by the fix below, and `make verify-spec` passes.
- **One approved fix after the lock.** The review showed that five attempts last about 8 seconds, and the human moved the default policy to eight (decision 12). Three locked cases pinned the five, found by running the locked file against eight attempts in a scratch copy. The human removed the file's line from the lock by hand. The first `spec-writer` run could not be resumed after a restart of the session, so a new run was given the locked text and the change, and no implementation, and wrote the file again. Against the locked version 8 lines changed and 3 were added, and nothing else. Against the code, 
… (cut; 3 lines in total)
````

</details>

**Bash**: Check every remaining mention of five attempts in the docs and show the updated lines

````bash
grep -n -i -E 'five attempts|5 attempts|five times|its five' DECISIONS.md docs/PLAN.md docs/API.md CLAUDE.md README.md | cut -c1-230; echo '--- deferred list lines and API row ---'; grep -n 'A provider that is down\|gave up may have been delivered' docs/PLAN.md | cut -c1-330; grep -n '^| `gave_up`' docs/API.md | cut -c1-260; LC_ALL=C git status --short
````

<details><summary>Result (15 lines)</summary>

````text
docs/PLAN.md:483:  - Starting values: 5 attempts, base 1 s, cap 60 s. The attempts became 8 on 2026-12-02 (decision 12).
docs/PLAN.md:553:- The provider fails by default now. The same run ended with 72 messages `rejected`, and about one message in ten took more than one attempt. With five attempts one message also `gave_up`; with eight none did.
docs/PLAN.md:738:- A message that gave up may have been delivered. The provider can deliver a message and lose its answer on every attempt, and it offers no way to ask afterwards. Seen once in 8,002 messages under the default fail
DECISIONS.md:402:- **On the running stack,** 5,000 users under the default failure rates, twice with five attempts (53.0 s and 52.2 s): 8,002 messages to send, 7,929 `sent`, 72 `rejected`, 1 `gave_up`. The provider: `max_per_recip
DECISIONS.md:403:- **A message that gave up was delivered.** The provider's ledger has 4,161 email deliveries for 4,160 `sent` rows: message 6918 was delivered on an attempt whose answer was lost, and its five attempts ran out. Wi
DECISIONS.md:429:Two costs seen in item 11. Five attempts were used up in about 8 seconds on average and 15 at most, since the waits were at most 1, 2, 4 and 8 seconds, and a provider that is down for longer fails every message th
DECISIONS.md:437:- The default moved from five attempts to eight by an approved fix to the locked test (`a5c0f26`) and then the code (`2e04b91`); decision 22 has the steps.
DECISIONS.md:658:- **One approved fix after the lock.** The review showed that five attempts last about 8 seconds, and the human moved the default policy to eight (decision 12). Three locked cases pinned the five, found by running
--- deferred list lines and API row ---
738:- A message that gave up may have been delivered. The provider can deliver a message and lose its answer on every attempt, and it offers no way to ask afterwards. Seen once in 8,002 messages under the default failure rates when a message had five attempts, and not at all with eight.
739:- A provider that is down for more than a minute or two. A message waits at most 1, 2, 4, 8, 16, 32 and 60 seconds between its eight attempts, about a minute on average and two at most. An outage longer than that fails the messages the worker takes during it, and nothing sends them again.
196:| `gave_up` | Every attempt failed: the provider throttled it, answered with a server error or did not answer, eight times. The message may still have reached the person, because the provider can 
… (cut; 15 lines in total)
````

</details>

**Bash**: Commit the doc changes for eight attempts and check whether main has moved since the last merge

````bash
git add DECISIONS.md docs/API.md docs/PLAN.md && git commit -q -F - <<'EOF'
docs: eight attempts; decisions 11, 12 and 22, the plan and the contract say so

Decision 12 gives the values as 8 attempts, a 1 s base and a 60 s cap,
and says what five cost and who chose eight. Decision 22 records the
approved fix to the locked policy test. The run with eight attempts is
in decisions 11 and 12: 7,930 sent, 72 rejected, none given up, and the
message that gave up with five sent on its sixth attempt. The plan's
list of what is left out and the reasons table of docs/API.md follow.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
LC_ALL=C git log --oneline -4; echo '--- main ---'; LC_ALL=C git log --oneline -1 main; LC_ALL=C git merge-base --is-ancestor main HEAD && echo "main is an ancestor of this branch"
````

<details><summary>Result (7 lines)</summary>

````text
4ce49d4 docs: eight attempts; decisions 11, 12 and 22, the plan and the contract say so
2e04b91 feat(sender): a message gets eight attempts (green)
a5c0f26 test(sender): the default policy gives a message eight attempts (red)
8138f28 docs: export the worker session (work item 11)
--- main ---
8138f28 docs: export the worker session (work item 11)
main is an ancestor of this branch
````

</details>
