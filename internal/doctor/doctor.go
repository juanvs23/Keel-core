// Package doctor diagnoses an installation without changing anything. Every
// finding carries a typed remedy; a finding with no repair the tool owns says so.
package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/deliver"
	"github.com/juanvs23/Keel-core/internal/harness"
	"github.com/juanvs23/Keel-core/internal/install"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

type Severity string

const (
	Blocking Severity = "blocking"
	Warning  Severity = "warning"
)

// Remedy says what to do. Kind "manual" means the tool owns no repair for it;
// kind "command" means Text is a keel command that repairs it.
type Remedy struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type Finding struct {
	Check     string   `json:"check"`
	Component string   `json:"component,omitempty"`
	Severity  Severity `json:"severity"`
	Message   string   `json:"message"`
	Remedy    Remedy   `json:"remedy"`
}

type Report struct {
	Checked  int       `json:"checked"`
	Findings []Finding `json:"findings"`
	// Applied lists the remedies --fix ran, so a report says what changed.
	Applied []string `json:"applied,omitempty"`
}

// Healthy is true when nothing blocks.
func (r Report) Healthy() bool {
	for _, f := range r.Findings {
		if f.Severity == Blocking {
			return false
		}
	}
	return true
}

// Run checks the manifests in componentsDir and that every source they name
// exists as a file under root. It reads, never writes.
func Run(root, componentsDir string) (Report, error) {
	var rep Report
	res, err := manifest.Load(componentsDir)
	if err != nil {
		rep.Findings = append(rep.Findings, Finding{
			Check: "components-dir", Severity: Blocking,
			Message: fmt.Sprintf("cannot read the components directory: %v", err),
			Remedy:  Remedy{Kind: "manual", Text: "Pass --components with the directory that holds the manifests."},
		})
		return rep, nil
	}
	for _, p := range res.Problems {
		rep.Checked++
		rep.Findings = append(rep.Findings, Finding{
			Check: "manifest-valid", Severity: Blocking,
			Message: fmt.Sprintf("%s: %v", filepath.Base(p.File), p.Err),
			Remedy:  Remedy{Kind: "manual", Text: "Fix the manifest " + p.File + "."},
		})
	}
	for _, c := range res.Components {
		rep.Checked++
		for _, s := range c.Sources {
			info, err := os.Stat(filepath.Join(root, filepath.FromSlash(s)))
			if err != nil || !info.Mode().IsRegular() {
				rep.Findings = append(rep.Findings, Finding{
					Check: "source-exists", Component: c.ID, Severity: Blocking,
					Message: fmt.Sprintf("source %s is missing or is not a file", s),
					Remedy:  Remedy{Kind: "manual", Text: "Restore " + s + " (for example with git restore) or remove it from the manifest of " + c.ID + "."},
				})
			}
		}
	}
	return rep, nil
}

// Backups reports the backups under a state directory that cannot be used: a
// directory that is not a complete snapshot, or a snapshot whose saved copies
// are missing or no longer match their hash. They are warnings: they do not
// block an install, but a restore would refuse them. It reads, never writes, and
// a store that does not exist yet is not a finding.
func Backups(stateDir string) []Finding {
	store := backup.Open(stateDir)
	snaps, bad := store.List()
	var out []Finding
	for _, b := range bad {
		out = append(out, Finding{
			Check: "backup-usable", Severity: Warning,
			Message: fmt.Sprintf("backup directory %s is incomplete or damaged: %v", b.ID, b.Err),
			Remedy:  Remedy{Kind: "manual", Text: "Delete " + filepath.Join(store.Dir, b.ID) + " if you do not need it; keel restore ignores it."},
		})
	}
	for _, s := range snaps {
		if err := store.Verify(s.ID); err != nil {
			out = append(out, Finding{
				Check: "backup-verified", Severity: Warning,
				Message: err.Error(),
				Remedy:  Remedy{Kind: "manual", Text: "keel restore will refuse backup " + s.ID + "; it cannot be repaired, only deleted."},
			})
		}
	}
	return out
}

