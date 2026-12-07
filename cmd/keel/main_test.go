package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var repo = filepath.Join("..", "..")

func exec(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

func TestNoCommandIsAUsageError(t *testing.T) {
	if code, _, _ := exec(t); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	if code, _, _ := exec(t, "frobnicate"); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
}

func TestDoctorOnTheRepositoryIsHealthy(t *testing.T) {
	code, out, _ := exec(t, "doctor", "--root", repo)
	if code != exitOK || !strings.Contains(out, "no findings") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestDoctorFailsOnAMissingSourceAndSaysItAsJSON(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "components"), os.DirFS(filepath.Join(repo, "components"))); err != nil {
		t.Fatal(err)
	}
	code, out, _ := exec(t, "doctor", "--root", root, "--json")
	if code != exitFailed {
		t.Fatalf("exit %d", code)
	}
	var rep struct {
		Findings []struct{ Check string } `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil || len(rep.Findings) == 0 || rep.Findings[0].Check != "source-exists" {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestPlanPrintsAValidPlanAndRejectsBadInput(t *testing.T) {
	code, out, _ := exec(t, "plan", "--root", repo, "--component", "companion-voice", "--set", "companion-voice.humor=notable")
	if code != exitOK || !strings.Contains(out, `"humor": "notable"`) || !strings.Contains(out, "core-rules") {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, bad := range [][]string{
		{"--component", "nope"},
		{"--set", "companion-voice.humor=notable"}, // not in the plan
		{"--component", "companion-voice", "--set", "companion-voice.humor=mucho"},
		{"--component", "companion-voice", "--set", "no-equals"},
	} {
		if code, _, _ := exec(t, append([]string{"plan", "--root", repo}, bad...)...); code != exitUsage {
			t.Fatalf("%v: exit %d", bad, code)
		}
	}
}

func TestTUIWithoutATerminalSaysSo(t *testing.T) {
	code, _, errOut := exec(t, "tui", "--root", repo)
	if code != exitUsage || !strings.Contains(errOut, "needs a terminal") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}
