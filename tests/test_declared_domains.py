"""Guard: the declared domains and the tree agree.

Contract: `AGENTS.md` owns the domain list - it says which domains exist
and which are planned. The tree says which directories hold files. The two
must agree in both directions:

- a domain declared `Implemented` exists and holds at least one file;
- a domain declared `Planned` may be absent - git cannot track an empty
  directory, so a fresh checkout does not have it - and when it is present
  it must hold no files, because content in a planned domain means the
  declaration is stale;
- every directory under `skills/` that holds files is declared.

This guard exists because three domains were declared without content and
nothing checked the declaration against the tree (roadmap step P1.6). Those
domains were real directories holding no files: declaring them `Planned` is
honest, declaring them `Implemented` would have been a lie, and a guard that
demanded the directory to exist would have failed on every fresh checkout -
a guard that fails on a clean clone is a guard that gets disabled.

What counts as content: tracked files plus untracked files that are not
ignored. Ignored files - caches, local environments - are not content of a
domain. Without git metadata the filesystem is the only source of truth.
"""

from __future__ import annotations

import re
import subprocess
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SKILLS_DIR = REPO_ROOT / "skills"
AGENTS_FILE = REPO_ROOT / "AGENTS.md"

DOMAINS_HEADING = "## Domains"
DOMAIN_PATH = re.compile(r"^skills/[a-z0-9]+(?:-[a-z0-9]+)*/$")
STATE_HEADING = re.compile(r"^(Implemented|Planned)\b", re.IGNORECASE)
BACKTICKED = re.compile(r"`([^`\n]+)`")
STATES = ("implemented", "planned")


def domain_section(lines: list[str]) -> list[str]:
    """The lines of the `## Domains` section of `AGENTS.md`."""
    start = None
    for index, line in enumerate(lines):
        if line.strip() == DOMAINS_HEADING:
            start = index
            break
    if start is None:
        return []
    section: list[str] = []
    for line in lines[start + 1 :]:
        if line.startswith("## "):
            break
        section.append(line)
    return section


def declared_domains() -> list[tuple[str, str]]:
    """Every domain declared in `AGENTS.md`, with the state it declares."""
    lines = AGENTS_FILE.read_text(encoding="utf-8").split("\n")
    state = ""
    declared: list[tuple[str, str]] = []
    for line in domain_section(lines):
        heading = STATE_HEADING.match(line.strip())
        if heading:
            state = heading.group(1).lower()
            continue
        for token in BACKTICKED.findall(line):
            if token.startswith("skills/"):
                declared.append((state, token))
    return declared


def files_under(domain: str) -> list[str]:
    """The files a domain holds, as a checkout would carry them."""
    if (REPO_ROOT / ".git").exists():
        listed: list[str] = []
        for extra in ([], ["--others", "--exclude-standard"]):
            result = subprocess.run(
                ["git", "-C", str(REPO_ROOT), "ls-files", *extra, "--", domain],
                capture_output=True,
                text=True,
                check=True,
            )
            listed.extend(line for line in result.stdout.splitlines() if line)
        return sorted(set(listed))

    root = REPO_ROOT / domain
    if not root.is_dir():
        return []
    return sorted(
        path.relative_to(REPO_ROOT).as_posix()
        for path in root.rglob("*")
        if path.is_file() and "__pycache__" not in path.parts
    )


def domain_directories() -> list[str]:
    """Every domain directory in the tree, whether or not it holds files."""
    if not SKILLS_DIR.is_dir():
        return []
    return sorted(f"skills/{path.name}/" for path in SKILLS_DIR.iterdir() if path.is_dir())


class DeclaredDomainsTest(unittest.TestCase):
    """The declared domains and the tree must agree."""

    def test_the_guard_is_not_vacuous(self) -> None:
        """The declaration and the tree must both carry something."""
        declared = declared_domains()
        self.assertGreaterEqual(
            len(declared),
            4,
            "AGENTS.md declares fewer than four domains: the guard would "
            "check almost nothing.",
        )
        states = {state for state, _ in declared}
        self.assertIn("implemented", states, "no domain is declared as implemented")
        self.assertIn("planned", states, "no domain is declared as planned")
        holding = [path for path in domain_directories() if files_under(path)]
        self.assertTrue(
            holding,
            "no domain directory holds files: the guard would pass on an "
            "empty tree.",
        )

    def test_every_declared_domain_carries_a_state(self) -> None:
        """A domain is declared with a state, not merely listed."""
        for state, path in declared_domains():
            self.assertIn(
                state,
                STATES,
                f"AGENTS.md lists `{path}` without an `Implemented:` or "
                "`Planned:` state: a listed domain is not a declared one.",
            )

    def test_declared_domains_are_well_formed(self) -> None:
        """A declared domain is a `skills/<name>/` path."""
        for state, path in declared_domains():
            self.assertRegex(
                path,
                DOMAIN_PATH,
                f"AGENTS.md declares `{path}`, which is not a domain path.",
            )

    def test_an_implemented_domain_holds_content(self) -> None:
        """A domain declared implemented exists and holds at least one file."""
        for state, path in declared_domains():
            if state != "implemented":
                continue
            self.assertTrue(
                (REPO_ROOT / path).is_dir(),
                f"AGENTS.md declares `{path}` as implemented, but the "
                "directory does not exist.",
            )
            self.assertTrue(
                files_under(path),
                f"AGENTS.md declares `{path}` as implemented, but it holds no "
                "files. Either the domain has content or the state is wrong.",
            )

    def test_a_planned_domain_holds_no_content(self) -> None:
        """A domain declared planned may be absent, but never holds content."""
        for state, path in declared_domains():
            if state != "planned":
                continue
            self.assertFalse(
                files_under(path),
                f"AGENTS.md declares `{path}` as planned, but it holds files. "
                "The declaration is stale: a domain with content is "
                "implemented, and the state must say so.",
            )

    def test_every_domain_with_content_is_declared(self) -> None:
        """A directory holding content is a domain, so it must be declared."""
        declared_paths = {path for _, path in declared_domains()}
        for directory in domain_directories():
            if not files_under(directory):
                continue
            self.assertIn(
                directory,
                declared_paths,
                f"`{directory}` holds files but AGENTS.md does not declare it. "
                "A domain that exists in the tree and not in the declaration "
                "is a domain nobody owns.",
            )


if __name__ == "__main__":
    unittest.main()
