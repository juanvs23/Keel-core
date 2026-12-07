// Package doctor diagnoses an installation without changing anything. Every
// finding carries a typed remedy; a finding with no repair the tool owns says so.
package doctor

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/juanvs23/Keel-core/internal/backup"
	"github.com/juanvs23/Keel-core/internal/manifest"
)

type Severity string

const (
	Blocking Severity = "blocking"
	Warning  Severity = "warning"
)

// Remedy says what to do. Kind "manual" means the tool owns no repair for it.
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
