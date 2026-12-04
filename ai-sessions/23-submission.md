# Session 23: Submission (work item 18)

The human set six decisions for the submission documents. The session cut DECISIONS.md from about 22,000 words to about 5,200 and checked every test name, path and commit hash it cites against the repository; collected the thirteen moments where the human changed the agent's call; rewrote the README from scratch without a tour; wrote the index of the sessions; applied the four planned changes to the diagram source; and ran the clean-clone check with no .env: the stack came up, the flow completed through the API and through the page, and make test passed.

Claude Code session, 04 Dec 2026 09:31 to 04 Dec 2026 09:49 UTC. Model `claude-fable-5-2`. 1 prompts, 90 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

The export was taken after the review step and before the commit, so the closing report, the commit, the merge and the PNG exports of the diagrams, which the human makes in draw.io, are not in it.

---

## Prompt 1 (04 Dec 09:31 UTC)

Let's start work item 18. Your decisions from me:

1. README: no five-minute tour. Rewrite it from scratch: the one
   command, what the system does, an architecture summary with the
   diagrams, how to run tests and evals, the LLM modes and demo-fake
   scenarios, a short "health and metrics" section (the docker compose
   exec lines and /api/health with the db stopped), and the known
   limitations from the deferred list. Item 17 was skipped: say so. Keep it short and concise.

2. DECISIONS.md is about 21,000 words; bring it near 5,000. Keep the
   summary table. Each decision: what was chosen, why, which
   alternatives were rejected and why, one line of evidence (test file
   and the one number that matters). Cut the measurement narrative;
   add one line at the top pointing to the last long version by commit
   hash.

3. While shortening, collect the moments where the human changed the
   agent's call into one short section, "Where the human changed the
   agent's call"

4. ai-sessions: an index in order. Claude Design
   share link is in one of the files.

5. Diagrams: the four changes in the plan. If you cannot re-export
   the PNGs, tell me and I will export them from draw.io.

6. design/handoff-README.html and the handoff zip are untracked:
   tell me whether they belong in design/ or are ignored.

Do 2 and 3 first, since they are the longest. Tell me early if
anything will not fit tonight.

### Claude

**Plan**

- [ ] Read item 18 and the current docs
- [ ] Shorten DECISIONS.md to about 5,000 words
- [ ] Add the human-changed-the-call section
- [ ] Rewrite README from scratch
- [ ] Write the ai-sessions index
- [ ] Apply the four diagram changes
- [ ] Settle the untracked design files
- [ ] Update PLAN and CLAUDE.md, run make test

**Bash**: List plan headings, doc sizes and directories

