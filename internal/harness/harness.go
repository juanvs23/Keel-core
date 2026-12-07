// Package harness finds which agent harnesses are installed and where each keeps
// its files. It is a port of the detection in installer/install.sh, so the two
// agree: a harness is detected when its CLI is on PATH or its configuration
// directory exists. It reads, never writes.
package harness

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Info is one harness: where it lives, and whether it was found.
type Info struct {
	ID    string `json:"id"` // a name from manifest.Harnesses
	CLI   string `json:"cli"`
	Dir   string `json:"dir"`
	Rules string `json:"rules"` // the always-on instructions file
	MCP   string `json:"mcp"`   // where MCP servers are registered
	// MaxBytes is how much of the rules this harness reads before it cuts, counted
	// after links are expanded; 0 means no cut was seen. Measured with the real CLI
	// on 2026-12-07 by sending ledgers of 10 to 154 KB: Antigravity cut at about
	// 24,000 bytes (what its documentation says), and Claude Code, Codex, OpenCode
	// and Pi cut nothing up to 154 KB (Codex's documented 32 KiB limit is for
	// project files and did not apply to the global one).
	MaxBytes   int    `json:"max_bytes,omitempty"`
	SkillsDir  string `json:"skills_dir"`            // where this harness reads user skills (measured with the real CLIs, 2026-12-07)
	Config     string `json:"config,omitempty"`      // the JSON config that lists instruction files, when the harness is connected that way
	Strategy   string `json:"strategy"`              // how the hub reaches this harness: import, link, json or block
	NeverTouch string `json:"never_touch,omitempty"` // a file of the harness reserved for the operator
	Detected   bool   `json:"detected"`
	Why        string `json:"why"` // "cli", "dir", "cli and dir" or "not found"
}

// Env is what detection looks at, so a test never reads the real machine.
type Env struct {
	Getenv   func(string) string
	LookPath func(string) (string, error)
	IsDir    func(string) bool
	Home     string
}

// System is the real machine.
func System() (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	return Env{
		Getenv:   os.Getenv,
		LookPath: exec.LookPath,
		IsDir:    func(p string) bool { i, err := os.Stat(p); return err == nil && i.IsDir() },
		Home:     home,
	}, nil
}

func (e Env) or(key, def string) string {
	if v := e.Getenv(key); v != "" {
		return v
	}
	return def
}

// Detect reports the five harnesses in the order of manifest.Harnesses.
func Detect(e Env) []Info {
	j := filepath.Join
	claudeDir := e.or("CLAUDE_CONFIG_DIR", j(e.Home, ".claude"))
	claudeJSON := j(e.Home, ".claude.json")
	if v := e.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		claudeJSON = j(v, ".claude.json")
	}
	codex := e.or("CODEX_HOME", j(e.Home, ".codex"))
	opencode := j(e.or("XDG_CONFIG_HOME", j(e.Home, ".config")), "opencode")
	pi := e.or("PI_CODING_AGENT_DIR", j(e.Home, ".pi", "agent"))
	agy := j(e.Home, ".gemini", "config")

	// Measured by putting a skill with a unique mark in every candidate directory
	// and reading which marks reached the model of each real CLI: Claude Code reads
	// only its own directory; Codex, OpenCode, Pi and Antigravity all read
	// ~/.agents/skills. Two directories cover the five.
	shared := j(e.Home, ".agents", "skills")
	infos := []Info{
		{ID: "claude-code", CLI: "claude", Dir: claudeDir, Rules: j(claudeDir, "CLAUDE.md"), MCP: claudeJSON, Strategy: "import", SkillsDir: j(claudeDir, "skills")},
		{ID: "codex", CLI: "codex", Dir: codex, Rules: j(codex, "AGENTS.md"), MCP: j(codex, "config.toml"), Strategy: "block", NeverTouch: j(codex, "AGENTS.override.md"), SkillsDir: shared},
		{ID: "opencode", CLI: "opencode", Dir: opencode, Rules: j(opencode, "AGENTS.md"), MCP: j(opencode, "opencode.json"), Config: j(opencode, "opencode.json"), Strategy: "json", SkillsDir: shared},
		{ID: "pi", CLI: "pi", Dir: pi, Rules: j(pi, "AGENTS.md"), MCP: j(pi, "mcp.json"), Strategy: "block", SkillsDir: shared},
		{ID: "antigravity", CLI: "agy", Dir: agy, Rules: j(agy, "AGENTS.md"), MCP: j(agy, "mcp_config.json"), Strategy: "link", SkillsDir: shared, MaxBytes: 24000},
	}
	for i := range infos {
		_, err := e.LookPath(infos[i].CLI)
		cli, dir := err == nil, e.IsDir(infos[i].Dir)
		switch {
		case cli && dir:
			infos[i].Detected, infos[i].Why = true, "cli and dir"
		case cli:
			infos[i].Detected, infos[i].Why = true, "cli"
		case dir:
			infos[i].Detected, infos[i].Why = true, "dir"
		default:
			infos[i].Why = "not found"
		}
	}
	return infos
}
