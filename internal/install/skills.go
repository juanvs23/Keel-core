package install

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/juanvs23/Keel-core/internal/harness"
)

// A skill is a directory with a SKILL.md, copied into the directory where a
// harness reads user skills. Two directories cover the five harnesses (see
// harness.Info.SkillsDir), so a skill is written once per directory, not once
// per harness.
//
// Ownership: a copy carries a mark file with the hash of what was installed. A
// directory without the mark is the operator's and is never touched; one with it
// is replaced when the source changes and removed on uninstall, and only when
// the record says the installer put it there. The mark name, the hash and the
// record line ("skill <dir>") are the shell installer's, so each can update and
// remove what the other installed. The mark holds the hash and nothing else: the
// shell also wrote the path of the repository, which no file under a harness
// directory may name.

const skillMark = ".keel-core"

// skill is one skill to install.
type skill struct {
	name string // the directory name, and the name in SKILL.md
	src  string // the directory of the source
}

// skillsOf lists the skill components: the directory of the first source is the
// skill, and it must hold a SKILL.md.
func skillsOf(o Options) ([]skill, error) {
	var out []skill
	for _, c := range o.Components {
		if c.Kind != "skill" || len(c.Sources) == 0 {
			continue
		}
		dir := filepath.Join(o.Root, filepath.FromSlash(path.Dir(c.Sources[0])))
		if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err != nil {
			return nil, fmt.Errorf("%s: no SKILL.md in %s", c.ID, dir)
		}
		out = append(out, skill{name: filepath.Base(dir), src: dir})
	}
	return out, nil
}

// skillDirs are the directories to write to, without repeats.
func skillDirs(hs []harness.Info) []string {
	var out []string
	for _, h := range hs {
		if h.SkillsDir != "" && !slices.Contains(out, h.SkillsDir) {
			out = append(out, h.SkillsDir)
		}
	}
	return out
}

// TreeHash is the content hash of a directory, ignoring the ownership mark: for
// each directory in path order, each file in name order, the relative path and
// the content, each followed by a NUL. It is the shell installer's hash.
func TreeHash(root string) (string, error) {
	type dirFiles struct {
		base  string
		files []string
	}
	var dirs []dirFiles
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		ents, err := os.ReadDir(p)
		if err != nil {
			return err
		}
		df := dirFiles{base: p}
		for _, e := range ents {
			if !e.IsDir() && e.Name() != skillMark {
				df.files = append(df.files, e.Name())
			}
		}
		slices.Sort(df.files)
		dirs = append(dirs, df)
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.SortFunc(dirs, func(a, b dirFiles) int { return strings.Compare(a.base, b.base) })
	h := sha256.New()
	for _, d := range dirs {
		for _, f := range d.files {
			full := filepath.Join(d.base, f)
			rel, _ := filepath.Rel(root, full)
			b, err := os.ReadFile(full)
			if err != nil {
				return "", err
			}
			h.Write(append([]byte(rel), 0))
			h.Write(append(b, 0))
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// copyTree copies the regular files of src into dst. A link or any other kind of
// file is refused: a skill is plain files.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type().IsRegular():
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			return os.WriteFile(target, b, info.Mode().Perm())
		default:
			return fmt.Errorf("%s is not a regular file; a skill is plain files", p)
		}
	})
}

func recordSkill(dest string) string { return "skill " + dest }

