import importlib.util
import unittest
from pathlib import Path

path = Path(__file__).resolve().parents[2] / ".github/scripts/promotion-changes.py"
spec = importlib.util.spec_from_file_location("promotion_changes", path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class PromotionChangesTests(unittest.TestCase):
    def test_preserves_complete_markdown_and_wrapped_text(self):
        details = "- First change with `code`\n  and continuation.\n- Second [change](https://example.com).\n\n```text\n## Not a heading\ncontent\n```"
        self.assertEqual(module.changes("## Changes Made\n" + details + "\n## Testing\nignored", required=True), details)

    def test_requires_real_section_and_rejects_placeholders(self):
        for body in ("", "## Changes Made\n<!-- placeholder -->\n-\n", "## Changes Made\n- None.\n", "```\n## Changes Made\nnot a section\n```", "## Changes Made\n```\nunclosed"):
            with self.subTest(body=body), self.assertRaises(ValueError):
                module.changes(body, required=True)
        self.assertEqual(module.changes("## Summary\nLegacy PR"), "")

    def test_duplicate_sections_fail(self):
        with self.assertRaisesRegex(ValueError, "exactly one"):
            module.changes("## Changes Made\n- A\n## Other\ntext\n## Changes Made\n- B", required=True)


if __name__ == "__main__":
    unittest.main()
