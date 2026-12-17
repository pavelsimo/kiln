package checks

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/pavelsimo/kiln/internal/run"
)

const file = `
- id: migrations-reversible
  when: { paths: ["db/migrations/**"] }
  run: echo migrate ok
  predicate: rollback one step, then migrate again
  blocking: true
- id: tokens-only
  when: { paths: ["src/**/*.css", "src/**/*.tsx"] }
  run: exit 1
  predicate: pnpm lint:tokens exits 0
  blocking: false
- id: always
  predicate: pnpm build exits 0
`

func load(t *testing.T, body string) ([]Check, error) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, File), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(dir)
}

func TestApplyAndExecute(t *testing.T) {
	cs, err := load(t, file)
	if err != nil {
		t.Fatal(err)
	}
	ms := Apply(cs, []string{"src/features/settings/Theme.tsx", "README.md"})
	if len(ms) != 2 || ms[0].ID != "tokens-only" || ms[1].ID != "always" {
		t.Fatalf("got %+v", ms)
	}
	// advisory failure still returns passed=true
	if ok := Execute(context.Background(), run.Exec{}, t.TempDir(), ms); !ok {
		t.Fatal("advisory check failure should not fail Execute")
	}
	if !ms[0].Result.Ran || ms[0].Result.Passed || ms[0].Result.ExitCode != 1 {
		t.Fatalf("unexpected advisory result: %+v", ms[0].Result)
	}
	if ms[1].Result.Ran {
		t.Fatal("check without run command should not execute")
	}

	// blocking pass
	m := Apply(cs, []string{"db/migrations/2026/001.sql"})
	if len(m) != 2 || m[0].ID != "migrations-reversible" || !m[0].Blocking {
		t.Fatalf("got %+v", m)
	}
	if ok := Execute(context.Background(), run.Exec{}, t.TempDir(), m); !ok || !m[0].Result.Passed {
		t.Fatalf("blocking passing check failed: %+v", m[0].Result)
	}

	// blocking failure returns false
	m[0].Run = "echo boom >&2; exit 2"
	if ok := Execute(context.Background(), run.Exec{}, t.TempDir(), m); ok || m[0].Result.ExitCode != 2 {
		t.Fatalf("blocking failing check should return false: ok=%v res=%+v", ok, m[0].Result)
	}
}

func TestLoadErrors(t *testing.T) {
	if cs, err := Load(t.TempDir()); err != nil || cs != nil {
		t.Fatalf("missing file should mean no checks, got %v %v", cs, err)
	}
	if _, err := load(t, "- predicate: x\n"); err == nil {
		t.Fatal("want error for a missing id")
	}
	if _, err := load(t, "- id: a\n  run: true\n- id: a\n  run: true\n"); err == nil {
		t.Fatal("want error for a duplicate id")
	}
	if _, err := load(t, "- id: a\n"); err == nil {
		t.Fatal("want error when neither run nor predicate is set")
	}
	if _, err := load(t, "- id: a\n  run: true\n  when: { paths: ['src/[x'] }\n"); err == nil {
		t.Fatal("want error for a bad glob")
	}
	if cs, err := load(t, "# only comments\n[]\n"); err != nil || len(cs) != 0 {
		t.Fatalf("empty list: %v %v", cs, err)
	}
}
