package attest

import (
	"context"
	"testing"

	"github.com/pavelsimo/kiln/internal/gittest"
	"github.com/pavelsimo/kiln/internal/gitx"
	"github.com/pavelsimo/kiln/internal/run"
)

func TestWriteReadAndResolve(t *testing.T) {
	ctx := context.Background()
	r := gittest.New(t)
	r.Git("checkout", "-q", "-b", "kiln/dark-mode")
	sha := r.Commit("✨ feat: add dark mode", map[string]string{"theme.css": "dark"})
	g := gitx.New(run.Exec{}, r.Dir)

	if _, err := Write(ctx, g, KindVerify, "VERIFIED", "HEAD", "main", "4/4 predicates"); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(ctx, g, KindReview, "PASS", "HEAD", "main", "self"); err != nil {
		t.Fatal(err)
	}

	// Fast path: exact SHA match preserves both verify and review.
	v, rev, err := Resolve(ctx, g, sha, "main", "")
	if err != nil {
		t.Fatal(err)
	}
	if v == nil || !v.Fresh || v.How != "same-sha" || v.Result != Verified || v.Note != "4/4 predicates" {
		t.Fatalf("unexpected verify match: %+v", v)
	}
	if rev == nil || !rev.Fresh || rev.How != "same-sha" || rev.Result != Pass {
		t.Fatalf("unexpected review match: %+v", rev)
	}

	// Clean rebase preserves freshness via patch-id.
	r.Git("checkout", "-q", "main")
	r.Commit("🐛 fix: unrelated", map[string]string{"other.go": "ok"})
	r.Git("checkout", "-q", "kiln/dark-mode")
	r.Git("rebase", "-q", "main")
	rebased, err := g.RevParse(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	v, rev, err = Resolve(ctx, g, rebased, "main", "")
	if err != nil {
		t.Fatal(err)
	}
	if v == nil || !v.Fresh || v.How != "patch-id" || rev == nil || !rev.Fresh || rev.How != "patch-id" {
		t.Fatalf("want patch-id freshness after rebase, got verify=%+v review=%+v", v, rev)
	}

	// Code change makes both stale.
	edited := r.Commit("✨ feat: change css", map[string]string{"theme.css": "darker"})
	v, rev, err = Resolve(ctx, g, edited, "main", "")
	if err != nil {
		t.Fatal(err)
	}
	if v == nil || v.Fresh || v.How != "stale" || rev == nil || rev.Fresh || rev.How != "stale" {
		t.Fatalf("want stale after code edit, got verify=%+v review=%+v", v, rev)
	}

	// Resolving an unrelated commit while on an attested branch must not bleed this branch's notes.
	r.Git("checkout", "-q", "-b", "kiln/other", "main")
	other := r.Commit("✨ feat: other", map[string]string{"other.txt": "1"})
	r.Git("checkout", "-q", "kiln/dark-mode")
	v, rev, err = Resolve(ctx, g, other, "main", "kiln/other")
	if err != nil {
		t.Fatal(err)
	}
	if v != nil || rev != nil {
		t.Fatalf("unrelated branch leaked notes: verify=%+v review=%+v", v, rev)
	}
}

func TestValidateResult(t *testing.T) {
	if got, err := ValidateResult("verify", "not_verified"); err != nil || got != NotVerified {
		t.Fatalf("got %q %v", got, err)
	}
	if got, err := ValidateResult("review", "pass"); err != nil || got != Pass {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := ValidateResult("verify", "PASS"); err == nil {
		t.Fatal("PASS should not be valid for verify")
	}
	if _, err := ValidateResult("bogus", "PASS"); err == nil {
		t.Fatal("bogus kind should fail")
	}
}
