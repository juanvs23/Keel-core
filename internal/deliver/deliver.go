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
	return "@" + Tilde(source, home, windows)
}

// Tilde writes a path under home with "~", as the kit does; on Windows it keeps
// the absolute path, because "~" is not expanded there by the file system.
func Tilde(p, home string, windows bool) string {
	if !windows && home != "" {
		if p == home {
			return "~"
		} else if strings.HasPrefix(p, home+"/") {
			return "~" + p[len(home):]
		}
	}
	return p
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

// RemoveBlock takes the managed block for id out of the file and keeps every
// other byte, as the shell installer's removal does: the newline that followed
// the block goes with it, and a run of blank lines left before it shrinks to one
// line break. It reports whether the file was written.
func RemoveBlock(file, id string) (bool, error) {
	real, existing, mode, exists, err := readTarget(file)
	if err != nil || !exists {
		return false, err
	}
	sp, err := find(existing, begin(id), end(id))
	if err != nil || sp == nil {
		return false, err
	}
	return true, write(real, mode, tidy(existing[:sp.start], existing[sp.end:]))
}

func tidy(before, after string) string {
	after = strings.TrimPrefix(after, "\n")
	for strings.HasSuffix(before, "\n\n") {
		before = before[:len(before)-1]
	}
	return before + after
}

// resolves reports whether an "@path" line points at source, expanding "~" and
// following links.
func resolves(line, source, home, dir string) bool {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "@") {
		return false
	}
	p := line[1:]
	if p == "~" || strings.HasPrefix(p, "~/") {
		p = filepath.Join(home, p[1:])
	}
	// A relative path is relative to the file that holds the line, as a harness
	// reads it, and not to wherever this program was started.
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	return real(abs(p)) == real(abs(source))
}

func abs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// RemoveImport takes the first "@path" line that resolves to source out of the
// file, with the one blank line the installer put beside it, and writes nothing
// when there is none. It reports whether the file was written.
func RemoveImport(file, source, home string) (bool, error) {
	dir := filepath.Dir(file)
	return removeFirstLine(file, func(l string) bool { return resolves(l, source, home, dir) })
}

// RemoveLine takes the first line equal to line (ignoring surrounding space) out
// of the file, as RemoveImport does.
func RemoveLine(file, line string) (bool, error) {
	return removeFirstLine(file, func(l string) bool { return strings.TrimSpace(l) == line })
}

func removeFirstLine(file string, match func(string) bool) (bool, error) {
	real, existing, mode, exists, err := readTarget(file)
	if err != nil || !exists {
		return false, err
	}
	lines := strings.SplitAfter(existing, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	i := -1
	for k, l := range lines {
		if match(l) {
			i = k
			break
		}
	}
	if i < 0 {
		return false, nil
	}
	drop := map[int]bool{i: true}
	if i > 0 && strings.TrimSpace(lines[i-1]) == "" {
		drop[i-1] = true
	} else if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
		drop[i+1] = true
	}
	var b strings.Builder
	for k, l := range lines {
		if !drop[k] {
			b.WriteString(l)
		}
	}
	out := b.String()
	if strings.TrimSpace(out) == "" {
		out = ""
	}
	return true, write(real, mode, tidy(out, ""))
}

// HasImportOf says whether the file has an "@path" line that points at source,
// after expanding "~" and following links, however the path is spelled.
func HasImportOf(file, source, home string) (bool, error) {
	_, existing, _, exists, err := readTarget(file)
	if err != nil || !exists {
		return false, err
	}
	for _, l := range strings.Split(existing, "\n") {
		if resolves(l, source, home, filepath.Dir(file)) {
			return true, nil
		}
	}
	return false, nil
}

// ImportTargets lists the paths of the "@path" lines of a file, "~" expanded.
func ImportTargets(file, home string) ([]string, error) {
	_, existing, _, exists, err := readTarget(file)
	if err != nil || !exists {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(existing, "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "@") || len(l) == 1 {
			continue
		}
		p := l[1:]
		if p == "~" || strings.HasPrefix(p, "~/") {
			p = filepath.Join(home, p[1:])
		}
		out = append(out, p)
	}
	return out, nil
}

// RemoveLines takes out every line for which match is true, each with the one
// blank line beside it, as RemoveLine does. It reports whether the file was written.
func RemoveLines(file string, match func(string) bool) (bool, error) {
	any := false
	for {
		changed, err := removeFirstLine(file, match)
		if err != nil || !changed {
			return any, err
		}
		any = true
	}
}

// LinkTarget returns the path of an "@[label](path)" line, and whether the line
// is one.
func LinkTarget(line string) (string, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "@[") || !strings.HasSuffix(line, ")") {
		return "", false
	}
	i := strings.Index(line, "](")
	if i < 0 {
		return "", false
	}
	return line[i+2 : len(line)-1], true
}

// LinkTargets lists the paths of the "@[label](path)" lines of a file, with "~"
// expanded, in order.
func LinkTargets(file, home string) ([]string, error) {
	_, existing, _, exists, err := readTarget(file)
	if err != nil || !exists {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(existing, "\n") {
		if p, ok := LinkTarget(l); ok {
			if p == "~" || strings.HasPrefix(p, "~/") {
				p = filepath.Join(home, p[1:])
			}
			out = append(out, p)
		}
	}
	return out, nil
}
