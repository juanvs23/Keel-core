package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/juanvs23/Keel-core/internal/manifest"
)

func TestTreeHashIsTheShellInstallersHash(t *testing.T) {
	want, _ := os.ReadFile(filepath.Join("testdata", "skilltree.sha256"))
	got, err := TreeHash(filepath.Join("testdata", "skilltree"))
	if err != nil || got != strings.TrimSpace(string(want)) {
		t.Fatalf("%q %v, the shell's helper gave %q (the tree has a subdirectory, a non-ASCII file and an ownership mark that must be ignored)", got, err, want)
	}
}

// withSkill adds a skill to the repository of the fixture and to its components.
func withSkill(t *testing.T, f *fx) string {
	t.Helper()
	dir := filepath.Join(f.root, "skills", "demo")
	os.MkdirAll(filepath.Join(dir, "templates"), 0o755)
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: demo\ndescription: d\n---\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "rules.md"), []byte("rules v1\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "templates", "t.md"), []byte("t\n"), 0o644)
	f.o.Components = append(f.o.Components, manifest.Component{ID: "demo", Kind: "skill", Harnesses: manifest.Harnesses,
		Sources: []string{"skills/demo/SKILL.md", "skills/demo/rules.md"}})
	return dir
}

func (f fx) skillDirs() (claude, shared string) {
	return filepath.Join(f.o.Home, ".claude", "skills", "demo"), filepath.Join(f.o.Home, ".agents", "skills", "demo")
}

func TestASkillIsWrittenOncePerDirectoryNotOncePerHarness(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	for _, r := range rows {
		if r.Harness == "skills" {
			n++
			if r.Status != "added" {
				t.Errorf("%+v", r)
			}
		}
	}
	if n != 2 {
		t.Fatalf("five harnesses, two directories: want 2 rows, got %d", n)
	}
	claude, shared := f.skillDirs()
	for _, d := range []string{claude, shared} {
		if b, _ := os.ReadFile(filepath.Join(d, "templates", "t.md")); string(b) != "t\n" {
			t.Errorf("the whole tree must be copied to %s", d)
		}
		if _, err := os.Stat(filepath.Join(d, skillMark)); err != nil {
			t.Errorf("%s must carry the mark", d)
		}
	}
	if rec, _ := readRecord(f.o.StateDir); !rec["skill "+claude] || !rec["skill "+shared] {
		t.Fatalf("both copies are recorded in the shell's format: %v", rec)
	}
	rows, _ = Run(f.o, f.store)
	for _, r := range rows {
		if r.Harness == "skills" && r.Status != "present" {
			t.Errorf("a second run changes nothing: %+v", r)
		}
	}
}

func TestNoFileOfACopyNamesTheRepository(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	Run(f.o, f.store)
	claude, shared := f.skillDirs()
	for _, d := range []string{claude, shared} {
		filepath.WalkDir(d, func(p string, e os.DirEntry, _ error) error {
			if b, _ := os.ReadFile(p); !e.IsDir() && strings.Contains(string(b), f.root) {
				t.Errorf("%s names the repository path", p)
			}
			return nil
		})
	}
}

func TestADirectoryTheOperatorOwnsIsRespected(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	_, shared := f.skillDirs()
	os.MkdirAll(shared, 0o755)
	os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("mine"), 0o644)
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	var respected bool
	for _, r := range rows {
		if r.Harness == "skills" && strings.Contains(r.Detail, shared) {
			respected = r.Status == "respected"
		}
	}
	if !respected {
		t.Fatalf("a skill directory without the mark is the operator's: %+v", rows)
	}
	if b, _ := os.ReadFile(filepath.Join(shared, "SKILL.md")); string(b) != "mine" {
		t.Fatal("the operator's skill was overwritten")
	}
	f2 := f
	if _, err := Uninstall(f2.o, f.store); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(shared, "SKILL.md")); string(b) != "mine" {
		t.Fatal("uninstall removed the operator's skill")
	}
}

func TestAChangedSourceUpdatesTheCopy(t *testing.T) {
	f := setup(t)
	src := withSkill(t, &f)
	Run(f.o, f.store)
	os.WriteFile(filepath.Join(src, "rules.md"), []byte("rules v2\n"), 0o644)
	os.Remove(filepath.Join(src, "templates", "t.md")) // a file that went away must go from the copy too
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	_, shared := f.skillDirs()
	if b, _ := os.ReadFile(filepath.Join(shared, "rules.md")); string(b) != "rules v2\n" {
		t.Fatalf("not updated: %q", b)
	}
	if _, err := os.Stat(filepath.Join(shared, "templates", "t.md")); err == nil {
		t.Fatal("the copy must mirror the source, not accumulate")
	}
	for _, r := range rows {
		if r.Harness == "skills" && r.Status != "updated" {
			t.Errorf("%+v", r)
		}
	}
}