````bash
LC_ALL=C grep -n "^## \|^### \|^#### " docs/PLAN.md | head -120; echo ---; wc -w DECISIONS.md README.md docs/*.md; echo ---; ls -la . docs docs/diagrams ai-sessions design 2>/dev/null | head -150
````

<details><summary>Result (118 lines)</summary>

````text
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
565:### 13. Design handoff review
617:### 14. Frontend: foundation, brief, audience
646:### 15. Frontend: content screen and email layout
684:### 16. Frontend: approval, dashboard, states
730:### 17. Scheduled sending (optional)
740:### 18. Submission (mandatory)
754:## Suggested pace
770:## Deferred and out of scope
---
   22052 DECISIONS.md
     137 README.md
    5724 docs/API.md
… (cut; 118 lines in total)
````

</details>

**Bash**: Read item 18, the README, the design-session file and gitignore

````bash
sed -n 730,830p docs/PLAN.md; echo ---README; cat README.md; echo ---; cat ai-sessions/06-claude-design-session.md; echo ---; cat .gitignore; echo ---; LC_ALL=C git status --short; ls -la ~/projects/smart-campaign-composer/design/ | head -30
````

<details><summary>Result (172 lines)</summary>

````text
### 17. Scheduled sending (optional)

**Build.** An optional `send_at` on approval sets the messages' initial `next_attempt_at`. The campaign shows as scheduled until then.

**Test.** Nothing is claimed before the time.

**Not in this item.** Cancelling a scheduled campaign, and recipient time zones.

**Note from item 3.** Scheduling is in neither the design nor the contract. Building this item adds one date field to the approval dialog, styled by hand, and changes `docs/API.md` then.

### 18. Submission (mandatory)

Starts no later than the last morning, whatever state item 17 is in.

- **README:** the one command, a short five-minute tour for reviewers (what to run, what to click, what to look at), an architecture summary with the diagrams, how to run tests and evals, the LLM modes and the demo-fake scenarios, and the known limitations: what was cut (from the list below) and the `/ponytail-debt` ledger of `shortcut:` comments.
- **`DECISIONS.md`:** every entry and table row complete, with concrete evidence, including what changed during implementation.
- **`ai-sessions/`:** every Claude Code session exported, the Claude Design share link, and an index in order. Keys and personal data are removed. Other AI tools are named.
- **Diagrams:** updated for four changes. There is no `approved` state. Content generation is a POST, not a GET. A rule that matches nobody keeps the campaign editable and does not cancel it. Editing the brief leads from `content_ready` back to `audience_ready`.
- **Clean-clone check** with no `.env`: `docker compose up`, the whole flow, `make test`.

**From the audit before this item.** `/ponytail-audit` ran on the whole repo. It found no bug in sending, consent or the rule, and six other things. The first is this item's README, which still describes the walking skeleton. The other five were fixed before this item started: the api refuses a request from another site, a reply with a NUL character is asked for again, a crashed worker starts again (decisions 40 to 42), an interface with one user is gone from `internal/campaign`, and three comments no longer speak of a time before submission. The tour can show the first: `curl -i -X POST -H 'Sec-Fetch-Site: cross-site' -d '{"brief":"x"}' localhost:8080/api/campaigns` answers 403. The fixes are commit `605a8a5`; `/ponytail-review` ran on them and named three sentences of evidence that said more than was measured, which were corrected before the commit.

**From item 12.** The tour should 
… (cut; 172 lines in total)
````

</details>

**Bash**: Compare the untracked handoff files with design/ and list DECISIONS headings

````bash
cd ~/projects/smart-campaign-composer && cmp design/handoff-README.html design/README.html && echo SAME-README; mkdir -p "/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad/zip" && unzip -l design/smart-campaign-composer-handoff.zip | tail -80; LC_ALL=C git -C ~/projects/smart-campaign-composer status --short | head; LC_ALL=C git -C ~/projects/smart-campaign-composer log --oneline -3; cd .claude/worktrees/work-item-18-docs-dfaa9e && LC_ALL=C grep -n "^#\|^---" DECISIONS.md | head -150
````

<details><summary>Result (103 lines)</summary>

````text
SAME-README
Archive:  design/smart-campaign-composer-handoff.zip
  Length      Date    Time    Name
---------  ---------- -----   ----
        0  11-30-2026 13:18   smart-campaign-composer-handoff/
        0  11-30-2026 13:18   smart-campaign-composer-handoff/frames/
    25091  11-30-2026 13:18   smart-campaign-composer-handoff/frames/P3.html
    19593  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M18.html
     9511  11-30-2026 13:18   smart-campaign-composer-handoff/frames/A7.html
    51402  11-30-2026 13:18   smart-campaign-composer-handoff/frames/Shell-states.html
    16222  11-30-2026 13:18   smart-campaign-composer-handoff/frames/D5.html
    48879  11-30-2026 13:18   smart-campaign-composer-handoff/frames/Main.html
    17005  11-30-2026 13:18   smart-campaign-composer-handoff/frames/D2.html
    20700  11-30-2026 13:18   smart-campaign-composer-handoff/frames/S3.html
     5712  11-30-2026 13:18   smart-campaign-composer-handoff/frames/H2.html
    17851  11-30-2026 13:18   smart-campaign-composer-handoff/frames/H1.html
    20299  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M6.html
    13165  11-30-2026 13:18   smart-campaign-composer-handoff/frames/D4.html
    24767  11-30-2026 13:18   smart-campaign-composer-handoff/frames/P6.html
    10810  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M8.html
    16787  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M2.html
    10854  11-30-2026 13:18   smart-campaign-composer-handoff/frames/Shell-tablet.html
    10104  11-30-2026 13:18   smart-campaign-composer-handoff/frames/D8.html
    24915  11-30-2026 13:18   smart-campaign-composer-handoff/frames/P1.html
    16537  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M3.html
    20469  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M12-failed.html
    22263  11-30-2026 13:18   smart-campaign-composer-handoff/frames/A11.html
    20950  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M11.html
    20448  11-30-2026 13:18   smart-campaign-composer-handoff/frames/M13.html
    19407  11-30-2026 13:18   smart-campaign-composer-handoff/frames/A12.html
… (cut; 103 lines in total)
````

</details>

**Bash**: Count DECISIONS lines and diff the zip against design/

````bash
wc -l DECISIONS.md && S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad" && rm -rf "$S/zip" && mkdir -p "$S/zip" && unzip -q ~/projects/smart-campaign-composer/design/smart-campaign-composer-handoff.zip -d "$S/zip" && diff -rq "$S/zip/smart-campaign-composer-handoff" design && echo ZIP-IDENTICAL-TO-design
````

<details><summary>Result (2 lines)</summary>

````text
749 DECISIONS.md
ZIP-IDENTICAL-TO-design
````

</details>

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

**Read** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

**Bash**: Check draw.io, DECISIONS references, and Docker status

````bash
ls /Applications | grep -i -E "draw|diagram"; which drawio draw.io 2>/dev/null; echo "--- last commit touching DECISIONS"; LC_ALL=C git log -3 --format='%h %ad %s' --date=short -- DECISIONS.md; echo "--- refs to DECISIONS anchors / decision numbers"; LC_ALL=C grep -rn "DECISIONS.md#\|DECISIONS.md\` row\|DECISIONS.md row" --include='*.md' --include='*.go' --include='*.ts' --include='*.vue' --include='*.yaml' --include='*.conf' --include='Makefile' . 2>/dev/null | grep -v "^./ai-sessions/" | grep -v "^./DECISIONS.md" | head -30; echo "--- 'decision N' refs outside DECISIONS and ai-sessions (counts by file)"; LC_ALL=C grep -rnoiE "decisions? [0-9]+|row [0-9]+" --include='*.md' --include='*.go' --include='*.ts' --include='*.vue' --include='*.yaml' --include='*.conf' --include='*.py' --include='Makefile' . 2>/dev/null | grep -v "^./ai-sessions/\|^./DECISIONS.md\|node_modules" | awk -F: '{print $1}' | sort | uniq -c; echo "--- orb"; (orbctl status 2>/dev/null || echo no-orbctl); docker ps --format '{{.Names}}' 2>/dev/null | head
````

<details><summary>Result (42 lines)</summary>

````text
drawio not found
draw.io not found
--- last commit touching DECISIONS
ab82057 2026-12-04 docs: audit before item 18; decisions 40 to 42, a note for item 18, three deferred
3ffa298 2026-12-03 docs: after testing; decision 21's fourth part, three changes to item 13, two deferred
78401b3 2026-12-02 docs: item 16 done; decision 21's third part, row 32, notes for items 17 and 18
--- refs to DECISIONS anchors / decision numbers
docs/PLAN.md:206:**Outcome.** The screens were agreed one at a time before either document was written; the reasons are in `DECISIONS.md` rows 28 to 34. Where that changed a later item, the item's text below was changed with it. `docs/API.md` ends with the list of differences from the skeleton and the item that applies each. Three things differ from the lists above: there is no `thinking` event, a rule that matches nobody does not cancel the campaign, and scheduled sending is in neither document.
docs/PLAN.md:360:- A regeneration gave Claude the brief and the note, not the current messages. Changed before item 8: with a note it gives the saved messages too, so "Shorter" shortens them and a saved edit is kept (`DECISIONS.md` row 35).
docs/PLAN.md:361:- A generation carried no `content_version`, so a tab that had not shown an edit saved in another tab could generate over it. Changed before item 8: it carries the version its tab shows, required as on a save, and answers 409 `stale_version` from an old one (`DECISIONS.md` row 27).
docs/PLAN.md:776:- Content in the recipient's language: designed, not built. See `DECISIONS.md` row 24.
ai-sessions/02-tooling.md:755:+ designed, not built. See `DECISIONS.md` row 24.
ai-sessions/05-api-contract-design-brief.md:819:**Outcome.** The screens were agreed one at a time before either document was written; the reasons are in `DECISIONS.md` rows 28 to 34. Where that changed a later item, the item's text below was changed with it. `docs/API.md` ends with the list of differences from the skeleton and the item that applies each. Three things differ from the lists above: there is no `thinking` event, a rule that matches nobody does not cancel the campaign, and scheduled sending is in neither document.
ai-sessions/08-verification-rails.md:1406:- Content in the recipient's language: designed, not built. See `DECISIONS.md` row 24.
ai-sessions/09-segment-audience.md:67:206:**Outcome.** The screens were agreed one at a time before either document was written; the reasons are in `DECISIONS.md` rows 28 to 34. Where 
… (cut; 42 lines in total)
````

</details>

**Bash**: Find where the plan records the human's calls

````bash
LC_ALL=C grep -n -i "human\|the user\b" docs/PLAN.md | cut -c1-330 | head -90
````

<details><summary>Result (3 lines)</summary>

````text
486:  1. Load the user.
611:Changed after testing (Thu 3 Dec), from the human's findings on the running app. Where a frame, a cut or a port note above disagrees with these, these win. The evidence is in `DECISIONS.md` entry 21, "After testing".
821:- A second variable, `{{city}}`. Asked for after testing and deferred by the human (3 Dec). It is a TDD item of its own: the locked content spec lists `{{city}}` as unknown and fixes `Render(text, firstName)`, the limits would count the longest city too, and the worker, the preview, the editor and Claude's prompt all change,
````

</details>

*Progress note:* I've finished reading item 18 and all of DECISIONS.md, and I'm starting the rewrite. draw.io isn't installed here, so I can edit architecture.drawio, but you'll need to export the three PNGs.

**Bash**: See how the session exports mark turns and titles

````bash
head -30 ai-sessions/11-phantom-rule-unknown-cities.md | cut -c1-400; echo ...; LC_ALL=C grep -n "^## \|^### " ai-sessions/11-phantom-rule-unknown-cities.md | head -20; echo; for f in ai-sessions/*.md; do printf "%s | " "$f"; head -1 "$f" | cut -c1-150; done
````

<details><summary>Result (66 lines)</summary>

````text
# Session 11: the invented rule for a city nobody lives in (bug fix)

The user tested the running app by hand and found a bug: a brief for users in a city that has no users (Elazığ, Muğla) was stored with a condition nobody asked for, such as "purchased in the last 365 days". The session reproduced it against the real model, found that the model's first reply was right and that the validation loop's own feedback ("The rule has no condition. It needs at least one.

Claude Code session, 01 Dec 2026 10:14 to 01 Dec 2026 11:15 UTC. Model `claude-fable-5-2`. 4 prompts, 104 tool calls.

How this file was made: the app's session export is a raw transcript, and [render.py](render.py) turned it into this page.

- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan, answers to questions, plan reviews, and the start of each tool result.
- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images, and the content of files written to the repository.
- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.
- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.

This is the second export of the session: the first was taken after commit 9318d92 and merged with it. This one was taken right after commit f125bcb, so this file's own commit, the second merge to main, the push and the closing report are not in it. The review step was Claude's own read of the diff, not a separate report. Two mistakes are kept visible: a test assertion added during that review did

---

## Prompt 1 (01 Dec 10:14 UTC)

I've decided to test the app and found a bug. When I test with the text 'We need to send a %30 off coupon for Cyber Monday for our users that live in Antalya.' the rule is working as expected and I am able to see 'People who:

* Live in Antalya' in the app. But when I try with a city that does not exist in the seed.sql such as Elazığ or Muğla it correctly highlights 'Not used for the audience: our users that live in Elazığ' but it makes up a rule by itself: ' People who:
   * Purchased in the last 365 days'

### Claude

**Plan**

- [ ] Find where the rule and unmatched text come from
- [ ] Reproduce the phantom rule
… (cut; 66 lines in total)
````

</details>

**Bash**: Print the opening of every user prompt across the session exports

````bash
python3 - <<'EOF'
import re,glob
tot=0
for f in sorted(glob.glob('ai-sessions/[0-9]*.md')):
    t=open(f,encoding='utf-8',errors='replace').read()
    parts=re.split(r'\n## Prompt (\d+) \(([^)]*)\)\n', t)
    n=(len(parts)-1)//3
    tot+=n
    print(f"\n=== {f} ({n} prompts)")
    for i in range(n):
        num,when,body=parts[1+3*i],parts[2+3*i],parts[3+3*i]
        body=body.split('\n### Claude')[0].strip().replace('\n',' ')
        print(f"[{num} {when}] {body[:420]}")
print(tot)
EOF
````

<details><summary>Result (122 lines)</summary>

````text
=== ai-sessions/01-planning.md (11 prompts)
[1 27 Nov 21:44 UTC] I'm working on a take-home case for a job application. The case is in docs/CASE.md (Turkish original in docs/CASE.tr.md). My initial architecture is in docs/architecture.drawio, with PNG exports of its three pages: components, campaign flow and state machines. We will not write code in this session. The goal is to settle the plan and the key decisions. I will create new sessions for new features to clear the context 
[2 28 Nov 12:59 UTC] Çalışma ağacındaki değişiklikleri anlamlı bir mesajla commit edin.
[3 28 Nov 13:00 UTC] *Pressed the app's Create PR button. The app sent its standard instructions.*  <details><summary>Create PR instructions</summary>  ` ` ` `text <create-pr-command> ## Overview  Create a pull request for the changes in this session, ready for review (not a draft).  ## Steps  1. Check for uncommitted changes. If any exist, stage and commit them with a message that describes what changed and why. 2. Push the branch to the r
[4 28 Nov 13:03 UTC] *Ran in the terminal:*  ` ` ` `bash cd ~/projects/smart-campaign-composer && echo .DS_Store >> .gitignore && git add .gitignore docs && git commit -m "docs: add case brief and architecture diagrams" ` ` ` `  <details><summary>Result</summary>  ` ` ` `text [main 64c6ab6] docs: add case brief and architecture diagrams  7 files changed, 190 insertions(+), 3 deletions(-)  create mode 100644 docs/CASE.md  create mode 100644 docs/C
[5 28 Nov 13:05 UTC] *Ran in the terminal:*  ` ` ` `bash git -C ~/projects/smart-campaign-composer push origin main ` ` ` `  <details><summary>Result</summary>  ` ` ` `text Enumerating objects: 12, done. Counting objects: 100% (12/12), done. Delta compression using up to 10 threads Compressing objects: 100% (10/10), done. Writing objects: 100% (10/10), 353.69 KiB | 27.21 MiB/s, done. Total 10 (delta 1), reused 0 (delta 0), pack-reused 0 (from 0) 
[6 28 Nov 13:07 UTC] Merge as is
[7 28 Nov 13:13 UTC] First, export this session to /ai-sessions. Then pull main to my local. And after these I will give you several instructions that we need to work on before actually starting with the work items.
[8 28 Nov 21:09 UTC] We need to merge the necessary changes, ai-sessions is missing 01-planning.md now on main. There was a 02-tooling already added in an another session
[1 13:32 UTC] Ponytail is now installed as a plugin and is active on every prompt. Before item 1, a short docs and tooling session:  1. CLAUDE.md: add a short Ponytail section. 
… (cut; 122 lines in total)
````

</details>

**Bash**: Print the human's key prompts in full

````bash
python3 - <<'EOF'
import re
want={'04-schema-seed':[1,2],'13-evals-model-defaults':[1,2,4,5],'18-worker':[3],'21-after-testing':[1],'16-frontend-foundation-audience':[2],'08-verification-rails':[2]}
import glob
for f in sorted(glob.glob('ai-sessions/[0-9]*.md')):
    key=f.split('/')[-1][:-3]
    if key not in want: continue
    t=open(f,encoding='utf-8',errors='replace').read()
    parts=re.split(r'\n## Prompt (\d+) \(([^)]*)\)\n', t)
    seen=set()
    for i in range((len(parts)-1)//3):
        num=int(parts[1+3*i])
        if num in want[key] and num not in seen:
            seen.add(num)
            body=parts[3+3*i].split('\n### Claude')[0].strip()
… (cut; 17 lines in total)
````

<details><summary>Result (91 lines)</summary>

````text
=== 04-schema-seed prompt 1 (29 Nov 14:52 UTC)
Before item 2, notes from my review of item 1:

1.  Keep the test line you added to item 2 (repeated audience or approve
  answers 409 and adds no rows). I'd rather have it now than wait for item 9.

2. A question from me, POST /campaigns/{id}/content checks the status, streams,

  and saves only at the end, so two tabs can both start generating. With
  fake content it's harmless, but from item 6 each one is a paid Claude
  call. I think item 3 should handle this in the API contract, maybe with
  a generating status. Tell me if you see a better option, and add it as
  an open question under item 3 in docs/PLAN.md.

Then do work item 2 from docs/PLAN.md, following the session protocol.
Restate the scope before writing code.

And also, I've manually tested the back button on Chrome, it's working. When I press the back button, the form is still usable.

=== 04-schema-seed prompt 2 (29 Nov 16:16 UTC)
Fix 1 and 2. Also I stopped item 1's stack, the port is free, so you can check the page in a browser now.

On the open question: your lease argument convinced me. A generating
status would act as a lock which would stay in that position if a campaign have crashed , lease is a better alternative because it now is a lock with a timer. Let's write it into the API contract in item 3.
 
Then finish the session protocol, merge to main and push.

=== 08-verification-rails prompt 2 (30 Nov 13:50 UTC)
Yes, add the notice. It should print, not fail.

… (cut; 91 lines in total)
````

</details>

**Bash**: Read the lock, dependencies, shortcut comments, env example and demo scenarios

````bash
echo "--- lock"; cat spec-tests.lock | awk '{print $2}'; echo "--- go.mod direct"; awk '/^require \(/{f=1;next} /^\)/{f=0} f && !/indirect/' go.mod; echo "--- shortcut comments"; LC_ALL=C grep -rn "shortcut:" --include='*.go' --include='*.ts' --include='*.vue' --include='*.css' --include='*.conf' --include='*.yaml' --include='Makefile' --include='*.py' --include='*.sql' . | grep -v node_modules | grep -v "^./ai-sessions" | cut -c1-260; echo "--- env example"; cat .env.example; echo "--- demo scenarios"; LC_ALL=C grep -n "demo:" internal/llm/demo.go | cut -c1-220 | head -30
````

<details><summary>Result (66 lines)</summary>

````text
--- lock
internal/campaign/audience_spec_test.go
internal/content/content_spec_test.go
internal/httpapi/approval_spec_test.go
internal/llm/rule_spec_test.go
internal/segment/fuzz_spec_test.go
internal/segment/query_spec_test.go
internal/segment/segment_spec_test.go
internal/sender/policy_spec_test.go
internal/sender/worker_spec_test.go
--- go.mod direct
	github.com/anthropics/anthropic-sdk-go/v2 v2.15.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/pressly/goose/v3 v3.30.2
	github.com/prometheus/client_golang v1.25.0
	golang.org/x/time v0.16.0
--- shortcut comments
cmd/eval/main.go:173:	// shortcut: the results are written once, here, so a run that is killed keeps nothing. Write
web/src/DropMenu.vue:7:// shortcut: Tab moves between the items, not the arrow keys; add roving focus when a menu holds more than a handful.
internal/segment/segment.go:88:// shortcut: Turkey only, replace with a table of the places the business serves when it has users elsewhere.
internal/mockprovider/mockprovider.go:151:	// shortcut: the ledger and its indexes live in memory and grow until Reset, about 1 MB for
ai-sessions/render.py:53:    # shortcut: the user name is replaced as a whole word, which garbles text when the name
--- env example
# Optional. Nothing requires a .env file: `docker compose up` and `make test` work without one.
# To set a value, copy this file to .env. Compose reads it and passes the values to the api service.

# Claude API key. Without one the app runs on the demo fake: canned replies, and /health says "fake".
ANTHROPIC_API_KEY=

# Which model layer answers: auto, claude or fake. auto is the default: Claude when a key is set,
… (cut; 66 lines in total)
````

</details>

Reading is done and I have the human's interventions pinned to their sessions; writing the short `DECISIONS.md` now.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md` (253 lines)

**Bash**: Count words and verify every cited test, path, hash and anchor

````bash
wc -w DECISIONS.md && python3 - <<'EOF'
import re,os,subprocess
t=open('DECISIONS.md').read()
bad=0
# Test names with a path in parentheses right after
for m in re.finditer(r'`(Test\w+)`(?: \(`([^`]+)`\))?', t):
    name,path=m.group(1),m.group(2)
    r=subprocess.run(['grep','-rl','--include=*_test.go',f'func {name}(','.'],capture_output=True,text=True).stdout.split()
    if not r: print('MISSING TEST',name); bad+=1
    elif path and './'+path not in r: print('WRONG FILE',name,'cited',path,'found',r); bad+=1
# paths
for p in set(re.findall(r'`((?:internal|web|docs|cmd|ai-sessions)/[^`*\s]+)`', t)):
    if not os.path.exists(p): print('MISSING PATH',p); bad+=1
# hashes
for h in set(re.findall(r'`([0-9a-f]{7})`', t)):
… (cut; 23 lines in total)
````

<details><summary>Result (8 lines)</summary>

````text
5741 DECISIONS.md
problems: 0
web/src/delivery.test.ts:67
web/src/api.test.ts:95
web/src/format.test.ts:36
web/src/reveal.test.ts:50
web/src/steps.test.ts:30
      22
````

</details>

**Bash**: Count words per section without table pipes

````bash
python3 - <<'EOF'
import re
t=open('DECISIONS.md').read()
words=[w for w in t.split() if re.search(r'\w',w)]
print('words without table pipes:',len(words))
secs=re.split(r'^## ',t,flags=re.M)
for s in secs:
    name=s.split('\n')[0][:50]
    print(len([w for w in s.split() if re.search(r'\w',w)]),name)
EOF
````

<details><summary>Result (21 lines)</summary>

````text
words without table pipes: 5369
118 # Decisions
728 Summary
1429 Smaller decisions
544 Where the human changed the agent's call
103 1. Two Claude calls
162 2. Structured output and streaming of structured c
175 3. Segment rule language and compilation
143 4. Validation loop and failure classes
165 5. Guarding against a valid but wrong audience
153 6. Running and testing without an API key
156 7. Models per call, chosen by eval
139 9. Limits, character counting, personalization
146 10. Queue: Postgres table with SKIP LOCKED
226 11. Delivery semantics and duplicate prevention
155 12. Retry policy
131 15. Campaign state machine, idempotent approval, c
131 19. Backend language, layout and dependencies
145 20. Compose topology
201 21. Frontend: contract first, design handoff, revi
219 22. Testing strategy
````

</details>

**Bash**: Find the longest table rows

````bash
python3 - <<'EOF'
# report only: longest cells of the two lower tables, to see where the words are
import re
t=open('DECISIONS.md').read()
sec=t.split('## Smaller decisions')[1].split('## 1. Two Claude calls')[0]
rows=[r for r in sec.split('\n') if r.startswith('| ') and not r.startswith('| #') and not r.startswith('| When')]
for r in sorted(rows,key=lambda r:-len(r.split()))[:14]:
    print(len(r.split()), r[:60])
EOF
````

<details><summary>Result (14 lines)</summary>

````text
87 | 8 | Email: text from Claude, fixed layout | Claude returns
84 | 27 | Concurrent generation | A lease, `generating_until`, 
78 | 37 | How the rate cap is proved | Every request is timed o
74 | 35 | A note changes the saved copy | With a note, a regene
70 | 36 | How the mock provider fails | Six ways, each decided 
69 | 17 | Stream transport | Generation is a POST read as a fet
69 | 18 | Data model, migrations, seed | goose, run by the one-
68 | 39 | Delivery counts and metrics | A retry the worker hold
65 | 32 | What the dashboard says | Sent, Waiting, Retrying, Fa
64 | 1 Dec, session 13 | For a brief that names a district the 
63 | 24 | Content in the recipient's language | **Designed, not
62 | 40 | Requests from another site | The api refuses a `POST`
61 | 26 | Ponytail in agent sessions | The plugin runs at `full
60 | 13 | Rate limiting | One `x/time/rate` limiter per channel
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Why the system is built the way it is. For each decision: what was chosen, why, what was rejected, and one line of evidence. The two tables are the short version. The sixteen decisions of the first table shaped the system and have a full entry below; the others are complete in the second table. Numbers are stable. Everything is built unless its row says otherwise (23 and 24).

This file was shortened for submission. The long version, about 22,000 words with every measurement, every guard broken on purpose and what each review found, is this file at commit `ab82057`: `git show ab82057:DECISIONS.md`.
````

With:

````text
For each decision: what was chosen, why, what was rejected, and one line of evidence. The sixteen decisions of the first table shaped the system and have a full entry below; the others are complete in the second table. Numbers are stable. Everything is built except rows 23 and 24.

This is the short version. The long one, about 22,000 words with every measurement and what each review found, is this file at commit `ab82057`: `git show ab82057:DECISIONS.md`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Claude returns a subject and a plain-text body. The layout is the handoff's, embedded as `html/template` with the text passed as data. | Text passed as data is escaped, and the preview and the worker call one function, so what is previewed is what is sent. Rejected: HTML from Claude, and MJML with a build step for one layout. |
````

With:

````text
Claude returns a subject and a plain-text body. The layout is the handoff's, an `html/template` with the text passed as data. | The text is escaped, and preview and worker call one function. Rejected: HTML from Claude; MJML, a build step for one layout. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
A lease, `generating_until`, taken by a conditional UPDATE on the database clock and fenced on save by its own value. A second generation answers 409. | One paid Claude call per campaign at a time. Rejected: a `generating` status, a lock that stays stuck after a crash. Approve and cancel are not blocked, so an abandoned tab cannot hold up a send. | `TestTheDatabaseDecidesWhoWritesTheCopy` (`internal/campaign/content_test.go`); after a `docker kill` mid-stream the lease freed itself in 135 s. |
````

With:

````text
A lease, `generating_until`, taken by a conditional UPDATE on the database clock and fenced on save by its own value. A second generation answers 409. | One paid Claude call per campaign at a time. Rejected: a `generating` status, a lock that stays stuck after a crash. | `TestTheDatabaseDecidesWhoWritesTheCopy` (`internal/campaign/content_test.go`); after a `docker kill` the lease freed itself in 135 s. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| A slack fixed in requests tightens as the window grows: 111 in any second, 101.4 a second over the run. Rejected: 115 in a second, a round number that proved little. |
````

With:

````text
| A fixed slack tightens as the window grows: 111 in any second, 101.4 a second over the run. Rejected: 115 in a second, a round number. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| "Shorter" has to mean shorter than what is on screen, and a saved edit has to survive. Rejected: the note alone, item 7's first choice. | `TestANoteTravelsWithTheSavedCopy` (`internal/httpapi/content_test.go`); with a key the SMS went from 125 to 76 characters and kept the marketer's code. |
````

With:

````text
| "Shorter" has to mean shorter than what is on screen, and a saved edit has to survive. Rejected: the note alone. | `TestANoteTravelsWithTheSavedCopy` (`internal/httpapi/content_test.go`); with a key the SMS went from 125 to 76 characters and kept the marketer's code. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| **Designed, not built.** `users.language`; the other variants are localized from the brief's by the same content call, each validated; the worker picks by language. | It widens the schema, the call, the validator, the preview and the worker, and the core flow came first. Open: approving text the marketer cannot read. | None. |
````

With:

````text
| **Designed, not built.** `users.language`; variants localized from the brief's by the same content call; the worker picks by language. | It widens the schema, the call, the validator, the preview and the worker. The core flow came first. | None. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| Claimed retries would read "Waiting" for the whole drain. Rejected: ending the stream on an error, which left the page on "Sending" for good after a 7 s database stop. |
````

With:

````text
| Claimed retries would read "Waiting" for the whole drain. Rejected: ending the stream on an error, which left the page on "Sending" for good. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| The plugin runs at `full` in every session. Its ladder decides how something is built, never whether. `/ponytail-review` ends each session. | The case asks for no unnecessary complexity and agent-written code tends to grow. The TDD protocol overrides its one-small-test rule. |
````

With:

````text
| The plugin runs at `full` in every session. Its ladder decides how something is built, never whether. `/ponytail-review` ends each session. | The case asks for no unnecessary complexity, and agent-written code tends to grow. |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
The agent proposed and built. These are the places where the human's review moved the result; the session is the file in `ai-sessions/`.
````

With:

````text
The agent proposed and built. Here the human's review moved the result. Sessions are the files in `ai-sessions/`; the number in brackets is the decision.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| 1 Dec, session 13 | For a brief that names a district the eval expected no city, so the campaign went to all of Turkey. | Shrink to the closest thing the rule can say: the district's city, with the district quoted. | One sentence in the rule prompt; the case went from 0 of 3 to 3 of 3 (5, 7). |
````

With:

````text
| 1 Dec, session 13 | A brief that names a district got no city, so it went to all of Turkey. | Shrink it to the district's city and quote the district. | One sentence in the rule prompt; the case went from 0 of 3 to 3 of 3 (5, 7). |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| 4 Dec, session 22 | Item 18 was next. | First an audit of the whole repo, and the human chose what to fix. | Decisions 40 to 42. |

Once the other way: the human asked for `{{city}}` as a second variable and for a lone brace to pass. The agent recommended against both, because the locked content spec pins them, and the human deferred them (session 21).
````

With:

````text
| 4 Dec, session 22 | Item 18 was next. | First an audit of the whole repo. | Decisions 40 to 42. |

Once the other way: the human asked for `{{city}}` as a second variable and for a lone brace to pass. The agent recommended against both, which the locked content spec pins, and the human deferred them (session 21).
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Evidence.** `internal/llm/fields_test.go`: the 55 recorded deltas, and a text cut at every position, add up to what `encoding/json` makes of the whole. The spike against the API found that Claude writes the fields in the order of the schema's `properties`, so that order is pinned: SMS, subject, body.
````

With:

````text
**Evidence.** `internal/llm/fields_test.go`: the 55 recorded deltas, and a text cut at every position, add up to what `encoding/json` makes of the whole.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Chosen.** Four deterministic guards plus the human. The rule carries an `unmapped` list for the parts of the brief it could not express. An empty rule is refused, because it would reach everyone. Enum values are checked against the database and, for cities, Turkey's 81 provinces. The backend renders the validated rule as text with the count and sample people. A district is quoted as unmapped and its city is the condition.

**Why.** The wrong audience is the most expensive mistake this product can make. The marketer approves what the system will do, rendered by the same check the SQL is compiled from.
````

With:

````text
**Chosen.** Four deterministic guards plus the human. An `unmapped` list holds the parts of the brief the rule could not express. An empty rule is refused, because it would reach everyone. Enum values are checked against the database and, for cities, Turkey's 81 provinces. The validated rule is rendered as text with the count and sample people.

**Why.** The wrong audience is the most expensive mistake here. The marketer approves what the system will do, rendered by the same check the SQL is compiled from.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Chosen.** Go. Packages by domain under `internal/`, one `cmd/` directory per binary. Standard library first: `net/http` routing, `log/slog`, `embed`. Five dependencies: `pgx` with plain SQL, `goose`, `x/time/rate`, `anthropic-sdk-go`, `prometheus/client_golang`. An interface only where there are two implementations.

**Why.** Goroutines fit a concurrent sender with a rate limiter, and streaming is plain `net/http`. The pure packages (segment, content, retry policy) import no I/O, so their tests need no database. The claim query and the conditional updates are what a reviewer wants to read.
````

With:

````text
**Chosen.** Go. Packages by domain under `internal/`, one `cmd/` directory per binary. Standard library first, and five dependencies: `pgx` with plain SQL, `goose`, `x/time/rate`, `anthropic-sdk-go`, `prometheus/client_golang`. An interface only where there are two implementations.

**Why.** Goroutines fit a rate-limited sender, and streaming is plain `net/http`. The pure packages (segment, content, retry policy) import no I/O, so their tests need no database. The claim query and the conditional updates are what a reviewer wants to read.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Chosen.** Red-first on six parts: the segment validator and compiler, the LLM validation loop, the content validator, idempotent approval, the retry policy, duplicate prevention. The human approves the stubs. A subagent that has the Write tool and nothing else writes the spec tests from the stubs' `go doc`. They are seen failing, locked by checksum in `spec-tests.lock`, and frozen by a hook that fails closed. Database behaviour runs against real Postgres, and delivery guarantees are asserted at the mock provider's ledger.
````

With:

````text
**Chosen.** Red-first on six parts: segment validator and compiler, LLM validation loop, content validator, idempotent approval, retry policy, duplicate prevention. The human approves the stubs. A subagent that has only the Write tool writes the spec tests from the stubs' `go doc`. They are seen failing, locked by checksum in `spec-tests.lock`, and frozen by a hook that fails closed. Database behaviour runs against real Postgres, and delivery is asserted at the mock provider's ledger.
````

</details>

**Bash**: Recount the words

````bash
wc -w DECISIONS.md && python3 -c "
import re
t=open('DECISIONS.md').read()
print('without table pipes:',len([w for w in t.split() if re.search(r'\w',w)]))"
````

<details><summary>Result (2 lines)</summary>

````text
5576 DECISIONS.md
without table pipes: 5204
````

</details>

*Progress note:* `DECISIONS.md` is rewritten at 5,204 words, with every cited test, path and hash checked against the repo. I'm moving on to the README and the diagrams next.

**Bash**: Read the operator section, demo scenarios, Makefile and eval summary

````bash
LC_ALL=C grep -n "Health and metrics for an operator" docs/API.md | head -3; awk '/^#+ Health and metrics for an operator/{f=1} f{print} f&&/^#+ /&&!/Health and metrics/{exit}' docs/API.md | head -45; echo "--- demo labels"; sed -n 25,75p internal/llm/demo.go; echo "--- Makefile"; cat Makefile; echo "--- evals head"; sed -n 1,40p docs/evals.md | cut -c1-400
````

<details><summary>Result (166 lines)</summary>

````text
291:- The worker and the mock provider have their own `/health`, and the api and worker serve `/metrics` in Prometheus format. None of them is proxied to the browser: see [Health and metrics for an operator](#health-and-metrics-for-an-operator). What the worker sends to the mock provider, and what the provider answers, is in the package comment of `internal/mockprovider`.
455:## Health and metrics for an operator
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
--- demo labels
// Scenario is one state the demo can show: 
… (cut; 166 lines in total)
````

</details>

**Bash**: List the pages, nodes and edges of the draw.io file

````bash
head -c 600 docs/architecture.drawio; echo; echo ---; python3 - <<'EOF'
import re,html
t=open('docs/architecture.drawio').read()
for d in re.finditer(r'<diagram[^>]*name="([^"]*)"[^>]*>',t): print('PAGE',d.group(1), 'at', d.start())
pages=re.split(r'(?=<diagram )',t)[1:]
for p in pages:
    name=re.search(r'name="([^"]*)"',p).group(1)
    print('\n=====',name)
    for m in re.finditer(r'<mxCell id="([^"]+)"(?: value="([^"]*)")?([^>]*)>',p):
        cid,val,rest=m.group(1),m.group(2),m.group(3)
        if val:
            v=re.sub(r'<[^>]+>',' ',html.unescape(val)).strip()
            v=re.sub(r'\s+',' ',v)
            kind='EDGE' if 'edge="1"' in rest else 'node'
            src=re.search(r'source="([^"]+)"',rest); tgt=re.search(r'target="([^"]+)"',rest)
… (cut; 21 lines in total)
````

<details><summary>Result (106 lines)</summary>

````text
<mxfile host="drawio">
<diagram name="1 Components"><mxGraphModel adaptiveColors="auto"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="title" value="Smart Campaign Composer · components" style="text;html=1;fontSize=20;fontStyle=1;align=left;verticalAlign=middle;" vertex="1" parent="1"><mxGeometry x="40" y="40" width="700" height="40" as="geometry"/></mxCell><mxCell id="mk" value="Marketer&lt;br&gt;&lt;small&gt;browser&lt;/small&gt;" style="rounded=1;whiteSpace=wrap;html=1;fillColor=#F2F4F7;strokeColor=#B8C0CC;fontColor=#1B1F24;fontSize=14;" vertex="1" parent="1"><mxGeometry x="4
---
PAGE 1 Components at 23
PAGE 2 Campaign flow at 6216
PAGE 3 State machines at 17654

===== 1 Components
title [node] Smart Campaign Composer · components
mk [node] Marketer browser
dc [node] docker compose up (one command, no API key needed)
web [node] Vue SPA (nginx) Brief · Audience · Preview + edit · Live dashboard · LLM mode banner
api [node] Go API · REST + SSE
ep [node] POST /campaigns · POST /campaigns/:id/audience · GET /campaigns/:id/content (SSE) · PUT /campaigns/:id/content · POST /campaigns/:id/approve (idempotent) · GET /campaigns
seg [node] Segment compiler JSON rule → whitelist → parameterized SQL
val [node] Content validator SMS ≤160 (worst-case name) · subject ≤80 · allowed {{vars}}
llm [node] LLM interface Claude adapter | FakeLLM (LLM_PROVIDER=mock)
db [node] Postgres users · events · campaigns messages = queue UNIQUE(campaign, user, channel)
wk [node] Go worker claim with SKIP LOCKED · token bucket 100/s per channel · backoff + jitter · stuck-lock reaper
mp [node] Mock provider POST /sms · POST /email · random 429 / 500 / latency · dedup by Idempotency-Key
seed [node] Seed job ~5k users + events, consent flags
cl [node] Claude API real mode only
e1 [EDGE mk->web] uses
e2 [EDGE web->api] HTTP · SSE
e3 [EDGE llm->cl] HTTPS
e4 [EDGE seg->db] read / write
e5 [EDGE wk->db] claim · status
e6 [EDGE wk->mp] send
e7 [EDGE seed->db] seed

… (cut; 106 lines in total)
````

</details>

**Bash**: Print the raw cells of diagram pages two and three

````bash
python3 - <<'EOF'
import re
t=open('docs/architecture.drawio').read()
pages=re.split(r'(?=<diagram )',t)[1:]
for p in pages[1:]:
    print('\n=====',re.search(r'name="([^"]*)"',p).group(1))
    for m in re.finditer(r'<mxCell id="[^"]+".*?(?:</mxCell>|/>)',p,re.S):
        s=m.group(0)
        if s.startswith('<mxCell id="0"') or s.startswith('<mxCell id="1"'): continue
        print(s)
EOF
echo; echo "--- page1 ep/llm/mp cells"; python3 - <<'EOF'
import re
t=open('~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio').read()
for cid in ['ep','llm','mp','web','api']:
… (cut; 18 lines in total)
````

<details><summary>Result (97 lines)</summary>

````text
===== 2 Campaign flow
<mxCell id="title" value="Campaign flow (happy path + failure paths)" style="text;html=1;align=left;verticalAlign=middle;fontSize=20;fontStyle=1;" vertex="1" parent="1"><mxGeometry x="40" y="20" width="600" height="40" as="geometry"/>
<mxCell id="A" value="Marketer submits brief" style="rounded=1;arcSize=50;whiteSpace=wrap;html=1;fillColor=#E7F6EC;strokeColor=#8BCB9F;fontSize=14;" vertex="1" parent="1"><mxGeometry x="300" y="80" width="200" height="60" as="geometry"/>
<mxCell id="B" value="Claude call 1&lt;br&gt;&lt;small&gt;segment rule as JSON, not streamed&lt;/small&gt;" style="rounded=1;whiteSpace=wrap;html=1;fillColor=#EEF4FF;strokeColor=#9DB8F2;fontSize=14;" vertex="1" parent="1"><mxGeometry x="300" y="190" width="200" height="70" as="geometry"/>
<mxCell id="C" value="Rule valid?" style="rhombus;whiteSpace=wrap;html=1;fillColor=#FFF6E0;strokeColor=#E8C36A;fontSize=14;" vertex="1" parent="1"><mxGeometry x="300" y="310" width="200" height="100" as="geometry"/>
<mxCell id="R1" value="Retry with validation error" style="rounded=1;whiteSpace=wrap;html=1;fillColor=#FFF0E5;strokeColor=#F0B48A;fontSize=14;" vertex="1" parent="1"><mxGeometry x="600" y="325" width="200" height="70" as="geometry"/>
<mxCell id="X1" value="Show error, edit brief" style="rounded=1;arcSize=50;whiteSpace=wrap;html=1;fillColor=#FDECEC;strokeColor=#EBA3A3;fontSize=14;" vertex="1" parent="1"><mxGeometry x="600" y="470" width="200" height="60" as="geometry"/>
<mxCell id="D" value="Compile to param. SQL&lt;br&gt;&lt;small&gt;count audience per channel after consent&lt;/small&gt;" style="rounded=1;whiteSpace=wrap;html=1;fillColor=#EEF4FF;strokeColor=#9DB8F2;fontSize=14;" vertex="1" parent="1"><mxGeometry x="300" y="460" width="200" height="80" as="geometry"/>
<mxCell id="E" value="Audience OK?" style="rhombus;whiteSpace=wrap;html=1;fillColor=#FFF6E0;strokeColor=#E8C36A;fontSize=14;" vertex="1" parent="1"><mxGeometry x="300" y="590" width="200" height="100" as="geometry"/>
<mxCell id="X2" value="Cancelled" style="rounded=1;arcSize=50;whiteSpace=wrap;html=1;fillColor=#FDECEC;strokeColor=#EBA3A3;fontSize=14;" vertex="1" parent="1"><mxGeometry x="20" y="610" width="180" height="60" as="geometry"/>
<mxCell id="F" value="Claude call 2&lt;br&gt;&lt;small&gt;SMS + email text, streamed via SSE&lt;/small&gt;" style="rounded=1;whiteSpace=wrap;html=1;fillColor=#EEF4FF;strokeColor=#9DB8F2;fontSize=14;" vertex="1" parent="1"><mxGeometry x="300" y="740" width="200" height="70" as="
… (cut; 97 lines in total)
````

</details>

**Bash**: Read session headers, the renderer's usage and Compose ports

````bash
for f in ai-sessions/[0-9]*.md; do printf "%s | " "${f#ai-sessions/}"; LC_ALL=C grep -m1 "^Claude Code session" "$f" | cut -c1-200; echo; done; echo "--- render.py usage"; sed -n 1,40p ai-sessions/render.py; echo "--- compose ports"; LC_ALL=C grep -n "ports:" -A2 compose.yaml; ls compose.override.yaml 2>/dev/null; LC_ALL=C grep -n "restart\|profiles" compose.yaml
````

<details><summary>Result (93 lines)</summary>

````text
01-planning.md | Claude Code session in the Claude desktop app, before any code. Branch `claude/case-study-architecture-2d3d30`. It challenged the initial architecture, settled the open decisions with the user, and wr

02-tooling.md | Claude Code session in the Claude desktop app, 28 Nov 2026, before work item 1. Model `claude-fable-5-2`, branch `claude/ponytail-docs-tooling-ffbec6`. It added the Ponytail rules and plugin declarati

03-walking-skeleton.md | Claude Code session, 28 Nov 2026 21:48 to 28 Nov 2026 22:23 UTC. Model `claude-fable-5-2`. 1 prompts, 114 tool calls.

04-schema-seed.md | Claude Code session, 29 Nov 2026 14:52 to 29 Nov 2026 16:19 UTC. Model `claude-opus-5-5`. 2 prompts, 50 tool calls.

05-api-contract-design-brief.md | Claude Code session, 29 Nov 2026 16:40 to 29 Nov 2026 20:55 UTC. Model `claude-fable-5-2`. 6 prompts, 59 tool calls.

06-claude-design-session.md | 
07-design-handoff-review.md | Claude Code session, 30 Nov 2026 10:37 to 30 Nov 2026 11:15 UTC. Model `claude-fable-5-2`. 2 prompts, 75 tool calls.

08-verification-rails.md | Claude Code session, 30 Nov 2026 11:26 to 30 Nov 2026 13:57 UTC. Model `claude-fable-5-2`. 2 prompts, 87 tool calls.

09-segment-audience.md | Claude Code session, 30 Nov 2026 14:26 to 30 Nov 2026 17:45 UTC. Model `claude-fable-5-2`. 2 prompts, 134 tool calls.

10-llm-layer.md | Claude Code session, 30 Nov 2026 18:18 to 30 Nov 2026 19:05 UTC. Model `claude-fable-5-2`. 2 prompts, 93 tool calls.

11-phantom-rule-unknown-cities.md | Claude Code session, 01 Dec 2026 10:14 to 01 Dec 2026 11:15 UTC. Model `claude-fable-5-2`. 4 prompts, 104 tool calls.

12-content.md | Claude Code session, 01 Dec 2026 11:27 to 01 Dec 2026 12:30 UTC. Model `claude-fable-5-2`. 4 prompts, 185 tool calls.

13-evals-model-defaults.md | Claude Code session, 01 Dec 2026 12:47 to 01 Dec 2026 15:47 UTC. Model `claude-fable-5-2`. 5 prompts, 274 tool calls.

14-approval-materialization.md | Claude Code session, 01 Dec 2026 15:56 to 01 Dec 2026 17:44 UTC. Model `claude-fable-5-2`. 3 prompts, 146 tool calls.

15-mock-provider.md | Claude Code session, 01 Dec 2026 17:58 to 01 Dec 2026 18:18 UTC. Model `claude-fable-5-2`. 1 prompts, 60 tool calls.

16-frontend-foundation-audience.md | Claude Code session, 02 Dec 2026 08:15 to 02 Dec 2026 09:03 UTC. Model `claude-fable-5-2`. 2 prompts, 192 tool calls.
… (cut; 93 lines in total)
````

</details>

Writing the README now; the session index and the diagram edits follow.

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/README.md` (118 lines)

**Bash**: Get the raw text of the diagram cells to edit

````bash
python3 - <<'EOF'
import re
t=open('docs/architecture.drawio').read()
print('lines:',t.count('\n'))
for pat in [r'<mxCell id="eMN".{0,260}', r'<mxCell id="c4".{0,330}', r'<mxCell id="ce3".{0,600}', r'<mxCell id="ce7".{0,260}', r'<mxCell id="eEX2".{0,60}', r'<mxCell id="eIX4".{0,60}']:
    m=re.search(pat,t,re.S); print(repr(m.group(0))); print()
EOF
````

<details><summary>Result (12 lines)</summary>

````text
lines: 5
'<mxCell id="eMN" style="edgeStyle=orthogonalEdgeStyle;rounded=1;html=1;labelBackgroundColor=default;" edge="1" parent="1" source="M" target="N"><mxGeometry relative="1" as="geometry"/></mxCell></root></mxGraphModel></diagram>\n<diagram name="3 State machines"><mxGraphModel ada'

'<mxCell id="c4" value="approved" style="rounded=1;arcSize=40;whiteSpace=wrap;html=1;fillColor=#EEF4FF;strokeColor=#9DB8F2;fontSize=14;" vertex="1" parent="cg"><mxGeometry x="560" y="50" width="140" height="50" as="geometry"/></mxCell><mxCell id="c5" value="sending" style="rounded=1;arcSize=40;whiteSpace=wrap;html=1;fillColor=#EEF4FF;strokeColo'

'<mxCell id="ce3" value="approve" style="endArrow=open;endSize=10;html=1;labelBackgroundColor=default;" edge="1" parent="cg" source="c3" target="c4"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="ce4" value="rows inserted" style="endArrow=open;endSize=10;html=1;labelBackgroundColor=default;" edge="1" parent="cg" source="c4" target="c5"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="ce5" value="no open rows" style="endArrow=open;endSize=10;html=1;labelBackgroundColor=default;" edge="1" parent="cg" source="c5" target="c6"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="ce'

'<mxCell id="ce7" value="reject" style="endArrow=open;endSize=10;html=1;fontColor=#C9302C;labelBackgroundColor=default;" edge="1" parent="cg" source="c3" target="c7"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="mg" value="Message (messages.status) · one row per'

'<mxCell id="eEX2" value="Reject / 0 users" style="edgeStyle=orthogonalEdgeSty'

'<mxCell id="eIX4" value="Reject" style="edgeStyle=orthogonalEdgeStyle;rounded'
````

</details>

**Write** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/ai-sessions/README.md` (57 lines)

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
GET /campaigns/:id/content (SSE)
````

With:

````text
POST /campaigns/:id/content (stream)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
Claude adapter | FakeLLM (LLM_PROVIDER=mock)
````

With:

````text
Claude adapter | demo fake (no API key)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
SMS + email text, streamed via SSE
````

With:

````text
SMS + email text, a POST that streams
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
<mxCell id="eEX2" value="Reject / 0 users"
````

With:

````text
<mxCell id="eEX2" value="Cancel"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
<mxCell id="eIX4" value="Reject"
````

With:

````text
<mxCell id="eIX4" value="Cancel"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
attempts &amp;lt; 2
````

With:

````text
attempts &amp;lt; 3
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
attempts = 2
````

With:

````text
attempts = 3
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
source="M" target="N"><mxGeometry relative="1" as="geometry"/></mxCell></root>
````

With:

````text
source="M" target="N"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="eEA" value="0 people: edit brief" style="edgeStyle=orthogonalEdgeStyle;rounded=1;html=1;exitX=1;exitY=0.5;entryX=1;entryY=0.7;labelBackgroundColor=default;" edge="1" parent="1" source="E" target="A"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="860" y="640"/><mxPoint x="860" y="122"/></Array></mxGeometry></mxCell><mxCell id="eIA" value="Edit brief" style="edgeStyle=orthogonalEdgeStyle;rounded=1;html=1;exitX=0.6;exitY=0.9;entryX=1;entryY=0.3;labelBackgroundColor=default;" edge="1" parent="1" source="I" target="A"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="420" y="1250"/><mxPoint x="920" y="1250"/><mxPoint x="920" y="98"/></Array></mxGeometry></mxCell></root>
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
<mxCell id="c4" value="approved" style="rounded=1;arcSize=40;whiteSpace=wrap;html=1;fillColor=#EEF4FF;strokeColor=#9DB8F2;fontSize=14;" vertex="1" parent="cg"><mxGeometry x="560" y="50" width="140" height="50" as="geometry"/></mxCell>
````

With:

````text

````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
<mxCell id="ce3" value="approve" style="endArrow=open;endSize=10;html=1;labelBackgroundColor=default;" edge="1" parent="cg" source="c3" target="c4"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="ce4" value="rows inserted" style="endArrow=open;endSize=10;html=1;labelBackgroundColor=default;" edge="1" parent="cg" source="c4" target="c5"><mxGeometry relative="1" as="geometry"/></mxCell>
````

With:

````text
<mxCell id="ce3" value="approve&lt;br&gt;status + rows, one transaction" style="endArrow=open;endSize=10;html=1;labelBackgroundColor=default;" edge="1" parent="cg" source="c3" target="c5"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="ce8" value="edit brief" style="edgeStyle=orthogonalEdgeStyle;rounded=1;endArrow=open;endSize=10;html=1;exitX=0.5;exitY=0;entryX=0.5;entryY=0;labelBackgroundColor=default;" edge="1" parent="cg" source="c3" target="c2"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="450" y="38"/><mxPoint x="270" y="38"/></Array></mxGeometry></mxCell>
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
value="reject"
````

With:

````text
value="cancel"
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/architecture.drawio`

<details><summary>Change</summary>

Replaced:

````text
Backoff: base × 2^attempt + jitter; 429 honours Retry-After&lt;br&gt;Max attempts configurable (e.g. 5), 4xx other than 429 = no retry
````

With:

````text
Backoff: exponential with full jitter; 429 honours Retry-After&lt;br&gt;Eight attempts; 4xx other than 429 = no retry
````

</details>

**Bash**: Check the diagram file parses and has no dangling edges

````bash
python3 - <<'EOF'
import xml.etree.ElementTree as ET
r=ET.parse('docs/architecture.drawio').getroot()
for d in r.findall('diagram'):
    cells=d.findall('.//mxCell'); ids={c.get('id') for c in cells}
    dangling=[(c.get('id'),c.get('source'),c.get('target')) for c in cells if c.get('edge') and (c.get('source') not in ids or c.get('target') not in ids)]
    dup=len(cells)-len(ids)
    print(d.get('name'),'cells',len(cells),'dangling',dangling,'duplicate ids',dup)
EOF
LC_ALL=C git diff --stat
````

<details><summary>Result (7 lines)</summary>

````text
1 Components cells 23 dangling [] duplicate ids 0
2 Campaign flow cells 48 dangling [] duplicate ids 0
3 State machines cells 30 dangling [] duplicate ids 0
 DECISIONS.md             | 732 ++++++++---------------------------------------
 README.md                | 109 ++++++-
 docs/architecture.drawio |   6 +-
 3 files changed, 223 insertions(+), 624 deletions(-)
````

</details>

The README, the session index and the diagram source are written; the diagram XML parses with no dangling edges. Now the plan and `CLAUDE.md` status, then `make test` and the clean-clone check.

**Bash**: See how the plan records item status

````bash
sed -n 11,64p docs/PLAN.md | cut -c1-420; echo ...; LC_ALL=C grep -n "^\*\*Status\|^\*\*Done\|Status:" docs/PLAN.md | cut -c1-200 | tail -12
````

<details><summary>Result (67 lines)</summary>

````text
## How to use this file

- One work item per session. Start a new session and name the item.
- Items are listed in the default order. "Tracks and gates" says which ones can move.
- Update the Status column when an item starts and when it ends.
- Items above the cut line are the core. Below it, item 17 is optional and item 18 is mandatory.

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
| 11 | Worker | yes | L | done |
| 12 | Dashboard stream, metrics, health | no | S | done |
| 13 | Design handoff review | no | S | done |
| 14 | Frontend: foundation, brief, audience | no | M | done |
| 15 | Frontend: content screen and email layout | no | L | done |
| 16 | Frontend: approval, dashboard, states | no | M | done |
| | **Cut line: core complete** | | | |
| 17 | Scheduled sending (optional) | no | S | todo |
| 18 | Submission (mandatory) | no | M | todo |
… (cut; 67 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
| 17 | Scheduled sending (optional) | no | S | todo |
| 18 | Submission (mandatory) | no | M | todo |
````

With:

````text
| 17 | Scheduled sending (optional) | no | S | skipped |
| 18 | Submission (mandatory) | no | M | done |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
### 17. Scheduled sending (optional)

**Build.**
````

With:

````text
### 17. Scheduled sending (optional)

**Skipped.** The item was optional and was not built. The README and `DECISIONS.md` row 23 say so.

**Build.**
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
**From item 12.** The tour should show the metrics and the health checks, which the case lists: the three `docker compose exec … wget` lines of `docs/API.md`, "Health and metrics for an operator", and `curl -i localhost:8080/api/health` before and after `docker compose stop db`. The diagrams need nothing from item 12.
````

With:

````text
**From item 12.** The tour should show the metrics and the health checks, which the case lists: the three `docker compose exec … wget` lines of `docs/API.md`, "Health and metrics for an operator", and `curl -i localhost:8080/api/health` before and after `docker compose stop db`. The diagrams need nothing from item 12.

**Outcome (Fri 4 Dec).** The human decided six things at the start, and where they differ from the list above, they win.

- **README:** rewritten from scratch, with no five-minute tour. It has the one command, what the system does, the architecture with the diagrams, tests and evals, the LLM modes and the demo scenarios, a "Health and metrics" section with the lines item 12 asked for, and the main limitations with a link to the list below. It says that item 17 was skipped, 
… (cut; 10 lines in total)
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
The email layout is the handoff's (item 15). The status of every item is in `docs/PLAN.md`.
````

With:

````text
The email layout is the handoff's (item 15). Scheduled sending (item 17) was skipped. The submission documents are item 18: the README, the index in `ai-sessions/README.md`, and a `DECISIONS.md` cut to about 5,200 words, whose long version is the file at commit `ab82057`. The status of every item is in `docs/PLAN.md`.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/CLAUDE.md`

<details><summary>Change</summary>

Replaced:

````text
ai-sessions/            exported sessions
````

With:

````text
ai-sessions/            exported sessions, in order in its README.md
````

</details>

**Bash**: Run the full test suite in the background

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad" && (make test > "$S/make-test.log" 2>&1; echo "exit=$?" >> "$S/make-test.log")
````

<details><summary>Result (1 lines)</summary>

````text
Command running in background with ID: bg0fp2xo3. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/tasks/bg0fp2xo3.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
````

</details>

**Bash**: Look for an earlier port override and check the ports

````bash
ls ~/projects/smart-campaign-composer/.claude/worktrees/ 2>/dev/null; for d in ~/projects/smart-campaign-composer/.claude/worktrees/*/; do [ -f "$d/compose.override.yaml" ] && { echo "== $d"; cat "$d/compose.override.yaml"; }; done; lsof -nP -iTCP:8080 -sTCP:LISTEN 2>/dev/null | head -3; lsof -nP -iTCP:8018 -sTCP:LISTEN 2>/dev/null | head -3; echo ports-checked
````

