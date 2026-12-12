import importlib.util
import json
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

path = Path(__file__).resolve().parents[2] / ".github/scripts/promotion-issues.py"
spec = importlib.util.spec_from_file_location("promotion_issues", path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class PromotionIssuesTests(unittest.TestCase):
    def test_requires_disposition_and_closing_keyword(self):
        body = "## Issue reconciliation\n- resolved: #1013\n- partial: #1129 - beta proof pending\n\n## Closing issues\nFixes #1013\n"
        self.assertEqual(module.validate(body, {1013, 1129}), {1013})
        with self.assertRaisesRegex(ValueError, "Missing dispositions"):
            module.validate(body, {1013, 1129, 927})
        with self.assertRaisesRegex(ValueError, "separate 'Fixes"):
            module.validate(body.replace("Fixes #1013", "Related to #1013"), {1013, 1129})

    def test_partial_requires_reason_and_cannot_close(self):
        with self.assertRaisesRegex(ValueError, "needs a reason"):
            module.validate("## Issue reconciliation\n- partial: #3\n", {3})
        with self.assertRaisesRegex(ValueError, "Closing keywords or links require"):
            module.validate("## Issue reconciliation\n- partial: #3 - pending\n\n## Closing issues\nFixes #3\n", {3})
        with self.assertRaisesRegex(ValueError, "Closing keywords or links require"):
            module.validate("## Issue reconciliation\n- partial: #3 - context says Fixes #3\n", {3})

    def test_empty_duplicate_and_fenced_declarations_fail(self):
        for body in ("", "## Issue reconciliation\n", "## Issue reconciliation\n- resolved: #1\n- unrelated: #1 - reason\n", "```\n## Issue reconciliation\nNone.\n```\n"):
            with self.subTest(body=body), self.assertRaises(ValueError):
                module.validate(body, set())
        self.assertEqual(module.validate("## Issue reconciliation\nNone.\n", set()), set())
        with self.assertRaisesRegex(ValueError, "Missing dispositions"):
            module.validate("## Issue reconciliation\nNone.\n", {8})

    def test_references_exclude_other_repositories(self):
        text = '''#17 Other/repo#18 https://github.com/Starosdev/scrutiny/issues/19
Starosdev/scrutiny#1062 GH-1063
<a href="https://redirect.github.com/typescript-eslint/typescript-eslint/pull/13075">#13075</a>
[#13074](https://github.com/external/project/issues/13074)
[#20](https://github.com/Starosdev/scrutiny/issues/20)
[evidence](https://github.com/Starosdev/scrutiny/issues/21#issuecomment-123)
<a href="https://github.com/Starosdev/scrutiny/issues/22/?x=1">evidence</a>
[external](https://github.com/Starosdev/scrutiny/issues/23/extra)'''
        self.assertEqual(module.references(text), {17, 19, 20, 21, 22, 1062, 1063})

    def test_commit_and_promotion_closing_links_conflict_with_partial(self):
        body = "## Issue reconciliation\n- partial: #1062 - beta pending\n"
        with self.assertRaisesRegex(ValueError, "Closing keywords or links require"):
            module.validate(body, {1062}, commit_closers={1062})
        with self.assertRaisesRegex(ValueError, "Closing keywords or links require"):
            module.validate(body, {1062}, promotion_closers={1062})

    def test_collects_commit_and_merged_develop_prs_and_filters_prs(self):
        def fake_git(*args):
            if args[0] == "rev-list":
                return "sha1\nsha2"
            return "fix: #10" if args[-1] == "sha1" else "merge #44"

        def fake_gh(path, paginate=False):
            if "/commits/sha1/pulls" in path:
                return [[{"number": 44, "merged_at": "yes", "base": {"ref": "develop"}, "merge_commit_sha": "sha1", "title": "Fix #10", "body": "Related #11 and #44"}]]
            if "/commits/sha2/pulls" in path:
                return [[]]
            return {"number": int(path.rsplit("/", 1)[-1]), **({"pull_request": {}} if path.endswith("/44") else {})}

        with patch.object(module, "git", side_effect=fake_git), patch.object(module, "gh", side_effect=fake_gh), patch.object(module, "linked_issues", return_value={12}):
            self.assertEqual(module.source_issues("base", "head"), ({10, 11, 12}, {10}))

    def test_post_merge_verification_reports_open_resolved_issue(self):
        body = "## Issue reconciliation\n- resolved: #10\n\n## Closing issues\nFixes #10\n"
        with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8") as event:
            json.dump({"pull_request": {"body": body}}, event)
            event.flush()
            with patch.dict(os.environ, {"GITHUB_EVENT_PATH": event.name}), patch.object(module.sys, "argv", ["promotion-issues.py", "verify"]), patch.object(module, "gh", return_value={"state": "open"}):
                with self.assertRaisesRegex(ValueError, "Resolved issues still open: #10"):
                    module.main()


if __name__ == "__main__":
    unittest.main()
