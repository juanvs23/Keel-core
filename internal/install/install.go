// Package install connects every detected harness to one central file, the hub:
// <config dir>/keel-core.md, generated from the core rules. A harness names the
// hub and nothing else of Keel-core; the persona and the feedback ledger are
// lines inside the hub, so a complement added later changes the hub and no
// harness file.
//
// Each harness is connected the way it can be:
//
//	import  an "@path" line in its rules file          (Claude Code)
//	link    an "@[keel-core](path)" line in that file   (Antigravity CLI)
//	json    an entry in the "instructions" list of its JSON config (OpenCode)
//	block   a managed block holding a copy of the hub   (Codex, Pi: no include syntax)
//
// The persona and the ledger are live files: created from their template when
// missing, never overwritten, never part of a backup (restoring a backup must not
// delete what the operator wrote). Every harness file is changed inside one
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
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/deliver"
	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

const (
	// HubFile is the name of the central file, inside the config directory.
	HubFile = "keel-core.md"
	// BlockID names the managed block of a harness that cannot import. It never
	// changes once installed.
	BlockID = "keel-core"
	label   = "keel-core"
)

// A complement is a live file the hub connects: it is written by the agent and
// read by every harness through the hub.
type complement struct {
	label   string
	rel     string // path under the config directory, with "/"
	pointer string // the file the earlier model wrote under copies/, which names the live file it read
}

// complements says which kinds of component are connected to the hub. A
// component of a listed kind needs only a manifest; a new kind is one row here.
var complements = map[string]complement{
	"persona": {"persona", "persona/PERSONA.md", "persona-pointer.md"},
	"ledger":  {"ledger", "live/FEEDBACK-LEDGER.md", "ledger-pointer.md"},
}

// order is the order complements appear in the hub.
var order = []string{"persona", "ledger"}

// The part of the hub that connects the complements. `keel sync` finds it again
// to rebuild a copy without the repository, so the text lives in one place.
const (
	complementsHeading = "\n\n## Connected complements\n"
	complementsIntro   = "Live files written by the agent, read through this file by every harness.\n"
)

// flatSection is one complement written into a copy of the hub, for a harness
// that cannot include files. install and sync both build it here, so a copy made
// by one is recognised as current by the other.
func flatSection(label, live, text string) string {
	return fmt.Sprintf("\n\n## %s\n> Copy of the live file %s, refreshed by the Keel-core installer. Write every change to the live file, never to this block.\n\n%s",
		label, live, strings.TrimSpace(text))
}

// Row is one line of the report.
type Row struct {
	Harness string `json:"harness"`
	Item    string `json:"item"`
	Status  string `json:"status"` // present, added, updated, removed, kept, would-*, failed
	Detail  string `json:"detail,omitempty"`
}

