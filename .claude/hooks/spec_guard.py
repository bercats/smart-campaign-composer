"""PreToolUse hook for Edit and Write: refuse spec-tests.lock and the spec tests it lists.

Exit 2 blocks the tool call and sends stderr to the agent. A shell command walks past
this hook; `make verify-spec` catches that afterwards.
"""
import json
import os
import sys

LOCK = "spec-tests.lock"


def refuse(name):
    print(
        f"{name} is frozen: it is the spec-test lock or a spec test listed in it. "
        "Do not change it by any other route. Stop and tell the human what looks wrong "
        "and why; they decide (CLAUDE.md invariant 12, docs/PLAN.md TDD protocol step 5).",
        file=sys.stderr,
    )
    sys.exit(2)


path = os.path.realpath(json.load(sys.stdin)["tool_input"]["file_path"])
if os.path.basename(path) == LOCK:
    refuse(LOCK)

# The nearest lock above the file belongs to its checkout, so a worktree is judged by its own lock.
root = os.path.dirname(path)
while not os.path.isfile(os.path.join(root, LOCK)):
    if root == os.path.dirname(root):
        sys.exit(0)  # no lock above this file: not in a checkout
    root = os.path.dirname(root)

with open(os.path.join(root, LOCK)) as f:
    # A sha256sum line is 64 hex digits, two separator characters, then the path.
    locked = {os.path.normpath(line[66:].strip()) for line in f if line.strip()}

rel = os.path.relpath(path, root)
if rel in locked:
    refuse(rel)
