// Package install delivers the always-on set (core rules, persona, feedback
// ledger) into the detected harnesses. It does what installer/install.sh does
// for that set, with the same ids and the same files, so an installation made by
// one is recognised by the other and nothing is loaded twice.
//
// The core reaches a harness from an installed copy, never from the repository.
// The persona and the ledger are live files: created from their template when
// missing, never overwritten, never part of a backup (restoring a backup must
// not delete what the operator wrote). Every harness file is changed inside one
// backup operation, so a failure undoes the whole run and one restore undoes it
// later.
package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/deliver"
	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

// item is one always-on piece. The ids name managed blocks (governance-kit:<id>),
// so they never change once installed.
type item struct {
	label    string
	importID string // block id of the pointer, for a harness that imports files
	copyID   string // block id of the copy, for a harness that does not
	copy     string // file name of the copy under the copies directory
	pointer  string // file name of the pointer under the copies directory
	live     string // path of the live file under the live directory; empty for the core
}

// kinds says which always-on pieces exist. A component of a listed kind needs
// only a manifest; a new kind is one row here.
var kinds = map[string]item{
	"core":    {label: "core", importID: "keel-core-rules", copyID: "keel-core-rules", copy: "core-rules.md", pointer: "core-rules.md"},
	"persona": {label: "persona", importID: "keel-persona", copyID: "keel-persona-copy", copy: "persona.md", pointer: "persona-pointer.md", live: filepath.Join("persona", "PERSONA.md")},
	"ledger":  {label: "ledger", importID: "keel-ledger", copyID: "keel-ledger-copy", copy: "ledger.md", pointer: "ledger-pointer.md", live: filepath.Join("live", "FEEDBACK-LEDGER.md")},
}

// Delivers says whether a component belongs to the always-on set this package
// delivers.
func Delivers(c manifest.Component) bool {
	_, ok := kinds[c.Kind]
	return ok && len(c.Sources) > 0
}

// order is the order the pieces reach a file, as in installer/install.sh. It is
// by kind and not by manifest name, so it does not depend on how files sort.
var order = []string{"core", "persona", "ledger"}

func sortByKind(comps []manifest.Component) []manifest.Component {
	rank := func(k string) int { return slices.Index(order, k) }
	out := slices.Clone(comps)
	slices.SortStableFunc(out, func(a, b manifest.Component) int { return rank(a.Kind) - rank(b.Kind) })
	return out
}

// Row is one line of the report.
type Row struct {
	Harness string `json:"harness"`
	Item    string `json:"item"`
	Status  string `json:"status"` // present, added, updated, would-add, would-update, failed
	Detail  string `json:"detail,omitempty"`
}

// Options say what to install and where.
type Options struct {
	Root       string               // repository root; the sources are under it
	Components []manifest.Component // the chosen components, in order
	Harnesses  []harness.Info       // the harnesses to deliver to
	LiveDir    string               // where the live persona and ledger are
	StateDir   string               // where copies and backups are kept
	Home       string
	DryRun     bool
}

// DefaultLiveDir is KEEL_LIVE_DIR, else $XDG_CONFIG_HOME/keel-core, else ~/.config/keel-core.
func DefaultLiveDir(e harness.Env) string {
	if d := e.Getenv("KEEL_LIVE_DIR"); d != "" {
		return d
	}
	if d := e.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "keel-core")
	}
	return filepath.Join(e.Home, ".config", "keel-core")
}

func pointerText(live string) string {
	return fmt.Sprintf("> Live file: %s, loaded below. Write every change to it.\n\n@%s\n", live, live)
}

func copyText(live, content string) string {
	return fmt.Sprintf("> Always-on copy of the live file %s, refreshed by the Keel-core installer.\n"+
		"> Read it here; write every change to the live file, never to this block.\n\n%s\n", live, strings.TrimSpace(content))
}

// need is what one item delivers: the text a block carries and the file a
// harness that imports points at.
type need struct {
	it        item
	pointerAt string // path a harness that imports is pointed at
	blockText string // text a harness without imports receives
}

// File is a file the installer keeps: an installed copy or pointer, or a live
// file created from its template.
type File struct {
	Path string
	Data []byte
	Live bool // a live file: created when missing, never overwritten
}

func readIfExists(p string) (string, bool, error) {
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	return string(b), err == nil, err
}

