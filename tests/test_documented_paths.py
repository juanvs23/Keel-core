"""Guard: every path the documentation names must resolve in the repository.

Contract: rule 4, "docs must not lie". The documentation is the only map a
reader has of this repository, so a path it names that does not exist is a
broken contract - the reader is sent to a file that is not there.

What counts as a path, and what does not:

- A backticked token with a slash, or a trailing slash, is a path.
- A backticked bare name is a path when it exists at the repository root or
  when it looks like a file name (a dot followed by an extension that starts
  with a letter). `LICENSE` and `uv.lock` are paths; `P1.1`, `engram` and
  `dev-governance-kit` are not.
- Commands, prose, identifiers, URLs, home paths, absolute paths and tokens
  written with a `<placeholder>` are not paths.
- A glob is checked by its directory prefix.

A path that does not resolve is allowed only when the line that names it
says so: the words the repository already uses to mark absence - planned,
reserved, empty, untracked, removed - or a negation right before the token.
Every such marking is explicit, on the line itself.

`docs/changelog.md` is out of scope: it records what used to be, and
rewriting history to satisfy a path checker is the lie this guard exists to
prevent.
"""

from __future__ import annotations

import re
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
DOC_ROOT = REPO_ROOT / "docs"

DOC_FILES = [
    REPO_ROOT / "README.md",
    REPO_ROOT / "AGENTS.md",
    REPO_ROOT / "CORE.md",
    REPO_ROOT / "CORE_RULES.md",
    REPO_ROOT / "installer" / "README.md",
    *sorted(path for path in DOC_ROOT.glob("*.md") if path.name != "changelog.md"),
]

BACKTICKED = re.compile(r"`([^`\n]+)`")
MARKERS = (
    "planned",
    "reserved",
    "empty",
    "untracked",
    "removed",
    "does not",
    "not yet",
)
NEGATION = re.compile(r"\b(no|not|without)\s+$", re.IGNORECASE)


def looks_like_a_file(token: str) -> bool:
    """A bare name that looks like a file name rather than an identifier."""
    if "." not in token:
        return False
    extension = token.rsplit(".", 1)[1]
    return bool(extension) and extension[0].isalpha()


def is_candidate(token: str) -> bool:
    """Whether a backticked token names a path in this repository."""
    if " " in token:
        return False
    if token.startswith(("~", "/", "http")) or "://" in token:
        return False
    if "<" in token or ">" in token:
        return False
    if "*" in token:
        prefix = token.split("*", 1)[0]
        return "/" in prefix
    if "/" in token:
        return True
    return looks_like_a_file(token) or (REPO_ROOT / token).exists()


def glob_directory(token: str) -> str:
    """The directory a glob is anchored in."""
    prefix = token.split("*", 1)[0]
    return prefix[: prefix.rfind("/") + 1]


def resolves(token: str) -> bool:
    """Whether the named path exists in the repository."""
    if "*" in token:
        return (REPO_ROOT / glob_directory(token)).is_dir()
    return (REPO_ROOT / token).exists()


def marked_as_absent(line: str, token_start: int) -> bool:
    """Whether the line that names the path says the path is not there."""
    before = line[:token_start]
    if NEGATION.search(before):
        return True
    lowered = line.lower()
    return any(marker in lowered for marker in MARKERS)


def missing_paths() -> list[tuple[str, int, str]]:
    """Every documented path that does not resolve and is not marked absent."""
    findings: list[tuple[str, int, str]] = []
    for path in DOC_FILES:
        for number, line in enumerate(path.read_text(encoding="utf-8").split("\n"), 1):
            for match in BACKTICKED.finditer(line):
                token = match.group(1)
                if not is_candidate(token):
                    continue
                if resolves(token):
                    continue
                if marked_as_absent(line, match.start()):
                    continue
                findings.append((str(path.relative_to(REPO_ROOT)), number, token))
    return findings


class DocumentedPathsTest(unittest.TestCase):
    """The paths the documentation names must resolve."""

    def test_the_guard_is_not_vacuous(self) -> None:
        """The guard must find candidates, or it checks nothing."""
        candidates = 0
        for path in DOC_FILES:
            for line in path.read_text(encoding="utf-8").split("\n"):
                candidates += sum(1 for token in BACKTICKED.findall(line) if is_candidate(token))
        self.assertGreater(
            candidates,
            20,
            "no path candidates were found: the guard would pass without "
            "checking anything.",
        )

    def test_every_documented_path_resolves(self) -> None:
        """A path the documentation names must exist, or say that it does not."""
        findings = missing_paths()
        self.assertEqual(
            findings,
            [],
            "documented paths that do not resolve and are not marked absent:\n"
            + "\n".join(f"  {where}:{line}: {token}" for where, line, token in findings),
        )


if __name__ == "__main__":
    unittest.main()
