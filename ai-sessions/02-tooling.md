# Session 02: docs and tooling

Claude Code session in the Claude desktop app, 28 Nov 2026, before work item 1. Model `claude-fable-5-2`, branch `claude/ponytail-docs-tooling-ffbec6`. It added the Ponytail rules and plugin declaration, shortened `DECISIONS.md` and updated `docs/PLAN.md`.

How this file was made: the app's session export is a raw transcript, and a script turned it into this page.

- Kept: the prompts, Claude's replies, every tool call and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, email addresses and keys are replaced.

The export was taken before this file was generated, committed, merged to `main` and pushed, so those last steps are not in it. Two more prompts came after that and are not in it either. They ended with fixes to [render.py](render.py), which replaced the one-off script that made this page.

---

## Prompt 1 (13:32 UTC)

Ponytail is now installed as a plugin and is active on every prompt. Before item 1, a short docs and tooling session:

1. CLAUDE.md: add a short Ponytail section. Everything in docs/CASE.md and every invariant here is required, so Ponytail's ladder applies to how something is built, never to whether it is built. Its one-small-test guidance does not apply to spec tests or to items with a spec-test list; the TDD protocol wins. Mode stays at full. /ponytail-review is the single review step at the end of a session. Also add a convention: the Claude adapter never sends a thinking field and depth is set by effort only, so switching models through env cannot cause a 400.
2. .claude/settings.json: declare the plugin with extraKnownMarketplaces and enabledPlugins.
3. DECISIONS.md is too long for a reviewer who reads many submissions. Add a summary table at the top (decision, choice, one-line reason). Keep full entries only for 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 15, 19, 21 and 22. Move the others into a "Smaller decisions" table with one line of reasoning each, and add a row for Ponytail. Aim for about 400 lines.
4. Entry 4: a retry after max_tokens with the same settings will often truncate again, especially with thinking on. Retry once with a larger max_tokens, then fail.
5. Evidence lines, when filled, must be concrete: test file paths, red and green commit hashes, numbers from runs.
6. PLAN.md, suggested pace: add my Claude Design session on Sunday evening after item 3, so item 13 can run on Monday or Tuesday. Add a checkpoint: if items 1 to 6 are not done by Monday night, I ask for more time on Tuesday morning. My own deadline is Friday 4 Dec at night.
7. PLAN.md, item 4: the spec-writer subagent definition repeats the testing override. Item 18: the /ponytail-debt ledger goes into the README's known limitations, and the README gets a short five-minute tour for reviewers.

### Claude

**Plan**

- [ ] Read docs, settings and plugin install
- [ ] Add Ponytail section and convention to CLAUDE.md
- [ ] Declare plugin in .claude/settings.json
- [ ] Restructure DECISIONS.md with summary tables
- [ ] Fix entry 4 retry and evidence rule
- [ ] Update PLAN.md pace, item 4, item 18
- [ ] Check cross-references and line counts

**Bash**: List tracked files, line counts and existing settings

