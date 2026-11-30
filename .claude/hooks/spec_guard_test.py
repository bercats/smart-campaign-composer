"""Checks for spec_guard.py. Run: python3 .claude/hooks/spec_guard_test.py"""
import json
import os
import subprocess
import sys
import tempfile
import unittest

GUARD = os.path.join(os.path.dirname(os.path.abspath(__file__)), "spec_guard.py")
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


if __name__ == "__main__":
    unittest.main()
