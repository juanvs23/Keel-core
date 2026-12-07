"""Guard: the installer honors its contract (installer/README.md).

Every test runs `installer/install.sh` inside a temporary HOME, with stub
harness CLIs on PATH. A stub records its arguments and writes the config file
the real CLI writes, in the shape the real CLI writes it (OpenCode 2 writes
`mcp.servers.<name>`, verified against opencode v2.4.4). An `engram` stub is on
PATH, so no test downloads anything: the suite never touches the network or
the developer's real configuration.

The rules are delivered by the dev-governance-kit installer. Here a stub `node`
plays the kit, reproducing its observable behaviour from its sources at the
pinned commit: the block format, the append rule, the native `@import` line and
the status lines Keel-core parses. One test runs the real kit instead, when
`KEEL_TEST_KIT_DIR` names a clone with its dependencies installed.

What this guard cannot see: whether the real CLIs keep accepting the flags the
installer passes. That is checked against each CLI's `--help` when the
installer changes, and recorded in installer/README.md.
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import tempfile
import textwrap
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
INSTALLER = REPO_ROOT / "installer" / "install.sh"
RULES = REPO_ROOT / "skills" / "ai-governance" / "development-rules.md"
BEGIN = "<!-- governance-kit:development-rules:begin -->"
END = "<!-- governance-kit:development-rules:end -->"
REAL_KIT = os.environ.get("KEEL_TEST_KIT_DIR")
CORE = REPO_ROOT / "CORE.md"
CORE_RULES = REPO_ROOT / "CORE_RULES.md"
SKILL = REPO_ROOT / "skills" / "ai-governance"


def block(kit: str, source: Path) -> str:
    """The managed block the kit writes for one kit."""
    return (f"<!-- governance-kit:{kit}:begin -->\n{source.read_text().strip()}\n"
            f"<!-- governance-kit:{kit}:end -->")

STUB = textwrap.dedent(
    r'''
    #!/usr/bin/env python3
    """Stub harness CLI: logs its call and edits the file the real CLI edits."""
    import json, os, re, sys
    from pathlib import Path

    name = Path(sys.argv[0]).name
    args = sys.argv[1:]
    home = Path(os.environ["HOME"])
    with open(home / "calls.log", "a") as log:
        log.write(name + " " + " ".join(args) + "\n")

    if name == "engram":
        print("engram stub")
        sys.exit(0)
    if args[:1] != ["mcp"] or len(args) < 2:
        sys.exit(0)
    verb, rest = args[1], args[2:]

    VALUED = {"--scope", "-s", "--transport", "-t", "--header", "-H", "--env",
              "-e", "--url", "--bearer-token-env-var"}

    def server_name(items):
        skip = False
        for item in items:
            if item == "--":
                return None
            if skip:
                skip = False
                continue
            if item in VALUED:
                skip = True
                continue
            if item.startswith("-"):
                continue
            return item
        return None

    def load(path):
        return json.loads(path.read_text()) if path.exists() else {}

    def save(path, data):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(data, indent=2) + "\n")

    server = server_name(rest)

    if name == "claude":
        cfg = os.environ.get("CLAUDE_CONFIG_DIR")
        path = Path(cfg) / ".claude.json" if cfg else home / ".claude.json"
        data = load(path)
        servers = data.setdefault("mcpServers", {})
        if verb == "add":
            servers[server] = {"stub": rest}
        elif verb == "remove":
            servers.pop(server, None)
        save(path, data)
    elif name == "pi":
        path = Path(os.environ.get("PI_CODING_AGENT_DIR", home / ".pi/agent")) / "mcp.json"
        data = load(path)
        servers = data.setdefault("mcpServers", {})
        if verb == "add":
            servers[server] = {"stub": rest}
        elif verb == "remove":
            servers.pop(server, None)
        save(path, data)
    elif name == "opencode":
        path = Path(os.environ.get("XDG_CONFIG_HOME", home / ".config")) / "opencode/opencode.json"
        data = load(path)
        if verb == "add":
            data.setdefault("mcp", {}).setdefault("servers", {})[server] = {"stub": rest}
        save(path, data)
    elif name == "codex":
        path = Path(os.environ.get("CODEX_HOME", home / ".codex")) / "config.toml"
        path.parent.mkdir(parents=True, exist_ok=True)
        text = path.read_text() if path.exists() else ""
        if verb == "add":
            text += f"\n[mcp_servers.{server}]\nstub = true\n"
        elif verb == "remove":
            text = re.sub(rf"\n\[mcp_servers\.{server}\]\nstub = true\n", "", text)
        path.write_text(text)
    '''
).lstrip()

KIT_STUB = textwrap.dedent(
    r'''
    #!/usr/bin/env python3
    """Stub `node` running the dev-governance-kit installer headless."""
    import json, os, sys
    from pathlib import Path

    home = Path(os.environ["HOME"])
    args = sys.argv[1:]
    with open(home / "calls.log", "a") as log:
        log.write("node " + " ".join(args) + "\n")
    config = json.loads(Path(next(a for a in args if a.startswith("--config="))[9:]).read_text())

    def marks(kid):
        return f"<!-- governance-kit:{kid}:begin -->", f"<!-- governance-kit:{kid}:end -->"

    def source(kid):
        return Path(config["kits"][kid]["source"]).read_text().strip()

    def import_line(kid):
        p = str(Path(config["kits"][kid]["source"]).expanduser())
        return "@~" + p[len(str(home)):] if p.startswith(str(home) + "/") else "@" + p

    def status(target, kid):
        path = Path(target["file"]).expanduser()
        if not path.parent.exists():
            return "harness-not-installed"
        text = path.read_text() if path.exists() else ""
        if target["strategy"] == "native-import":
            return "wired" if import_line(kid) in [l.strip() for l in text.splitlines()] else "not-wired"
        B, E = marks(kid)
        i = text.find(B)
        if i < 0:
            return "not-wired"
        return "wired" if text[i + len(B):text.find(E, i)].strip() == source(kid) else "drifted"

    def apply(target, kid):
        path = Path(target["file"]).expanduser()
        text = path.read_text() if path.exists() else ""
        if target["strategy"] == "native-import":
            new = import_line(kid)
        else:
            B, E = marks(kid)
            new = B + "\n" + source(kid) + "\n" + E
            i = text.find(B)
            if i >= 0:
                j = text.find(E, i) + len(E)
                path.write_text(text[:i] + new + text[j:])
                return
        sep = "" if not text else ("" if text.endswith("\n\n") else "\n" if text.endswith("\n") else "\n\n")
        path.write_text(text + sep + new + "\n")

    results = {(tid, kid): status(t, kid) for tid, t in config["targets"].items() for kid in t["kits"]}
    if "--status" in args:
        for (tid, kid), s in results.items():
            print(f"- {tid} / {kid} \u2014 {s}")
    if "--apply" in args:
        for (tid, kid), s in results.items():
            if s in ("not-wired", "drifted"):
                apply(config["targets"][tid], kid)
                print(f"applied: {tid} / {kid}")
    '''
).lstrip()

HARNESS_CLIS = ("claude", "codex", "opencode", "pi", "engram")


class InstallerTest(unittest.TestCase):
    """Install, re-run, respect, back up, dry-run and uninstall, in a fake HOME."""

    def setUp(self) -> None:
        self.tmp = Path(tempfile.mkdtemp(prefix="keel-installer-"))
        self.home = self.tmp / "home"
        self.bin = self.tmp / "bin"
        self.home.mkdir()
        self.bin.mkdir()
        for cli in HARNESS_CLIS:
            stub = self.bin / cli
            stub.write_text(STUB)
            stub.chmod(0o755)
        node = self.bin / "node"
        node.write_text(KIT_STUB)
        node.chmod(0o755)
        npm = self.bin / "npm"
        npm.write_text("#!/bin/sh\nexit 0\n")
        npm.chmod(0o755)
        self.kit = self.tmp / "kit"
        (self.kit / "installer" / "node_modules").mkdir(parents=True)
        (self.kit / "installer" / "bin.js").write_text("// stub\n")
        # Antigravity is detected by its config directory; it needs no CLI.
        (self.home / ".gemini" / "config").mkdir(parents=True)

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp, ignore_errors=True)

    # --- helpers -----------------------------------------------------------

    def env(self, **extra: str) -> dict[str, str]:
        python_dir = str(Path(shutil.which("python3") or "/usr/bin/python3").parent)
        env = {
            "HOME": str(self.home),
            "PATH": os.pathsep.join([str(self.bin), python_dir, "/usr/bin", "/bin"]),
            "LANG": "C.UTF-8",
            "KEEL_KIT_DIR": str(self.kit),
        }
        env.update(extra)
        return env

    def install(self, *args: str, **env: str) -> subprocess.CompletedProcess[str]:
        result = subprocess.run(
            ["bash", str(INSTALLER), *args],
            env=self.env(**env),
            capture_output=True,
            text=True,
            timeout=120,
        )
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        return result

    def calls(self) -> list[str]:
        log = self.home / "calls.log"
        return log.read_text().splitlines() if log.exists() else []

    def mcp_adds(self) -> list[str]:
        return [c for c in self.calls() if " mcp add " in f" {c} "]

    def snapshot(self) -> dict[str, str]:
        """Every file under HOME, except backups and the stub call log."""
        files = {}
        for path in sorted(self.home.rglob("*")):
            if path.is_file() and ".keel-bak-" not in path.name and path.name != "calls.log":
                files[str(path.relative_to(self.home))] = path.read_text()
        return files

    def read(self, relative: str) -> str:
        return (self.home / relative).read_text()

    def json(self, relative: str) -> dict:
        return json.loads(self.read(relative))

    # --- paths of the always-on set --------------------------------------

    def copies(self) -> Path:
        return self.home / ".local/state/keel-core/copies"

    def core_import(self) -> str:
        """The line Claude Code imports for the core: the installed copy, not the clone."""
        return "@~/" + str((self.copies() / "core-rules.md").relative_to(self.home))

    def live(self, name: str, base: Path | None = None) -> Path:
        base = base or self.home / ".config/keel-core"
        return base / ("persona/PERSONA.md" if name == "persona" else "live/FEEDBACK-LEDGER.md")

    BLOCK_TARGETS = (".codex/AGENTS.md", ".config/opencode/AGENTS.md",
                     ".pi/agent/AGENTS.md", ".gemini/config/AGENTS.md")

    # --- the contract ------------------------------------------------------

    def test_install_delivers_the_always_on_set_and_both_servers(self) -> None:
        """Core, persona and ledger always-on, plus Context7 and Engram, everywhere."""
        self.install()
        claude = self.read(".claude/CLAUDE.md").splitlines()
        self.assertIn(self.core_import(), claude)
        self.assertEqual((self.copies() / "core-rules.md").read_text(), CORE_RULES.read_text())
        for name in ("persona", "ledger"):
            pointer = self.copies() / f"{name}-pointer.md"
            self.assertIn("@~/" + str(pointer.relative_to(self.home)), claude)
            self.assertIn(f"@{self.live(name)}", pointer.read_text().splitlines())
        for target in self.BLOCK_TARGETS:
            with self.subTest(target=target):
                text = self.read(target)
                self.assertIn(block("keel-core-rules", CORE_RULES), text)
                self.assertIn(block("keel-persona-copy", self.copies() / "persona.md"), text)
                self.assertIn(block("keel-ledger-copy", self.copies() / "ledger.md"), text)
                self.assertIn(str(self.live("ledger")), text)
        for name in ("context7", "engram"):
            with self.subTest(server=name):
                self.assertIn(name, self.json(".claude.json")["mcpServers"])
                self.assertIn(name, self.json(".pi/agent/mcp.json")["mcpServers"])
                self.assertIn(name, self.json(".config/opencode/opencode.json")["mcp"]["servers"])
                self.assertIn(f"[mcp_servers.{name}]", self.read(".codex/config.toml"))
                self.assertIn(name, self.json(".gemini/config/mcp_config.json")["mcpServers"])
        agy = self.json(".gemini/config/mcp_config.json")["mcpServers"]
        self.assertEqual(agy["context7"], {"serverUrl": "https://mcp.context7.com/mcp"})
        self.assertEqual(agy["engram"]["args"], ["mcp", "--tools=agent"])

    def test_only_the_core_is_always_on_the_rest_is_on_demand(self) -> None:
        """Neither the full rules nor CORE.md are delivered always-on."""
        self.install()
        claude = self.read(".claude/CLAUDE.md").splitlines()
        self.assertNotIn(f"@{RULES}", claude)
        self.assertNotIn(f"@{CORE}", claude)
        for target in self.BLOCK_TARGETS:
            with self.subTest(target=target):
                self.assertNotIn(BEGIN, self.read(target))
                self.assertNotIn("governance-kit:keel-core:begin", self.read(target))
        self.assertTrue((self.home / ".claude/skills/ai-governance/development-rules.md").is_file())

    def test_the_live_files_are_created_from_the_templates(self) -> None:
        """A missing persona or ledger starts as the repository template."""
        self.install()
        self.assertEqual(self.live("persona").read_text(), (REPO_ROOT / "persona/PERSONA.template.md").read_text())
        self.assertEqual(self.live("ledger").read_text(), (REPO_ROOT / "live/FEEDBACK-LEDGER.md").read_text())

    def test_a_live_file_is_never_overwritten(self) -> None:
        """The operator's persona survives install and uninstall, and reaches the copies."""
        persona = self.live("persona")
        persona.parent.mkdir(parents=True)
        persona.write_text("my voice\n")
        self.install()
        self.assertEqual(persona.read_text(), "my voice\n")
        self.assertIn("my voice", self.read(".codex/AGENTS.md"))
        self.install("--uninstall")
        self.assertEqual(persona.read_text(), "my voice\n")

    def test_keel_live_dir_is_honored(self) -> None:
        """KEEL_LIVE_DIR points the always-on set at existing live files."""
        shared = self.home / ".config/shared-agent-rules"
        self.live("ledger", shared).parent.mkdir(parents=True)
        self.live("ledger", shared).write_text("2026-01-01 | a real entry | why | scope\n")
        self.install(KEEL_LIVE_DIR=str(shared))
        self.assertIn("a real entry", self.read(".pi/agent/AGENTS.md"))
        pointer = (self.copies() / "ledger-pointer.md").read_text()
        self.assertIn(f"@{self.live('ledger', shared)}", pointer.splitlines())
        self.assertFalse((self.home / ".config/keel-core").exists())

    def test_a_change_to_a_live_file_reaches_the_copies_on_the_next_run(self) -> None:
        """A harness without imports sees what the agent wrote, after one more run."""
        self.install()
        ledger = self.live("ledger")
        ledger.write_text(ledger.read_text() + "2026-12-04 | a new rule | why | scope\n")
        self.assertIn("updated", self.install().stdout)
        self.assertIn("a new rule", self.read(".codex/AGENTS.md"))

    def test_an_always_on_full_rules_block_is_reported_and_left_alone(self) -> None:
        """The kit's earlier always-on rules block is not Keel-core's to remove."""
        legacy = block("development-rules", RULES) + "\n"
        (self.home / ".pi/agent").mkdir(parents=True)
        (self.home / ".pi/agent/AGENTS.md").write_text(legacy)
        output = self.install().stdout
        self.assertIn("duplicate the on-demand ai-governance skill", output)
        self.assertTrue(self.read(".pi/agent/AGENTS.md").startswith(legacy))
        self.install("--uninstall")
        self.assertEqual(self.read(".pi/agent/AGENTS.md"), legacy)

    def test_install_copies_the_skills_into_each_skills_directory(self) -> None:
        """One copy per skills directory; ~/.agents/skills serves three harnesses."""
        self.install()
        for directory in (".claude/skills", ".agents/skills", ".gemini/config/skills"):
            with self.subTest(directory=directory):
                copy = self.home / directory / "ai-governance"
                for source in SKILL.rglob("*"):
                    if source.is_file():
                        relative = source.relative_to(SKILL)
                        self.assertEqual((copy / relative).read_bytes(), source.read_bytes())
                self.assertTrue((copy / ".keel-core").is_file())

    def test_a_skill_directory_it_did_not_create_is_respected(self) -> None:
        """A same-named skill without the ownership mark is never replaced."""
        mine = self.home / ".agents/skills/ai-governance"
        mine.mkdir(parents=True)
        (mine / "SKILL.md").write_text("mine\n")
        self.assertIn("respected", self.install().stdout)
        self.assertEqual((mine / "SKILL.md").read_text(), "mine\n")
        self.install("--uninstall")
        self.assertEqual((mine / "SKILL.md").read_text(), "mine\n")

    def test_an_outdated_skill_copy_is_refreshed(self) -> None:
        """A copy it owns is brought back to the clone's content on the next run."""
        self.install()
        copy = self.home / ".claude/skills/ai-governance/SKILL.md"
        copy.write_text("edited\n")
        self.assertIn("updated", self.install().stdout)
        self.assertEqual(copy.read_text(), (SKILL / "SKILL.md").read_text())

    def test_a_second_run_changes_nothing(self) -> None:
        """The installer is idempotent: same files, no new registrations."""
        self.install()
        before, adds = self.snapshot(), len(self.mcp_adds())
        self.install()
        self.assertEqual(self.snapshot(), before)
        self.assertEqual(len(self.mcp_adds()), adds)

    def test_an_existing_server_is_respected(self) -> None:
        """A server with the same name is left alone and never registered again."""
        (self.home / ".claude.json").write_text(json.dumps({"mcpServers": {"context7": {"mine": True}}}))
        self.install()
        self.assertEqual(self.json(".claude.json")["mcpServers"]["context7"], {"mine": True})
        self.assertFalse([c for c in self.mcp_adds() if c.startswith("claude") and "context7" in c])

    def test_a_drifted_core_block_is_updated_and_kept_on_uninstall(self) -> None:
        """The kit owns its blocks: an old one is refreshed, never claimed."""
        old = "<!-- governance-kit:keel-core-rules:begin -->\nold\n<!-- governance-kit:keel-core-rules:end -->\n"
        (self.home / ".pi/agent").mkdir(parents=True)
        (self.home / ".pi/agent/AGENTS.md").write_text(old)
        self.assertIn("updated", self.install().stdout)
        self.assertTrue(self.read(".pi/agent/AGENTS.md").startswith(block("keel-core-rules", CORE_RULES) + "\n"))
        self.install("--uninstall")
        self.assertIn("governance-kit:keel-core-rules:begin", self.read(".pi/agent/AGENTS.md"))

    def test_no_path_of_the_clone_reaches_a_harness(self) -> None:
        """Harnesses load an installed copy of the core: the clone can move or change freely."""
        self.install()
        for target in (".claude/CLAUDE.md", *self.BLOCK_TARGETS):
            with self.subTest(target=target):
                self.assertNotIn(str(REPO_ROOT), self.read(target))

    def test_a_stale_core_copy_is_refreshed_on_the_next_run(self) -> None:
        """The copy is a snapshot of the clone: one more run brings it back in step."""
        self.install()
        copy = self.copies() / "core-rules.md"
        copy.write_text("stale\n")
        self.install()
        self.assertEqual(copy.read_text(), CORE_RULES.read_text())

    def test_a_direct_import_of_the_clone_is_reported_and_left_alone(self) -> None:
        """An import of the clone's CORE_RULES.md is the operator's line, not Keel-core's to remove."""
        (self.home / ".claude").mkdir()
        legacy = f"@{CORE_RULES}\n"
        (self.home / ".claude/CLAUDE.md").write_text(legacy)
        output = self.install().stdout
        self.assertIn("imports the clone's CORE_RULES.md directly", output)
        self.assertTrue(self.read(".claude/CLAUDE.md").startswith(legacy))
        self.install("--uninstall")
        self.assertEqual(self.read(".claude/CLAUDE.md"), legacy)

    def test_a_legacy_opencode_entry_is_respected(self) -> None:
        """OpenCode 2 still connects a V1 entry, so it counts as present.

        Adding a V2 sibling would register the same server twice. Observed on
        opencode v2.4.4: servers that exist only in the V1 shape are listed as
        connected by `opencode mcp list`.
        """
        (self.home / ".config/opencode").mkdir(parents=True)
        legacy = {"mcp": {"context7": {"type": "remote", "url": "x", "enabled": True}}}
        (self.home / ".config/opencode/opencode.json").write_text(json.dumps(legacy))
        self.install()
        config = self.json(".config/opencode/opencode.json")
        self.assertEqual(config["mcp"]["context7"], legacy["mcp"]["context7"])
        self.assertNotIn("context7", config["mcp"].get("servers", {}))
        self.assertIn("engram", config["mcp"]["servers"])

    def test_claude_config_dir_is_honored(self) -> None:
        """CLAUDE_CONFIG_DIR moves the rules file, the MCP config and the skills."""
        profile = self.home / ".claude-b"
        self.install(CLAUDE_CONFIG_DIR=str(profile))
        self.assertIn(self.core_import(), (profile / "CLAUDE.md").read_text().splitlines())
        self.assertIn("engram", json.loads((profile / ".claude.json").read_text())["mcpServers"])
        self.assertTrue((profile / "skills/ai-governance/SKILL.md").is_file())
        self.assertFalse((self.home / ".claude/CLAUDE.md").exists())
        self.assertFalse((self.home / ".claude.json").exists())

    def test_a_dry_run_writes_nothing(self) -> None:
        """--dry-run reports the plan and changes no file and calls no CLI."""
        before = self.snapshot()
        output = self.install("--dry-run").stdout
        self.assertEqual(self.snapshot(), before)
        self.assertEqual(self.mcp_adds(), [])
        self.assertIn("would-add", output)

    def test_existing_files_are_backed_up_before_a_change(self) -> None:
        """A file the installer changes is copied aside first, byte for byte."""
        (self.home / ".codex").mkdir()
        (self.home / ".codex/AGENTS.md").write_text("original\n")
        self.install()
        backups = list((self.home / ".codex").glob("AGENTS.md.keel-bak-*"))
        self.assertEqual(len(backups), 1)
        self.assertEqual(backups[0].read_text(), "original\n")

    def test_uninstall_removes_only_what_it_added(self) -> None:
        """Uninstall restores the rules files and keeps what it found there."""
        (self.home / ".codex").mkdir()
        (self.home / ".codex/AGENTS.md").write_text("original\n")
        (self.home / ".claude.json").write_text(json.dumps({"mcpServers": {"context7": {"mine": True}}}))
        self.install()
        self.install("--uninstall")
        self.assertEqual(self.read(".codex/AGENTS.md"), "original\n")
        self.assertEqual(self.read(".claude/CLAUDE.md"), "")
        self.assertEqual(self.json(".claude.json")["mcpServers"], {"context7": {"mine": True}})
        self.assertEqual(self.json(".gemini/config/mcp_config.json")["mcpServers"], {})
        self.assertEqual(self.json(".config/opencode/opencode.json")["mcp"]["servers"], {})
        self.assertNotIn("[mcp_servers.engram]", self.read(".codex/config.toml"))
        for directory in (".claude/skills", ".agents/skills", ".gemini/config/skills"):
            self.assertFalse((self.home / directory / "ai-governance").exists())
        self.assertTrue(self.live("ledger").is_file())

    def test_only_limits_the_harnesses(self) -> None:
        """--only installs into the named harnesses and no other."""
        self.install("--only", "pi")
        self.assertTrue((self.home / ".pi/agent/AGENTS.md").exists())
        self.assertFalse((self.home / ".codex/AGENTS.md").exists())
        self.assertFalse((self.home / ".gemini/config/AGENTS.md").exists())

    def test_the_guard_is_not_vacuous(self) -> None:
        """The stubs really are on PATH and really record calls."""
        self.install()
        clis = {call.split()[0] for call in self.mcp_adds()}
        self.assertEqual(clis, {"claude", "codex", "opencode", "pi"})
        self.assertTrue([c for c in self.calls() if c.startswith("node ") and "--apply" in c])

    @unittest.skipUnless(REAL_KIT, "KEEL_TEST_KIT_DIR is not set")
    def test_the_real_kit_installs_and_uninstall_restores(self) -> None:
        """Against the real dev-governance-kit installer, not the stub."""
        (self.bin / "node").unlink()
        (self.bin / "npm").unlink()
        node_dir = str(Path(shutil.which("node") or "").parent)
        env = {"KEEL_KIT_DIR": REAL_KIT, "PATH": node_dir + os.pathsep + self.env()["PATH"]}
        (self.home / ".codex").mkdir()
        (self.home / ".codex/AGENTS.md").write_text("original\n")
        self.install(**env)
        codex = self.read(".codex/AGENTS.md")
        self.assertIn(block("keel-core-rules", CORE_RULES), codex)
        self.assertIn(block("keel-ledger-copy", self.copies() / "ledger.md"), codex)
        self.assertIn(block("keel-persona-copy", self.copies() / "persona.md"), self.read(".gemini/config/AGENTS.md"))
        claude = self.read(".claude/CLAUDE.md").splitlines()
        self.assertIn(self.core_import(), claude)
        self.assertIn("@" + str(self.copies() / "ledger-pointer.md").replace(str(self.home), "~", 1), claude)
        before = self.snapshot()
        self.install(**env)
        self.assertEqual(self.snapshot(), before)
        self.install("--uninstall", **env)
        self.assertEqual(self.read(".codex/AGENTS.md"), "original\n")
        self.assertEqual(self.read(".claude/CLAUDE.md"), "")

if __name__ == "__main__":
    unittest.main()
