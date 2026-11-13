"""Guard: every skill file under `skills/` carries valid Agent Skills frontmatter.

Contract: the Agent Skills open standard (https://agentskills.io/specification.md),
which Claude Code, OpenCode, Codex and Pi all implement.

Required fields are `name` and `description`. `name` must use only lowercase
letters, digits and single hyphens, must not exceed 64 characters, and must
match the parent directory name. `description` must be non-empty, must not
exceed 1024 characters, and must state when the skill applies. The optional
fields are `license`, `compatibility`, `metadata` and `allowed-tools`.

This guard exists because the only skill in this repository shipped without
frontmatter, so no loader could discover it (roadmap step P1.1). A skill with
no frontmatter is not a degraded skill: it is an invisible one.
"""

from __future__ import annotations

import re
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SKILLS_DIR = REPO_ROOT / "skills"

NAME_PATTERN = re.compile(r"^[a-z0-9]+(?:-[a-z0-9]+)*$")
MAX_NAME_LENGTH = 64
MAX_DESCRIPTION_LENGTH = 1024
MAX_COMPATIBILITY_LENGTH = 500

try:
    import yaml
except ImportError:  # pragma: no cover - reported as a test failure, not a skip
    yaml = None


def skill_files() -> list[Path]:
    """Every SKILL.md under `skills/`, in a stable order."""
    if not SKILLS_DIR.is_dir():
        return []
    return sorted(SKILLS_DIR.rglob("SKILL.md"))


def parse_frontmatter(path: Path) -> tuple[object | None, str]:
    """Return the parsed frontmatter mapping and the body of a SKILL.md.

    The opening `---` must be the first line of the file, and the frontmatter
    ends at the next `---` line. Anything else means there is no frontmatter.
    """
    lines = path.read_text(encoding="utf-8").splitlines()
    if not lines or lines[0].strip() != "---":
        return None, "\n".join(lines)
    for index in range(1, len(lines)):
        if lines[index].strip() == "---":
            raw = "\n".join(lines[1:index])
            body = "\n".join(lines[index + 1 :])
            return yaml.safe_load(raw), body
    return None, "\n".join(lines)


class SkillFrontmatterTest(unittest.TestCase):
    """The frontmatter contract for every skill in the repository."""

    def setUp(self) -> None:
        if yaml is None:
            self.fail(
                "PyYAML is required to validate skill frontmatter. "
                "Install it with: pip install pyyaml"
            )

    def test_the_guard_is_not_vacuous(self) -> None:
        """At least one skill must exist, or this guard would pass on an empty tree."""
        self.assertTrue(
            skill_files(),
            "No SKILL.md found under skills/: the frontmatter guard would pass "
            "without checking anything.",
        )

    def require_frontmatter(self, path: Path) -> dict:
        """Parse the frontmatter of a skill, failing the test when it is absent."""
        data, _ = parse_frontmatter(path)
        relative = path.relative_to(REPO_ROOT)
        if data is None:
            self.fail(
                f"{relative} has no frontmatter: the first line of the file must "
                "be `---`."
            )
        if not isinstance(data, dict):
            self.fail(f"{relative} frontmatter must be a YAML mapping.")
        return data

    def test_every_skill_has_frontmatter(self) -> None:
        """Each SKILL.md opens with a `---` delimited YAML mapping."""
        for path in skill_files():
            with self.subTest(skill=path.as_posix()):
                self.require_frontmatter(path)

    def test_name_is_valid_and_matches_the_directory(self) -> None:
        """`name` follows the naming rules and matches the parent directory."""
        for path in skill_files():
            with self.subTest(skill=path.as_posix()):
                data = self.require_frontmatter(path)
                name = data.get("name")
                self.assertIsInstance(
                    name, str, f"{path.relative_to(REPO_ROOT)} has no `name`."
                )
                self.assertLessEqual(
                    len(name),
                    MAX_NAME_LENGTH,
                    f"`name` of {path.relative_to(REPO_ROOT)} exceeds "
                    f"{MAX_NAME_LENGTH} characters.",
                )
                self.assertRegex(
                    name,
                    NAME_PATTERN,
                    f"`name` of {path.relative_to(REPO_ROOT)} must use only lowercase "
                    "letters, digits and single hyphens.",
                )
                self.assertEqual(
                    name,
                    path.parent.name,
                    f"`name` of {path.relative_to(REPO_ROOT)} must match its parent "
                    f"directory name `{path.parent.name}`.",
                )

    def test_description_states_what_and_when(self) -> None:
        """`description` is present, bounded, and says when the skill applies."""
        for path in skill_files():
            with self.subTest(skill=path.as_posix()):
                data = self.require_frontmatter(path)
                description = data.get("description")
                self.assertIsInstance(
                    description,
                    str,
                    f"{path.relative_to(REPO_ROOT)} has no `description`.",
                )
                self.assertTrue(
                    description.strip(),
                    f"`description` of {path.relative_to(REPO_ROOT)} is empty.",
                )
                self.assertLessEqual(
                    len(description),
                    MAX_DESCRIPTION_LENGTH,
                    f"`description` of {path.relative_to(REPO_ROOT)} exceeds "
                    f"{MAX_DESCRIPTION_LENGTH} characters.",
                )
                self.assertIn(
                    "when",
                    description.lower(),
                    f"`description` of {path.relative_to(REPO_ROOT)} must state when "
                    "the skill applies, not only what it does.",
                )

    def test_optional_fields_are_well_formed(self) -> None:
        """`license`, `compatibility`, `metadata` and `allowed-tools` respect the spec."""
        for path in skill_files():
            with self.subTest(skill=path.as_posix()):
                data = self.require_frontmatter(path)

                if "license" in data:
                    self.assertIsInstance(data["license"], str)

                if "compatibility" in data:
                    self.assertIsInstance(data["compatibility"], str)
                    self.assertLessEqual(
                        len(data["compatibility"]),
                        MAX_COMPATIBILITY_LENGTH,
                        f"`compatibility` of {path.relative_to(REPO_ROOT)} exceeds "
                        f"{MAX_COMPATIBILITY_LENGTH} characters.",
                    )

                if "metadata" in data:
                    metadata = data["metadata"]
                    self.assertIsInstance(
                        metadata,
                        dict,
                        f"`metadata` of {path.relative_to(REPO_ROOT)} must be a map.",
                    )
                    for key, value in metadata.items():
                        self.assertIsInstance(key, str)
                        self.assertIsInstance(
                            value,
                            str,
                            f"`metadata.{key}` of {path.relative_to(REPO_ROOT)} must be "
                            "a string value.",
                        )

                if "allowed-tools" in data:
                    self.assertIsInstance(data["allowed-tools"], str)


if __name__ == "__main__":
    unittest.main()
