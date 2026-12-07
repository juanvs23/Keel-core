// Package deliver writes a component's content into a harness file. It has the
// two strategies of dev-governance-kit's installer and the same bytes, so a file
// that kit wrote is recognised and never duplicated:
//
//   - block: the content between <!-- governance-kit:ID:begin --> and
//     <!-- governance-kit:ID:end -->, replaced in place or appended;
//   - import: one "@path" line, present exactly once.
//
// A strategy belongs to the harness and an ID to the component, so a new
// component needs no new code. Everything outside the managed span is kept
// byte for byte, and a write that would change nothing does not happen.
//
// One deliberate difference from the kit: a begin marker with no end marker is
// an error here. The kit appends a second block and leaves the broken one.
package deliver

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
)

const markerPrefix = "governance-kit"

// legacyID is the only ID that ever used the old nested markers, written by the
// retired sync-shared-rules script; it is migrated, never left beside the new.
const (
	legacyID    = "development-rules"
	legacyBegin = "<!-- user:development-rules -->"
	legacyEnd   = "<!-- /user:development-rules -->"
)

func begin(id string) string { return fmt.Sprintf("<!-- %s:%s:begin -->", markerPrefix, id) }
func end(id string) string   { return fmt.Sprintf("<!-- %s:%s:end -->", markerPrefix, id) }

// Render is a managed block as it appears in the file.
func Render(id, content string) string {
	return begin(id) + "\n" + strings.TrimSpace(content) + "\n" + end(id)
}

type span struct{ start, end int }

// find returns the span from the first begin marker to the first end marker after
// it. Begin without end is an error: the file is damaged and nothing is guessed.
func find(text, b, e string) (*span, error) {
	i := strings.Index(text, b)
	if i < 0 {
		return nil, nil
	}
	j := strings.Index(text[i:], e)
	if j < 0 {
		return nil, fmt.Errorf("found %q with no %q after it; fix or remove the broken block by hand", b, e)
	}
	return &span{i, i + j + len(e)}, nil
}

func appendBlock(existing, block string) string {
	if existing == "" {
		return block + "\n"
	}
	sep := "\n\n"
	switch {
	case strings.HasSuffix(existing, "\n\n"):
		sep = ""
	case strings.HasSuffix(existing, "\n"):
		sep = "\n"
	}
	return existing + sep + block + "\n"
}

// readTarget resolves a symlink first, so the real file is written and the link
// survives. A missing file is not an error: it is created on write.
func readTarget(file string) (real, text string, mode fs.FileMode, exists bool, err error) {
	if !filepath.IsAbs(file) {
		return "", "", 0, false, fmt.Errorf("target %q must be an absolute path", file)
	}
	real = file
	if r, e := filepath.EvalSymlinks(file); e == nil {
		real = r
	}
	info, err := os.Stat(real)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return real, "", 0o644, false, nil
	case err != nil:
		return "", "", 0, false, err
	case !info.Mode().IsRegular():
		return "", "", 0, false, fmt.Errorf("%s is not a regular file", real)
	}
	b, err := os.ReadFile(real)
	return real, string(b), info.Mode().Perm(), true, err
}

func write(real string, mode fs.FileMode, text string) error {
	if err := os.MkdirAll(filepath.Dir(real), 0o755); err != nil {
		return err
	}
	return backup.WriteFileAtomic(real, []byte(text), mode)
}

// ApplyBlock puts content in the file's managed block for id. It reports whether
// the file was written.
func ApplyBlock(file, id, content string) (bool, error) {
	real, existing, mode, exists, err := readTarget(file)
	if err != nil {
		return false, err
	}
	block := Render(id, content)
	var updated string
	sp, err := find(existing, begin(id), end(id))
	if err != nil {
		return false, err
	}
	if sp == nil && id == legacyID {
		if sp, err = find(existing, legacyBegin, legacyEnd); err != nil {
			return false, err
		}
	}
	if sp != nil {
		updated = existing[:sp.start] + block + existing[sp.end:]
	} else {
		updated = appendBlock(existing, block)
	}
	if exists && updated == existing {
		return false, nil
	}
	return true, write(real, mode, updated)
}

// BlockStatus is what InspectBlock found.
type BlockStatus struct {
	Present        bool `json:"present"`
	MatchesContent bool `json:"matches_content"`
	Legacy         bool `json:"legacy"`
}

// InspectBlock reads the file and says whether its block for id is there and
// current. It changes nothing.
func InspectBlock(file, id, content string) (BlockStatus, error) {
	_, existing, _, exists, err := readTarget(file)
	if err != nil || !exists {
		return BlockStatus{}, err
	}
	sp, err := find(existing, begin(id), end(id))
	if err != nil {
		return BlockStatus{}, err
	}
	if sp != nil {
		return BlockStatus{Present: true, MatchesContent: existing[sp.start:sp.end] == Render(id, content)}, nil
	}
	if id == legacyID {
		if sp, err = find(existing, legacyBegin, legacyEnd); err != nil {
			return BlockStatus{}, err
		}
		if sp != nil {
			return BlockStatus{Present: true, Legacy: true}, nil
		}
	}
	return BlockStatus{}, nil
}

// ImportLine is the "@path" line for a source. On POSIX a path under home is
// written with "~", as the kit does; on Windows the absolute path is written.
func ImportLine(source, home string, windows bool) string {
	p := source
	if !windows && home != "" {
		if p == home {
			p = "~"
		} else if strings.HasPrefix(p, home+"/") {
			p = "~" + p[len(home):]
		}
	}
	return "@" + p
}

func hasLine(text, line string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == line {
			return true
		}
	}
	return false
}

// ApplyImport ensures the file has the import line exactly once and touches no
// other line. It reports whether the file was written.
func ApplyImport(file, line string) (bool, error) {
	real, existing, mode, _, err := readTarget(file)
	if err != nil {
		return false, err
	}
	if hasLine(existing, line) {
		return false, nil
	}
	sep := ""
	switch {
	case existing == "":
	case !strings.HasSuffix(existing, "\n"):
		sep = "\n\n"
	case !strings.HasSuffix(existing, "\n\n"):
		sep = "\n"
	}
	return true, write(real, mode, existing+sep+line+"\n")
}

// HasImport reads the file and says whether the import line is there.
func HasImport(file, line string) (bool, error) {
	_, existing, _, exists, err := readTarget(file)
	if err != nil || !exists {
		return false, err
	}
	return hasLine(existing, line), nil
}

// CheckNotProtected refuses a target that resolves to a file the harness
// reserves for the operator (for example Codex's AGENTS.override.md).
func CheckNotProtected(target, neverTouch string) error {
	if neverTouch == "" {
		return nil
	}
	a, b := real(target), real(neverTouch)
	if a == b {
		return fmt.Errorf("%s is protected (%s); refusing to write", target, neverTouch)
	}
	return nil
}

func real(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}
