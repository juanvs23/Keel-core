package install

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// What the operator writes, or can write, is never only in one place. Before an
// operation that writes anything, the live files and the hub are copied into
// <state>/live-history/<stamp>/ when their content differs from the newest copy.
// Nothing in the installer reads these copies back or restores them by itself: a
// recovery is the operator copying a file, so a copy can never be the thing that
// overwrites newer work. The newest keepSnapshots are kept.
//
// The live files are not in the backup of an install (a restore removes what an
// operation created, and could remove what the operator wrote into a new file),
// so this is their safety net.

const (
	historyDir    = "live-history"
	keepSnapshots = 30
)

// keptFiles are the paths worth keeping, relative to the config directory.
func keptFiles() []string {
	out := []string{HubFile}
	for _, kind := range order {
		out = append(out, filepath.FromSlash(complements[kind].rel))
	}
	return out
}

func fileHash(p string) (string, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", false
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), true
}

// snapshotsOf lists the snapshot directories, oldest first.
func snapshotsOf(stateDir string) []string {
	ents, _ := os.ReadDir(filepath.Join(stateDir, historyDir))
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// KeepLive copies the live files and the hub when they changed since the newest
// copy. It returns the snapshot's name, or "" when nothing changed or nothing
// exists yet. A failure is an error: the caller must not go on to write.
func KeepLive(o Options) (string, error) {
	now := map[string]string{}
	for _, rel := range keptFiles() {
		if h, ok := fileHash(filepath.Join(o.LiveDir, rel)); ok {
			now[rel] = h
		}
	}
	if len(now) == 0 {
		return "", nil
	}
	snaps := snapshotsOf(o.StateDir)
	if n := len(snaps); n > 0 {
		last := filepath.Join(o.StateDir, historyDir, snaps[n-1])
		same := true
		for _, rel := range keptFiles() {
			h, ok := fileHash(filepath.Join(last, rel))
			if now[rel] != h || (now[rel] == "") != !ok {
				same = false
				break
			}
		}
		if same {
			return "", nil
		}
	}
	base := filepath.Join(o.StateDir, historyDir)
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", err
	}
	// Sorted by time to the nanosecond and never behind the newest one.
	at := time.Now().UTC()
	if n := len(snaps); n > 0 {
		if t, err := time.Parse("20060102-150405.000000000", snaps[n-1]); err == nil && !at.After(t) {
			at = t.Add(time.Nanosecond)
		}
	}
	name := at.Format("20060102-150405.000000000")
	dir := filepath.Join(base, name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", err
	}
	for rel := range now {
		b, err := os.ReadFile(filepath.Join(o.LiveDir, rel))
		if err != nil {
			os.RemoveAll(dir)
			return "", fmt.Errorf("keeping a copy of %s: %w", rel, err)
		}
		dst := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			os.RemoveAll(dir)
			return "", err
		}
		if err := os.WriteFile(dst, b, 0o600); err != nil {
			os.RemoveAll(dir)
			return "", fmt.Errorf("keeping a copy of %s: %w", rel, err)
		}
	}
	if all := snapshotsOf(o.StateDir); len(all) > keepSnapshots {
		for _, old := range all[:len(all)-keepSnapshots] {
			os.RemoveAll(filepath.Join(base, old))
		}
	}
	return name, nil
}

// keepBeforeWriting is what every operation that writes calls first. A dry run
// writes nothing, so it keeps nothing.
func keepBeforeWriting(o Options) ([]Row, error) {
	if o.DryRun {
		return nil, nil
	}
	name, err := KeepLive(o)
	if err != nil {
		return nil, fmt.Errorf("could not keep a copy of your live files, so nothing was changed: %w", err)
	}
	if name == "" {
		return nil, nil
	}
	return []Row{{"live", "history", "kept", filepath.Join(o.StateDir, historyDir, name)}}, nil
}
