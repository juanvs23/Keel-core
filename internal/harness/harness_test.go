package harness

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/juanvs23/Keel-core/internal/manifest"
)

func env(vars map[string]string, clis []string, dirs ...string) Env {
	return Env{
		Home:   "/h",
		Getenv: func(k string) string { return vars[k] },
		LookPath: func(n string) (string, error) {
			if slices.Contains(clis, n) {
				return "/bin/" + n, nil
			}
			return "", errors.New("not found")
		},
		IsDir: func(p string) bool { return slices.Contains(dirs, p) },
	}
}

func byID(t *testing.T, infos []Info, id string) Info {
	t.Helper()
	for _, i := range infos {
		if i.ID == id {
			return i
		}
	}
	t.Fatalf("no %s", id)
	return Info{}
}

func TestEveryManifestHarnessIsCoveredInOrder(t *testing.T) {
	var ids []string
	for _, i := range Detect(env(nil, nil)) {
		ids = append(ids, i.ID)
	}
	if !slices.Equal(ids, manifest.Harnesses) {
		t.Fatalf("got %v, manifests know %v", ids, manifest.Harnesses)
	}
}

func TestNothingFoundDetectsNothing(t *testing.T) {
	for _, i := range Detect(env(nil, nil)) {
		if i.Detected || i.Why != "not found" {
			t.Fatalf("%+v", i)
		}
	}
}

func TestACLIOrADirectoryIsEnough(t *testing.T) {
	infos := Detect(env(nil, []string{"codex", "agy"}, "/h/.claude", "/h/.codex"))
	for id, why := range map[string]string{"claude-code": "dir", "codex": "cli and dir", "antigravity": "cli"} {
		if i := byID(t, infos, id); !i.Detected || i.Why != why {
			t.Errorf("%s: %+v", id, i)
		}
	}
	for _, id := range []string{"opencode", "pi"} {
		if byID(t, infos, id).Detected {
			t.Errorf("%s must not be detected", id)
		}
	}
}

func TestEnvironmentOverridesMovePaths(t *testing.T) {
	infos := Detect(env(map[string]string{
		"CLAUDE_CONFIG_DIR": "/c", "CODEX_HOME": "/x", "XDG_CONFIG_HOME": "/xdg", "PI_CODING_AGENT_DIR": "/p",
	}, nil, "/c"))
	j := filepath.Join
	want := map[string][3]string{
		"claude-code": {"/c", j("/c", "CLAUDE.md"), j("/c", ".claude.json")},
		"codex":       {"/x", j("/x", "AGENTS.md"), j("/x", "config.toml")},
		"opencode":    {j("/xdg", "opencode"), j("/xdg", "opencode", "AGENTS.md"), j("/xdg", "opencode", "opencode.json")},
		"pi":          {"/p", j("/p", "AGENTS.md"), j("/p", "mcp.json")},
	}
	for id, w := range want {
		if i := byID(t, infos, id); i.Dir != w[0] || i.Rules != w[1] || i.MCP != w[2] {
			t.Errorf("%s: %+v want %v", id, i, w)
		}
	}
	if !byID(t, infos, "claude-code").Detected {
		t.Error("the overridden directory is the one that counts")
	}
}

func TestDefaultPathsUnderHome(t *testing.T) {
	infos := Detect(env(nil, nil))
	j := filepath.Join
	if i := byID(t, infos, "claude-code"); i.MCP != j("/h", ".claude.json") || i.Rules != j("/h", ".claude", "CLAUDE.md") {
		t.Errorf("%+v", i)
	}
	if i := byID(t, infos, "antigravity"); i.Dir != j("/h", ".gemini", "config") {
		t.Errorf("%+v", i)
	}
}

func TestEveryHarnessIsConnectedTheWayItCan(t *testing.T) {
	want := map[string]string{"claude-code": "import", "antigravity": "link", "opencode": "json", "codex": "block", "pi": "block"}
	for _, i := range Detect(env(nil, nil)) {
		if i.Strategy != want[i.ID] {
			t.Errorf("%s: %q, want %q", i.ID, i.Strategy, want[i.ID])
		}
		if (i.Strategy == "json") != (i.Config != "") {
			t.Errorf("%s: a JSON-connected harness names its config, and only it: %q", i.ID, i.Config)
		}
	}
}

func TestSkillsDirsCoverTheFiveWithTwoDirectories(t *testing.T) {
	dirs := map[string]string{}
	for _, i := range Detect(env(map[string]string{"CLAUDE_CONFIG_DIR": "/c"}, nil)) {
		dirs[i.ID] = i.SkillsDir
	}
	if dirs["claude-code"] != filepath.Join("/c", "skills") {
		t.Errorf("Claude Code reads only its own directory, which follows CLAUDE_CONFIG_DIR: %q", dirs["claude-code"])
	}
	shared := filepath.Join("/h", ".agents", "skills")
	for _, id := range []string{"codex", "opencode", "pi", "antigravity"} {
		if dirs[id] != shared {
			t.Errorf("%s: %q, want the shared %q", id, dirs[id], shared)
		}
	}
}
