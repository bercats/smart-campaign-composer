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
import zipfile
from datetime import datetime
from pathlib import Path

MAX_LINES, MAX_CHARS = 30, 2500
SKIP_TOOLS = {"mcp__ccd_session__mark_chapter"}
NO_OUTPUT = {"Read", "Write", "Edit", "ToolSearch", "Skill"}  # file contents and tool schemas

REMINDER = re.compile(r"<system-reminder>.*?</system-reminder>\s*", re.S)
EMAIL = re.compile(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}")
KEEP_EMAILS = {"noreply@anthropic.com"}  # the commit attribution line, not personal
KEY = re.compile(r"\b(?:sk-ant-[A-Za-z0-9_-]{8,}|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})")
BASH_INPUT = re.compile(
    r"<bash-input>(.*?)</bash-input>\s*<bash-stdout>(.*?)</bash-stdout>\s*<bash-stderr>(.*?)</bash-stderr>", re.S
)


def scrub(text, home=None):
    """Replace this machine's home directory and user name, emails and keys. Returns (text, counts)."""
    home = str(home or Path.home())
    name = home.rsplit("/", 1)[-1]
    counts = {"home paths": text.count(home)}
    text = text.replace(home, "~")
    # shortcut: the user name is replaced as a whole word, which garbles text when the name
    # is an ordinary word (root, max); limit it to paths and listings if that ever happens.
    text, counts["user name"] = re.subn(rf"\b{re.escape(name)}\b", "user", text)
    counts["emails"] = sum(1 for m in EMAIL.findall(text) if m not in KEEP_EMAILS)
    text = EMAIL.sub(lambda m: m.group() if m.group() in KEEP_EMAILS else "[email removed]", text)
    text, counts["keys"] = KEY.subn("[key removed]", text)
    # A NUL byte from a tool result makes the page a binary file to grep: show it as text.
    text = text.replace("\x00", "\\x00")
    return text, counts


def clean(text):
    return REMINDER.sub("", text or "").strip()


def cut(text, n):
    """The first n characters, without a word that the cut would split: half an address, key or path gets past scrub."""
    return text if len(text) <= n else re.sub(r"[\w.%+@-]+\Z", "", text[:n])


def shorten(text, max_lines=MAX_LINES, max_chars=MAX_CHARS):
    text = text.rstrip()
    lines = text.splitlines()
    out = cut("\n".join(lines[:max_lines]), max_chars)
    if len(out) < len(text):
        out += f"\n… (cut; {len(lines)} lines in total)"
    return out


def fence(text, lang="text"):
    return f"````{lang}\n" + text.replace("````", "` ` ` `").rstrip() + "\n````"


def details(summary, body):
    return f"<details><summary>{summary}</summary>\n\n{body}\n\n</details>"


def quote(text):
    return "\n".join(("> " + line).rstrip() for line in text.strip().splitlines())


def demote(text):
    """Push headings inside a message two levels down, so prompt headings stay on top."""
    out, in_code = [], False
    for line in text.splitlines():
        if line.lstrip().startswith("```"):
            in_code = not in_code
        m = None if in_code else re.match(r"(#{1,6})(\s.*)", line)
        out.append("#" * min(6, len(m.group(1)) + 2) + m.group(2) if m else line)
    return "\n".join(out)


def result_text(content):
    if isinstance(content, str):
        return content
    parts = []
    for block in content or []:
        kind = block.get("type")
        if kind == "text":
            parts.append(block.get("text", ""))
        elif kind == "image":
            parts.append("(image)")
    return "\n".join(parts)


