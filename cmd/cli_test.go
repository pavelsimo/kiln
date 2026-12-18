package cmd_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavelsimo/kiln/internal/assets"
	"github.com/pavelsimo/kiln/internal/gittest"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "kiln-bin-")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "kiln")
	build := exec.Command("go", "build", "-ldflags", "-X github.com/pavelsimo/kiln/cmd.Version=0.0.0-test", "-o", bin, "..")
	if out, err := build.CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func kiln(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	c := exec.Command(bin, args...)
	c.Dir = dir
	// no host git config and no network: the fake origin must never be dialed
	c.Env = append(os.Environ(), "NO_COLOR=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_SSH_COMMAND=false")
	out, err := c.CombinedOutput()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

func TestEndToEnd(t *testing.T) {
	r := gittest.New(t)
	r.Git("remote", "add", "origin", "git@github.com:acme/app.git")

	out, code := kiln(t, r.Dir, "init")
	if code != 0 || !strings.Contains(out, fmt.Sprintf("%d skills", len(assets.SkillNames()))) || !strings.Contains(out, "/kiln-onboard") {
		t.Fatalf("init (%d):\n%s", code, out)
	}
	r.Git("add", "-A")
	r.Git("commit", "-q", "-m", "🔧 chore: install kiln")

	out, code = kiln(t, r.Dir, "doctor", "--no-github", "--json")
	var doc struct {
		Healthy  bool `json:"healthy"`
		Findings []struct{ Name, Level, Detail string }
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("doctor json: %v\n%s", err, out)
	}
	if code != 0 || !doc.Healthy {
		t.Fatalf("doctor (%d): %+v", code, doc.Findings)
	}

	// standing check with an executable run command
	r.Write(map[string]string{".kiln/verify/checks.yaml": "- id: css-tokens\n  when: { paths: [\"src/**/*.css\"] }\n  run: grep -q dark src/theme.css\n  predicate: dark token exists\n  blocking: true\n"})
	r.Git("add", "-A")
	r.Git("commit", "-q", "-m", "🔧 chore: add a check")

	// kiln start creates an isolated worktree
	out, code = kiln(t, r.Dir, "start", "dark-mode", "--no-fetch", "--base", "main", "--json")
	var started struct {
		Branch   string `json:"branch"`
		Worktree string `json:"worktree"`
		Existed  bool   `json:"existed"`
	}
	if err := json.Unmarshal([]byte(out), &started); err != nil || code != 0 || started.Branch != "kiln/dark-mode" || started.Existed {
		t.Fatalf("start (%d): %+v\n%s", code, started, out)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(started.Worktree)) })

	// running kiln start again is idempotent and returns existed: true
	out, code = kiln(t, r.Dir, "start", "dark-mode", "--no-fetch", "--base", "main", "--json")
	if code != 0 || !strings.Contains(out, `"existed": true`) {
		t.Fatalf("second start (%d):\n%s", code, out)
	}

	// commit inside the worktree
	wt := gittest.Repo{T: t, Dir: started.Worktree}
	wt.Commit("✨ feat: toggle", map[string]string{"src/theme.css": "dark"})

	out, code = kiln(t, started.Worktree, "checks", "--base", "main", "--run", "--json")
	if code != 0 || !strings.Contains(out, `"css-tokens"`) || !strings.Contains(out, `"passed": true`) {
		t.Fatalf("checks --run (%d):\n%s", code, out)
	}

	_, code = kiln(t, started.Worktree, "verdict", "--base", "main")
	if code != 3 {
		t.Fatalf("verdict with no attestation should exit 3, got %d", code)
	}
	out, code = kiln(t, started.Worktree, "attest", "verify", "VERIFIED", "--base", "main", "--note", "2 predicates")
	if code != 0 || !strings.Contains(out, "VERIFIED") {
		t.Fatalf("attest verify (%d):\n%s", code, out)
	}
	out, code = kiln(t, started.Worktree, "verdict", "--base", "main", "--only", "verify")
	if code != 0 || !strings.Contains(out, "fresh") {
		t.Fatalf("verdict --only verify (%d):\n%s", code, out)
	}
	_, code = kiln(t, started.Worktree, "verdict", "--base", "main")
	if code != 3 {
		t.Fatalf("verdict without review should exit 3, got %d", code)
	}
	out, code = kiln(t, started.Worktree, "attest", "review", "PASS", "--base", "main", "--note", "self")
	if code != 0 || !strings.Contains(out, "PASS") {
		t.Fatalf("attest review (%d):\n%s", code, out)
	}
	out, code = kiln(t, started.Worktree, "verdict", "--base", "main")
	if code != 0 || !strings.Contains(out, "fresh") {
		t.Fatalf("full verdict (%d):\n%s", code, out)
	}

	out, code = kiln(t, r.Dir, "status", "--no-github", "--json")
	if code != 0 || !strings.Contains(out, `"kiln/dark-mode"`) || !strings.Contains(out, `"fresh": true`) || !strings.Contains(out, `"waiting": "pr"`) {
		t.Fatalf("status (%d):\n%s", code, out)
	}
	out, code = kiln(t, r.Dir, "status", "--no-github")
	if code != 0 || !strings.Contains(out, "1 waiting on you") || !strings.Contains(out, "✓ attested") || !strings.Contains(out, "ready for PR") {
		t.Fatalf("status human (%d):\n%s", code, out)
	}

	r.Git("merge", "-q", "--squash", "kiln/dark-mode")
	r.Git("commit", "-q", "-m", "✨ feat: add dark mode to settings (#42)")
	out, code = kiln(t, r.Dir, "release", "plan", "--ref", "main", "--json")
	var plan struct{ Version, Rule string }
	if err := json.Unmarshal([]byte(out), &plan); err != nil || code != 0 || plan.Version != "0.1.0" {
		t.Fatalf("release plan (%d): %+v\n%s", code, plan, out)
	}

	out, code = kiln(t, r.Dir, "update", "--dry-run")
	if code != 0 || !strings.Contains(out, "up to date") {
		t.Fatalf("update (%d):\n%s", code, out)
	}
}

func TestExitCodes(t *testing.T) {
	r := gittest.New(t)
	r.Git("tag", "v0.1.0")
	tests := []struct {
		args []string
		want int
	}{
		{[]string{"version"}, 0},
		{[]string{"--bogus"}, 2},
		{[]string{"nope"}, 2},
		{[]string{"attest", "verify"}, 2},
		{[]string{"attest", "verify", "PASS"}, 2},
		{[]string{"attest", "bogus", "PASS"}, 2},
		{[]string{"verdict"}, 3},                          // no attestation yet
		{[]string{"update"}, 1},                           // not installed
		{[]string{"release", "plan", "--ref", "main"}, 3}, // nothing since v0.1.0
	}
	for _, tt := range tests {
		out, code := kiln(t, r.Dir, tt.args...)
		if code != tt.want {
			t.Errorf("kiln %s = %d, want %d\n%s", strings.Join(tt.args, " "), code, tt.want, out)
		}
	}
	out, code := kiln(t, t.TempDir(), "status")
	if code != 1 || !strings.Contains(out, "not a git repository") {
		t.Errorf("outside a repo: %d %s", code, out)
	}
}