// installSkills writes every skill to every directory. It reports one row per
// skill and directory, and the destinations it wrote, to record.
func installSkills(o Options) (rows []Row, wrote []string, err error) {
	skills, err := skillsOf(o)
	if err != nil || len(skills) == 0 {
		return nil, nil, err
	}
	for _, dir := range skillDirs(o.Harnesses) {
		for _, sk := range skills {
			dest := filepath.Join(dir, sk.name)
			row := Row{Harness: "skills", Item: sk.name, Detail: dest}
			want, herr := TreeHash(sk.src)
			if herr != nil {
				return rows, wrote, herr
			}
			_, statErr := os.Stat(dest)
			exists := statErr == nil
			markRaw, markErr := os.ReadFile(filepath.Join(dest, skillMark))
			if exists && markErr != nil {
				row.Status, row.Detail = "respected", dest+" exists and was not installed by Keel-core"
				rows = append(rows, row)
				continue
			}
			if exists {
				have, _ := TreeHash(dest)
				first, _, _ := strings.Cut(string(markRaw), "\n")
				if first == want && have == want {
					row.Status = "present"
					rows = append(rows, row)
					continue
				}
			}
			verb := map[bool]string{true: "updated", false: "added"}[exists]
			if o.DryRun {
				row.Status = "would-" + map[bool]string{true: "update", false: "add"}[exists]
				rows = append(rows, row)
				continue
			}
			if err := writeSkill(sk, dest, want); err != nil {
				row.Status = "failed"
				rows = append(rows, row)
				return rows, wrote, fmt.Errorf("skill %s: %w", sk.name, err)
			}
			row.Status = verb
			rows = append(rows, row)
			wrote = append(wrote, dest)
		}
	}
	return rows, wrote, nil
}

// writeSkill puts the copy next to its destination first and renames it into
// place, so a failure while copying leaves the old copy as it was.
func writeSkill(sk skill, dest, hash string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dest), ".keel-skill-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := copyTree(sk.src, tmp); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, skillMark), []byte(hash+"\n"), 0o644); err != nil {
		return err
	}
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// uninstallSkills removes the copies the record says the installer put there and
// that still carry the mark; anything else is kept and said so.
func uninstallSkills(o Options, rec map[string]bool) (rows []Row, removed []string, err error) {
	var names []string
	for _, c := range o.Components {
		if c.Kind == "skill" && len(c.Sources) > 0 {
			names = append(names, path.Base(path.Dir(c.Sources[0])))
		}
	}
	for _, dir := range skillDirs(o.Harnesses) {
		for _, name := range names {
			dest := filepath.Join(dir, name)
			row := Row{Harness: "skills", Item: name, Detail: dest}
			_, markErr := os.Stat(filepath.Join(dest, skillMark))
			if !rec[recordSkill(dest)] || markErr != nil {
				row.Status, row.Detail = "kept", dest+" was not installed by this installer"
				rows = append(rows, row)
				continue
			}
			if o.DryRun {
				row.Status = "would-remove"
				rows = append(rows, row)
				continue
			}
			if err := os.RemoveAll(dest); err != nil {
				row.Status = "failed"
				rows = append(rows, row)
				return rows, removed, err
			}
			row.Status = "removed"
			rows = append(rows, row)
			removed = append(removed, recordSkill(dest))
		}
	}
	return rows, removed, nil
}

// SkillState is what doctor needs to know about one installed skill.
type SkillState struct {
	Dest     string
	Recorded bool // the installer put it there
	Present  bool
	Marked   bool // it carries the mark: the installer's copy, not the operator's
	Current  bool // it carries the mark and matches its source
}

// SkillStates compares every skill with its source, and writes nothing.
func SkillStates(o Options) ([]SkillState, error) {
	skills, err := skillsOf(o)
	if err != nil {
		return nil, err
	}
	rec, err := readRecord(o.StateDir)
	if err != nil {
		return nil, err
	}
	var out []SkillState
	for _, dir := range skillDirs(o.Harnesses) {
		for _, sk := range skills {
			dest := filepath.Join(dir, sk.name)
			st := SkillState{Dest: dest, Recorded: rec[recordSkill(dest)]}
			if _, err := os.Stat(dest); err == nil {
				st.Present = true
				want, _ := TreeHash(sk.src)
				have, _ := TreeHash(dest)
				raw, merr := os.ReadFile(filepath.Join(dest, skillMark))
				first, _, _ := strings.Cut(string(raw), "\n")
				st.Marked = merr == nil
				st.Current = merr == nil && first == want && have == want
			}
			out = append(out, st)
		}
	}
	return out, nil
}