func TestAHandEditedCopyIsRestored(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	Run(f.o, f.store)
	_, shared := f.skillDirs()
	os.WriteFile(filepath.Join(shared, "rules.md"), []byte("edited"), 0o644)
	st, _ := SkillStates(f.o)
	var stale bool
	for _, s := range st {
		if s.Dest == shared {
			stale = s.Marked && !s.Current
		}
	}
	if !stale {
		t.Fatal("doctor must see that the installer's copy drifted")
	}
	Run(f.o, f.store)
	if b, _ := os.ReadFile(filepath.Join(shared, "rules.md")); string(b) != "rules v1\n" {
		t.Fatalf("not restored: %q", b)
	}
}

func TestSkillDryRunChangesNothing(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	f.o.DryRun = true
	rows, err := Run(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	claude, shared := f.skillDirs()
	for _, d := range []string{claude, shared, filepath.Join(f.o.Home, ".agents")} {
		if _, err := os.Stat(d); err == nil {
			t.Fatalf("dry run created %s", d)
		}
	}
	var would int
	for _, r := range rows {
		if r.Harness == "skills" && r.Status == "would-add" {
			would++
		}
	}
	if would != 2 {
		t.Fatalf("%+v", rows)
	}
}

func TestUninstallRemovesOnlyRecordedCopies(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	Run(f.o, f.store)
	claude, shared := f.skillDirs()
	// A copy that carries the mark but that the record does not know: kept.
	changeRecord(f.o.StateDir, nil, []string{"skill " + claude})
	rows, err := Uninstall(f.o, f.store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(claude); err != nil {
		t.Fatal("a copy the record does not list must stay")
	}
	if _, err := os.Stat(shared); err == nil {
		t.Fatal("a recorded copy must go")
	}
	got := map[string]string{}
	for _, r := range rows {
		if r.Harness == "skills" {
			got[filepath.Base(filepath.Dir(r.Detail))+"|"+r.Status] = r.Detail
		}
	}
	if len(got) == 0 {
		t.Fatalf("%+v", rows)
	}
}

func TestARecordedCopyWithoutTheMarkIsTheOperatorsNow(t *testing.T) {
	f := setup(t)
	withSkill(t, &f)
	Run(f.o, f.store)
	claude, _ := f.skillDirs()
	os.Remove(filepath.Join(claude, skillMark)) // the operator took the directory over
	os.WriteFile(filepath.Join(claude, "SKILL.md"), []byte("now mine"), 0o644)
	if _, err := Uninstall(f.o, f.store); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(claude, "SKILL.md")); string(b) != "now mine" {
		t.Fatal("a directory without the mark must never be removed, whatever the record says")
	}
}

func TestASkillWithALinkIsRefusedAndTheOldCopyKept(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need privileges")
	}
	f := setup(t)
	src := withSkill(t, &f)
	Run(f.o, f.store)
	claude, shared := f.skillDirs()
	before, _ := os.ReadFile(filepath.Join(claude, "rules.md"))
	os.WriteFile(filepath.Join(src, "rules.md"), []byte("rules v2\n"), 0o644)
	os.Symlink("/etc/passwd", filepath.Join(src, "evil.md"))
	rows, err := Run(f.o, f.store)
	if err == nil || !strings.Contains(err.Error(), "plain files") {
		t.Fatalf("a link in a skill must be refused: %v", err)
	}
	// The first directory is the one that fails: its old copy must still be there.
	for _, d := range []string{claude, shared} {
		if after, _ := os.ReadFile(filepath.Join(d, "rules.md")); string(after) != string(before) {
			t.Fatalf("a failed update must leave the old copy of %s as it was, got %q", d, after)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(shared))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".keel-skill-") {
			t.Fatalf("a temporary copy was left: %s", e.Name())
		}
	}
	var failed bool
	for _, r := range rows {
		failed = failed || r.Status == "failed"
	}
	if !failed {
		t.Fatalf("the failure must show in the report: %+v", rows)
	}
}

func TestASkillWithoutASkillMdIsAnError(t *testing.T) {
	f := setup(t)
	f.o.Components = append(f.o.Components, manifest.Component{ID: "bad", Kind: "skill", Harnesses: manifest.Harnesses, Sources: []string{"nowhere/x.md"}})
	if _, err := Run(f.o, f.store); err == nil || !strings.Contains(err.Error(), "SKILL.md") {
		t.Fatalf("%v", err)
	}
}
