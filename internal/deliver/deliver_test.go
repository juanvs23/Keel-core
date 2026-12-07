package deliver

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The golden files in testdata are the output of dev-governance-kit's own engine
// (strategies/generated-block.ts and native-import.ts) for the same inputs.
func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func target(t *testing.T, initial string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "AGENTS.md")
	if err := os.WriteFile(p, []byte(initial), 0o640); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBlockMatchesTheKitByteForByte(t *testing.T) {
	content := golden(t, "content.txt")
	for _, name := range []string{"block_empty", "block_no_nl", "block_nl", "block_two_nl", "block_replace", "block_other_kept", "block_legacy"} {
		t.Run(name, func(t *testing.T) {
			p := target(t, golden(t, name+".in"))
			changed, err := ApplyBlock(p, golden(t, name+".id"), content)
			if err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(p)
			if string(got) != golden(t, name+".target") {
				t.Fatalf("differs from the kit:\n%q\nwant\n%q", got, golden(t, name+".target"))
			}
			if want := golden(t, name+".changed") == "true"; changed != want {
				t.Fatalf("changed=%v, the kit said %v", changed, want)
			}
		})
	}
}

func TestImportMatchesTheKitByteForByte(t *testing.T) {
	for _, name := range []string{"imp_empty", "imp_no_nl", "imp_nl", "imp_two_nl", "imp_present"} {
		t.Run(name, func(t *testing.T) {
			p := target(t, golden(t, name+".in"))
			changed, err := ApplyImport(p, "@/abs/src.md")
			if err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(p)
			if string(got) != golden(t, name+".target") {
				t.Fatalf("differs from the kit:\n%q\nwant\n%q", got, golden(t, name+".target"))
			}
			if want := golden(t, name+".changed") == "true"; changed != want {
				t.Fatalf("changed=%v, the kit said %v", changed, want)
			}
		})
	}
}

func TestApplyingTwiceChangesNothing(t *testing.T) {
	p := target(t, "mine\n")
	if c, _ := ApplyBlock(p, "x", "body"); !c {
		t.Fatal("first run writes")
	}
	before, _ := os.ReadFile(p)
	if c, err := ApplyBlock(p, "x", "body"); c || err != nil {
		t.Fatalf("second run must not write: %v %v", c, err)
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Fatal("content changed")
	}
}

func TestAnUnclosedBlockIsAnErrorAndTheFileIsUntouched(t *testing.T) {
	initial := golden(t, "block_unclosed.in")
	p := target(t, initial)
	if _, err := ApplyBlock(p, "keel-core-rules", "body"); err == nil || !strings.Contains(err.Error(), "no") {
		t.Fatalf("want an error, got %v", err)
	}
	if got, _ := os.ReadFile(p); string(got) != initial {
		t.Fatal("a damaged file must not be written")
	}
	if _, err := InspectBlock(p, "keel-core-rules", "body"); err == nil {
		t.Fatal("inspect must report it too")
	}
}

func TestTwoComponentsKeepTheirOwnBlocks(t *testing.T) {
	p := target(t, "")
	ApplyBlock(p, "a", "one")
	ApplyBlock(p, "b", "two")
	ApplyBlock(p, "a", "one changed")
	got, _ := os.ReadFile(p)
	s := string(got)
	if strings.Count(s, ":begin -->") != 2 || !strings.Contains(s, "one changed") || !strings.Contains(s, "two") || strings.Contains(s, "\none\n") {
		t.Fatalf("got %q", s)
	}
}

func TestInspectBlock(t *testing.T) {
	p := target(t, "")
	if st, _ := InspectBlock(p, "x", "body"); st.Present {
		t.Fatal("empty file has no block")
	}
	ApplyBlock(p, "x", "body")
	if st, _ := InspectBlock(p, "x", "body"); !st.Present || !st.MatchesContent {
		t.Fatalf("%+v", st)
	}
	if st, _ := InspectBlock(p, "x", "other"); !st.Present || st.MatchesContent {
		t.Fatalf("stale content must be seen: %+v", st)
	}
	if st, err := InspectBlock(filepath.Join(t.TempDir(), "none"), "x", "b"); err != nil || st.Present {
		t.Fatalf("a missing file is not an error: %+v %v", st, err)
	}
	lp := target(t, golden(t, "block_legacy.in"))
	if st, _ := InspectBlock(lp, "development-rules", "b"); !st.Legacy {
		t.Fatalf("legacy markers must be recognised: %+v", st)
	}
}

