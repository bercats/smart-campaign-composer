"""Checks for the spec-test rails: spec_guard.py, and spec-lock and verify-spec in the Makefile.

Run: python3 .claude/hooks/spec_guard_test.py
"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

GUARD = os.path.join(os.path.dirname(os.path.abspath(__file__)), "spec_guard.py")
MAKEFILE = os.path.join(os.path.dirname(GUARD), "../../Makefile")
LOCKED = "internal/seg/a_spec_test.go"


def guard(path):
    payload = json.dumps({"tool_name": "Edit", "tool_input": {"file_path": path}})
    return subprocess.run([sys.executable, GUARD], input=payload, capture_output=True, text=True)


class GuardTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = tmp.name
        self.lock(self.root, [LOCKED])

    def lock(self, root, paths):
        os.makedirs(root, exist_ok=True)
        with open(os.path.join(root, "spec-tests.lock"), "w") as f:
            f.writelines("0" * 64 + "  " + p + "\n" for p in paths)

    def test_locked_spec_test_is_refused(self):
        r = guard(os.path.join(self.root, LOCKED))
        self.assertEqual(r.returncode, 2)
        self.assertIn("Stop and tell the human", r.stderr)

    def test_lock_file_is_refused(self):
        self.assertEqual(guard(os.path.join(self.root, "spec-tests.lock")).returncode, 2)

    def test_unlocked_spec_test_and_ordinary_files_are_allowed(self):
        for rel in ("internal/seg/b_spec_test.go", "internal/seg/a_test.go", "Makefile"):
            self.assertEqual(guard(os.path.join(self.root, rel)).returncode, 0, rel)

    def test_a_nested_worktree_is_judged_by_its_own_lock(self):
        worktree = os.path.join(self.root, ".claude/worktrees/x")
        self.lock(worktree, ["internal/seg/b_spec_test.go"])
        self.assertEqual(guard(os.path.join(worktree, LOCKED)).returncode, 0)
        self.assertEqual(guard(os.path.join(worktree, "internal/seg/b_spec_test.go")).returncode, 2)

    def test_input_the_guard_cannot_read_is_an_error_not_a_pass(self):
        r = subprocess.run([sys.executable, GUARD], input="{}", capture_output=True, text=True)
        self.assertNotEqual(r.returncode, 0)  # settings.json turns a failure into a block with onFailure


class LockTest(unittest.TestCase):
    """The Makefile targets, run in a scratch tree that holds one spec test and an empty lock."""

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = tmp.name
        shutil.copy(MAKEFILE, self.root)
        os.makedirs(os.path.join(self.root, "cmd"))
        os.makedirs(os.path.join(self.root, "internal/seg"))
        self.write("spec-tests.lock", "")
        self.write(LOCKED, "package seg_test\n")

    def write(self, rel, text):
        with open(os.path.join(self.root, rel), "w") as f:
            f.write(text)

    def lock_text(self):
        with open(os.path.join(self.root, "spec-tests.lock")) as f:
            return f.read()

    def make(self, target):
        return subprocess.run(["make", target], cwd=self.root, capture_output=True, text=True)

    def test_an_unlocked_spec_test_is_named_and_does_not_fail(self):
        r = self.make("verify-spec")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("not locked yet: " + LOCKED, r.stdout)
        self.assertEqual(self.make("spec-lock").returncode, 0)
        r = self.make("verify-spec")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertNotIn("not locked yet", r.stdout)

    def test_a_changed_locked_test_fails_verify_and_is_not_locked_again(self):
        self.assertEqual(self.make("spec-lock").returncode, 0)
        lock = self.lock_text()
        self.assertIn(LOCKED, lock)
        self.write(LOCKED, "package seg_test // changed through the shell\n")
        self.write("internal/seg/b_spec_test.go", "package seg_test\n")
        self.assertNotEqual(self.make("verify-spec").returncode, 0)
        self.assertNotEqual(self.make("spec-lock").returncode, 0)
        self.assertEqual(self.lock_text(), lock)


if __name__ == "__main__":
    unittest.main()