def render_tool(name, inp, result):
    """One tool call as Markdown. Returns "" for calls that are not worth showing."""
    text, is_error = result if result else ("", False)
    text = clean(text)
    label = name.split("__")[-1] if name.startswith("mcp__") else name
    out = []
    if name == "mcp__ccd_turn__update_plan":  # show the plan when it is set, skip progress ticks
        items = inp.get("items") or []
        if not items:
            return ""
        return "**Plan**\n\n" + "\n".join(
            f"- [{'x' if i.get('status') == 'completed' else ' '}] {i.get('content', '')}" for i in items
        )
    if name == "Bash":
        out.append(f"**Bash**: {inp.get('description', '')}")
        out.append(fence(shorten(inp.get("command", ""), 15, 1500), "bash"))
    elif name == "Read":
        out.append(f"**Read** `{inp.get('file_path')}`")
    elif name == "Write":
        body, path = inp.get("content", ""), inp.get("file_path", "")
        out.append(f"**Write** `{path}` ({len(body.splitlines())} lines)")
        if "/.claude/plans/" in path:  # the plan lives outside the repository, so keep it here
            out.append(details("Plan file content", fence(body, "markdown")))
    elif name == "Edit":
        out.append(f"**Edit** `{inp.get('file_path')}`")
        old, new = (fence(shorten(inp.get(k, ""), 12, 800)) for k in ("old_string", "new_string"))
        out.append(details("Change", f"Replaced:\n\n{old}\n\nWith:\n\n{new}"))
    elif name == "AskUserQuestion":
        out.append("**Questions to the user**")
        for q in inp.get("questions") or []:
            options = "\n".join(f"- **{o.get('label')}**: {o.get('description', '')}" for o in q.get("options", []))
            out.append(f"**{q.get('header', '')}.** {q.get('question', '')}\n\n{options}")
        out.append("**Answers**\n\n" + quote(text.split(" Read the answers carefully")[0]))
        text = ""
    elif name == "ExitPlanMode":
        out.append("**Plan submitted for approval**")
        if is_error:
            feedback = text.split("the user said:\n", 1)[-1]
            out.append("**The user rejected the plan with this feedback:**\n\n" + quote(feedback))
        else:
            out.append("**The user approved the plan.**")
        text = ""
    elif name == "mcp__ccd_turn__wrap_up":
        box = f"**Next-step box**: {inp.get('recap', '')}"
        if inp.get("ask"):
            buttons = [a.get("label") or a.get("action") for a in inp.get("actions") or []]
            box += f"\n\nQuestion: {inp['ask']} Buttons: {', '.join(b for b in buttons if b)}."
        out.append(box)
        text = ""
    elif name == "mcp__ccd_session__start_session":
        out.append(f"**Session proposed**: {inp.get('title', '')}")
        brief = "\n\n".join(x for x in (inp.get("background"), inp.get("prompt")) if x)
        out.append(details("Background and brief", fence(brief)))
    elif name == "Agent":  # the whole prompt: it is the record of what a subagent was told
        out.append(f"**Agent** ({inp.get('subagent_type', 'general-purpose')}): {inp.get('description', '')}")
        out.append(details("Prompt", fence(inp.get("prompt", ""))))
    elif name in ("ToolSearch", "Skill"):
        out.append(f"**{name}** `{inp.get('query') or inp.get('skill')}`")
    else:
        args = json.dumps(inp, ensure_ascii=False)
        out.append(f"**{label}**" + (f" `{cut(args, 200)}`" if inp else ""))
    # Outside connectors return account data, so only built-in and app tools show a result.
    connector = name.startswith("mcp__") and not name.startswith("mcp__ccd_")
    if text and name not in NO_OUTPUT and not connector:
        lines = len(text.splitlines())
        out.append(details(f"Result ({lines} lines{', error' if is_error else ''})", fence(shorten(text))))
    return "\n\n".join(out)


def render_user(text):
    m = BASH_INPUT.fullmatch(text)
    if m:
        command, stdout, stderr = (html.unescape(x).strip() for x in m.groups())
        parts = ["*Ran in the terminal:*", fence(command, "bash")]
        if stdout:
            parts.append(details("Result", fence(shorten(stdout))))
        if stderr:
            parts.append(details("Errors", fence(shorten(stderr))))
        return "\n\n".join(parts)
    if text.startswith("<create-pr-command>"):
        return "*Pressed the app's Create PR button. The app sent its standard instructions.*\n\n" + details(
            "Create PR instructions", fence(text)
        )
    return demote(text)


def load(path):
    if zipfile.is_zipfile(path):
        with zipfile.ZipFile(path) as z:
            data = z.read("transcript.jsonl").decode("utf-8")
    else:
        with open(path, encoding="utf-8") as fh:
            data = fh.read()
    return [json.loads(line) for line in data.splitlines() if line.strip()]


def when(ts, fmt="%d %b %H:%M UTC"):
    return datetime.fromisoformat(ts.replace("Z", "+00:00")).strftime(fmt)


