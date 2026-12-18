package status

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/config"
	"github.com/pavelsimo/kiln/internal/ghx"
	"github.com/pavelsimo/kiln/internal/gittest"
	"github.com/pavelsimo/kiln/internal/gitx"
	"github.com/pavelsimo/kiln/internal/run"
)

func TestClassify(t *testing.T) {
	cfg := config.Default()
	green := &PRInfo{Number: 58, Checks: ghx.CheckSummary{Passed: 3, Total: 3}, Mergeable: "MERGEABLE"}
	running := &PRInfo{Number: 57, Checks: ghx.CheckSummary{Passed: 4, Total: 6, Pending: 2}, Mergeable: "MERGEABLE"}
	conflicting := &PRInfo{Number: 59, Checks: ghx.CheckSummary{Passed: 3, Total: 3}, Mergeable: "CONFLICTING"}
	fresh := &Verdict{Verify: attest.Verified, Review: attest.Pass, Fresh: true}
	inconclusive := &Verdict{Verify: attest.Inconclusive, Review: attest.Pass}
	inconclusiveFix := &Verdict{Verify: attest.Inconclusive, Review: attest.Fix}
	notVerified := &Verdict{Verify: attest.NotVerified, Review: attest.Pass}
	reviewFix := &Verdict{Verify: attest.Verified, Review: attest.Fix}
	stale := &Verdict{Verify: StateStale, Review: StateStale}
	unverified := &Verdict{}

	tests := []struct {
		name     string
		autonomy string
		branch   string
		pr       *PRInfo
		verdict  *Verdict
		waiting  string
	}{
		{"gated green fresh", "gated", "kiln/dark-mode", green, fresh, WaitingMerge},
		{"autopilot green fresh", "autopilot", "kiln/dark-mode", green, fresh, ""},
		{"gated green inconclusive", "gated", "kiln/dark-mode", green, inconclusive, WaitingInconclusive},
		{"autopilot green inconclusive", "autopilot", "kiln/dark-mode", green, inconclusive, WaitingInconclusive},
		{"gated green inconclusive with fix", "gated", "kiln/dark-mode", green, inconclusiveFix, ""},
		{"gated green not verified", "gated", "kiln/dark-mode", green, notVerified, ""},
		{"gated green review fix", "gated", "kiln/dark-mode", green, reviewFix, ""},
		{"gated green stale", "gated", "kiln/dark-mode", green, stale, ""},
		{"gated green unverified", "gated", "kiln/dark-mode", green, unverified, ""},
		{"gated green unfetched", "gated", "kiln/dark-mode", green, nil, ""},
		{"gated housekeeping green", "gated", "kiln/retro-2026-04-01", green, nil, WaitingMerge},
		{"autopilot housekeeping green", "autopilot", "kiln/retro-2026-04-01", green, nil, ""},
		{"gated running ci", "gated", "kiln/dark-mode", running, fresh, ""},
		{"gated conflicting", "gated", "kiln/dark-mode", conflicting, fresh, ""},
		{"local worktree fresh", "gated", "kiln/dark-mode", nil, fresh, WaitingPR},
		{"local worktree inconclusive", "autopilot", "kiln/dark-mode", nil, inconclusive, WaitingInconclusive},
		{"local worktree unverified", "gated", "kiln/dark-mode", nil, unverified, ""},
		{"local worktree stale", "gated", "kiln/dark-mode", nil, stale, ""},
		{"local worktree review fix", "gated", "kiln/dark-mode", nil, reviewFix, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.Autonomy = tt.autonomy
			it := Item{Branch: tt.branch, Worktree: "../app.kiln/dark-mode", PR: tt.pr, Verdict: tt.verdict}
			classify(&it, cfg)
			if it.Waiting != tt.waiting || it.Next == "" {
				t.Errorf("waiting = %q (want %q), next = %q", it.Waiting, tt.waiting, it.Next)
			}
		})
	}
}

