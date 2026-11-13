"""Guard: the governance rule set has one source of truth and is pinned.

Contract: the rule set is owned upstream by `dev-governance-kit` and imported
here as a single copy. The import is pinned by the sha256 of the content that
was taken, so a local edit is detectable and a re-import is visible in the
diff. The upstream path is never stored in this repository: it belongs to the
owner of the rules and is passed to `tools/sync-governance-rules.sh`.

This guard exists because the rule set used to live in this repository three
times, byte-identical, with no sync mechanism: one rule with no owner
(roadmap steps P1.2, P1.3 and P1.9).
"""

from __future__ import annotations

import hashlib
import re
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SKILLS_DIR = REPO_ROOT / "skills"
SKILL_DIR = REPO_ROOT / "skills" / "ai-governance"
RULE_SET = SKILL_DIR / "development-rules.md"
PIN_FILE = SKILL_DIR / "development-rules.sha256"
EXPECTED_RULE_COUNT = 16
RULE_HEADING = re.compile(r"^(\d+)\. \*\*", re.MULTILINE)


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


class RuleSetIntegrityTest(unittest.TestCase):
    """One source of truth, pinned, and never duplicated."""

    def test_the_pin_file_exists_and_names_the_rule_set(self) -> None:
        """The pin records the hash of the rule set and points at it."""
        self.assertTrue(
            PIN_FILE.is_file(),
            f"{PIN_FILE.relative_to(REPO_ROOT)} is missing: without it the "
            "import is not pinned and local drift is silent.",
        )
        recorded_hash, _, recorded_path = (
            PIN_FILE.read_text(encoding="utf-8").strip().partition("  ")
        )
        self.assertRegex(recorded_hash, r"^[0-9a-f]{64}$")
        self.assertEqual(
            recorded_path.strip(),
            str(RULE_SET.relative_to(REPO_ROOT)),
            "the pin must name the rule set it pins.",
        )

    def test_the_rule_set_matches_its_pin(self) -> None:
        """The rule set is byte-for-byte the copy that was imported."""
        self.assertTrue(
            PIN_FILE.is_file(),
            f"{PIN_FILE.relative_to(REPO_ROOT)} is missing: there is nothing to "
            "compare the rule set against.",
        )
        recorded_hash = PIN_FILE.read_text(encoding="utf-8").strip().split("  ")[0]
        actual_hash = sha256(RULE_SET)
        self.assertEqual(
            actual_hash,
            recorded_hash,
            "the rule set drifted from the pinned import. If the change is "
            "intended, re-import it with tools/sync-governance-rules.sh and "
            "commit the updated pin.",
        )

    def test_no_other_file_duplicates_the_rule_set(self) -> None:
        """A second copy of the rule set is one rule with no owner."""
        rule_set_hash = sha256(RULE_SET)
        duplicates = [
            path.relative_to(REPO_ROOT)
            for path in sorted(SKILLS_DIR.rglob("*"))
            if path.is_file() and path != RULE_SET and sha256(path) == rule_set_hash
        ]
        self.assertEqual(
            duplicates,
            [],
            f"byte-identical copies of the rule set exist: {duplicates}",
        )

    def test_the_rule_set_keeps_its_shape(self) -> None:
        """The imported set still carries the sixteen numbered rules."""
        headings = RULE_HEADING.findall(RULE_SET.read_text(encoding="utf-8"))
        self.assertEqual(
            len(headings),
            EXPECTED_RULE_COUNT,
            f"the rule set carries {len(headings)} numbered rules, "
            f"expected {EXPECTED_RULE_COUNT}",
        )
        self.assertEqual(
            [int(number) for number in headings],
            list(range(1, EXPECTED_RULE_COUNT + 1)),
            "the rule numbers must be 1 to 16, in order and without gaps.",
        )


if __name__ == "__main__":
    unittest.main()