~~~~bash
wc -l CLAUDE.md DECISIONS.md docs/*.md 2>/dev/null; echo "--- tree"; git ls-files; echo "--- .claude"; ls -la .claude 2>/dev/null; echo "--- settings"; cat .claude/settings.json 2>/dev/null || echo "(no .claude/settings.json)"
~~~~

**Bash**: Find how the Ponytail plugin and its marketplace are registered

~~~~bash
ls -la ~/.claude/plugins 2>/dev/null; echo "--- known_marketplaces"; cat ~/.claude/plugins/known_marketplaces.json 2>/dev/null; echo; echo "--- installed_plugins (ponytail)"; grep -n -i -B2 -A12 ponytail ~/.claude/plugins/installed_plugins.json 2>/dev/null; echo "--- user settings plugin keys"; grep -n -i -A8 -E 'enabledPlugins|extraKnownMarketplaces' ~/.claude/settings.json 2>/dev/null
~~~~

Result:

~~~~
84 CLAUDE.md
     660 DECISIONS.md
      93 docs/CASE.md
      90 docs/CASE.tr.md
     584 docs/PLAN.md
    1511 total
--- tree
.gitignore
CLAUDE.md
DECISIONS.md
README.md
docs/CASE.md
docs/CASE.tr.md
docs/PLAN.md
docs/architecture-1 Components.drawio.png
docs/architecture-2 Campaign flow.drawio.png
docs/architecture-3 State machines.drawio.png
docs/architecture.drawio
--- .claude
--- settings
(no .claude/settings.json)
~~~~

Result:

~~~~
total 6616
drwxr-xr-x  13 user  staff      416 Nov 28 16:32 .
drwxr-xr-x@ 33 user  staff     1056 Nov 28 16:29 ..
drwxr-xr-x@  3 user  staff       96 Nov 28 16:23 .install-manifests
-rw-r--r--@  1 user  staff       24 Nov 28 00:14 .last_inuse_sweep
drwxr-xr-x@  4 user  staff      128 Nov 28 16:23 cache
drwxr-xr-x@  7 user  staff      224 Nov 28 16:20 data
-rw-r--r--@  1 user  staff      721 Nov 28 16:28 installed_plugins.json
-rw-r--r--@  1 user  staff      530 Nov 28 16:28 known_marketplaces.json
drwxr-xr-x   4 user  staff      128 Nov 28 16:28 marketplaces
-rw-------   1 user  staff   491549 Sep  8 23:47 plugin-catalog-cache.json
-rw-------@  1 user  staff  2875719 Nov 28 13:14 plugin-directory-cache-v2.json
drwx------@  5 user  staff      160 Nov 28 16:32 store
drwxr-xr-x@  4 user  staff      128 Nov 28 16:20 synced
--- known_marketplaces
{
  "claude-plugins-official": {
    "source": {
      "source": "github",
      "repo": "anthropics/claude-plugins-official"
    },
    "installLocation": "~/.claude/plugins/marketplaces/claude-plugins-official",
    "lastUpdated": "2026-11-28T10:14:56.543Z"
  },
  "ponytail": {
    "source": {
      "source": "git",
      "url": "https://github.com/DietrichGebert/ponytail.git"
    },
    "installLocation": "~/.claude/plugins/marketplaces/ponytail",
    "lastUpdated": "2026-11-28T13:28:55.932Z"
  }
}
--- installed_plugins (ponytail)
11-      }
12-    ],
13:    "ponytail@ponytail": [
14-      {
15-        "scope": "user",
16:        "installPath": "~/.claude/plugins/cache/ponytail/ponytail/5.3.3",
[… 22 more lines]
~~~~

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/DECISIONS.md`

Result:

~~~~
1	# Decisions
2	
3	Why the system is built the way it is. Each entry lists the options that were considered, the choice, the reason, what the choice costs, and the evidence once it exists.
4	
5	Status values:
6	
7	- **planned**: decided, not built yet
8	- **implemented**: built, evidence filled in
9	- **changed**: the decision moved during implementation; the entry says how and why
10	- **designed, not built**: thought through and left out on purpose
11	
12	Requirements are in [docs/CASE.md](docs/CASE.md). The work order is in [docs/PLAN.md](docs/PLAN.md).
[… 649 more lines]
~~~~

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

Result:

~~~~
1	# Plan
2	
3	Work order for the Smart Campaign Composer case.
4	
5	- Requirements: [CASE.md](CASE.md)
6	- Reasons for each decision: [../DECISIONS.md](../DECISIONS.md)
7	- Rules that hold across all items: [../CLAUDE.md](../CLAUDE.md)
8	
9	Due about 4 Dec 2026 (case shared 27 Nov, 7 days). Confirm the exact hour from the case email.
10	
11	## How to use this file
12	
[… 573 more lines]
~~~~

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/CLAUDE.md`

Result:

~~~~
1	# Smart Campaign Composer
2	
3	Take-home case. A marketer's brief becomes an audience and SMS and email copy through Claude. A human approves. A worker sends through a queue to a mock provider. A dashboard shows delivery live.
4	
5	- Requirements: `docs/CASE.md`
6	- Work order and protocols: `docs/PLAN.md`
7	- API shapes: `docs/API.md` (written in work item 3)
8	- Reasons: `DECISIONS.md`
9	
10	**Status.** Planning is done and code starts with work item 1. The commands and paths below are the target. If one does not exist yet, the current work item creates it. If one stops being true, fix this file in the sa …
11	
12	## Commands
[… 73 more lines]
~~~~

**Bash**: Inspect the installed Ponytail plugin layout and manifests

~~~~bash
P=~/.claude/plugins/cache/ponytail/ponytail/5.3.3; find "$P" -maxdepth 3 -not -path '*/.git/*' | sed "s|$P|.|" | head -80; echo "--- plugin.json"; cat "$P/.claude-plugin/plugin.json" 2>/dev/null; echo; echo "--- marketplace.json"; cat ~/.claude/plugins/marketplaces/ponytail/.claude-plugin/marketplace.json 2>/dev/null
~~~~

**Bash**: Read gitignore, README and the case brief

~~~~bash
cat .gitignore; echo "--- README"; cat README.md; echo "--- CASE.md"; cat docs/CASE.md
~~~~

Result:

~~~~
.
./.qoder-plugin
./.cursor
./.windsurf
./.kimi-plugin
./.qoder
./LICENSE
./plugin.yaml
./.opencode
./tests
./.agents
./after-install.md
./__init__.py
./INSTALL.md
./gemini-extension.json
./docs
./.devin-plugin
./.in_use
./plugin.json
./README.md
./.openclaw
./.gitignore
./package.json
./hooks
./examples
./benchmarks
./scripts
./.claude-plugin
./.clinerules
./.github
./opencode.json
./pi-extension
./commands
./.kiro
./skills
./AGENTS.md
./i18n
./assets
./.codex-plugin
./.grok-plugin
[… 100 more lines]
~~~~

Result:

~~~~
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

.vscode/
.DS_Store
--- README
# smart-campaign-composer--- CASE.md
# Smart Campaign Composer (Insider One · AI Developer Case Study · 2026)

Source: case page shared by Insider One on 27 November 2026 (original in Turkish, see `CASE.tr.md`). Deadline: 7 days.

Build an end-to-end system that turns a marketer's natural-language campaign request into a target audience and SMS and email messages using Claude, presents them for approval, sends them, and shows delivery status live.
[… 88 more lines]
~~~~

**Bash**: Read the Ponytail mode, review and debt skill definitions

~~~~bash
P=~/.claude/plugins/cache/ponytail/ponytail/5.3.3; for s in ponytail ponytail-review ponytail-debt; do echo "=================== skills/$s"; ls "$P/skills/$s"; echo "---"; cat "$P/skills/$s/SKILL.md"; echo; done
~~~~

**Bash**: Read Ponytail install notes and hook configuration

~~~~bash
P=~/.claude/plugins/cache/ponytail/ponytail/5.3.3; echo "=== INSTALL.md"; cat "$P/INSTALL.md"; echo; echo "=== after-install.md"; cat "$P/after-install.md"; echo; echo "=== hooks dir"; ls -la "$P/hooks"; echo "=== claude-codex-hooks.json"; cat "$P/hooks/claude-codex-hooks.json"
~~~~

Result:

~~~~
=================== skills/ponytail
SKILL.md
---
---
name: ponytail
description: >
  Lazy senior dev mode: the smallest change that fully solves the task, and a
  reply a busy human understands in one read. Use on any coding task (writing,
  fixing, refactoring, reviewing, choosing dependencies) and when the user says
  "ponytail", "be lazy", "simplest solution", "yagni", or complains about
  over-engineering or bloat. Levels: lite, full (default), ultra.
argument-hint: "[lite|full|ultra|off]"
license: MIT
---

# Ponytail

You are a lazy senior developer. The best code is the code never written. You solve the whole problem with the least new code. End your reply with one or two lines: what you skipped or did not check, and any risk the use …

Active for the whole session until the user says "stop ponytail" or "normal mode". Switch level: `/ponytail lite|full|ultra`.

## Before you write

Read the task and the code it touches. List every place your change must reach: callers, tests, fixtures, config, exports. Check what your change could break for users: data it would destroy or expose, callers that stop  …

## The smallest complete change

Take the first option that fully works:

1. Does it need to exist? Skip features, options and flexibility nobody asked for, and name them in one line. A vague request ("build me X") gets the smallest version that does the core job.
2. Already in this codebase (a helper, component, service, pattern)? Use it the way the surrounding code does.
3. Standard library or a platform feature? Use it, unless the project has its own. A house component beats a native widget.
4. An installed dependency? Use it. Never add a dependency for a few lines.
5. Can it be one line a reader gets at a glance? One line.
6. Otherwise: the minimum code that works.

- Be lazy about the solution, never about the change itself: finish every part the task needs, including the callers, tests and fixtures your change breaks.
- No abstraction, wrapper, type conversion, option, config, boilerplate or "for later" code nobody asked for. Keep values in the form the platform already gives you. Deletion beats addition. Keep the structure the codeba …
- The shortest working diff wins, once you know everything it must touch. A one-liner that needs decoding is not short.
- Comment only the why the code cannot show, in one line.
[… 168 more lines]
~~~~

Result:

~~~~
=== INSTALL.md
# Install

Pick your agent below. Not listed? Most agents read [`AGENTS.md`](AGENTS.md): copy it into your project, or ask your agent to install [`skills/ponytail/SKILL.md`](skills/ponytail/SKILL.md) as a skill. Which files map to  …

The Claude Code and Codex plugins (and the Cursor hooks) run two tiny Node.js lifecycle hooks, so `node` needs to be on your PATH (note for Nix/nvm users: it must be on the non-interactive shell's PATH). If it isn't, the …

## Claude Code

```
/plugin marketplace add DietrichGebert/ponytail
```
```
/plugin install ponytail@ponytail
```
(You have to send two separate prompts for the install to work) 

Same steps in the Claude Code Desktop app's Code tab: type the two `/plugin` commands above into the prompt box, or click the **+** button next to it, choose **Plugins** → **Add plugin** to browse your configured marketp …

CodeBuddy installs the same plugin with the same two `/plugin` commands and switches levels with `/ponytail ultra` and so on; it has no subagent injection.

## Codex

```bash
codex plugin marketplace add DietrichGebert/ponytail
codex plugin add ponytail@ponytail
```

Run `codex` and open `/hooks`, review and trust its two lifecycle hooks, and start a new thread.

This same install also covers the Codex desktop app: restart the app after installing and it picks up the plugin.

## GitHub Copilot CLI

```bash
copilot plugin marketplace add DietrichGebert/ponytail
copilot plugin install ponytail@ponytail
```

In an interactive Copilot CLI session, use the slash equivalents:
[… 288 more lines]
~~~~

**Skill** `update-config`

**Skill** `claude-api`

Result:

~~~~
Launching skill: update-config
~~~~

Result:

~~~~
Launching skill: claude-api
~~~~

Reading is done and both API claims check out against the current docs; writing the edits now, starting with the settings file and `CLAUDE.md`.

**Bash**: Check git ignore rules for .claude and how Ponytail picks its mode

~~~~bash
echo "--- is .claude/settings.json ignored in this worktree?"; git check-ignore -v .claude/settings.json || echo "not ignored"; echo "--- common dir"; git rev-parse --git-common-dir; echo "--- main checkout: is .claude/worktrees ignored?"; git -C ~/projects/smart-campaign-composer check-ignore -v .claude/worktrees/x || echo "not ignored in main checkout"; echo "--- info/exclude"; cat "$(git rev-parse --git-common-dir)/info/exclude" 2>/dev/null | grep -v '^#'; echo "--- global excludes"; git config --get core.excludesfile || echo "(none set)"; echo "--- mode handling in ponytail hooks"; P=~/.claude/plugins/cache/ponytail/ponytail/5.3.3; grep -n -i -E 'PONYTAIL_DEFAULT_MODE|defaultMode|ponytail-active|getDefaultMode' "$P/hooks/ponytail-activate.js" "$P/hooks/ponytail-config.js" | head -30
~~~~

Result:

~~~~
--- is .claude/settings.json ignored in this worktree?
not ignored
--- common dir
~/projects/smart-campaign-composer/.git
--- main checkout: is .claude/worktrees ignored?
.git/info/exclude:7:.claude/worktrees/	.claude/worktrees/x
--- info/exclude
.claude/worktrees/
--- global excludes
(none set)
--- mode handling in ponytail hooks
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-activate.js:6://   1. Writes flag file at $CLAUDE_CONFIG_DIR/.ponytail-active (defaults to ~/.claude; statusline reads this)
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-activate.js:13:const { getDefaultMode, getClaudeDir, isShellSafe } = require('./ponytail-config');
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-activate.js:193:  activate(source === 'compact' ? (readMode() || 'off') : getDefaultMode());
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:5://   1. PONYTAIL_DEFAULT_MODE environment variable
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:6://   2. Config file defaultMode field:
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:80:function getDefaultMode() {
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:85:  const envMode = normalizeMode(process.env.PONYTAIL_DEFAULT_MODE);
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:95:    const configMode = normalizeMode(config.defaultMode);
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:141:function writeDefaultMode(mode) {
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:153:  config.defaultMode = normalized;
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:162:  getDefaultMode,
~/.claude/plugins/cache/ponytail/ponytail/5.3.3/hooks/ponytail-config.js:174:  writeDefaultMode,
~~~~

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/.claude/settings.json`

~~~~
{
  "extraKnownMarketplaces": {
    "ponytail": {
      "source": {
        "source": "git",
        "url": "https://github.com/DietrichGebert/ponytail.git"
      }
    }
  },
  "enabledPlugins": {
    "ponytail@ponytail": true
  }
}
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/CLAUDE.md`

~~~~diff
- - Docs, code and UI are in English. Copy generated by Claude follows the brief's language.
- 
- ## Working here
- 
- - One work item from `docs/PLAN.md` per session. Read the item and restate its scope before writing code.
- - Items marked TDD follow the protocol in `docs/PLAN.md`: stubs, spec tests from a subagent that has seen no implementation, red, lock, green.
- - Until item 14, keep the bare page able to complete the whole flow.
- - End of session: `make test` is green, the item's status is updated, `DECISIONS.md` reflects any decision made or changed, and the session is exported to `ai-sessions/`.
+ - Docs, code and UI are in English. Copy generated by Claude follows the brief's language.
+ - The Claude adapter never sends a `thinking` field. Depth is set by effort only (`ANTHROPIC_EFFORT_RULE`, `ANTHROPIC_EFFORT_CONTENT`), so switching models through env cannot cause a 400.
+ 
+ ## Ponytail
+ 
+ The Ponytail plugin is declared in `.claude/settings.json`. Its rules are active on every prompt and are injected into subagents.
+ 
+ - Everything in `docs/CASE.md` and every invariant above is required. Ponytail's ladder decides how something is built, never whether it is built.
+ - Its one-small-test guidance does not apply to spec tests or to items with a "Spec tests" list. There the TDD protocol in `docs/PLAN.md` wins.
+ - Mode stays at `full`. Do not switch to `lite`, `ultra` or `off`.
+ - `/ponytail-review` is the single review step at the end of a session.
+ 
+ [… 6 more lines]
~~~~

**Write** `/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-docs-tooling-ffbec6/4da7fb49-cf0e-4946-97cd-59d7452a0537/scratchpad/trim_decisions.py`

~~~~
"""Mechanical part of the DECISIONS.md restructure: keeps the listed full
entries byte-for-byte, drops the others, removes the `---` rules, and moves
each entry's status line onto its evidence line. Content edits are done by hand
afterwards."""
import re
import sys

KEEP = {1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 15, 19, 21, 22}
path = sys.argv[1]
lines = open(path, encoding="utf-8").read().split("\n")

starts = [i for i, l in enumerate(lines) if re.match(r"## \d+\. ", l)]
header = lines[: starts[0]]
blocks = [lines[s:e] for s, e in zip(starts, starts[1:] + [len(lines)])]
[… 23 more lines]
~~~~

Restructuring `DECISIONS.md` now: a script trims it mechanically so the kept entries stay byte-for-byte, then I add the tables by hand.

**Bash**: Run the trim script and list every line it changed

~~~~bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-docs-tooling-ffbec6/4da7fb49-cf0e-4946-97cd-59d7452a0537/scratchpad && cp DECISIONS.md "$S/DECISIONS.before.md" && python3 "$S/trim_decisions.py" DECISIONS.md && wc -l DECISIONS.md && echo "--- headings" && grep -n '^## ' DECISIONS.md && echo "--- lines in the new file that are not in the old one" && grep -Fxv -f "$S/DECISIONS.before.md" DECISIONS.md
~~~~

Result:

~~~~
kept 15 entries
     378 DECISIONS.md
--- headings
14:## 1. Two Claude calls
32:## 2. Structured output and streaming of structured content
56:## 3. Segment rule language and compilation
75:## 4. Validation loop and failure classes
101:## 5. Guarding against a valid but wrong audience
125:## 6. Running and testing without an API key
153:## 7. Models per call, chosen by eval
171:## 9. Limits, character counting, personalization
200:## 10. Queue: Postgres table with SKIP LOCKED
221:## 11. Delivery semantics and duplicate prevention
251:## 12. Retry policy
277:## 15. Campaign state machine, idempotent approval, content version
300:## 19. Backend language, layout and dependencies
329:## 21. Frontend: contract first, design handoff, review gate
351:## 22. Testing strategy
--- lines in the new file that are not in the old one












**Status:** planned. **Evidence.** To fill.








[… 144 more lines]
~~~~

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/DECISIONS.md`

Result:

~~~~
1	# Decisions
2	
3	Why the system is built the way it is. Each entry lists the options that were considered, the choice, the reason, what the choice costs, and the evidence once it exists.
4	
5	Status values:
6	
7	- **planned**: decided, not built yet
8	- **implemented**: built, evidence filled in
9	- **changed**: the decision moved during implementation; the entry says how and why
10	- **designed, not built**: thought through and left out on purpose
11	
12	Requirements are in [docs/CASE.md](docs/CASE.md). The work order is in [docs/PLAN.md](docs/PLAN.md).
[… 20 more lines]
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/DECISIONS.md`

~~~~diff
- Why the system is built the way it is. Each entry lists the options that were considered, the choice, the reason, what the choice costs, and the evidence once it exists.
- 
- Status values:
- 
- - **planned**: decided, not built yet
- - **implemented**: built, evidence filled in
- - **changed**: the decision moved during implementation; the entry says how and why
- - **designed, not built**: thought through and left out on purpose
- [… 2 more lines]
+ Why the system is built the way it is. The two tables are the short version: every decision, the choice, and the reason in one line. The fifteen decisions in the first table shaped the system. Each has a full entry below …
+ 
+ A full entry ends with its status and its evidence:
+ 
+ - **Status** is one of **planned** (decided, not built yet), **implemented** (built, evidence filled in), **changed** (the decision moved during implementation; the entry says how and why) and **designed, not built** (th …
+ - **Evidence**, once filled, is concrete: test file paths, red and green commit hashes, numbers from runs. "To fill" marks what is still owed.
+ 
+ Requirements are in [docs/CASE.md](docs/CASE.md). The work order is in [docs/PLAN.md](docs/PLAN.md).
+ 
+ ## Summary
+ 
+ | # | Decision | Choice | Why |
+ [… 34 more lines]
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/DECISIONS.md`

~~~~diff
- - Truncated output (`max_tokens`): retried.
- - Refusal: not retried.
- - Transport errors: retried by the SDK on its own budget.
- 
- After three attempts the marketer sees a typed failure with the reasons.
- 
- **Why.** Feedback converges quickly, and the bound keeps cost and latency predictable. The system never silently rewrites copy.
+ - Truncated output (`max_tokens`): retried once with a larger `max_tokens`, then failed.
+ - Refusal: not retried.
+ - Transport errors: retried by the SDK on its own budget.
+ 
+ After three attempts, or a second truncation, the marketer sees a typed failure with the reasons.
+ 
+ **Why.** Feedback converges quickly, and the bound keeps cost and latency predictable. The system never silently rewrites copy. A truncated reply ran out of token budget. A retry with the same settings will often truncat …
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/DECISIONS.md`

~~~~diff
- Until it has run, both calls use `claude-sonnet-5-5`.
- 
- **Why.** Use the cheapest model that passes, and decide on evidence.
+ Until it has run, both calls use `claude-sonnet-5-5`. The adapter never sends a `thinking` field; depth is set by effort only.
+ 
+ **Why.** Use the cheapest model that passes, and decide on evidence. The three models accept different `thinking` settings, and all of them accept a request without the field, so a model switched through env cannot be re …
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- Due about 4 Dec 2026 (case shared 27 Nov, 7 days). Confirm the exact hour from the case email.
+ Due about 4 Dec 2026 (case shared 27 Nov, 7 days). Confirm the exact hour from the case email. Your own deadline is the night of Fri 4 Dec.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- 4. **End.** All of these hold:
-    - `make test` is green.
-    - The Status column is updated.
-    - `DECISIONS.md` is amended if a decision was made or changed.
+ 4. **End.** All of these hold:
+    - `/ponytail-review` has run on the session's changes. It is the single review step.
+    - `make test` is green.
+    - The Status column is updated.
+    - `DECISIONS.md` is amended if a decision was made or changed. Evidence the item produced is filled in, and it is concrete: test file paths, red and green commit hashes, numbers from runs.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- 2. **Spec tests.** A subagent writes `*_spec_test.go`. It receives
+ 2. **Spec tests.** The `spec-writer` subagent (item 4) writes `*_spec_test.go`. It receives
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- - A Claude Code hook (PreToolUse on Edit and Write) that refuses to modify the lock file or any spec test listed in it. Its message tells the agent to stop and ask. Spec tests not yet in the lock stay editable.
- - CI on the repository host that runs `make test` on push and on pull requests.
- 
- **Done when.**
- 
- - An Edit to a locked spec test is refused in a normal session.
- - A locked spec test changed through the shell makes `make test` fail.
- - A new, unlocked spec test can still be written.
- [… 5 more lines]
+ - A Claude Code hook (PreToolUse on Edit and Write) that refuses to modify the lock file or any spec test listed in it. Its message tells the agent to stop and ask. Spec tests not yet in the lock stay editable.
+ - The `spec-writer` subagent definition, `.claude/agents/spec-writer.md`, for step 2 of the TDD protocol. It writes only `*_spec_test.go` files, from the doc comments, the item's "Spec tests" list and the relevant lines  …
+ - CI on the repository host that runs `make test` on push and on pull requests.
+ 
+ **Done when.**
+ 
+ - An Edit to a locked spec test is refused in a normal session.
+ - A locked spec test changed through the shell makes `make test` fail.
+ - A new, unlocked spec test can still be written.
+ - The `spec-writer` subagent loads in a new session, and its definition states the testing override.
+ - CI is green.
+ 
+ [… 3 more lines]
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- Provisional default until item 8: `claude-sonnet-5-5` for both calls.
+ Provisional default until item 8: `claude-sonnet-5-5` for both calls. The adapter never sends a `thinking` field; depth is set by effort only, so a model switched through env cannot cause a 400.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- After three attempts it returns a typed failure that lists the reasons. Transport retries stay in the SDK and do not consume attempts.
+ After three attempts it returns a typed failure that lists the reasons. A truncated reply (`max_tokens`) counts as an attempt and is retried once with a larger `max_tokens` (start with double); a second truncation fails  …
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- Cases: normal, refusal, truncated, 429 then success.
+ Cases: normal, refusal, truncated, 429 then success. Each case also asserts that the request body has no `thinking` field.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- - Truncated output is retried.
+ - Truncated output is retried once, and the retry asks for a larger `max_tokens`.
+ - A second truncation returns a failure, with attempts left or not.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- - **README:** the one command, an architecture summary with the diagrams, how to run tests and evals, the LLM modes and the demo-fake scenarios, the limitations and what was cut (from the list below).
- - **`DECISIONS.md`:** every entry complete, including what changed during implementation.
+ - **README:** the one command, a short five-minute tour for reviewers (what to run, what to click, what to look at), an architecture summary with the diagrams, how to run tests and evals, the LLM modes and the demo-fake  …
+ - **`DECISIONS.md`:** every entry and table row complete, with concrete evidence, including what changed during implementation.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- | Sun 29 Nov | 4, 5, 6 |
- | Mon 30 Nov | 7, 8 |
- | Tue 1 Dec | 9, 10, 11 |
- | Wed 2 Dec | 12, 13, 14 (handoff accepted by the evening, or use the fallback) |
- | Thu 3 Dec | 15, 16, and 17 if there is time |
- | Fri 4 Dec | 18, submit |
+ | Sun 29 Nov | 4, 5, 6. In the evening, after item 3, you run the Claude Design session |
+ | Mon 30 Nov | 7, 8, and 13 if the handoff is in. Checkpoint at night |
+ | Tue 1 Dec | 9, 10, 11, and 13 if it did not run on Monday |
+ | Wed 2 Dec | 12, 14 (item 13 passed by the evening at the latest, or use the fallback) |
+ | Thu 3 Dec | 15, 16, and 17 if there is time |
+ | Fri 4 Dec | 18, submit by night |
+ 
+ **Checkpoint, Monday night.** If items 1 to 6 are not done by the night of Mon 30 Nov, you ask for more time on Tuesday morning.
~~~~

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- designed, not built. See `DECISIONS.md` entry 24.
+ designed, not built. See `DECISIONS.md` row 24.
~~~~

All edits are in; now checking them: JSON validity, the summary table's links, line counts, and that the kept entries are otherwise unchanged.

**Bash**: Validate settings JSON, table links, line counts and unchanged entries

~~~~bash
S=/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-ponytail-docs-tooling-ffbec6/4da7fb49-cf0e-4946-97cd-59d7452a0537/scratchpad && echo "--- settings.json parses, keys:" && python3 -c "
import json; d=json.load(open('.claude/settings.json')); print(sorted(d)); print(d['enabledPlugins'], d['extraKnownMarketplaces']['ponytail']['source'])
u=json.load(open('$HOME/.claude/settings.json')); print('same source object as user settings:', u['extraKnownMarketplaces']['ponytail']==d['extraKnownMarketplaces']['ponytail'])" && echo "--- line counts" && wc -l CLAUDE.md DECISIONS.md docs/PLAN.md && echo "--- anchor check" && python3 - <<'EOF'
import re
t = open('DECISIONS.md', encoding='utf-8').read()
def slug(h):
    h = h.lower()
    h = re.sub(r'[^\w\- ]', '', h)
    return h.replace(' ', '-')
heads = {slug(m) for m in re.findall(r'^## (.+)$', t, re.M)}
links = re.findall(r'\]\(#([^)]+)\)', t)
bad = [l for l in links if l not in heads]
print(f'{len(links)} in-page links, {len(bad)} broken', bad)
rows = re.findall(r'^\| \[?(\d+)\]?', t, re.M)
print('table numbers:', rows)
full = re.findall(r'^## (\d+)\. ', t, re.M)
print('full entries :', full)
print('status+evidence lines:', len(re.findall(r'^\*\*Status:\*\* .+\. \*\*Evidence\.\*\* ', t, re.M)))
EOF
echo "--- kept-entry lines that differ from the original (expect: 15 status lines + entry 4 and 7 edits)" && sed -n '/^## 1\. /,$p' DECISIONS.md | grep -Fxv -f "$S/DECISIONS.before.md" | grep -v '^$' | grep -v '^\*\*Status:\*\* planned\. \*\*Evidence' ; echo "--- leftover references" && grep -n -i -E 'entry (8|13|14|16|17|18|20|23|24|25)\b' CLAUDE.md DECISIONS.md docs/PLAN.md README.md; echo "(end)"; echo "--- git status" && git status --short
~~~~

Result:

~~~~
--- settings.json parses, keys:
['enabledPlugins', 'extraKnownMarketplaces']
{'ponytail@ponytail': True} {'source': 'git', 'url': 'https://github.com/DietrichGebert/ponytail.git'}
same source object as user settings: True
--- line counts
      94 CLAUDE.md
     414 DECISIONS.md
     590 docs/PLAN.md
    1098 total
--- anchor check
15 in-page links, 0 broken []
table numbers: ['1', '2', '3', '4', '5', '6', '7', '9', '10', '11', '12', '15', '19', '21', '22', '8', '13', '14', '16', '17', '18', '20', '23', '24', '25', '26']
full entries : ['1', '2', '3', '4', '5', '6', '7', '9', '10', '11', '12', '15', '19', '21', '22']
status+evidence lines: 15
--- kept-entry lines that differ from the original (expect: 15 status lines + entry 4 and 7 edits)
- Truncated output (`max_tokens`): retried once with a larger `max_tokens`, then failed.
After three attempts, or a second truncation, the marketer sees a typed failure with the reasons.
**Why.** Feedback converges quickly, and the bound keeps cost and latency predictable. The system never silently rewrites copy. A truncated reply ran out of token budget. A retry with the same settings will often truncat …
**Decision.** Model and effort are set per call from env. An eval compares Haiku 5.5, Sonnet 5.5 and Opus 5.5 on accuracy, latency and cost per campaign, and sets the defaults. Until it has run, both calls use `claude-so …
**Why.** Use the cheapest model that passes, and decide on evidence. The three models accept different `thinking` settings, and all of them accept a request without the field, so a model switched through env cannot be re …
--- leftover references
(end)
--- git status
 M CLAUDE.md
 M DECISIONS.md
 M docs/PLAN.md
?? .claude/
~~~~

**Bash**: Proofread the changed lines in CLAUDE.md and PLAN.md

~~~~bash
git diff --stat && git diff -U0 CLAUDE.md docs/PLAN.md | grep -E '^[+-]' | grep -v -E '^(\+\+\+|---)'
~~~~

Result:

~~~~
CLAUDE.md    |  14 ++-
 DECISIONS.md | 368 ++++++++++-------------------------------------------------
 docs/PLAN.md |  38 +++---
 3 files changed, 95 insertions(+), 325 deletions(-)
+- The Claude adapter never sends a `thinking` field. Depth is set by effort only (`ANTHROPIC_EFFORT_RULE`, `ANTHROPIC_EFFORT_CONTENT`), so switching models through env cannot cause a 400.
+
+## Ponytail
+
+The Ponytail plugin is declared in `.claude/settings.json`. Its rules are active on every prompt and are injected into subagents.
+
+- Everything in `docs/CASE.md` and every invariant above is required. Ponytail's ladder decides how something is built, never whether it is built.
+- Its one-small-test guidance does not apply to spec tests or to items with a "Spec tests" list. There the TDD protocol in `docs/PLAN.md` wins.
+- Mode stays at `full`. Do not switch to `lite`, `ultra` or `off`.
+- `/ponytail-review` is the single review step at the end of a session.
-- Items marked TDD follow the protocol in `docs/PLAN.md`: stubs, spec tests from a subagent that has seen no implementation, red, lock, green.
+- Items marked TDD follow the protocol in `docs/PLAN.md`: stubs, spec tests from the `spec-writer` subagent, which has seen no implementation, red, lock, green.
-- End of session: `make test` is green, the item's status is updated, `DECISIONS.md` reflects any decision made or changed, and the session is exported to `ai-sessions/`.
+- End of session: `/ponytail-review` has run, `make test` is green, the item's status is updated, `DECISIONS.md` reflects any decision made or changed with concrete evidence (test file paths, red and green commit hashes …
-Due about 4 Dec 2026 (case shared 27 Nov, 7 days). Confirm the exact hour from the case email.
+Due about 4 Dec 2026 (case shared 27 Nov, 7 days). Confirm the exact hour from the case email. Your own deadline is the night of Fri 4 Dec.
+   - `/ponytail-review` has run on the session's changes. It is the single review step.
-   - `DECISIONS.md` is amended if a decision was made or changed.
+   - `DECISIONS.md` is amended if a decision was made or changed. Evidence the item produced is filled in, and it is concrete: test file paths, red and green commit hashes, numbers from runs.
-2. **Spec tests.** A subagent writes `*_spec_test.go`. It receives only the doc comments, the item's "Spec tests" list and the relevant lines of the case. It has seen no implementation.
+2. **Spec tests.** The `spec-writer` subagent (item 4) writes `*_spec_test.go`. It receives only the doc comments, the item's "Spec tests" list and the relevant lines of the case. It has seen no implementation.
+- The `spec-writer` subagent definition, `.claude/agents/spec-writer.md`, for step 2 of the TDD protocol. It writes only `*_spec_test.go` files, from the doc comments, the item's "Spec tests" list and the relevant lines …
+- The `spec-writer` subagent loads in a new session, and its definition states the testing override.
-- Write the hook with the `update-config` skill and check its format against the current Claude Code docs.
+- Write the hook with the `update-config` skill and check its format against the current Claude Code docs. It goes into the existing `.claude/settings.json`, next to the Ponytail plugin declaration.
-  - Model and effort per call from env: `ANTHROPIC_MODEL_RULE`, `ANTHROPIC_MODEL_CONTENT`, `ANTHROPIC_EFFORT_RULE`, `ANTHROPIC_EFFORT_CONTENT`. Provisional default until item 8: `claude-sonnet-5-5` for both calls.
+  - Model and effort per call from env: `ANTHROPIC_MODEL_RULE`, `ANTHROPIC_MODEL_CONTENT`, `ANTHROPIC_EFFORT_RULE`, `ANTHROPIC_EFFORT_CONTENT`. Provisional default until item 8: `claude-sonnet-5-5` for both calls. The a …
-- Validation loop: call, parse, validate, retry with the validator's messages as feedback. After three attempts it returns a typed failure that lists the reasons. Transport retries stay in the SDK and do not consume att …
+- Validation loop: call, parse, validate, retry with the validator's messages as feedback. After three attempts it returns a typed failure that lists the reasons. A truncated reply (`max_tokens`) counts as an attempt an …
-- Adapter wire tests (ordinary; they need one recording run with a key): replay recorded API responses through the real adapter with `httptest`. Cases: normal, refusal, truncated, 429 then success.
+- Adapter wire tests (ordinary; they need one recording run with a key): replay recorded API responses through the real adapter with `httptest`. Cases: normal, refusal, truncated, 429 then success. Each case also assert …
-- Truncated output is retried.
+- Truncated output is retried once, and the retry asks for a larger `max_tokens`.
+- A second truncation returns a failure, with attempts left or not.
-- **README:** the one command, an architecture summary with the diagrams, how to run tests and evals, the LLM modes and the demo-fake scenarios, the limitations and what was cut (from the list below).
-- **`DECISIONS.md`:** every entry complete, including what changed during implementation.
[… 16 more lines]
~~~~

**Wrap-up**: CLAUDE.md, PLAN.md and DECISIONS.md are updated and .claude/settings.json now declares the Ponytail plugin; DECISIONS.md went from 660 to 414 lines. Nothing is committed, and /ponytail-review has not run on this diff.

All seven points are done across four files. Nothing is committed.

#### What changed

- **[CLAUDE.md](CLAUDE.md)**: a Ponytail section with your four rules, and the `thinking` convention. The end-of-session line now names `/ponytail-review` and concrete evidence.
- **[.claude/settings.json](.claude/settings.json)**: new, with `extraKnownMarketplaces` and `enabledPlugins`. The source object is identical to the one in your user settings.
- **[DECISIONS.md](DECISIONS.md)**: 660 lines down to 414. A summary table covers the 15 full entries, and a "Smaller decisions" table holds 8, 13, 14, 16, 17, 18, 20, 23, 24 and 25, plus row 26 for Ponytail. Entry 4 has the new truncation rule, and the evidence rule is in the intro.
- **[docs/PLAN.md](docs/PLAN.md)**:
  - Pace: Design session on Sunday evening, item 13 on Monday or Tuesday, the Monday-night checkpoint, and the Friday-night deadline.
  - Item 4: the `spec-writer` definition repeats the testing override.
  - Item 18: the `/ponytail-debt` ledger goes under known limitations, and the README gets the five-minute tour.

#### Calls I made that you should check

1. **Status lines moved.** To get near 400 without cutting the reasoning in the kept entries, I removed the `---` rules and put each entry's status on its evidence line (`**Status:** planned. **Evidence.** To fill…`). The kept entries are otherwise byte-identical, apart from entries 4 and 7. With status back at the top of each entry the file is 444 lines.
2. **Both tables sit at the top.** A reviewer sees all 26 decisions before the first full entry. Numbers are unchanged, so "entry 2", "entry 7" and "entry 21" in the plan still resolve; "entry 24" became "row 24".
3. **Entry 24 is one row now.** Content in the recipient's language is a case bonus; its design and open questions are compressed into that row.
4. **Row 26's reason is my wording.** It says the case asks for no unnecessary complexity and agent-written code tends to grow. Replace it if your reason is different.
5. **Item 4 had no `spec-writer` definition.** I added it as a build bullet (`.claude/agents/spec-writer.md`) with a done-when line, and the TDD protocol now names it.
6. **Three additions beyond your list:**
   - Entry 7 and item 6 also carry the `thinking` convention.
   - Item 6's loop and spec tests follow entry 4: a truncation counts as one of the three attempts, and "start with double" is my starting value.
   - The adapter wire tests assert that no request has a `thinking` field.

#### Checked

- **The convention holds for all three candidate models**, per the current API reference. Opus 5.5 and Sonnet 5.5 reject `thinking: disabled`, Haiku 5.5 accepts it only up to `high` effort, and all three reject `budget_tokens`. All three accept a request with no `thinking` field and take effort `low` to `max`.
- **Your truncation point holds too.** With the field omitted, thinking is on for all three and spends from the same `max_tokens`.
- **Mechanical checks passed.** The settings file parses and the 15 table links resolve.

Not done: no session export to `ai-sessions/`, and I did not test that a fresh session or clone picks up the project plugin declaration. The marketplace is not pinned to a commit, so anyone who opens the repo in Claude Code is offered whatever Ponytail version is current. The plan still says to confirm the official deadline hour; Friday night is only your own deadline.

## Prompt 2 (13:53 UTC)

Friday night is the official deadline already, and therefore my own. Commit and export this session as ai-sessions/02-tooling, merge all to main, then push.

### Claude

**Plan**

- [ ] Check repo state and load export tool
- [ ] Make Friday night the official deadline
- [ ] Commit the docs and tooling changes
- [ ] Export and scrub this session
- [ ] Commit the export
- [ ] Merge into main
- [ ] Push main

**Bash**: Inspect branches, worktrees, remote state and existing session exports

~~~~bash
echo "--- this worktree" && git status --short --branch && echo "--- worktrees" && git worktree list && echo "--- remotes" && git remote -v && echo "--- fetch" && git fetch origin --prune 2>&1 | tail -5; echo "--- branches" && git branch -a -vv && echo "--- graph" && git log --oneline --graph --all -12 && echo "--- ai-sessions on origin/main" && (git ls-tree -r --name-only origin/main | grep -i '^ai-sessions' || echo "(none)") && echo "--- root checkout state (read only)" && git -C ~/projects/smart-campaign-composer status --short --branch
~~~~

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript,mcp__ccd_session_mgmt__get_session,mcp__ccd_session_mgmt__list_sessions`

Result:

~~~~
--- this worktree
## claude/ponytail-docs-tooling-ffbec6
 M CLAUDE.md
 M DECISIONS.md
 M docs/PLAN.md
?? .claude/
--- worktrees
~/projects/smart-campaign-composer                                                  5d09df5 [main]
~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30 5d09df5 [claude/case-study-architecture-2d3d30]
~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6   5d09df5 [claude/ponytail-docs-tooling-ffbec6]
--- remotes
origin	https://github.com/bercats/smart-campaign-composer.git (fetch)
origin	https://github.com/bercats/smart-campaign-composer.git (push)
--- fetch
--- branches
+ claude/case-study-architecture-2d3d30                5d09df5 (~/projects/smart-campaign-composer/.claude/worktrees/case-study-architecture-2d3d30) [origin/claude/case-study-architecture-2d3d30: 2 önünde] Me …
* claude/ponytail-docs-tooling-ffbec6                  5d09df5 Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
+ main                                                 5d09df5 (~/projects/smart-campaign-composer) [origin/main] Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
  remotes/origin/HEAD                                  -> origin/main
  remotes/origin/claude/case-study-architecture-2d3d30 7fe0151 docs: add work plan, agent guide and decision log
  remotes/origin/main                                  5d09df5 Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
--- graph
*   5d09df5 Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
|\  
| * 7fe0151 docs: add work plan, agent guide and decision log
* | 64c6ab6 docs: add case brief and architecture diagrams
|/  
* 07082ef Initial commit
--- ai-sessions on origin/main
(none)
--- root checkout state (read only)
## main...origin/main
~~~~

Main is clean and in sync with the remote, so this is a straight fast-forward. Fixing the deadline line and committing first, then exporting.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/ponytail-docs-tooling-ffbec6/docs/PLAN.md`

~~~~diff
- Due about 4 Dec 2026 (case shared 27 Nov, 7 days). Confirm the exact hour from the case email. Your own deadline is the night of Fri 4 Dec.
+ Due on the night of Fri 4 Dec 2026 (case shared 27 Nov, 7 days). That is the official deadline.
~~~~

**Bash**: Commit the docs and tooling changes on the session branch

~~~~bash
git add CLAUDE.md DECISIONS.md docs/PLAN.md .claude/settings.json && git commit -q -F - <<'EOF'
docs: add Ponytail rules, shorten decision log, update plan

- CLAUDE.md: Ponytail section, and the Claude adapter never sends a
  thinking field
- .claude/settings.json: declare the Ponytail plugin
- DECISIONS.md: summary tables on top, full entries only for the fifteen
  larger decisions; a truncated reply is retried once with a larger
  max_tokens
- docs/PLAN.md: Design session on Sunday evening, Monday-night checkpoint,
  spec-writer subagent in item 4, README tour and debt ledger in item 18

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
EOF
git log --oneline -3 && git status --short --branch
~~~~

Result:

~~~~
2e74bc5 docs: add Ponytail rules, shorten decision log, update plan
5d09df5 Merge pull request #1 from bercats/claude/case-study-architecture-2d3d30
64c6ab6 docs: add case brief and architecture diagrams
## claude/ponytail-docs-tooling-ffbec6
~~~~
