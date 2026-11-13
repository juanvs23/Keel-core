# Changelog

## 2026-11-13 - Documentation honesty pass
- README.md: ecosystem marked unpublished (no git remote); downstream repos marked planned; domains marked implemented/planned; empty `agents/` and `tools/` marked reserved; `npm run setup` removed (no npm package, no `package.json`); installer described as a dependency check; "Current state" section added; downstream licenses marked undecided
- AGENTS.md: three contentless domains moved to "Planned"; delegation roles marked as planned with `agents/` empty; harness paths marked as installer targets
- CORE.md: always-on set given its measured size; levels and domains given real states; the frontmatter gap in `skills/ai-governance/SKILL.md` stated; integration no longer claims submodule or npm consumption; `persona/` declared a global component
- CORE_RULES.md: Development Gate rewritten against the real upstream mapping (condensed 1, 5, 6, 9, 10, 12-16; omitted 2, 3, 4, 7, 8, 11); dead `skills/best-practices-development/*` reference removed; Profile A dual-write cross-reference to `live/FEEDBACK-LEDGER.md` added to rule 6
- installer/README.md: "installs missing components via package managers" removed; explicit list of what the script does and does not do added
- docs/context.md: implementation status table added; upstream owner, downstream consumer, guard, work unit and planned added to the vocabulary; ten repository deviations recorded as Known Issues
- docs/roadmap.md: replaced with an itemized per-step plan (Phases 0-4) with acceptance criteria, file lists and dependencies; the domain and path guards (P1.6, P1.8) were corrected to tolerate planned-but-absent paths, which a fresh clone does not contain
- docs/changelog.md: this entry
- Deferred to the roadmap, recorded not forgotten: the missing frontmatter in `skills/ai-governance/SKILL.md` (`P1.1`) and the duplicated rules file (`P1.3`)

## 2026-11-02 - Initialization
- Created Keel-core repository
- Bootstrap AGENTS.md, README.md, .gitignore, LICENSE Apache 2.0
- Docs: context, roadmap, changelog
- Initial structure for 4 domains
- Ecosystem: Keel-core → xms-keel (stable) / coltman-keel (modern)

## 2026-11-02 - Documentation English
- Translated all documentation and artifacts to English