// Installation compares what the installer should have left with what is there:
// the hub, the live files and the connection of each harness. Those checks run
// only when the installer has connected something (the record is not empty); a
// machine that never installed Keel-core has nothing to diagnose. The entries of
// the earlier model (three per harness), a direct import of the repository and
// the full development rules always-on are reported whenever they are there,
// because the hub replaces them and they would load the same content twice.
// It reads, never writes.
func Installation(o install.Options) ([]Finding, error) {
	var out []Finding
	has, err := install.HasRecord(o.StateDir)
	if err != nil {
		return nil, err
	}
	fix := Remedy{Kind: "command", Text: "keel install"}
	if has {
		w, err := install.Expected(o)
		if err != nil {
			return nil, err
		}
		for _, f := range w.Files {
			cur, rerr := os.ReadFile(f.Path)
			switch {
			case f.Live && rerr != nil:
				out = append(out, Finding{Check: "live-missing", Severity: Warning,
					Message: f.Path + " is missing, so the hub connects a file that does not exist", Remedy: fix})
			case f.Live:
			case rerr != nil:
				out = append(out, Finding{Check: "hub-missing", Severity: Blocking,
					Message: "the hub " + f.Path + " is missing; every harness points at it", Remedy: fix})
			case string(cur) != string(f.Data):
				out = append(out, Finding{Check: "hub-stale", Severity: Warning,
					Message: "the hub " + f.Path + " differs from what the core and its complements generate", Remedy: fix})
			}
		}
		for _, d := range w.Deliveries {
			id := d.Harness.ID
			rec, _ := install.Recorded(o.StateDir, d.Harness)
			var present, current bool
			switch d.Harness.Strategy {
			case "import":
				present, err = deliver.HasImportOf(d.Target, w.HubPath, o.Home)
				current = true
			case "link":
				current = true
				for i, e := range d.Entries {
					var in bool
					if in, err = deliver.HasImport(d.Target, e); err != nil {
						break
					}
					if i == 0 {
						present = in
					}
					current = current && in
				}
			case "json":
				current = true
				for i, e := range d.Entries {
					var in bool
					if in, err = deliver.HasInList(d.Target, "instructions", e); err != nil {
						break
					}
					if i == 0 {
						present = in
					}
					current = current && in
				}
			case "block":
				var st deliver.BlockStatus
				st, err = deliver.InspectBlock(d.Target, install.BlockID, d.Flat)
				present, current = st.Present, st.MatchesContent
			}
			if err != nil {
				return out, fmt.Errorf("%s: %w", id, err)
			}
			switch {
			case !present && rec:
				out = append(out, Finding{Check: "entry-missing", Component: id, Severity: Warning,
					Message: id + ": the connection to the hub is gone from " + d.Target, Remedy: fix})
			case present && !current:
				out = append(out, Finding{Check: "entry-stale", Component: id, Severity: Warning,
					Message: id + ": the copy of the hub in " + d.Target + " differs from what an install would write", Remedy: fix})
			}
		}
	}

	// Skills: the installer's copy that is gone or that drifted from its source.
	// A directory without the mark is the operator's and is not judged.
	states, err := install.SkillStates(o)
	if err != nil {
		return out, err
	}
	for _, st := range states {
		switch {
		case st.Recorded && !st.Present:
			out = append(out, Finding{Check: "skill-missing", Severity: Warning,
				Message: "the skill the installer put at " + st.Dest + " is gone", Remedy: fix})
		case st.Marked && !st.Current:
			out = append(out, Finding{Check: "skill-stale", Severity: Warning,
				Message: "the skill at " + st.Dest + " differs from its source", Remedy: fix})
		}
	}

	for _, h := range o.Harnesses {
		out = append(out, sizeFinding(h, o.Home)...)
		for _, f := range []string{h.Rules, h.Config} {
			if f == "" {
				continue
			}
			text, _ := os.ReadFile(f)
			for _, id := range install.OldBlockIDs {
				if strings.Contains(string(text), "governance-kit:"+id+":begin") {
					out = append(out, Finding{Check: "old-entry", Component: h.ID, Severity: Warning,
						Message: h.ID + ": " + f + " still has the block " + id + " of the earlier model; the hub replaces it",
						Remedy:  Remedy{Kind: "manual", Text: "Remove the block " + id + " from " + f + "."}})
				}
			}
		}
		targets, err := deliver.ImportTargets(h.Rules, o.Home)
		if err != nil {
			return out, fmt.Errorf("%s: %w", h.ID, err)
		}
		for _, t := range targets {
			base := filepath.Base(t)
			if filepath.Base(filepath.Dir(t)) == "copies" && (base == "core-rules.md" || base == "persona-pointer.md" || base == "ledger-pointer.md") {
				out = append(out, Finding{Check: "old-entry", Component: h.ID, Severity: Warning,
					Message: h.ID + ": " + h.Rules + " imports " + t + " (the earlier model); the hub replaces it",
					Remedy:  Remedy{Kind: "manual", Text: "Remove that import line from " + h.Rules + "."}})
			}
			if has && strings.HasPrefix(t, o.LiveDir+string(filepath.Separator)) {
				if info, err := os.Stat(t); err != nil || !info.Mode().IsRegular() {
					out = append(out, Finding{Check: "import-broken", Component: h.ID, Severity: Blocking,
						Message: h.ID + ": " + h.Rules + " imports " + t + ", which does not exist", Remedy: fix})
				}
			}
		}
		for _, c := range o.Components {
			if c.Kind != "core" || len(c.Sources) == 0 {
				continue
			}
			src := filepath.Join(o.Root, filepath.FromSlash(c.Sources[0]))
			if direct, _ := deliver.HasImportOf(h.Rules, src, o.Home); direct {
				out = append(out, Finding{Check: "duplicate-entry", Component: h.ID, Severity: Warning,
					Message: h.ID + ": " + h.Rules + " imports " + src + " directly, so the same rules load twice once the hub is connected",
					Remedy:  Remedy{Kind: "manual", Text: "Remove that import line from " + h.Rules + "; the hub replaces it."}})
			}
		}
		b, _ := os.ReadFile(h.Rules)
		if legacyRules(string(b)) {
			out = append(out, Finding{Check: "legacy-rules", Component: h.ID, Severity: Warning,
				Message: h.ID + ": " + h.Rules + " loads the full development rules always-on (not installed by Keel-core); they duplicate the on-demand ai-governance skill",
				Remedy:  Remedy{Kind: "manual", Text: "Remove them from " + h.Rules + " if the skill is enough."}})
		}
	}
	return out, nil
}

