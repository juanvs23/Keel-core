"""Guard: the canonical test command has one owner, and every reference uses it.

Contract: the guard suite is run with one command, and that command is
written in exactly one place - `tools/run-guards.sh`. The documentation
points at the script, the CI runs the script, and the script owns the
command. A rule that has to be repeated in three places has no owner, and an
owner is what keeps the documentation, the CI and the developer from
drifting apart.

This guard exists because the command was stated in three documents and the
CI would have been a fourth copy (roadmap step P1.10). With four copies,
one of them is eventually wrong, and the wrong one is the one the CI runs.

Two places are out of scope, for different reasons:

- `tests/`, because a measurement has to name the value it measures;
- `docs/changelog.md`, because it records what used to be, and rewriting
  history to satisfy a checker is the lie this guard exists to prevent.
"""

from __future__ import annotations

import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SCRIPT = REPO_ROOT / "tools" / "run-guards.sh"
WORKFLOWS = REPO_ROOT / ".github" / "workflows"

CANONICAL_COMMAND = "uv run python -m unittest discover -s tests -v"
SCRIPT_REFERENCE = "tools/run-guards.sh"

# The documents that tell a reader how to run the suite.
RUN_INSTRUCTIONS = [
    "AGENTS.md",
    "README.md",
    "docs/context.md",
]


def contract_files() -> list[str]:
    """The files that state the current contract of the repository."""
    files = [
        "AGENTS.md",
        "CORE.md",
        "CORE_RULES.md",
        "README.md",
        "installer/README.md",
    ]
    files.extend(
        f"docs/{path.name}"
        for path in sorted((REPO_ROOT / "docs").glob("*.md"))
        if path.name != "changelog.md"
    )
    files.extend(
        f".github/workflows/{path.name}"
        for path in sorted(WORKFLOWS.glob("*.yml"))
    )
    return files


def read(relative: str) -> str:
    """The text of a repository file."""
    return (REPO_ROOT / relative).read_text(encoding="utf-8")


class CanonicalCommandTest(unittest.TestCase):
    """One command, one owner, and every reference pointing at it."""

    def test_the_owner_exists_and_is_runnable(self) -> None:
        """The script that owns the command is there and can be run."""
        self.assertTrue(
            SCRIPT.is_file(),
            f"{SCRIPT_REFERENCE} is missing: without it there is no owner for "
            "the canonical command.",
        )
        self.assertTrue(
            SCRIPT.stat().st_mode & 0o111,
            f"{SCRIPT_REFERENCE} is not executable.",
        )

    def test_the_owner_carries_the_command_once(self) -> None:
        """The command is written once, in the owner."""
        occurrences = read(SCRIPT_REFERENCE).count(CANONICAL_COMMAND)
        self.assertEqual(
            occurrences,
            1,
            f"{SCRIPT_REFERENCE} must carry the canonical command exactly "
            f"once, found {occurrences}.",
        )

    def test_no_contract_file_repeats_the_command(self) -> None:
        """A document that repeats the command is a second owner."""
        offenders = []
        for relative in contract_files():
            if relative == SCRIPT_REFERENCE:
                continue
            if CANONICAL_COMMAND in read(relative):
                offenders.append(relative)
        self.assertEqual(
            offenders,
            [],
            "the canonical command is written outside its owner: "
            f"{offenders}. Point them at `{SCRIPT_REFERENCE}` instead.",
        )

    def test_the_run_instructions_name_the_owner(self) -> None:
        """The documents that say how to run the suite point at the script."""
        for relative in RUN_INSTRUCTIONS:
            self.assertIn(
                SCRIPT_REFERENCE,
                read(relative),
                f"{relative} does not tell the reader how to run the suite: "
                f"it must name `{SCRIPT_REFERENCE}`.",
            )

    def test_the_ci_runs_the_owner(self) -> None:
        """The CI runs the script, not a copy of the command."""
        workflows = sorted(WORKFLOWS.glob("*.yml"))
        self.assertTrue(
            workflows,
            "no workflow exists under .github/workflows/: the suite only "
            "runs when somebody remembers to run it.",
        )
        runners = []
        for workflow in workflows:
            text = workflow.read_text(encoding="utf-8")
            if "run-guards.sh" in text:
                runners.append(workflow.name)
        self.assertTrue(
            runners,
            "no workflow runs the guard suite: "
            f"{[path.name for path in workflows]} do not run "
            f"`{SCRIPT_REFERENCE}`.",
        )
        for name in runners:
            text = (WORKFLOWS / name).read_text(encoding="utf-8")
            self.assertNotIn(
                CANONICAL_COMMAND,
                text,
                f".github/workflows/{name} repeats the canonical command "
                "instead of running the script that owns it.",
            )

    def test_the_guard_is_not_vacuous(self) -> None:
        """The contract files and the owner must both be there."""
        self.assertGreaterEqual(
            len(contract_files()),
            8,
            "the set of contract files collapsed: the guard would check "
            "almost nothing.",
        )
        self.assertIn(
            SCRIPT_REFERENCE,
            read("AGENTS.md"),
            "the always-on set does not name the owner: a session that only "
            "reads AGENTS.md would not know how to run the suite.",
        )


if __name__ == "__main__":
    unittest.main()
