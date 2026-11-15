"""Guard: every skill declares the external sources it cites.

Contract: rule 2, "check current sources before trusting memory", carries
this guard. The condensed core numbers it as rule 2; the imported upstream
rule set numbers the same rule as rule 5. A skill that cites an external
standard must say where that standard comes from, so the next reader can
check the current source instead of trusting the skill's memory.

Definitions:

- A skill is a directory under `skills/` that holds a `SKILL.md`.
- A skill body is every `*.md` file under that skill's directory, including
  the skill file and its templates.
- A declared source is a URL inside the `## Sources` section of that skill's
  `SKILL.md`. The section ends at the next level-2 heading or end of file.
- A URL is `http://` or `https://` followed by non-whitespace characters,
  excluding markdown link punctuation (`,`, `)`, `]`, `>` and backtick).

Scope: every skill body under `skills/`, including the sources section
itself. The guard reads local files only and never touches the network.
"""

from __future__ import annotations

import re
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SKILLS_DIR = REPO_ROOT / "skills"

URL = re.compile(r"https?://[^\s,)\]>`]+")
SOURCES_HEADING = re.compile(r"^##[ \t]+Sources[ \t]*$")
LEVEL_TWO_HEADING = re.compile(r"^##(?!#)[ \t]+.*$")


def skill_directories() -> list[Path]:
    """The skill directories under `skills/` that hold a `SKILL.md`."""
    if not SKILLS_DIR.is_dir():
        return []
    return sorted(path.parent for path in SKILLS_DIR.rglob("SKILL.md"))


def skill_body_files(skill_dir: Path) -> list[Path]:
    """Every markdown file in a skill's body."""
    return sorted(skill_dir.rglob("*.md"))


def sources_section(lines: list[str]) -> tuple[list[tuple[int, str]], set[int]]:
    """The URLs declared in a Sources section and the lines it occupies."""
    start = next(
        (index for index, line in enumerate(lines) if SOURCES_HEADING.fullmatch(line)),
        None,
    )
    if start is None:
        return [], set()

    declarations: list[tuple[int, str]] = []
    occupied = {start + 1}
    for index in range(start + 1, len(lines)):
        line = lines[index]
        if LEVEL_TWO_HEADING.match(line):
            break
        occupied.add(index + 1)
        declarations.extend(
            (index + 1, match.group(0)) for match in URL.finditer(line)
        )
    return declarations, occupied


def declared_sources(skill_dir: Path) -> list[tuple[int, str]]:
    """The source URLs declared by a skill."""
    lines = (skill_dir / "SKILL.md").read_text(encoding="utf-8").split("\n")
    declarations, _ = sources_section(lines)
    return declarations


def body_urls(
    skill_dir: Path, *, exclude_sources: bool = False
) -> list[tuple[Path, int, str]]:
    """Every URL in a skill body, optionally excluding its Sources section."""
    skill_file = skill_dir / "SKILL.md"
    source_lines: set[int] = set()
    if exclude_sources:
        _, source_lines = sources_section(
            skill_file.read_text(encoding="utf-8").split("\n")
        )

    findings: list[tuple[Path, int, str]] = []
    for path in skill_body_files(skill_dir):
        for number, line in enumerate(
            path.read_text(encoding="utf-8").split("\n"), 1
        ):
            if path == skill_file and number in source_lines:
                continue
            findings.extend(
                (path, number, match.group(0)) for match in URL.finditer(line)
            )
    return findings


def relative(path: Path) -> str:
    """A repository-relative path for failure messages."""
    return str(path.relative_to(REPO_ROOT))


class DeclaredSourcesTest(unittest.TestCase):
    """Every skill body must have declared sources of record."""

    def test_the_guard_is_not_vacuous(self) -> None:
        """The guard must find skills, URLs and declared sources."""
        skills = skill_directories()
        self.assertTrue(
            skills,
            "no skill exists under `skills/`: the guard would check nothing.",
        )

        urls = [url for skill in skills for _, _, url in body_urls(skill)]
        self.assertTrue(
            urls,
            "no URL exists in a skill body: the guard would never prove that "
            "a source is declared.",
        )

        declaring = [skill for skill in skills if declared_sources(skill)]
        self.assertTrue(
            declaring,
            "no skill declares a source: the guard would never prove that a "
            "declaration is required.",
        )

    def test_every_skill_declares_its_sources(self) -> None:
        """Every skill has a Sources section with at least one URL."""
        for skill in skill_directories():
            with self.subTest(skill=relative(skill)):
                self.assertTrue(
                    declared_sources(skill),
                    f"the skill `{relative(skill)}` must have a `## Sources` "
                    "section with at least one URL.",
                )

    def test_every_url_in_a_skill_body_is_declared(self) -> None:
        """Every URL in a skill body is declared in that skill's Sources."""
        for skill in skill_directories():
            declarations = {url for _, url in declared_sources(skill)}
            skill_file = skill / "SKILL.md"
            for path, number, url in body_urls(skill):
                with self.subTest(file=relative(path), line=number, url=url):
                    self.assertIn(
                        url,
                        declarations,
                        f"{relative(path)}:{number}: URL `{url}` is not declared "
                        f"in `{relative(skill_file)}` under `## Sources`.",
                    )

    def test_a_declared_source_is_used(self) -> None:
        """Every declared source is used outside the Sources section."""
        for skill in skill_directories():
            used = {
                url for _, _, url in body_urls(skill, exclude_sources=True)
            }
            skill_file = skill / "SKILL.md"
            seen: set[str] = set()
            for number, url in declared_sources(skill):
                if url in seen:
                    continue
                seen.add(url)
                with self.subTest(file=relative(skill_file), line=number, url=url):
                    self.assertIn(
                        url,
                        used,
                        f"{relative(skill_file)}:{number}: declared source "
                        f"`{url}` is not used outside its `## Sources` section.",
                    )


if __name__ == "__main__":
    unittest.main()