<details><summary>Result (69 lines)</summary>

````text
case-study-architecture-2d3d30
concurrent-campaign-content-f67def
elegant-snyder-eb0f22
messages-page-testing-f6bd56
phantom-rule-unknown-cities-3a716e
plan-work-item-4-54ca6e
ponytail-audit-findings-b93c40
ponytail-docs-tooling-ffbec6
product-screens-api-design-8ba959
regeneration-race-condition-273126
wizardly-joliot-db5f91
work-item-10-ebe1c7
work-item-11-docker-b0ce5f
work-item-12-801af1
work-item-13-design-review-93a162
work-item-14-docker-f944d1
work-item-15-planning-02a0b2
work-item-16-5c0679
work-item-18-docs-dfaa9e
work-item-5-plan-8382bd
work-item-6-plan-2516e6
work-item-7-70acbd
work-item-9-65818c
== ~/projects/smart-campaign-composer/.claude/worktrees/messages-page-testing-f6bd56/
# Untracked (.git/info/exclude): this worktree's stack stays off the main checkout's port 8080.
services:
  web:
    ports: !override ["127.0.0.1:8019:80"]
== ~/projects/smart-campaign-composer/.claude/worktrees/ponytail-audit-findings-b93c40/
# Untracked, this worktree only: its stack stays off host port 8080, which belongs to the main checkout.
… (cut; 69 lines in total)
````