func TestPermissionsAndSymlinkSurvive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("modes and symlinks differ on Windows")
	}
	dir := t.TempDir()
	real, link := filepath.Join(dir, "real.md"), filepath.Join(dir, "link.md")
	os.WriteFile(real, []byte("x\n"), 0o640)
	os.Symlink(real, link)
	if _, err := ApplyBlock(link, "x", "body"); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the link must survive")
	}
	if fi, _ := os.Stat(real); fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode lost: %v", fi.Mode().Perm())
	}
	if b, _ := os.ReadFile(real); !strings.Contains(string(b), "body") {
		t.Fatal("the real file must carry the block")
	}
}

func TestCreatesMissingFileAndDirectories(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "b", "AGENTS.md")
	if c, err := ApplyBlock(p, "x", "body"); !c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if b, _ := os.ReadFile(p); string(b) != Render("x", "body")+"\n" {
		t.Fatalf("got %q", b)
	}
}

func TestRelativeTargetIsRefused(t *testing.T) {
	if _, err := ApplyBlock("AGENTS.md", "x", "b"); err == nil {
		t.Fatal("relative target must be refused")
	}
}

func TestImportLine(t *testing.T) {
	if got := ImportLine("/h/.config/k/k.md", "/h", false); got != "@~/.config/k/k.md" {
		t.Fatal(got)
	}
	if got := ImportLine("/h", "/h", false); got != "@~" {
		t.Fatal(got)
	}
	if got := ImportLine("/hx/a", "/h", false); got != "@/hx/a" {
		t.Fatalf("a sibling of home is not under home: %s", got)
	}
	if got := ImportLine("C:\\Users\\a\\k.md", "C:\\Users\\a", true); got != "@C:\\Users\\a\\k.md" {
		t.Fatal(got)
	}
}

func TestHasImportAndProtectedTarget(t *testing.T) {
	p := target(t, "x\n  @/a.md  \n")
	if ok, _ := HasImport(p, "@/a.md"); !ok {
		t.Fatal("a padded line counts, as in the kit")
	}
	if ok, _ := HasImport(p, "@/b.md"); ok {
		t.Fatal("other line")
	}
	dir := t.TempDir()
	prot := filepath.Join(dir, "AGENTS.override.md")
	os.WriteFile(prot, nil, 0o600)
	if CheckNotProtected(prot, prot) == nil {
		t.Fatal("must refuse the protected file")
	}
	if err := CheckNotProtected(filepath.Join(dir, "AGENTS.md"), prot); err != nil {
		t.Fatal(err)
	}
	if CheckNotProtected(prot, "") != nil {
		t.Fatal("no protection declared")
	}
}

// The files in testdata/rm are the output of the shell installer's own removal
// (kit-remove in installer/install.sh) for the same inputs.
func TestRemovalMatchesTheShellInstaller(t *testing.T) {
	entries, _ := os.ReadDir(filepath.Join("testdata", "rm"))
	n := 0
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".in")
		if !ok {
			continue
		}
		n++
		t.Run(name, func(t *testing.T) {
			in, _ := os.ReadFile(filepath.Join("testdata", "rm", name+".in"))
			want, _ := os.ReadFile(filepath.Join("testdata", "rm", name+".out"))
			p := target(t, string(in))
			var err error
			if strings.HasPrefix(name, "rmb_") {
				_, err = RemoveBlock(p, "keel-core-rules")
			} else if name == "rmi_tilde" {
				_, err = RemoveImport(p, "/home/zz/x/src.md", "/home/zz")
			} else {
				_, err = RemoveImport(p, "/abs/src.md", "/home/zz")
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(p); string(got) != string(want) {
				t.Fatalf("differs from the shell:\n%q\nwant\n%q", got, want)
			}
		})
	}
	if n != 14 {
		t.Fatalf("expected 14 golden cases, found %d", n)
	}
}

func TestRemovalWritesNothingWhenThereIsNothingToRemove(t *testing.T) {
	p := target(t, "mine\n")
	if c, err := RemoveBlock(p, "x"); c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if c, err := RemoveImport(p, "/abs/none.md", "/h"); c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if c, err := RemoveBlock(filepath.Join(t.TempDir(), "none"), "x"); c || err != nil {
		t.Fatalf("a missing file is not an error: %v %v", c, err)
	}
}