// legacyRules is true when the text loads the full development rules always-on,
// as a managed block or as an import of development-rules.md.
func legacyRules(text string) bool {
	if strings.Contains(text, "governance-kit:development-rules:begin") {
		return true
	}
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "@") && strings.HasSuffix(l, "development-rules.md") {
			return true
		}
	}
	return false
}

// sizeFinding says when a harness that cuts its rules would cut what it is given,
// or is close. The size counts the rules file and every file it links, as the
// harness does. The ledger grows by appending, so what is cut first is the newest
// entries.
func sizeFinding(h harness.Info, home string) []Finding {
	if h.MaxBytes == 0 || h.Strategy != "link" {
		return nil
	}
	info, err := os.Stat(h.Rules)
	if err != nil {
		return nil
	}
	total := int(info.Size())
	targets, _ := deliver.LinkTargets(h.Rules, home)
	for _, t := range targets {
		if fi, err := os.Stat(t); err == nil {
			total += int(fi.Size())
		}
	}
	remedy := Remedy{Kind: "manual", Text: "Shorten what " + h.ID + " loads, most of all the ledger: keep a compact always-on part and read the rest on demand (roadmap P2.15)."}
	switch {
	case total > h.MaxBytes:
		return []Finding{{Check: "size-limit", Component: h.ID, Severity: Warning,
			Message: fmt.Sprintf("%s loads %d bytes of rules and cuts at about %d: the end is lost, and the end of the ledger is its newest entries", h.ID, total, h.MaxBytes), Remedy: remedy}}
	case total*100 >= h.MaxBytes*85:
		return []Finding{{Check: "size-limit", Component: h.ID, Severity: Warning,
			Message: fmt.Sprintf("%s loads %d bytes of rules, %d%% of the %d it reads before cutting", h.ID, total, total*100/h.MaxBytes, h.MaxBytes), Remedy: remedy}}
	}
	return nil
}
