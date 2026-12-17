package verdict

import (
	"context"
	"testing"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/gittest"
	"github.com/pavelsimo/kiln/internal/gitx"
	"github.com/pavelsimo/kiln/internal/run"
)

func setup(t *testing.T) (*gittest.Repo, *gitx.Git, string) {
	r := gittest.New(t)
	r.Git("checkout", "-q", "-b", "kiln/dark-mode")
	sha := r.Commit("✨ feat: add toggle", map[string]string{"src/theme.css": "dark"})
	return r, gitx.New(run.Exec{}, r.Dir), sha
}

func check(t *testing.T, g *gitx.Git, opts Options) Report {
	t.Helper()
	if opts.Rev == "" {
		opts.Rev = "HEAD"
	}
	if opts.Base == "" {
		opts.Base = "main"
	}
	rep, err := Check(context.Background(), g, opts)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func attestBoth(t *testing.T, g *gitx.Git, vRes, rRes string) {
	t.Helper()
	ctx := context.Background()
	if vRes != "" {
		if _, err := attest.Write(ctx, g, attest.KindVerify, vRes, "HEAD", "main", ""); err != nil {
			t.Fatal(err)
		}
	}
	if rRes != "" {
		if _, err := attest.Write(ctx, g, attest.KindReview, rRes, "HEAD", "main", ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFreshOnSameSHA(t *testing.T) {
	_, g, sha := setup(t)
	attestBoth(t, g, Verified, Pass)
	rep := check(t, g, Options{})
	if !rep.Fresh || rep.Verify.How != "same-sha" || rep.Verify.SHA != sha {
		t.Fatalf("want fresh via same-sha, got %+v %+v", rep, rep.Verify)
	}
}

func TestStaleAfterCodeChange(t *testing.T) {
	r, g, _ := setup(t)
	attestBoth(t, g, Verified, Pass)
	r.Commit("✨ feat: one more thing", map[string]string{"src/other.ts": "x"})
	rep := check(t, g, Options{})
	if rep.Fresh || rep.Verify.Fresh || rep.Verify.How != "stale" {
		t.Fatalf("want stale, got %+v", rep.Verify)
	}
}

func TestFreshAfterRebase(t *testing.T) {
	r, g, _ := setup(t)
	attestBoth(t, g, Verified, Pass)
	r.Git("checkout", "-q", "main")
	r.Commit("🐛 fix: unrelated", map[string]string{"server/x.go": "y"})
	r.Git("checkout", "-q", "kiln/dark-mode")
	r.Git("rebase", "-q", "main")
	rep := check(t, g, Options{})
	if !rep.Fresh || rep.Verify.How != "patch-id" {
		t.Fatalf("want fresh via patch-id, got %+v", rep.Verify)
	}
}

func TestResults(t *testing.T) {
	_, g, _ := setup(t)
	attestBoth(t, g, Inconclusive, Pass)
	if rep := check(t, g, Options{}); rep.Fresh {
		t.Fatal("INCONCLUSIVE should not pass")
	}
	if rep := check(t, g, Options{AcceptInconclusive: true}); !rep.Fresh {
		t.Fatalf("accepted INCONCLUSIVE should pass: %v", rep.Reasons)
	}
	attestBoth(t, g, Verified, Fix)
	if rep := check(t, g, Options{}); rep.Fresh {
		t.Fatal("FIX should not pass")
	}
	if rep := check(t, g, Options{Only: "verify"}); !rep.Fresh {
		t.Fatalf("--only verify should ignore review: %v", rep.Reasons)
	}
}

func TestNoAttestation(t *testing.T) {
	_, g, _ := setup(t)
	rep := check(t, g, Options{})
	if rep.Fresh || len(rep.Reasons) != 2 {
		t.Fatalf("want not fresh with 2 reasons, got %+v", rep)
	}
}
