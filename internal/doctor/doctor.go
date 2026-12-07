// Package doctor diagnoses an installation without changing anything. Every
// finding carries a typed remedy; a finding with no repair the tool owns says so.
package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/deliver"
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

// Installation compares what the installer should have left in each harness with
// what is there. It looks only when the installer has added something (the
// record is not empty): a machine that never installed Keel-core has nothing to
// diagnose. It reads, never writes.
func Installation(o install.Options) ([]Finding, error) {
	has, err := install.HasRecord(o.StateDir)
	if err != nil || !has {
		return nil, err
	}
	deliveries, files, err := install.Expected(o)
	if err != nil {
		return nil, err
	}
	fix := Remedy{Kind: "command", Text: "keel install"}
	var out []Finding
	for _, f := range files {
		cur, rerr := os.ReadFile(f.Path)
		switch {
		case f.Live && rerr != nil:
			out = append(out, Finding{Check: "live-missing", Severity: Warning,
				Message: f.Path + " is missing, so the harnesses carry a copy of its template", Remedy: fix})
		case f.Live:
		case rerr != nil:
			out = append(out, Finding{Check: "copy-missing", Severity: Blocking,
				Message: "the installed copy " + f.Path + " is missing", Remedy: fix})
		case string(cur) != string(f.Data):
			out = append(out, Finding{Check: "copy-stale", Severity: Warning,
				Message: "the installed copy " + f.Path + " is out of date with its source", Remedy: fix})
		}
	}
	copies := filepath.Join(o.StateDir, "copies")
	for _, d := range deliveries {
		where := d.Harness.ID
		if d.Import {
			ok, err := deliver.HasImport(d.Harness.Rules, deliver.ImportLine(d.PointerAt, o.Home, runtime.GOOS == "windows"))
			if err != nil {
				return out, fmt.Errorf("%s: %w", where, err)
			}
			if rec, _ := install.Recorded(o.StateDir, d); !ok && rec {
				out = append(out, Finding{Check: "entry-missing", Component: d.Label, Severity: Warning,
					Message: where + ": " + d.Harness.Rules + " no longer imports the " + d.Label, Remedy: fix})
			}
			continue
		}
		st, err := deliver.InspectBlock(d.Harness.Rules, d.BlockID, d.BlockText)
		if err != nil {
			return out, fmt.Errorf("%s: %w", where, err)
		}
		switch {
		case !st.Present:
			if rec, _ := install.Recorded(o.StateDir, d); rec {
				out = append(out, Finding{Check: "entry-missing", Component: d.Label, Severity: Warning,
					Message: where + ": the " + d.Label + " block is gone from " + d.Harness.Rules, Remedy: fix})
			}
		case !st.MatchesContent:
			out = append(out, Finding{Check: "entry-stale", Component: d.Label, Severity: Warning,
				Message: where + ": the " + d.Label + " block in " + d.Harness.Rules + " differs from what an install would write", Remedy: fix})
		}
	}
	for _, h := range o.Harnesses {
		targets, err := deliver.ImportTargets(h.Rules, o.Home)
		if err != nil {
			return out, fmt.Errorf("%s: %w", h.ID, err)
		}
		for _, t := range targets {
			// An import into the installed copies that points at nothing.
			if strings.HasPrefix(t, copies+string(filepath.Separator)) {
				if info, err := os.Stat(t); err != nil || !info.Mode().IsRegular() {
					out = append(out, Finding{Check: "import-broken", Severity: Blocking,
						Message: h.ID + ": " + h.Rules + " imports " + t + ", which does not exist", Remedy: fix})
				}
			}
		}
		for _, c := range o.Components {
			if !install.Delivers(c) {
				continue
			}
			src := filepath.Join(o.Root, filepath.FromSlash(c.Sources[0]))
			if direct, _ := deliver.HasImportOf(h.Rules, src, o.Home); direct {
				out = append(out, Finding{Check: "duplicate-entry", Component: c.ID, Severity: Warning,
					Message: h.ID + ": " + h.Rules + " imports " + src + " directly, so the installed copy loads the same content twice",
					Remedy:  Remedy{Kind: "manual", Text: "Remove that import line from " + h.Rules + "; the installed copy replaces it."}})
			}
		}
		b, _ := os.ReadFile(h.Rules)
		if legacyRules(string(b)) {
			out = append(out, Finding{Check: "legacy-rules", Severity: Warning,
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