</details>

**Bash**: List the API endpoints and read the note on live runs

````bash
LC_ALL=C grep -n "^### \|^## " docs/API.md | sed -n 1,60p; echo; cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/live-run-for-the-dashboard.md | head -40; env | grep -c "^ANTHROPIC" || true
````

<details><summary>Result (49 lines)</summary>

````text
9:## Conventions
20:### Status codes
34:### Error envelope
66:### Problem
94:## The campaign
149:### Rule
161:### Audience
172:### Delivery
205:### Campaign summary
214:## State table
242:### Generation lease
257:## Endpoints
275:### GET /health
293:### POST /campaigns
302:### GET /campaigns
306:### GET /campaigns/{id}
310:### POST /campaigns/{id}/audience
328:### POST /campaigns/{id}/content
386:### POST /campaigns/{id}/content/check
395:### PUT /campaigns/{id}/content
411:### GET /campaigns/{id}/email-preview
418:### POST /campaigns/{id}/approve
431:### POST /campaigns/{id}/cancel
439:### GET /campaigns/{id}/events
455:## Health and metrics for an operator

---
name: live-run-for-the-dashboard
description: "How to get a real 53-second sending campaign on the stack to look at (item 16 needs one), and two limits of watching it from the browser pane"
metadata:
… (cut; 49 lines in total)
````