func TestBuildAttestations(t *testing.T) {
	ctx := context.Background()
	r := gittest.New(t)
	wtRoot := t.TempDir()

	addWT := func(branch, file, content string) *gitx.Git {
		dir := filepath.Join(wtRoot, filepath.Base(branch))
		r.Git("worktree", "add", "-q", "-b", branch, dir, "main")
		wt := gittest.Repo{T: t, Dir: dir}
		wt.Commit("✨ feat: "+branch, map[string]string{file: content})
		return gitx.New(run.Exec{}, dir)
	}

	// 1. Fresh VERIFIED + PASS -> waiting "pr"
	gFresh := addWT("kiln/fresh", "a.txt", "1")
	if _, err := attest.Write(ctx, gFresh, attest.KindVerify, attest.Verified, "HEAD", "main", "ok"); err != nil {
		t.Fatal(err)
	}
	if _, err := attest.Write(ctx, gFresh, attest.KindReview, attest.Pass, "HEAD", "main", "ok"); err != nil {
		t.Fatal(err)
	}

	// 2. INCONCLUSIVE + PASS -> waiting "inconclusive"
	gInc := addWT("kiln/inc", "b.txt", "1")
	if _, err := attest.Write(ctx, gInc, attest.KindVerify, attest.Inconclusive, "HEAD", "main", "no browser"); err != nil {
		t.Fatal(err)
	}
	if _, err := attest.Write(ctx, gInc, attest.KindReview, attest.Pass, "HEAD", "main", "ok"); err != nil {
		t.Fatal(err)
	}

	// 3. Stale after a follow-up commit -> waiting ""
	gStale := addWT("kiln/stale", "c.txt", "1")
	if _, err := attest.Write(ctx, gStale, attest.KindVerify, attest.Verified, "HEAD", "main", "ok"); err != nil {
		t.Fatal(err)
	}
	if _, err := attest.Write(ctx, gStale, attest.KindReview, attest.Pass, "HEAD", "main", "ok"); err != nil {
		t.Fatal(err)
	}
	(&gittest.Repo{T: t, Dir: gStale.Dir}).Commit("🐛 fix: follow-up", map[string]string{"c.txt": "2"})

	// 4. Unverified -> waiting ""
	_ = addWT("kiln/wip", "d.txt", "1")

	rep, err := Build(ctx, nil, gitx.New(run.Exec{}, r.Dir), r.Dir, "acme/app", config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if got := rep.WaitingOnYou(); got != 2 {
		t.Fatalf("WaitingOnYou = %d, want 2 (work: %+v)", got, rep.Work)
	}

	byBranch := map[string]Item{}
	for _, it := range rep.Work {
		byBranch[it.Branch] = it
	}

	if it := byBranch["kiln/fresh"]; it.Verdict == nil || !it.Verdict.Fresh || it.Waiting != WaitingPR {
		t.Errorf("fresh item: %+v (verdict=%+v)", it, it.Verdict)
	}
	if it := byBranch["kiln/inc"]; it.Verdict == nil || it.Verdict.Verify != attest.Inconclusive || it.Verdict.Review != attest.Pass || it.Verdict.Fresh || it.Waiting != WaitingInconclusive {
		t.Errorf("inc item: %+v (verdict=%+v)", it, it.Verdict)
	}
	if it := byBranch["kiln/stale"]; it.Verdict == nil || it.Verdict.Verify != StateStale || it.Verdict.Review != StateStale || it.Waiting != "" {
		t.Errorf("stale item: %+v (verdict=%+v)", it, it.Verdict)
	}
	if it := byBranch["kiln/wip"]; it.Verdict == nil || it.Verdict.Verify != "" || it.Verdict.Review != "" || it.Verdict.Fresh || it.Waiting != "" {
		t.Errorf("wip item: %+v (verdict=%+v)", it, it.Verdict)
	}
	// Waiting items sort ahead of non-waiting items.
	if rep.Work[0].Waiting == "" || rep.Work[1].Waiting == "" || rep.Work[2].Waiting != "" {
		t.Errorf("waiting items should sort first: %+v", rep.Work)
	}

	// Running status from inside an attested worktree must not mark unverified siblings stale.
	fromWT, err := Build(ctx, nil, gFresh, gFresh.Dir, "acme/app", config.Default())
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range fromWT.Work {
		if it.Branch == "kiln/wip" && (it.Verdict == nil || it.Verdict.Verify != "" || it.Verdict.Review != "") {
			t.Errorf("running inside attested worktree leaked note onto kiln/wip: %+v", it.Verdict)
		}
	}
}
