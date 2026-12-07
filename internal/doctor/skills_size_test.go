package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/install"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

func withSkill(t *testing.T, o *install.Options) (claude, shared string) {
	t.Helper()
	dir := filepath.Join(o.Root, "skills", "demo")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: demo\ndescription: d\n---\n"), 0o644)
	o.Components = append(o.Components, manifest.Component{ID: "demo", Kind: "skill", Harnesses: manifest.Harnesses, Sources: []string{"skills/demo/SKILL.md"}})
	claude = filepath.Join(o.Home, ".claude", "skills")
	shared = filepath.Join(o.Home, ".agents", "skills")
	o.Harnesses[0].SkillsDir = claude
	o.Harnesses[1].SkillsDir = shared
	o.Harnesses[2].SkillsDir = shared
	return filepath.Join(claude, "demo"), filepath.Join(shared, "demo")
}

func TestSkillsAreDiagnosed(t *testing.T) {
	o, store := installed(t)
	claude, shared := withSkill(t, &o)
	if _, err := install.Run(o, store); err != nil {
		t.Fatal(err)
	}
	if m := checks(t, o); len(m) != 0 {
		t.Fatalf("a fresh install of a skill is healthy: %v", m)
	}
	os.WriteFile(filepath.Join(claude, "SKILL.md"), []byte("edited"), 0o644)
	if m := checks(t, o); m["skill-stale"] != Warning || len(m) != 1 {
		t.Fatalf("%v", m)
	}
	os.RemoveAll(shared)
	if m := checks(t, o); m["skill-missing"] != Warning {
		t.Fatalf("a copy the installer put there and that is gone: %v", m)
	}
}

func TestAnOperatorsSkillIsNotJudged(t *testing.T) {
	o, store := installed(t)
	_, shared := withSkill(t, &o)
	os.MkdirAll(shared, 0o755)
	os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("mine, differs from the source"), 0o644)
	if _, err := install.Run(o, store); err != nil {
		t.Fatal(err)
	}
	if m := checks(t, o); len(m) != 0 {
		t.Fatalf("a directory without the mark is the operator's: %v", m)
	}
}

func linkRules(t *testing.T, rulesBytes int, linked ...int) harness.Info {
	t.Helper()
	dir := t.TempDir()
	var lines strings.Builder
	for i, n := range linked {
		p := filepath.Join(dir, "f"+string(rune('a'+i))+".md")
		os.WriteFile(p, []byte(strings.Repeat("x", n)), 0o644)
		lines.WriteString("@[l](" + p + ")\n")
	}
	rules := filepath.Join(dir, "AGENTS.md")
	os.WriteFile(rules, []byte(lines.String()+strings.Repeat("y", rulesBytes)), 0o644)
	return harness.Info{ID: "antigravity", Rules: rules, Strategy: "link", MaxBytes: 1000}
}

func TestSizeFindingCountsTheRulesAndEveryLinkedFile(t *testing.T) {
	// 100 of rules + 2 linked files of 450 and 450 = 1000+: over, though no single file is.
	h := linkRules(t, 0, 450, 450)
	f := sizeFinding(h, "/h")
	if len(f) != 1 || f[0].Check != "size-limit" || !strings.Contains(f[0].Message, "newest entries") {
		t.Fatalf("over the limit: %+v", f)
	}
	if f[0].Remedy.Kind != "manual" {
		t.Fatal("there is no automatic repair for a ledger that is too long")
	}
}

func TestSizeFindingWarnsBeforeTheCut(t *testing.T) {
	near := sizeFinding(linkRules(t, 0, 900), "/h") // about 900 plus the link line: past 85%
	if len(near) != 1 || !strings.Contains(near[0].Message, "% of the 1000") {
		t.Fatalf("%+v", near)
	}
	if f := sizeFinding(linkRules(t, 0, 300), "/h"); len(f) != 0 {
		t.Fatalf("well under the limit: %+v", f)
	}
}

func TestSizeFindingOnlyWhereACutWasMeasured(t *testing.T) {
	h := linkRules(t, 0, 5000)
	h.MaxBytes = 0
	if f := sizeFinding(h, "/h"); len(f) != 0 {
		t.Fatal("no cut was seen: nothing to warn about")
	}
	h.MaxBytes, h.Strategy = 1000, "block"
	if f := sizeFinding(h, "/h"); len(f) != 0 {
		t.Fatal("only a harness connected by links has files to add up")
	}
	if f := sizeFinding(harness.Info{MaxBytes: 1000, Strategy: "link", Rules: "/nonexistent"}, "/h"); len(f) != 0 {
		t.Fatal("a missing file is not a size problem")
	}
}