func TestRemovalRefusesADamagedBlock(t *testing.T) {
	initial := golden(t, "block_unclosed.in")
	p := target(t, initial)
	if _, err := RemoveBlock(p, "keel-core-rules"); err == nil {
		t.Fatal("a begin with no end must be an error")
	}
	if got, _ := os.ReadFile(p); string(got) != initial {
		t.Fatal("file touched")
	}
}

func TestInstallThenRemoveRestoresTheOperatorsBytes(t *testing.T) {
	for _, initial := range []string{"", "mine", "mine\n", "mine\n\n", "a\n\nb\n"} {
		p := target(t, initial)
		ApplyBlock(p, "x", "body")
		if _, err := RemoveBlock(p, "x"); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(p)
		if strings.TrimRight(string(got), "\n") != strings.TrimRight(initial, "\n") {
			t.Errorf("block: %q became %q", initial, got)
		}
		q := target(t, initial)
		ApplyImport(q, "@/abs/s.md")
		if _, err := RemoveImport(q, "/abs/s.md", "/h"); err != nil {
			t.Fatal(err)
		}
		got, _ = os.ReadFile(q)
		if strings.TrimRight(string(got), "\n") != strings.TrimRight(initial, "\n") {
			t.Errorf("import: %q became %q", initial, got)
		}
	}
}

func TestAnImportThroughASymlinkResolvesToItsSource(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	src, link := filepath.Join(dir, "src.md"), filepath.Join(dir, "link.md")
	os.WriteFile(src, []byte("x"), 0o644)
	os.Symlink(src, link)
	p := target(t, "mine\n\n@"+link+"\n")
	if c, err := RemoveImport(p, src, "/h"); !c || err != nil {
		t.Fatalf("a link to the source is the source: %v %v", c, err)
	}
}

func TestLinkTarget(t *testing.T) {
	for line, want := range map[string]string{
		"@[keel-core](~/.config/k/k.md)":  "~/.config/k/k.md",
		"  @[persona](/a/b.md)  ":         "/a/b.md",
		"@[label with (parens)](/a/b.md)": "/a/b.md",
	} {
		if got, ok := LinkTarget(line); !ok || got != want {
			t.Errorf("%q: %q %v", line, got, ok)
		}
	}
	for _, line := range []string{"@/a/b.md", "[x](/a)", "@[x](/a) trailing", "@[x]", ""} {
		if _, ok := LinkTarget(line); ok {
			t.Errorf("%q is not a link", line)
		}
	}
}

func TestRemoveLinesTakesEveryMatchAndOnlyThose(t *testing.T) {
	p := target(t, "mine\n\n@[a](/x/1.md)\n\n@[b](/x/2.md)\n\n@[other](/y/3.md)\ntail\n")
	under := func(l string) bool { t2, ok := LinkTarget(l); return ok && strings.HasPrefix(t2, "/x/") }
	if c, err := RemoveLines(p, under); !c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	got, _ := os.ReadFile(p)
	if strings.Contains(string(got), "/x/") || !strings.Contains(string(got), "@[other](/y/3.md)") || !strings.HasPrefix(string(got), "mine\n") || !strings.HasSuffix(string(got), "tail\n") {
		t.Fatalf("%q", got)
	}
	if c, err := RemoveLines(p, under); c || err != nil {
		t.Fatal("nothing left to remove must write nothing")
	}
}

func TestARelativeImportIsRelativeToTheFileThatHoldsIt(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	src := filepath.Join(dir, "core.md")
	os.WriteFile(src, []byte("x"), 0o644)
	rules := filepath.Join(dir, "sub", "CLAUDE.md")
	os.WriteFile(rules, []byte("mine\n\n@../core.md\n"), 0o644)
	// Whatever directory the program runs from, the line names core.md one level up.
	if ok, err := HasImportOf(rules, src, "/h"); err != nil || !ok {
		t.Fatalf("a relative import must resolve against the file's own directory: %v %v", ok, err)
	}
	other := filepath.Join(dir, "other.md")
	if ok, _ := HasImportOf(rules, other, "/h"); ok {
		t.Fatal("a different file must not match")
	}
	if c, err := RemoveImport(rules, src, "/h"); !c || err != nil {
		t.Fatalf("%v %v", c, err)
	}
	if b, _ := os.ReadFile(rules); string(b) != "mine\n" {
		t.Fatalf("%q", b)
	}
}
