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

    def test_heading_boundaries_and_fenced_comments_are_preserved(self):
        details = "- A with `<!-- literal inline -->`\n```html\n<!-- literal -->\n``` trailing text\n## still inside code\n```\n- B"
        for boundary in ("# Testing", "  ## Testing", "### Child\n- C\n# Testing"):
            expected = details + ("\n### Child\n- C" if boundary.startswith("###") else "")
            body = "## Changes Made\n" + details + "\n" + boundary + "\nreview-only text"
            with self.subTest(boundary=boundary):
                self.assertEqual(module.changes(body, required=True), expected)

    def test_multiline_inline_code_preserves_literal_comment(self):
        details = "- Use `literal\n<!-- still literal -->\ntext` in configuration."
        self.assertEqual(module.changes("## Changes Made\n" + details + "\n## Testing\nignored", required=True), details)

    def test_setext_and_html_headings_end_section(self):
        for boundary in ("Testing\n=======", "Testing\n-------", "Testing with\ntwo lines\n-------", "<h2>Testing</h2>"):
            with self.subTest(boundary=boundary):
                body = "## Changes Made\n- Published\n" + boundary + "\nreview-only text"
                self.assertEqual(module.changes(body, required=True), "- Published")

    def test_fence_followed_by_horizontal_rule_is_not_a_setext_heading(self):
        details = "- Published\n```text\nexample\n```\n---\n- Still published"
        self.assertEqual(module.changes("## Changes Made\n" + details + "\n## Testing\nignored", required=True), details)

    def test_ordered_list_followed_by_horizontal_rule_is_preserved(self):
        for marker in ("2.", "2)"):
            details = f"- Published\n1. First change\n{marker} Second change\n---\n- Final change"
            with self.subTest(marker=marker):
                self.assertEqual(module.changes("## Changes Made\n" + details + "\n## Testing\nignored", required=True), details)

    def test_wrapped_list_and_indented_code_before_rule_are_preserved(self):
        for block in ("1. First change\n   continued", "- First change\n  continued", "    indented code", "\tindented code", "  \tindented code"):
            details = "- Published\n" + block + "\n---\n- Final change"
            with self.subTest(block=block):
                self.assertEqual(module.changes("## Changes Made\n" + details + "\n## Testing\nignored", required=True), details)

    def test_indented_code_preserves_comments_and_leading_whitespace(self):
        details = "    <!-- literal\n- Final change"
        self.assertEqual(module.changes("## Changes Made\n\n" + details + "\n## Testing\nignored", required=True), details)
        details = "- Published\n\n\tcode\n---\n- Final change"
        self.assertEqual(module.changes("## Changes Made\n" + details + "\n## Testing\nignored", required=True), details)

    def test_unicode_only_content_is_valid(self):
        self.assertEqual(module.changes("## Changes Made\n- 修復\n", required=True), "- 修復")
        self.assertEqual(module.section("## Product changes\n## Summary\n修復\n", "Summary", required=True, after_product=True), "修復")

    def test_product_summary_uses_same_boundaries_and_allows_none(self):
        for boundary in ("# Testing", "  ## Testing", "Testing\n-------", "<h2>Testing</h2>"):
            body = "## Product changes\n## Summary\nVisible\n\n" + boundary + "\nreview-only text"
            with self.subTest(boundary=boundary):
                self.assertEqual(module.section(body, "Summary", required=True, after_product=True), "Visible")
        self.assertEqual(module.section("## Product changes\n## Summary\nNone.\n", "Summary", required=True, after_product=True), "None.")
        with self.assertRaises(ValueError):
            module.section("## Summary\nVisible", "Summary", required=True, after_product=True)


if __name__ == "__main__":
    unittest.main()