// Options say what to install and where.
type Options struct {
	Root       string               // repository root; the sources are under it
	Components []manifest.Component // the chosen components
	Harnesses  []harness.Info       // the harnesses to connect
	LiveDir    string               // the config directory: the hub and the live files are here
	StateDir   string               // where backups and the record are kept
	Home       string
	DryRun     bool
	// NewLive allows creating a live file from its template even when the earlier
	// install read a live file with content from somewhere else.
	NewLive bool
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

// HubPath is where the hub is.
func (o Options) HubPath() string { return filepath.Join(o.LiveDir, HubFile) }

// Delivers says whether a component takes part in the hub: the core is its
// source, and a complement is connected to it.
func Delivers(c manifest.Component) bool {
	if len(c.Sources) == 0 {
		return false
	}
	_, ok := complements[c.Kind]
	return ok || c.Kind == "core" || c.Kind == "skill"
}

// File is a file the installer keeps: the hub, or a live file created from its
// template.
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

// Wanted is what an install leaves on disk.
type Wanted struct {
	HubPath    string
	HubText    string // the hub: the core and the lines that connect the complements
	Flat       string // the hub with every complement inlined, for a harness that cannot import
	Files      []File
	LiveRows   []Row
	Deliveries []Delivery
	// Complements are the live files of the connected complements, with the
	// path written as a harness config should name it.
	Complements []Entry
}

// Entry is a connected file: its label and its path, "~"-relative where it can be.
type Entry struct{ Label, Path string }

// Delivery is the connection of one harness.
type Delivery struct {
	Harness harness.Info
	Target  string // the file that changes: the rules file, or the JSON config
	Value   string // the line, or the first list entry; empty for a block
	Flat    string // what a block holds
	// Entries: json and link, everything the harness must list or link, the hub
	// first and then each complement. A harness that follows no nested include
	// gets each file as an entry of its own.
	Entries []string
}

func isWindows() bool { return runtime.GOOS == "windows" }

func link(label, path string) string { return "@[" + label + "](" + path + ")" }

// target is the file a harness's connection lives in.
func target(h harness.Info) string {
	if h.Strategy == "json" {
		return h.Config
	}
	return h.Rules
}

// Expected works out what an install would leave on disk, and writes nothing.
// Run writes it; doctor compares it with what is there.
func Expected(o Options) (Wanted, error) {
	w := Wanted{HubPath: o.HubPath()}
	var core string
	var haveCore bool
	byKind := map[string]manifest.Component{}
	for _, c := range o.Components {
		if !Delivers(c) {
			continue
		}
		if c.Kind == "core" {
			b, err := os.ReadFile(filepath.Join(o.Root, filepath.FromSlash(c.Sources[0])))
			if err != nil {
				return w, fmt.Errorf("%s: cannot read its source %s: %w", c.ID, c.Sources[0], err)
			}
			core, haveCore = strings.TrimSpace(string(b)), true
			continue
		}
		byKind[c.Kind] = c
	}
	if !haveCore {
		return w, errors.New("no core component: nothing to generate the hub from")
	}

	hub, flat := core, core
	var lines []string
	for _, kind := range order {
		c, ok := byKind[kind]
		if !ok {
			continue
		}
		comp := complements[kind]
		live := filepath.Join(o.LiveDir, filepath.FromSlash(comp.rel))
		text, exists, err := readIfExists(live)
		if err != nil {
			return w, err
		}
		if !exists {
			if other := earlierLive(o.StateDir, comp.pointer, live); other != "" && !o.NewLive {
				return w, fmt.Errorf("the earlier install read your %s from %s, which has content; creating an empty one from the template at %s would replace it for every harness. Point KEEL_LIVE_DIR (or --live-dir) at its directory, or link %s to it, or pass --new-live to start from the template anyway",
					comp.label, other, live, live)
			}
			tpl, err := os.ReadFile(filepath.Join(o.Root, filepath.FromSlash(c.Sources[0])))
			if err != nil {
				return w, fmt.Errorf("%s: cannot read its source %s: %w", c.ID, c.Sources[0], err)
			}
			text = string(tpl)
			w.Files = append(w.Files, File{Path: live, Data: tpl, Live: true})
			w.LiveRows = append(w.LiveRows, Row{"live", comp.label, map[bool]string{true: "would-add", false: "added"}[o.DryRun], live + ", from " + c.Sources[0]})
		} else {
			w.LiveRows = append(w.LiveRows, Row{"live", comp.label, "present", live})
		}
		lines = append(lines, "@"+comp.rel)
		w.Complements = append(w.Complements, Entry{comp.label, deliver.Tilde(live, o.Home, isWindows())})
		flat += flatSection(comp.label, live, text)
	}
	if len(lines) > 0 {
		hub += complementsHeading + complementsIntro + strings.Join(lines, "\n")
	}
	w.HubText, w.Flat = hub+"\n", flat+"\n"
	w.Files = append([]File{{Path: w.HubPath, Data: []byte(w.HubText)}}, w.Files...)

	for _, h := range o.Harnesses {
		d := Delivery{Harness: h, Target: target(h)}
		switch h.Strategy {
		case "import":
			d.Value = deliver.ImportLine(w.HubPath, o.Home, isWindows())
		case "link":
			// Antigravity expands an "@[label](path)" link but not the "@" lines
			// inside the file it links (checked against the real program): the hub
			// and every complement are links of their own.
			hub := deliver.Tilde(w.HubPath, o.Home, isWindows())
			d.Value = link(label, hub)
			d.Entries = []string{d.Value}
			for _, c := range w.Complements {
				d.Entries = append(d.Entries, link(c.Label, c.Path))
			}
		case "json":
			// OpenCode loads the files its list names and follows no includes
			// (checked against the real program): the hub and every complement are
			// entries of their own.
			d.Value = deliver.Tilde(w.HubPath, o.Home, isWindows())
			d.Entries = []string{d.Value}
			for _, c := range w.Complements {
				d.Entries = append(d.Entries, c.Path)
			}
		case "block":
			d.Flat = w.Flat
		default:
			return w, fmt.Errorf("%s: unknown strategy %q", h.ID, h.Strategy)
		}
		w.Deliveries = append(w.Deliveries, d)
	}
	return w, nil
}

// write puts a generated file down, only when it differs.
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

// Run installs. In a dry run it writes nothing and says what it would do.
func Run(o Options, store backup.Store) ([]Row, error) {
	w, err := Expected(o)
	if err != nil {
		return nil, err
	}
	kept, err := keepBeforeWriting(o)
	if err != nil {
		return nil, err
	}
	rows := append(kept, w.LiveRows...)
	for _, f := range w.Files {
		if f.Live {
			if o.DryRun {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(f.Path), 0o755); err != nil {
				return rows, err
			}
			// Only if nothing is there: a file that appeared since we looked is the operator's.
			if err := backup.WriteFileNew(f.Path, f.Data, 0o644); err != nil && !errors.Is(err, fs.ErrExist) {
				return rows, err
			}
			continue
		}
		cur, exists, err := readIfExists(f.Path)
		if err != nil {
			return rows, err
		}
		status := "present"
		switch {
		case !exists:
			status = map[bool]string{true: "would-add", false: "added"}[o.DryRun]
		case cur != string(f.Data):
			status = map[bool]string{true: "would-update", false: "updated"}[o.DryRun]
		}
		rows = append([]Row{{"hub", label, status, f.Path}}, rows...)
		if err := o.write(f.Path, f.Data); err != nil {
			return rows, err
		}
	}

	var paths []string
	for _, d := range w.Deliveries {
		paths = append(paths, d.Target)
	}
	var out []Row
	var added []string
	fn := func() error {
		for _, d := range w.Deliveries {
			if err := deliver.CheckNotProtected(d.Target, d.Harness.NeverTouch); err != nil {
				return fmt.Errorf("%s: %w", d.Harness.ID, err)
			}
			r, err := o.connect(d, w)
			out = append(out, r)
			if r.Status == "added" {
				added = append(added, recordLine(d.Harness.ID, BlockID))
			}
			if err != nil {
				return fmt.Errorf("%s: %w", d.Harness.ID, err)
			}
		}
		return nil
	}
	if o.DryRun || len(paths) == 0 {
		err = fn()
	} else {
		err = store.Apply("install", paths, fn)
	}
	if err == nil && !o.DryRun {
		err = changeRecord(o.StateDir, added, nil)
	}
	rows = append(rows, out...)
	if err != nil {
		return rows, err
	}
	// Skills are plain directories, not files of the backup: they are written
	// after the connections succeeded, and a failure is reported, never hidden.
	srows, wrote, serr := installSkills(o)
	rows = append(rows, srows...)
	if !o.DryRun && len(wrote) > 0 {
		lines := make([]string, len(wrote))
		for i, w := range wrote {
			lines[i] = recordSkill(w)
		}
		if rerr := changeRecord(o.StateDir, lines, nil); serr == nil {
			serr = rerr
		}
	}
	return rows, serr
}

func (o Options) connect(d Delivery, w Wanted) (Row, error) {
	row := Row{Harness: d.Harness.ID, Item: label, Detail: d.Target}
	status := func(present, current bool) string {
		switch {
		case present && current:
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
	fail := func(err error) (Row, error) { row.Status = "failed"; return row, err }

	switch d.Harness.Strategy {
	case "import":
		// by what it points at, not by how the path is spelled
		has, err := deliver.HasImportOf(d.Target, w.HubPath, o.Home)
		if err != nil {
			return fail(err)
		}
		row.Status = status(has, true)
		if !has && !o.DryRun {
			if _, err := deliver.ApplyImport(d.Target, d.Value); err != nil {
				return fail(err)
			}
		}
	case "link":
		hub, all := false, true
		for i, e := range d.Entries {
			in, err := deliver.HasImport(d.Target, e)
			if err != nil {
				return fail(err)
			}
			if i == 0 {
				hub = in
			}
			all = all && in
		}
		row.Status = status(hub, all)
		if !all && !o.DryRun {
			for _, e := range d.Entries {
				if _, err := deliver.ApplyImport(d.Target, e); err != nil {
					return fail(err)
				}
			}
		}
	case "json":
		hub, all := false, true
		for i, e := range d.Entries {
			in, err := deliver.HasInList(d.Target, "instructions", e)
			if err != nil {
				return fail(err)
			}
			if i == 0 {
				hub = in
			}
			all = all && in
		}
		row.Status = status(hub, all)
		if !all && !o.DryRun {
			for _, e := range d.Entries {
				if _, err := deliver.AddToList(d.Target, "instructions", e); err != nil {
					return fail(err)
				}
			}
		}
	case "block":
		st, err := deliver.InspectBlock(d.Target, BlockID, d.Flat)
		if err != nil {
			return fail(err)
		}
		row.Status = status(st.Present, st.MatchesContent)
		if row.Status != "present" && !o.DryRun {
			if _, err := deliver.ApplyBlock(d.Target, BlockID, d.Flat); err != nil {
				return fail(err)
			}
		}
	}
	return row, nil
}

// Uninstall removes what Install recorded, and only that: an entry the operator
// wrote, or one this installer did not add, is kept and said so. The hub, the
// live files and everything else stay. Every harness file changes inside one
// backup operation, like an install.
func Uninstall(o Options, store backup.Store) ([]Row, error) {
	rec, err := readRecord(o.StateDir)
	if err != nil {
		return nil, err
	}
	kept, err := keepBeforeWriting(o)
	if err != nil {
		return nil, err
	}
	// The hub is not generated here: only the paths and values are needed.
	hub := o.HubPath()
	var ds []Delivery
	for _, h := range o.Harnesses {
		d := Delivery{Harness: h, Target: target(h)}
		switch h.Strategy {
		case "import":
			d.Value = deliver.ImportLine(hub, o.Home, isWindows())
		}
		ds = append(ds, d)
	}
	var paths []string
	for _, d := range ds {
		paths = append(paths, d.Target)
	}
	var rows []Row
	var removed []string
	fn := func() error {
		for _, d := range ds {
			if err := deliver.CheckNotProtected(d.Target, d.Harness.NeverTouch); err != nil {
				return fmt.Errorf("%s: %w", d.Harness.ID, err)
			}
			row := Row{Harness: d.Harness.ID, Item: label, Detail: d.Target}
			line := recordLine(d.Harness.ID, BlockID)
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
			switch d.Harness.Strategy {
			case "import":
				_, err = deliver.RemoveImport(d.Target, hub, o.Home)
			case "link":
				// every link to a file under the config directory
				_, err = deliver.RemoveLines(d.Target, func(l string) bool {
					p, ok := deliver.LinkTarget(l)
					return ok && underDir(expandHome(p, o.Home), o.LiveDir)
				})
			case "json":
				// every entry under the config directory: the hub and its complements
				_, err = deliver.RemoveMatching(d.Target, "instructions", func(e string) bool {
					return underDir(expandHome(e, o.Home), o.LiveDir)
				})
			case "block":
				_, err = deliver.RemoveBlock(d.Target, BlockID)
			}
			if err != nil {
				row.Status = "failed"
				rows = append(rows, row)
				return fmt.Errorf("%s: %w", d.Harness.ID, err)
			}
			row.Status = "removed"
			rows = append(rows, row)
			removed = append(removed, line)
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
	if err != nil {
		return rows, err
	}
	srows, gone, serr := uninstallSkills(o, rec)
	rows = append(append(kept, rows...), srows...)
	if !o.DryRun && len(gone) > 0 {
		if rerr := changeRecord(o.StateDir, nil, gone); serr == nil {
			serr = rerr
		}
	}
	return rows, serr
}

// Recorded says whether the installer connected the harness, from the record.
func Recorded(stateDir string, h harness.Info) (bool, error) {
	rec, err := readRecord(stateDir)
	return rec[recordLine(h.ID, BlockID)], err
}

// HasRecord is true when the installer has connected any harness.
func HasRecord(stateDir string) (bool, error) {
	rec, err := readRecord(stateDir)
	for l := range rec {
		if strings.HasSuffix(l, " kit "+BlockID) {
			return true, err
		}
	}
	return false, err
}

// OldBlockIDs are the managed blocks of the earlier model, three entries per
// harness. They are not removed by the installer: doctor names them and the
// operator removes them.
var OldBlockIDs = []string{"keel-core-rules", "keel-persona-copy", "keel-ledger-copy"}

func expandHome(p, home string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[1:])
	}
	return p
}

func underDir(p, dir string) bool {
	p, dir = filepath.Clean(p), filepath.Clean(dir)
	return p == dir || strings.HasPrefix(p, dir+string(filepath.Separator))
}

// earlierLive is the live file the earlier model read, when that file exists, has
// content and is not the one this install would use. The earlier model wrote a
// pointer under copies/ whose first line names it ("> Live file: <path>, loaded
// below."), so the installer can tell that the operator already has one and must
// not replace it with an empty template.
func earlierLive(stateDir, pointer, want string) string {
	b, err := os.ReadFile(filepath.Join(stateDir, "copies", pointer))
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(string(b), "\n")
	_, rest, found := strings.Cut(first, "Live file: ")
	if !found {
		return ""
	}
	path, _, _ := strings.Cut(rest, ", loaded below")
	path = strings.TrimSpace(path)
	if path == "" || filepath.Clean(path) == filepath.Clean(want) {
		return ""
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return ""
	}
	return path
}
