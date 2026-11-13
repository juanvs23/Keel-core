"""Guard: every skill the roadmap names is on disk, or marked `Planned`.

Contract: the roadmap carries the skill inventory of the core - a table with
a `Skill` column - and it is checked against the tree in both directions:

- a skill the inventory marks `Implemented` exists on disk;
- a skill it marks `Planned` does not have to exist yet;
- every skill that exists on disk is in the inventory;
- a skill named in the prose of a roadmap row exists on disk, unless that
  row marks it `Planned`.

A skill's identity is its directory name: the frontmatter guard already
asserts that `name` matches the parent directory, so this guard does not
re-implement YAML parsing. It reads two shapes of declaration, because the
roadmap uses both: the inventory table, and the prose of a row, where a
run of names follows the word "skills".

This guard exists because the old roadmap named twelve skills that never
existed, and nothing checked the names against the tree (roadmap step
P1.7). A name without a skill behind it is a promise written in a table.
"""

from __future__ import annotations

import re
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SKILLS_DIR = REPO_ROOT / "skills"
ROADMAP = REPO_ROOT / "docs" / "roadmap.md"

SKILL_NAME = re.compile(r"^[a-z0-9]+(?:-[a-z0-9]+)*$")
BACKTICKED = re.compile(r"`([^`\n]+)`")
PROSE_START = re.compile(r"\bskills?\b\s*`", re.IGNORECASE)
SEPARATOR = re.compile(r"\s*(?:,|;)\s*|\s+and\s+")


def roadmap_lines() -> list[str]:
    """The lines of the roadmap."""
    return ROADMAP.read_text(encoding="utf-8").split("\n")


def table_cells(line: str) -> list[str] | None:
    """The cells of a markdown table row, or None when the line is not a row."""
    stripped = line.strip()
    if not stripped.startswith("|"):
        return None
    return [cell.strip() for cell in stripped.strip("|").split("|")]


def is_separator(cells: list[str]) -> bool:
    """Whether the cells are the dashes under a table header."""
    return bool(cells) and all(cell and set(cell) <= set("-: ") for cell in cells)


def tables(lines: list[str]) -> list[list[tuple[int, list[str]]]]:
    """Every markdown table in the document, as a list of (line number, cells)."""
    blocks: list[list[tuple[int, list[str]]]] = []
    current: list[tuple[int, list[str]]] = []
    for number, line in enumerate(lines, 1):
        cells = table_cells(line)
        if cells is None:
            if current:
                blocks.append(current)
                current = []
            continue
        current.append((number, cells))
    if current:
        blocks.append(current)
    return blocks


def row_states(lines: list[str]) -> dict[int, str]:
    """The `State` cell of every table row that belongs to a table with one."""
    states: dict[int, str] = {}
    for block in tables(lines):
        header = block[0][1]
        if "State" not in header:
            continue
        column = header.index("State")
        for number, cells in block[1:]:
            if is_separator(cells) or len(cells) <= column:
                continue
            states[number] = cells[column]
    return states


def inventory(lines: list[str]) -> list[tuple[int, str, str]]:
    """Every skill declared in the inventory: line number, name, state."""
    declared: list[tuple[int, str, str]] = []
    for block in tables(lines):
        header = block[0][1]
        if "Skill" not in header:
            continue
        skill_column = header.index("Skill")
        state_column = header.index("State") if "State" in header else None
        for number, cells in block[1:]:
            if is_separator(cells) or len(cells) <= skill_column:
                continue
            name = cells[skill_column].strip("`")
            state = ""
            if state_column is not None and len(cells) > state_column:
                state = cells[state_column]
            declared.append((number, name, state))
    return declared


def prose_skills(lines: list[str]) -> list[tuple[int, str, str]]:
    """Every skill named in prose: line number, name, state of that row."""
    states = row_states(lines)
    named: list[tuple[int, str, str]] = []
    for number, line in enumerate(lines, 1):
        start = PROSE_START.search(line)
        if not start:
            continue
        position = start.end() - 1
        tokens: list[str] = []
        while True:
            token = BACKTICKED.match(line, position)
            if not token:
                break
            tokens.append(token.group(1))
            position = token.end()
            separator = SEPARATOR.match(line, position)
            if not separator:
                break
            following = BACKTICKED.match(line, separator.end())
            if not following:
                break
            position = separator.end()
        for token in tokens:
            if SKILL_NAME.match(token):
                named.append((number, token, states.get(number, "")))
        break
    return named


def existing_skills() -> set[str]:
    """The skills on disk, by directory name."""
    if not SKILLS_DIR.is_dir():
        return set()
    return {path.parent.name for path in SKILLS_DIR.rglob("SKILL.md")}


class NamedSkillsTest(unittest.TestCase):
    """The skills the roadmap names and the skills on disk must agree."""

    def test_the_guard_is_not_vacuous(self) -> None:
        """The inventory must exercise both branches: planned and existing."""
        lines = roadmap_lines()
        declared = inventory(lines)
        self.assertTrue(
            declared,
            "the roadmap declares no skills: the guard would check nothing.",
        )
        on_disk = existing_skills()
        self.assertTrue(
            on_disk,
            "no skill exists on disk: the guard would never prove that a "
            "declared skill is there.",
        )
        existing = [name for _, name, _ in declared if name in on_disk]
        self.assertTrue(
            existing,
            "the inventory names no skill that exists on disk: the branch that "
            "requires a skill to exist is never exercised.",
        )
        planned = [name for _, name, state in declared if state.lower() == "planned"]
        self.assertTrue(
            planned,
            "the inventory names no planned skill: the branch that allows a "
            "missing skill is never exercised.",
        )

    def test_a_declared_skill_is_planned_or_exists(self) -> None:
        """A declared skill exists on disk, unless it is marked `Planned`."""
        on_disk = existing_skills()
        for number, name, state in inventory(roadmap_lines()):
            if state.lower() == "planned":
                continue
            self.assertIn(
                name,
                on_disk,
                f"docs/roadmap.md:{number} declares the skill `{name}` as "
                f"{state or 'unmarked'}, and no skill of that name exists "
                "under `skills/`. Name it as planned, or build it.",
            )

    def test_every_existing_skill_is_declared(self) -> None:
        """A skill on disk is a skill the roadmap has to account for."""
        declared = {name for _, name, _ in inventory(roadmap_lines())}
        for name in sorted(existing_skills()):
            self.assertIn(
                name,
                declared,
                f"the skill `{name}` exists on disk but the roadmap inventory "
                "does not declare it. A skill nobody declared is a skill "
                "nobody owns.",
            )

    def test_a_skill_named_in_prose_exists_or_is_planned(self) -> None:
        """A skill named in the prose of a row exists, unless the row plans it."""
        on_disk = existing_skills()
        for number, name, state in prose_skills(roadmap_lines()):
            if state.lower() == "planned":
                continue
            self.assertIn(
                name,
                on_disk,
                f"docs/roadmap.md:{number} names the skill `{name}` and does "
                f"not mark it as planned, but no skill of that name exists "
                "under `skills/`.",
            )


if __name__ == "__main__":
    unittest.main()