def render(entries, title, summary="", note=""):
    # A compacted session stores a machine-written summary of its earlier part as a user message.
    entries = [e for e in entries if not e.get("isSidechain") and not e.get("isCompactSummary")]
    results, models, prs, stamps = {}, set(), [], []
    for e in entries:
        msg = e.get("message") if isinstance(e.get("message"), dict) else {}
        if e.get("type") in ("user", "assistant") and e.get("timestamp"):
            stamps.append(e["timestamp"])
        if e.get("type") == "assistant" and msg.get("model"):
            models.add(msg["model"])
        if e.get("type") == "pr-link" and e.get("prUrl") not in prs:
            prs.append(e.get("prUrl"))
        if e.get("type") == "user" and isinstance(msg.get("content"), list):
            for block in msg["content"]:
                if block.get("type") == "tool_result":
                    results[block.get("tool_use_id")] = (result_text(block.get("content")), bool(block.get("is_error")))

    body, role, prompts, tools = [], None, 0, 0
    for e in entries:
        msg = e.get("message") if isinstance(e.get("message"), dict) else {}
        content = msg.get("content")
        if e.get("type") == "user" and not e.get("isMeta"):
            texts = [content] if isinstance(content, str) else [b.get("text", "") for b in content or [] if b.get("type") == "text"]
            text = "\n\n".join(t for t in map(clean, texts) if t)
            if text:
                prompts += 1
                body.append(f"## Prompt {prompts} ({when(e['timestamp'])})\n\n{render_user(text)}")
                role = "user"
        elif e.get("type") == "assistant":
            for block in content or []:
                kind = block.get("type")
                if kind == "text" and block.get("text", "").strip():
                    chunk = demote(block["text"].strip())
                elif kind == "thinking" and (block.get("thinking") or "").strip():
                    chunk = "*Progress note:* " + block["thinking"].strip()
                elif kind == "tool_use" and block.get("name") not in SKIP_TOOLS:
                    chunk = render_tool(block["name"], block.get("input") or {}, results.get(block.get("id")))
                    tools += bool(chunk)
                else:
                    continue
                if not chunk:
                    continue
                if role != "assistant":
                    body.append("### Claude")
                    role = "assistant"
                body.append(chunk)

    full = "%d %b %Y %H:%M"
    span = f"{when(min(stamps), full)} to {when(max(stamps), full)} UTC" if stamps else "time unknown"
    facts = f"Claude Code session, {span}. Model `{', '.join(sorted(models)) or 'unknown'}`."
    facts += f" {prompts} prompts, {tools} tool calls." + "".join(f" Pull request: {url}." for url in prs)
    head = [
        f"# {title}",
        *(["", summary] if summary else []),
        "",
        facts,
        "",
        "How this file was made: the app's session export is a raw transcript,"
        " and [render.py](render.py) turned it into this page.",
        "",
        "- Kept: the prompts, Claude's replies and progress notes, every tool call with its key input, the plan,"
        " answers to questions, plan reviews, and the start of each tool result.",
        "- Left out: system and harness context, Claude's internal reasoning, the text of loaded skills, images,"
        " and the content of files written to the repository.",
        "- Long tool results and long edits are cut, and each cut is marked. The full changes are in the commits.",
        "- Home directory paths, the local user name, email addresses, keys and a few private words are replaced.",
        *(["", note] if note else []),
        "",
        "---",
        "",
    ]
    return scrub("\n".join(head) + "\n" + "\n\n".join(body) + "\n")


def selftest():
    home = "/Users/jane"
    text, counts = scrub("cd /Users/jane/x; ls -l jane; a@b.co noreply@anthropic.com sk-ant-abcdefgh1234", home)
    assert text == "cd ~/x; ls -l user; [email removed] noreply@anthropic.com [key removed]", text
    assert counts == {"home paths": 1, "user name": 1, "emails": 1, "keys": 1}, counts
    docker = "WORKDIR /home/node/app\nRUN node build.js"  # someone else's home path is not ours to rewrite
    assert scrub(docker, home)[0] == docker
    assert scrub("a\x00b", home)[0] == "a\\x00b"
    assert "secret" not in render_tool("mcp__mail__search", {"q": "x"}, ("secret", False))
    assert "hello" in render_tool("Bash", {"command": "echo hello"}, ("hello", False))
    assert clean("<system-reminder>\nsecret\n</system-reminder>\nhello") == "hello"
    assert demote("# A\n```\n# not a heading\n```\n###### F") == "### A\n```\n# not a heading\n```\n###### F"
    assert shorten("a\nb\nc", max_lines=2).startswith("a\nb\n… (cut; 3 lines")
    assert render_tool("mcp__ccd_turn__update_plan", {"advance": True}, None) == ""
    plan = render_tool("mcp__ccd_turn__update_plan", {"items": [{"content": "A", "status": "completed"}]}, None)
    assert plan == "**Plan**\n\n- [x] A", plan
    assert "ada" not in shorten("x" * (MAX_CHARS - 5) + " ada@b.co"), "an address is not cut in the middle"
    assert "ghp_" not in shorten("x" * (MAX_CHARS - 9) + " ghp_" + "a1" * 18), "a token is not cut in the middle"
    assert "p" * 300 in render_tool("Agent", {"prompt": "p" * 300}, None), "a subagent prompt is shown whole"
    summary = {"type": "user", "isCompactSummary": True, "timestamp": "2026-01-01T00:00:00Z", "message": {"content": "earlier"}}
    assert "earlier" not in render([summary], "t")[0], "a context summary is not a prompt"
    print("selftest ok")


def main():
    parser = argparse.ArgumentParser(description=(__doc__ or "").splitlines()[0])
    parser.add_argument("export", nargs="?")
    parser.add_argument("output", nargs="?")
    parser.add_argument("--title", default="Claude Code session")
    parser.add_argument("--summary", default="", help="one paragraph on what the session did")
    parser.add_argument("--note", default="", help="what the export does not contain, for example the final commit")
    parser.add_argument("--redact", nargs="*", default=[], metavar="WORD", help="more private words to replace")
    parser.add_argument("--selftest", action="store_true")
    args = parser.parse_args()
    if args.selftest:
        return selftest()
    if not (args.export and args.output):
        parser.error("EXPORT and OUTPUT are required")
    text, counts = render(load(args.export), args.title, args.summary, args.note)
    for word in args.redact:  # words no pattern can know, such as the names of connected services
        text = re.sub(re.escape(word), "[redacted]", text, flags=re.I)
    with open(args.output, "w", encoding="utf-8") as fh:
        fh.write(text)
    print(f"wrote {args.output}: {len(text.splitlines())} lines; replaced {counts}", file=sys.stderr)


if __name__ == "__main__":
    main()