</details>

Tests are running in the background; I'm setting up the clean-clone check (a fresh clone with no `.env`, on port 8018 so it stays off 8080).

**Bash**: Clone the repo fresh and overlay this session's documents

````bash
env | grep "^ANTHROPIC" | cut -d= -f1; S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad"; W=~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e; rm -rf "$S/scc-clean" && LC_ALL=C git clone -q --no-hardlinks "$W" "$S/scc-clean" && cd "$S/scc-clean" && for f in DECISIONS.md README.md CLAUDE.md docs/PLAN.md docs/architecture.drawio ai-sessions/README.md; do cp "$W/$f" "$f"; done && printf '# Clean-clone check only: stays off host port 8080.\nservices:\n  web:\n    ports: !override ["127.0.0.1:8018:80"]\n' > compose.override.yaml && ls -a | head -30 && LC_ALL=C git status --short && test ! -e .env && echo "no .env"
````

<details><summary>Result (35 lines)</summary>

````text
ANTHROPIC_BASE_URL
.
..
.claude
.dockerignore
.env.example
.git
.github
.gitignore
CLAUDE.md
DECISIONS.md
Dockerfile
Makefile
README.md
ai-sessions
cmd
compose.override.yaml
compose.yaml
design
docs
go.mod
go.sum
internal
migrations
spec-tests.lock
web
 M CLAUDE.md
 M DECISIONS.md
 M README.md
 M docs/PLAN.md