// desired works out what an install would leave on disk, and writes nothing.
// Run writes it; doctor compares it with what is there.
func desired(o Options) (needs []need, files []File, rows []Row, err error) {
	copies := filepath.Join(o.StateDir, "copies")
	for _, c := range sortByKind(o.Components) {
		it, ok := kinds[c.Kind]
		if !ok || len(c.Sources) == 0 {
			continue // a kind the always-on set does not deliver
		}
		srcText, err := os.ReadFile(filepath.Join(o.Root, filepath.FromSlash(c.Sources[0])))
		if err != nil {
			return nil, nil, rows, fmt.Errorf("%s: cannot read its source %s: %w", c.ID, c.Sources[0], err)
		}
		n := need{it: it}
		if it.live == "" {
			// The core: an installed copy, so editing the repository changes nothing a harness loads.
			n.pointerAt = filepath.Join(copies, it.copy)
			n.blockText = string(srcText)
			files = append(files, File{Path: n.pointerAt, Data: srcText})
		} else {
			live := filepath.Join(o.LiveDir, it.live)
			text, exists, err := readIfExists(live)
			if err != nil {
				return nil, nil, rows, err
			}
			if !exists {
				text = string(srcText)
				files = append(files, File{Path: live, Data: srcText, Live: true})
				rows = append(rows, Row{"live", it.label, map[bool]string{true: "would-add", false: "added"}[o.DryRun], live + ", from " + c.Sources[0]})
			} else {
				rows = append(rows, Row{"live", it.label, "present", live})
			}
			n.pointerAt = filepath.Join(copies, it.pointer)
			n.blockText = copyText(live, text)
			files = append(files,
				File{Path: filepath.Join(copies, it.copy), Data: []byte(n.blockText)},
				File{Path: n.pointerAt, Data: []byte(pointerText(live))})
		}
		needs = append(needs, n)
	}
	return needs, files, rows, nil
}

// Run installs. In a dry run it writes nothing and says what it would do.
func Run(o Options, store backup.Store) ([]Row, error) {
	needs, files, rows, err := desired(o)
	if err != nil {
		return rows, err
	}
	for _, f := range files {
		if o.DryRun {
			continue
		}
		if f.Live {
			if err := os.MkdirAll(filepath.Dir(f.Path), 0o755); err != nil {
				return rows, err
			}
			if err := backup.WriteFileAtomic(f.Path, f.Data, 0o644); err != nil {
				return rows, err
			}
			continue
		}
		if err := o.write(f.Path, f.Data); err != nil {
			return rows, err
		}
	}

	// Every harness file goes into one backup operation.
	var paths []string
	for _, h := range o.Harnesses {
		paths = append(paths, h.Rules)
	}
	var out []Row
	var added []string
	deliver1 := func() error {
		for _, h := range o.Harnesses {
			if err := deliver.CheckNotProtected(h.Rules, h.NeverTouch); err != nil {
				return fmt.Errorf("%s: %w", h.ID, err)
			}
			for _, n := range needs {
				r, err := o.deliverOne(h, n)
				out = append(out, r)
				if r.Status == "added" {
					added = append(added, recordLine(h.ID, n.blockID(h)))
				}
				if err != nil {
					return fmt.Errorf("%s / %s: %w", h.ID, n.it.label, err)
				}
			}
		}
		return nil
	}
	if o.DryRun || len(paths) == 0 {
		err = deliver1()
	} else {
		err = store.Apply("install", paths, deliver1)
	}
	if err == nil && !o.DryRun {
		// Only what this run created is the installer's to remove later.
		err = changeRecord(o.StateDir, added, nil)
	}
	return append(rows, out...), err
}

// blockID is the id a harness records for a piece: the pointer's for a harness
// that imports, the copy's for one that does not.
func (n need) blockID(h harness.Info) string {
	if h.Strategy == "import" {
		return n.it.importID
	}
	return n.it.copyID
}

