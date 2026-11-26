"""Guard: a document never affirms the same fact as both working and broken.

Contract: a repository document is written so a reader can act on it. If the
same claim - a list of guards, a component, a capability - appears once under a
heading that says it works and once under a heading that says it does not, the
document asserts both at the same time and the reader cannot tell which is
true. One of the two is eventually wrong, and the wrong one is the one acted on.

This guard exists because `README.md` carried exactly that defect (roadmap step
`P4.7`): the seven guards of the suite were listed under "Works today" and
listed again, word for word, under "Does not work today". Every one of the seven
syntactic guards passed, because none of them reads meaning - they check paths,
frontmatter, domains, names, commands and hashes.

What this guard measures, stated exactly: the same substantial claim shared
between an affirmative section and a negative section of one file. It does not
decide truth in general - no mechanical check can. It measures the signature of
this defect class, not the whole class, and that limit is declared here rather
than implied.

Out of scope, for different reasons:

- `docs/changelog.md`, because it records what used to be, and history repeating
  itself is the point of a changelog;
- `tests/`, because a measurement has to name the value it measures.
"""

from __future__ import annotations

import re
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent

SCOPE = [
    "AGENTS.md",
    "CORE.md",
    "CORE_RULES.md",
    "README.md",
    "installer/README.md",
]
SCOPE.extend(
    f"docs/{path.name}"
    for path in sorted((REPO_ROOT / "docs").glob("*.md"))
    if path.name != "changelog.md"
)

# A claim worth comparing: an enumeration of three or more items, or one long
# sentence. Below that length, a repeated phrase is vocabulary, not a claim.
CLAIM_MIN_LENGTH = 60
CLAIM_MIN_ITEMS = 3

# The words that make a heading affirmative or negative about what it describes.
AFFIRMATIVE = ("works today", "implemented", "shipped", "done")
NEGATIVE = (
    "does not work",
    "not work",
    "not implemented",
    "planned",
    "absent",
    "missing",
    "does not exist",
)


def read(relative: str) -> str:
    """The text of a repository file."""
    return (REPO_ROOT / relative).read_text(encoding="utf-8")


def sections(text: str) -> list[tuple[str, str]]:
    """Split a document into (heading, body) pairs.

    Two kinds of delimiter, because the repository uses both: a Markdown
    heading, and a short plain line ending in a colon. The second matters more
    than it looks - `README.md` puts "Works today:" and "Does not work today:"
    as plain colon lines inside one `## Current state` heading, so a splitter
    that only knows Markdown headings sees a single neutral section and the
    defect is invisible. This guard was built that way first, passed its own
    fixture, and failed against the real defect.
    """
    found: list[tuple[str, str]] = []
    delimiter = re.compile(r"^(?:#{1,6}\s+.+|[^|>`\-\s][^:]{0,58}:)\s*$", re.M)
    matches = list(delimiter.finditer(text))
    for index, match in enumerate(matches):
        start = match.end()
        end = matches[index + 1].start() if index + 1 < len(matches) else len(text)
        heading = match.group(0).lstrip("#").strip().strip("*").rstrip(":").strip()
        found.append((heading, text[start:end]))
    return found


def claims_of(body: str) -> list[frozenset[str]]:
    """The substantial claims one section makes, as sets of their items.

    A claim is compared by its items and not by its wording on purpose: the
    defect this guard hunts appears twice under different redactions - "three
    guards: the schema guard, the path guard and the frontmatter guard" and
    "guard coverage: three guards, namely the schema guard, the path guard and
    the frontmatter guard" are one fact said twice, not two facts.
    """
    found: list[frozenset[str]] = []
    for line in body.splitlines():
        candidate = line.strip().strip("`*").strip()
        if len(candidate) < CLAIM_MIN_LENGTH:
            continue
        items = _items(candidate)
        if len(items) >= CLAIM_MIN_ITEMS:
            found.append(frozenset(items))
    return found


FILLER = ("namely ", "that is ", "the ", "a ", "an ", "and ", "or ")


def _items(text: str) -> set[str]:
    """The enumerable items of one line, normalised for comparison.

    Split on commas, colons, semicolons and conjunctions, then strip the filler
    words that carry no identity. Only compound items count: a bare word such as
    "python" is vocabulary, while "the skill frontmatter contract" is a named
    thing, and comparing vocabulary is how a guard starts failing for the wrong
    reason.
    """
    found: set[str] = set()
    for part in re.split(r"[,:;]|\band\b|\bor\b", text):
        item = _normalise(part).strip(" -:;.()")
        for word in FILLER:
            if item.startswith(word):
                item = item[len(word) :].strip()
        if len(item.split()) >= 2:
            found.add(item)
    return found


def _normalise(text: str) -> str:
    """Collapse whitespace and case, so formatting alone is not a difference."""
    return re.sub(r"\s+", " ", text).strip().lower()


def _polarity(heading: str) -> str:
    """Whether a heading affirms or denies what its section describes."""
    lowered = heading.lower()
    for word in NEGATIVE:
        if word in lowered:
            return "negative"
    for word in AFFIRMATIVE:
        if word in lowered:
            return "affirmative"
    return "neutral"


def contradictions_in(text: str) -> list[list[str]]:
    """Every claim this document both affirms and denies.

    Two claims are the same fact when they share at least `CLAIM_MIN_ITEMS`
    items, whatever words separate them.
    """
    found: list[list[str]] = []
    affirming: list[frozenset[str]] = []
    denying: list[frozenset[str]] = []
    for heading, body in sections(text):
        polarity = _polarity(heading)
        claims = claims_of(body)
        if polarity == "affirmative":
            affirming.extend(claims)
        elif polarity == "negative":
            denying.extend(claims)
    for affirmed in affirming:
        for denied in denying:
            shared = affirmed & denied
            if len(shared) >= CLAIM_MIN_ITEMS:
                found.append(sorted(shared))
    return found


class SemanticContradictionTest(unittest.TestCase):
    """A document affirms a fact, or it denies it. Never both."""

    def test_no_claim_is_both_affirmed_and_denied(self) -> None:
        """No in-scope file asserts one fact as working and as broken."""
        for relative in SCOPE:
            with self.subTest(file=relative):
                found = contradictions_in(read(relative))
                self.assertEqual(
                    found,
                    [],
                    f"{relative} both affirms and denies the same items: "
                    f"{found}. State which one is true and delete the other, "
                    "or mark the section's state so a reader can tell them "
                    "apart.",
                )

    def test_the_guard_is_not_vacuous(self) -> None:
        """The guard fails on the defect it was written for.

        The original `README.md` defect, rebuilt in a temporary file: one list of
        three items, affirmed under a working heading and denied under a
        not-working one. A guard that cannot see its own defect measures
        nothing.
        """
        defect = (
            "# Project\n\n"
            "## Works today\n\n"
            "- Three guards: the schema guard, the path guard and the "
            "frontmatter guard.\n\n"
            "## Does not work today\n\n"
            "- Guard coverage: three guards, namely the schema guard, the path "
            "guard and the frontmatter guard.\n"
        )
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "README.md"
            path.write_text(defect, encoding="utf-8")

            found = contradictions_in(path.read_text(encoding="utf-8"))

        self.assertTrue(
            found,
            "The guard did not detect a claim affirmed as working and denied as "
            "not working in the same file. It is vacuous and measures nothing.",
        )