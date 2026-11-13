# Feedback Ledger — Zero-Infra Mirror for Profile A Memory

> This file is the filesystem floor for **Profile A** feedback (see
> `development-rules.md` rule 12 and `MANIFESTO.md`): a process correction or
> confirmation tied to a documented incident, a repeated violation, or a
> standing decision — cross-project by nature, not tied to one repo.
>
> It exists so this specific class of memory survives even when no external
> memory backend is configured or reachable, in any runtime — a flat file
> has no MCP server to go down. The dual-write mandate below applies on
> every qualifying save, not just when no backend is available.
>
> **When to write here:** every time a `feedback`-type (or causally-justified
> `decision`/`architecture`-type) memory is saved to external memory and it
> qualifies as Profile A, mirror it here in the same action — dual-write, not
> instead-of.
>
> **Anonymize at write time:** reference actors, clients, and projects by
> role ("the client", "a customer project"), never by real name — assume
> the host repository may be public, because entries are published with it.
> An entry that would be unsafe to publish is not ready to be written.
>
> **Format:** `date | rule | why (incident/cause) | scope` — one line per
> entry, anonymized, e.g. `2026-10-08 | write always-on files compact from
> the first draft, not only when asked | verbosity was requested twice in
> one session without losing substance | global, any always-on file in any
> project`

## Log

<!-- auto-written by the agent; don't reorder or rewrite existing entries, only append -->

2026-11-13 | verify every guard on a fresh checkout before shipping it, not only in the working tree | a guard that asserts on documented paths was green in the working tree and red in a fresh checkout, because git cannot track an empty directory and three planned paths existed only as empty local directories | global, any repository whose guards assert against the tree

### Examples
2026-11-02 | move persona system to core, not ai-governance | persona is voice layer, general to all domains, not domain-specific | global, all harnesses
2026-11-02 | generalize development rules to core | rules 5,6,10,12,13,14,15 are cross-project | global, core rules