// write puts a file in the installed copies, only when it differs.
func (o Options) write(path string, data []byte) error {
	if o.DryRun {
		return nil
	}
	if cur, ok, err := readIfExists(path); err != nil {
		return err
	} else if ok && cur == string(data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return backup.WriteFileAtomic(path, data, 0o644)
}

func (o Options) deliverOne(h harness.Info, n need) (Row, error) {
	row := Row{Harness: h.ID, Item: n.it.label, Detail: h.Rules}
	verb := func(present bool, stale bool) string {
		switch {
		case present && !stale:
			return "present"
		case o.DryRun && present:
			return "would-update"
		case o.DryRun:
			return "would-add"
		case present:
			return "updated"
		}
		return "added"
	}
	if h.Strategy == "import" {
		line := deliver.ImportLine(n.pointerAt, o.Home, runtime.GOOS == "windows")
		has, err := deliver.HasImport(h.Rules, line)
		if err != nil {
			row.Status = "failed"
			return row, err
		}
		row.Status = verb(has, false)
		if !has && !o.DryRun {
			if _, err := deliver.ApplyImport(h.Rules, line); err != nil {
				row.Status = "failed"
				return row, err
			}
		}
		return row, nil
	}
	st, err := deliver.InspectBlock(h.Rules, n.it.copyID, n.blockText)
	if err != nil {
		row.Status = "failed"
		return row, err
	}
	row.Status = verb(st.Present, !st.MatchesContent)
	if row.Status == "present" || o.DryRun {
		return row, nil
	}
	if _, err := deliver.ApplyBlock(h.Rules, n.it.copyID, n.blockText); err != nil {
		row.Status = "failed"
		return row, err
	}
	return row, nil
}

// Uninstall removes what Install recorded, and only that: an entry the operator
// wrote, or one this installer did not add, is kept and said so. Live files and
// the installed copies stay. Every harness file changes inside one backup
// operation, like an install.
func Uninstall(o Options, store backup.Store) ([]Row, error) {
	copies := filepath.Join(o.StateDir, "copies")
	rec, err := readRecord(o.StateDir)
	if err != nil {
		return nil, err
	}
	var needs []need
	for _, c := range sortByKind(o.Components) {
		if it, ok := kinds[c.Kind]; ok && len(c.Sources) > 0 {
			n := need{it: it, pointerAt: filepath.Join(copies, it.pointer)}
			needs = append(needs, n)
		}
	}
	var paths []string
	for _, h := range o.Harnesses {
		paths = append(paths, h.Rules)
	}
	var rows []Row
	var removed []string
	fn := func() error {
		for _, h := range o.Harnesses {
			if err := deliver.CheckNotProtected(h.Rules, h.NeverTouch); err != nil {
				return fmt.Errorf("%s: %w", h.ID, err)
			}
			for _, n := range needs {
				id := n.blockID(h)
				row := Row{Harness: h.ID, Item: n.it.label, Detail: h.Rules}
				line := recordLine(h.ID, id)
				if !rec[line] {
					row.Status, row.Detail = "kept", "not added by this installer"
					rows = append(rows, row)
					continue
				}
				if o.DryRun {
					row.Status = "would-remove"
					rows = append(rows, row)
					continue
				}
				var err error
				if h.Strategy == "import" {
					_, err = deliver.RemoveImport(h.Rules, n.pointerAt, o.Home)
				} else {
					_, err = deliver.RemoveBlock(h.Rules, id)
				}
				if err != nil {
					row.Status = "failed"
					rows = append(rows, row)
					return fmt.Errorf("%s / %s: %w", h.ID, n.it.label, err)
				}
				row.Status = "removed"
				rows = append(rows, row)
				removed = append(removed, line)
			}
		}
		return nil
	}
	if o.DryRun || len(paths) == 0 {
		err = fn()
	} else {
		err = store.Apply("uninstall", paths, fn)
	}
	if err == nil && !o.DryRun {
		err = changeRecord(o.StateDir, nil, removed)
	}
	return rows, err
}

// Delivery is one piece expected in one harness file.
type Delivery struct {
	Harness   harness.Info
	Label     string
	BlockID   string
	Import    bool   // the harness imports a file; otherwise it holds a block
	PointerAt string // the file an import points at
	BlockText string // what the block holds
}

// Expected says what an install would leave on disk, and writes nothing: the
// files it keeps and, for each harness, the pieces its file should carry.
// doctor compares this with what is there.
func Expected(o Options) ([]Delivery, []File, error) {
	needs, files, _, err := desired(o)
	if err != nil {
		return nil, nil, err
	}
	var out []Delivery
	for _, h := range o.Harnesses {
		for _, n := range needs {
			out = append(out, Delivery{Harness: h, Label: n.it.label, BlockID: n.blockID(h),
				Import: h.Strategy == "import", PointerAt: n.pointerAt, BlockText: n.blockText})
		}
	}
	return out, files, nil
}

// Recorded says whether the installer added the piece to the harness, from the
// record both installers share.
func Recorded(stateDir string, d Delivery) (bool, error) {
	rec, err := readRecord(stateDir)
	return rec[recordLine(d.Harness.ID, d.BlockID)], err
}

// HasRecord is true when the installer has added anything to any harness.
func HasRecord(stateDir string) (bool, error) {
	rec, err := readRecord(stateDir)
	for l := range rec {
		if strings.Contains(l, " kit ") {
			return true, err
		}
	}
	return false, err
}