… (cut; 35 lines in total)
````

</details>

**Bash**: Start the clean clone's stack and wait for its health check

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad"; cd "$S/scc-clean" && (docker compose up --build -d > "$S/clean-up.log" 2>&1; echo "up exit=$?") && curl -s --retry 90 --retry-delay 1 --retry-all-errors -o /dev/null -w "health %{http_code}\n" http://localhost:8018/api/health && curl -s http://localhost:8018/api/health | head -c 700; echo; docker compose ps --all --format '{{.Service}} {{.State}} {{.ExitCode}}'
````

<details><summary>Result (10 lines)</summary>

````text
up exit=0
health 200
{"llm":"fake","scenarios":[{"label":"Messages need a second attempt","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: second attempt]"},{"label":"Messages fail three times","brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun. [demo: three failures]"},{"label":"Nobody to send to","brief":"Bugün sepetine ürün ekleyen kullanıcılara ücretsiz kargo fırsatını duyur. [demo: nobody]"},{"label":"Part of the brief can't be applied","brief":"Son 30 günde sepetine ürün e
api running 0
db running 0
mockprovider running 0
setup exited 0
web running 0
worker running 0
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e
````

</details>

**Bash**: Read the test result and drive the whole flow on the clean clone

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad"; tail -5 "$S/make-test.log"; LC_ALL=C grep -c "^ok " "$S/make-test.log"; LC_ALL=C grep -E "FAIL|Test Files|Tests " "$S/make-test.log" | head; LC_ALL=C grep -c ": OK" "$S/make-test.log"
B=http://localhost:8018/api
# whole flow with the example brief, through the API as the page does
ID=$(curl -s -X POST -H 'Content-Type: application/json' -d '{"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' $B/campaigns | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'); echo "campaign $ID"
curl -s -X POST -H 'Content-Type: application/json' -d '{}' $B/campaigns/$ID/audience | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["status"], json.dumps(c.get("audience"),ensure_ascii=False)[:300])'
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; print(json.load(sys.stdin)["content_version"])')
curl -s -X POST -H 'Content-Type: application/json' -d "{\"content_version\":$V}" $B/campaigns/$ID/content | tail -1 | python3 -c 'import sys,json; e=json.loads(sys.stdin.read()); print("last event:", e.get("type"))'
V=$(curl -s $B/campaigns/$ID | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["content_version"])')
curl -s -o /dev/null -w "approve %{http_code}\n" -X POST -H 'Content-Type: 
… (cut; 11 lines in total)
````

<details><summary>Result (14 lines)</summary>

````text
[2m      Tests [22m [1m[32m22 passed[39m[22m[90m (22)[39m
[2m   Start at [22m 09:45:36
[2m   Duration [22m 154ms[2m (transform 68%, import 17%, tests 12%, worker 3%)[22m

exit=0
11
[2m Test Files [22m [1m[32m5 passed[39m[22m[90m (5)[39m
[2m      Tests [22m [1m[32m22 passed[39m[22m[90m (22)[39m
9
campaign 1
audience_ready {"matched": 472, "sms": {"reachable": 380, "no_consent": 92}, "email": {"reachable": 401, "no_consent": 71}, "sample": [{"first_name": "Elif", "city": "İstanbul", "sms_consent": true, "email_consent": true}, {"first_name": "Mehmet", "city": "İstanbul", "sms_consent": true, "email_consent": true}, {"
last event: validated
approve 200
approve again 200
````

</details>

**Bash**: Check delivery, metrics and the health check with the database stopped

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad"; cd "$S/scc-clean"; B=http://localhost:8018/api; ID=$(cat "$S/clean-id")
curl -s $B/campaigns/$ID | python3 -c 'import sys,json; c=json.load(sys.stdin); print(c["status"], json.dumps(c.get("delivery"))[:500])'
echo "--- provider stats"; docker compose exec -T mockprovider wget -qO- http://localhost:8082/stats | head -c 600; echo
echo "--- api metrics (llm)"; docker compose exec -T api wget -qO- http://localhost:8080/metrics | grep "^llm_calls_total" | head -5
echo "--- worker metrics"; docker compose exec -T worker wget -qO- http://localhost:8081/metrics | grep "^send_attempts_total\|^send_queue_depth" | head -12
echo "--- worker health"; docker compose exec -T worker wget -qO- http://localhost:8081/health; echo
echo "--- cross-site POST"; curl -s -o /dev/null -w "%{http_code}\n" -X POST -H 'Sec-Fetch-Site: cross-site' -d '{"brief":"x"}' $B/campaigns
echo "--- health with db stopped"; curl -s -o /dev/null -w "before %{http_code}\n" $B/health; docker compose stop db >/dev/null 2>&1; curl -s -w " <- during %{http_code}\n" $B/health | tail -c 120; docker compose start db >/dev/null 2>&1; curl -s --retry 20 --retry-delay 1 --retry-all-errors -o /dev/null -w "after %{http_code}\n" $B/health
````

<details><summary>Result (30 lines)</summary>

````text
completed {"total": 781, "sent": 771, "failed": 10, "channels": {"email": {"pending": 0, "sending": 0, "retry": 0, "sent": 396, "failed": 5, "skipped": 71, "rate_per_second": 0}, "sms": {"pending": 0, "sending": 0, "retry": 0, "sent": 375, "failed": 5, "skipped": 92, "rate_per_second": 0}}, "failures": [{"channel": "sms", "reason": "rejected", "count": 5}, {"channel": "email", "reason": "rejected", "count": 5}]}
--- provider stats
{"email":{"delivered":396,"duplicates_suppressed":11,"peak_per_second":101,"max_per_recipient":1,"outcomes":{"dropped":5,"error_after":6,"error_before":12,"invalid_recipient":5,"ok":373,"rate_limited":1,"slow":23,"throttled":15}},"sms":{"delivered":375,"duplicates_suppressed":11,"peak_per_second":101,"max_per_recipient":1,"outcomes":{"dropped":6,"error_after":5,"error_before":13,"invalid_recipient":5,"ok":355,"rate_limited":1,"slow":20,"throttled":24}}}

--- api metrics (llm)
llm_calls_total{outcome="accepted",purpose="content"} 1
llm_calls_total{outcome="accepted",purpose="rule"} 1
--- worker metrics
send_attempts_total{channel="email",result="rejected"} 5
send_attempts_total{channel="email",result="retry"} 39
send_attempts_total{channel="email",result="sent"} 396
send_attempts_total{channel="sms",result="rejected"} 5
send_attempts_total{channel="sms",result="retry"} 49
send_attempts_total{channel="sms",result="sent"} 375
send_queue_depth{channel="email",status="pending"} 0
send_queue_depth{channel="email",status="retry"} 0
send_queue_depth{channel="email",status="sending"} 0
send_queue_depth{channel="sms",status="pending"} 0
send_queue_depth{channel="sms",status="retry"} 0
send_queue_depth{channel="sms",status="sending"} 0
--- worker health
{"status":"ok"}
--- cross-site POST
403
--- health with db stopped
before 200
daki premium üyelere %30 indirim hatırlatması gönder. [demo: not applied]"}],"status":"unavailable"}
 <- during 503
after 200
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e
````

</details>

**Bash**: Run the test suite inside the clean clone

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad"; cd "$S/scc-clean" && (make test > "$S/clean-make-test.log" 2>&1; echo "exit=$?" >> "$S/clean-make-test.log")
````

<details><summary>Result (2 lines)</summary>

````text
Command running in background with ID: bqgs67gll. Output is being written to: /private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/tasks/bqgs67gll.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
Session cwd remains ~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e; directory changes made by the backgrounded command do not apply to subsequent commands.
````

</details>

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8018/"}}, {"name": "get_page_text", "input": {"max_chars": 1500}}, {"name": "navigate", "input": {"url": "http://localhost:8018/`

*Progress note:* The clean clone ran a full campaign through the API (771 of 781 sent, no duplicate deliveries) with no `.env` present. `make test` is running now, and I'm clicking through the same flow in the page.

**browser_batch** `{"actions": [{"name": "navigate", "input": {"url": "http://localhost:8018/"}}, {"name": "find", "input": {"query": "Cart reminder in İstanbul"}}, {"name": "find", "input": {"query": "Find audience"}},`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_13", "action_summary": "Fills the brief with the example 'Cart reminder in İstanbul'"}}, {"name": "computer", "input": {`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_69", "action_summary": "Starts writing the messages"}}, {"name": "computer", "input": {"action": "wait", "duration": 10}`

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_99", "action_summary": "Opens the approval dialog"}}, {"name": "computer", "input": {"action": "wait", "duration": 2}}, `

**browser_batch** `{"actions": [{"name": "computer", "input": {"action": "left_click", "ref": "ref_117", "action_summary": "Approves the test campaign on the local stack, which queues 781 messages to the mock provider"}`

The clean clone passed the whole flow through the page too. Checking its test log and tearing the stack down, then the review step and the session export.

**Bash**: Read the clean clone's test result and stop its stack

````bash
S="/private/tmp/claude-501/-Users-user-projects-smart-campaign-composer--claude-worktrees-work-item-18-docs-dfaa9e/87790d8d-2069-43a1-bbc5-411458d37e28/scratchpad"; tail -1 "$S/clean-make-test.log"; LC_ALL=C grep -c "^ok " "$S/clean-make-test.log"; LC_ALL=C grep -c ": OK" "$S/clean-make-test.log"; LC_ALL=C grep -E "Tests |FAIL" "$S/clean-make-test.log" | sed 's/\x1b\[[0-9;]*m//g' | head -3; cd "$S/scc-clean" && docker compose down --volumes --remove-orphans > "$S/clean-down.log" 2>&1; echo "down exit=$?"; docker ps --format '{{.Names}}' | head; lsof -nP -iTCP:8018 -sTCP:LISTEN 2>/dev/null | head -2; echo done
````

<details><summary>Result (7 lines)</summary>

````text
exit=0
11
9
      Tests  22 passed (22)
down exit=0
done
Shell cwd was reset to ~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e
````

</details>

**tabs_close** `{"tabId": "seed"}`

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
**Evidence.** A clean clone with no `.env`: `docker compose up --build`, the whole flow, and `make test`.
````

With:

````text
**Evidence.** A clean clone with no `.env`, at submission: `docker compose up --build`, the flow through the page to "Completed · 771 of 781 messages sent", and `make test` green.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
They are not added.
````

With:

````text
They are not added.
- **Clean-clone check.** A fresh clone of the branch with this item's documents, no `.env` and no key, with one difference from a reviewer's: an override that publishes the page on 8018, because 8080 belongs to the main checkout. `docker compose up --build` came up and `/api/health` said `fake` with the four scenarios. The example brief went through the API and again through the page: 472 people, 781 messages, "Completed · 771 of 781 messages sent" with 10 rejected, and the provider's `max_per_recipient` 1 on both channels with 22 duplicates suppressed. The README's lines answered as it says: the four `docker compose exec … wget` lines, and `/api/health` 200, then 503 with the database stopped, then 200 again. `make test` passed in the clone: 11 Go packages, 22 Vitest 
… (cut; 2 lines in total)
````

</details>

**Skill** `ponytail:ponytail-review`

**Bash**: Check the review's open questions against the repo

````bash
LC_ALL=C git diff --stat && echo "--- FromEnv" && LC_ALL=C grep -n -A22 "^func FromEnv" internal/llm/*.go | grep -v _test | head -40; echo "--- stale pointers into the old DECISIONS"; LC_ALL=C grep -rn "Port, part\|entry 21\|DECISIONS.md" docs/PLAN.md docs/API.md docs/evals.md docs/DESIGN_BRIEF.md CLAUDE.md README.md | cut -c1-210 | grep -v "^docs/PLAN.md:7[5-9][0-9]" | head -30; echo "--- README links"; python3 - <<'EOF'
import re,os,urllib.parse
for f in ['README.md','ai-sessions/README.md','DECISIONS.md']:
    t=open(f).read(); base=os.path.dirname(f)
    for l in re.findall(r'\]\(([^)#]+)(?:#[^)]*)?\)',t):
        if l.startswith('http'): continue
        p=os.path.normpath(os.path.join(base,urllib.parse.unquote(l)))
        if not os.path.exists(p): print('BROKEN',f,'->',l)
print('links checked')
EOF
LC_ALL=C grep -n "Item 18 copies" docs/PLAN.md; LC_ALL=C grep -n "Timeout\|timeout" internal/sender/*.go | grep -v _test | head -5
````

<details><summary>Result (65 lines)</summary>

````text
CLAUDE.md                |   4 +-
 DECISIONS.md             | 732 ++++++++---------------------------------------
 README.md                | 109 ++++++-
 docs/PLAN.md             |  16 +-
 docs/architecture.drawio |   6 +-
 5 files changed, 239 insertions(+), 628 deletions(-)
--- FromEnv
internal/llm/claude.go:70:func FromEnv(getenv func(string) string) (Client, error) {
internal/llm/claude.go-71-	hasKey := strings.TrimSpace(getenv("ANTHROPIC_API_KEY")) != ""
internal/llm/claude.go-72-	switch mode := cmp.Or(getenv("LLM_PROVIDER"), "auto"); {
internal/llm/claude.go-73-	case mode == "fake", mode == "auto" && !hasKey:
internal/llm/claude.go-74-		return &Demo{Delay: 40 * time.Millisecond}, nil
internal/llm/claude.go-75-	case mode == "claude" && !hasKey:
internal/llm/claude.go-76-		return nil, errors.New("LLM_PROVIDER is claude and ANTHROPIC_API_KEY is not set")
internal/llm/claude.go-77-	case mode == "claude", mode == "auto":
internal/llm/claude.go-78-		return NewClaude(getenv), nil
internal/llm/claude.go-79-	default:
internal/llm/claude.go-80-		return nil, fmt.Errorf("LLM_PROVIDER is %q: it must be auto, claude or fake", mode)
internal/llm/claude.go-81-	}
internal/llm/claude.go-82-}
internal/llm/claude.go-83-
internal/llm/claude.go-84-// rulePrompt is built from the catalog, so a field added there is described here too.
internal/llm/claude.go-85-func rulePrompt() string {
internal/llm/claude.go-86-	var fields strings.Builder
internal/llm/claude.go-87-	for _, f := range segment.Catalog {
internal/llm/claude.go-88-		ops := "`" + strings.Join(f.Ops, "` or `") + "`"
internal/llm/claude.go-89-		if f.Kind == segment.Event {
internal/llm/claude.go-90-			fmt.Fprintf(&fields, "- %s: something the person did. %s, with within_days: whole days counted back from now, %d to %d.\n",
internal/llm/claude.go-91-				f.Name, ops, segment.MinDays, segment.MaxDays)
internal/llm/claude.go-92-		} else {
… (cut; 65 lines in total)
````

</details>

The review step found six wording problems where a document said more than the repo does; fixing them now, then exporting this session.

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/README.md`

<details><summary>Change</summary>

Replaced:

````text
The mock provider fails about one request in ten by default (429, 500 before and after delivery, dropped connections, slow answers, refused recipients), so every run shows retries. The rates are env values.
````

With:

````text
The mock provider fails about one request in ten by default (429, 500 before and after delivery, dropped connections), so every run shows retries. It also answers some requests slowly and refuses a few recipients for good. The rates are env values.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/README.md`

<details><summary>Change</summary>

Replaced:

````text
- Four shortcuts are marked in the code with a `shortcut:` comment:
````

With:

````text
- Four shortcuts are marked in the product's code with a `shortcut:` comment:
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
in three runs the model then invented one, once `purchase did_not 1`, which is nearly everyone.
````

With:

````text
in two of three runs the model then invented conditions, once `purchase did_not 1`, which is nearly everyone.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
Six ways, each decided by a hash of the seed, the key and the attempt's number. A repeated key replays the delivery, not the error.
````

With:

````text
Six ways. An attempt's fate is a hash of the seed, the key and the attempt's number; a refused recipient is a hash of the seed and the recipient. A repeated key replays the delivery, not the error.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/DECISIONS.md`

<details><summary>Change</summary>

Replaced:

````text
| 4 Dec, session 22 | Item 18 was next. | First an audit of the whole repo. | Decisions 40 to 42. |
````

With:

````text
| 4 Dec, session 22 | Each session reviewed its own change. | Audit the whole repo before submission. | Three fixes no single review had found (40 to 42). |
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/ai-sessions/README.md`

<details><summary>Change</summary>

Replaced:

````text
Every session that planned, built or reviewed this project, in the order they started. Sessions 16 to 18 ran in parallel.
````

With:

````text
Every session that planned, built or reviewed this project, in order. Sessions 16 to 18 overlapped: 16 and 18 started together, and 17 ran beside 18.
````

</details>

**Edit** `~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e/docs/PLAN.md`

<details><summary>Change</summary>

Replaced:

````text
Sessions add to this list. Item 18 copies it into the README.
````

With:

````text
Sessions add to this list. The README carries the main ones and links here.
````

</details>

**ToolSearch** `select:mcp__ccd_session_mgmt__export_transcript`

**Bash**: Read the export procedure and the renderer's options

````bash
cat ~/.claude/projects/-Users-user-projects-smart-campaign-composer/memory/export-the-session-yourself.md; cd ~/projects/smart-campaign-composer/.claude/worktrees/work-item-18-docs-dfaa9e && LC_ALL=C git log -3 --format='%h %s' -- ai-sessions/22-audit-before-submission.md && sed -n 40,75p ai-sessions/render.py
````

<details><summary>Result (59 lines)</summary>

````text
---
name: export-the-session-yourself
description: "The end-of-session export to ai-sessions/ needs no zip from the user; export_transcript(\"self\") writes it to ~/Downloads"
metadata:
  node_type: memory
  type: reference
  originSessionId: dee38c37-0b83-4464-b588-08af416d2142
  modified: 2026-12-04T09:19:47.545Z
---

The session protocol in `docs/PLAN.md` ends with an export to `ai-sessions/NN-title.md`. The zip does not have to come from the user: the deferred tool `mcp__ccd_session_mgmt__export_transcript` with `session_id: "self"` writes `~/Downloads/session-export-<n>.zip` (load its schema with ToolSearch first). Then:

`python3 -I ai-sessions/render.py <zip> ai-sessions/NN-title.md --title … --summary … --note …`

Read the page for personal data before committing it (grep for the user's name, email, connected-service names). The export is a snapshot: whatever comes after the call, such as the closing message and the merge, is not in it, so say that in `--note`, or re-export after the merge.

**The scan for personal data must not contain personal data.** On 2026-12-02 (work item 14) I grepped the first page for the user's name and the connected services by writing them out in the command. A second export then carried those commands, so the page held exactly the words the scan was meant to keep out. I caught it before the commit and passed the exact strings to `--redact`. Do it this way instead: take the name from `git config user.name` inside the script, build each service word from two pieces (`'g' + 'mail'`), and never type them whole in a command or in a reply. If a session is exported twice, scan the second page for the first scan's own text.

**Scan the page with Python, not with grep.** `grep` in this shell is a wrapper around ugrep with `-I` and `--ignore-files`: it skips a file that holds a NUL byte, and a gitignored one, and prints nothing, which reads like "clean". On 2026-12-04 (the audit session, page 22) the page held one raw NUL from a Go test's output, every grep on it came back empty, and the page was pushed with the byte in it before I noticed. `render.py` now writes a NUL as `\x00` (commit `16688d6`). When a grep prints nothing where something must match, try `command grep` or read the file in Python.

Found on 2026-11-30 in the work item 5 session, whose plan had still said "I need the export zip from you". See also [[parallel-sessions-land-on-main]] for the merge step that follows.
16688d6 fix(ai-sessions): a NUL byte in a tool 
… (cut; 59 lines in total)
````

</details>
