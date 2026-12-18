// Package status summarizes active worktrees and open PRs.
package status

import (
	"context"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/config"
	"github.com/pavelsimo/kiln/internal/ghx"
	"github.com/pavelsimo/kiln/internal/gitx"
	"github.com/pavelsimo/kiln/internal/verdict"
)

// VerdictState and Waiting constants shared by status and CLI output.
const (
	StateStale          = "stale"
	WaitingMerge        = "merge"
	WaitingInconclusive = "inconclusive"
	WaitingPR           = "pr"
)

// PRInfo summarizes a pull request.
type PRInfo struct {
	Number    int              `json:"number"`
	Title     string           `json:"title"`
	Checks    ghx.CheckSummary `json:"checks"`
	Mergeable string           `json:"mergeable"`
	Review    string           `json:"review_decision,omitempty"`
	Draft     bool             `json:"draft,omitempty"`
}

// Verdict summarizes local verify and review attestations for an item's head commit.
type Verdict struct {
	Verify string `json:"verify,omitempty"` // VERIFIED, NOT VERIFIED, INCONCLUSIVE, or "stale"
	Review string `json:"review,omitempty"` // PASS, FIX, or "stale"
	Fresh  bool   `json:"fresh"`            // true when verify is fresh VERIFIED and review is fresh PASS
}

// Item is one active branch, worktree, or open PR.
type Item struct {
	Branch   string   `json:"branch"`
	Title    string   `json:"title"`
	Worktree string   `json:"worktree,omitempty"`
	PR       *PRInfo  `json:"pr,omitempty"`
	Verdict  *Verdict `json:"verdict,omitempty"`
	Waiting  string   `json:"waiting,omitempty"` // "", "merge", "inconclusive", or "pr"
	Next     string   `json:"next"`
}

// Report is the full status view.
type Report struct {
	Repo        string   `json:"repo"`
	Autonomy    string   `json:"autonomy"`
	MaxInFlight int      `json:"max_in_flight"`
	Work        []Item   `json:"work"`
	Stale       []string `json:"stale_worktrees,omitempty"`
}

// WaitingOnYou counts items waiting for human approval or judgment.
func (r Report) WaitingOnYou() int {
	n := 0
	for _, it := range r.Work {
		if it.Waiting != "" {
			n++
		}
	}
	return n
}

// Build reads open PRs, git worktrees, and local attestations. Works even without GitHub if gh is nil.
func Build(ctx context.Context, gh *ghx.GH, g *gitx.Git, root, repo string, cfg config.Config) (Report, error) {
	rep := Report{
		Repo:        repo,
		Autonomy:    cfg.Autonomy,
		MaxInFlight: cfg.Worktrees.MaxInFlight,
		Work:        []Item{},
	}
	var prs []ghx.PR
	if gh != nil {
		var err error
		if prs, err = gh.OpenPRs(ctx); err != nil {
			return rep, err
		}
	}
	wts, _ := g.Worktrees(ctx)

	type revTarget struct {
		sha  string
		base string
	}
	targets := map[string]revTarget{}
	byBranch := map[string]*Item{}
	for _, p := range prs {
		s := ghx.Summarize(p.StatusCheckRollup)
		byBranch[p.HeadRefName] = &Item{
			Branch: p.HeadRefName,
			Title:  p.Title,
			PR: &PRInfo{
				Number:    p.Number,
				Title:     p.Title,
				Checks:    s,
				Mergeable: p.Mergeable,
				Review:    p.ReviewDecision,
				Draft:     p.IsDraft,
			},
		}
		if p.HeadRefOid != "" {
			targets[p.HeadRefName] = revTarget{sha: p.HeadRefOid, base: p.BaseRefName}
		}
	}
	for _, w := range wts {
		if w.IsPrimary {
			continue
		}
		if w.Prunable {
			rep.Stale = append(rep.Stale, relTo(root, w.Path))
			continue
		}
		if w.Branch == "" {
			continue
		}
		if it, ok := byBranch[w.Branch]; ok {
			it.Worktree = relTo(root, w.Path)
			continue
		}
		byBranch[w.Branch] = &Item{
			Branch:   w.Branch,
			Title:    w.Branch,
			Worktree: relTo(root, w.Path),
		}
		if w.Head != "" {
			targets[w.Branch] = revTarget{sha: w.Head}
		}
	}

	var defaultBase string
	if len(byBranch) > 0 {
		defaultBase = g.BaseRef(ctx)
	}

	for _, it := range byBranch {
		if !gitx.IsHousekeepingBranch(it.Branch) {
			if t, ok := targets[it.Branch]; ok && t.sha != "" && g.RefExists(ctx, t.sha) {
				base := defaultBase
				if t.base != "" && g.RefExists(ctx, "origin/"+t.base) {
					base = "origin/" + t.base
				}
				if v, err := verdict.Check(ctx, g, verdict.Options{Rev: t.sha, Base: base, Branch: it.Branch}); err == nil {
					it.Verdict = summarizeVerdict(v)
				}
			}
		}
		classify(it, cfg)
		rep.Work = append(rep.Work, *it)
	}
	sort.Slice(rep.Work, func(i, j int) bool {
		a, b := rep.Work[i], rep.Work[j]
		if pa, pb := waitingPriority(a.Waiting), waitingPriority(b.Waiting); pa != pb {
			return pa < pb
		}
		if (a.PR != nil) != (b.PR != nil) {
			return a.PR != nil
		}
		if a.PR != nil && b.PR != nil {
			return a.PR.Number < b.PR.Number
		}
		return a.Branch < b.Branch
	})
	return rep, nil
}

func summarizeVerdict(r verdict.Report) *Verdict {
	v := &Verdict{Fresh: r.Fresh}
	if r.Verify != nil {
		if r.Verify.Fresh {
			v.Verify = r.Verify.Result
		} else {
			v.Verify = StateStale
		}
	}
	if r.Review != nil {
		if r.Review.Fresh {
			v.Review = r.Review.Result
		} else {
			v.Review = StateStale
		}
	}
	return v
}

func waitingPriority(w string) int {
	switch w {
	case WaitingMerge:
		return 0
	case WaitingInconclusive:
		return 1
	case WaitingPR:
		return 2
	default:
		return 3
	}
}

func classify(it *Item, cfg config.Config) {
	if it.PR == nil {
		classifyWorktree(it)
		return
	}
	prNum := strconv.Itoa(it.PR.Number)
	switch {
	case it.PR.Draft:
		it.Next = "gh pr ready " + prNum
	case strings.EqualFold(it.PR.Mergeable, "CONFLICTING"):
		it.Next = "rebase PR #" + prNum
	case it.PR.Checks.Failing > 0:
		it.Next = "fix CI on PR #" + prNum
	case it.PR.Checks.Pending > 0:
		it.Next = "wait for CI on PR #" + prNum
	case strings.EqualFold(it.PR.Review, "CHANGES_REQUESTED"):
		it.Next = "address review on PR #" + prNum
	case gitx.IsHousekeepingBranch(it.Branch):
		classifyReadyPR(it, cfg, prNum)
	case it.Verdict == nil:
		it.Next = "kiln ready " + prNum
	case it.Verdict.Fresh:
		classifyReadyPR(it, cfg, prNum)
	case it.Verdict.Verify == attest.Inconclusive && it.Verdict.Review == attest.Pass:
		it.Waiting = WaitingInconclusive
		it.Next = "review INCONCLUSIVE, then kiln merge " + prNum + " --accept-inconclusive"
	case it.Verdict.Verify == attest.NotVerified:
		it.Next = "fix verification findings on PR #" + prNum
	case it.Verdict.Review == attest.Fix:
		it.Next = "fix review findings on PR #" + prNum
	case it.Verdict.Verify != attest.Verified && it.Verdict.Verify != attest.Inconclusive:
		it.Next = "run /kiln-verify on PR #" + prNum
	default:
		it.Next = "run /kiln-review on PR #" + prNum
	}
}

func classifyReadyPR(it *Item, cfg config.Config, prNum string) {
	if cfg.GateActive("merge", "M") {
		it.Waiting = WaitingMerge
		it.Next = "kiln ready " + prNum + ", then kiln merge " + prNum
		return
	}
	it.Next = "kiln merge " + prNum
}

func classifyWorktree(it *Item) {
	if it.Verdict == nil {
		it.Next = "continue in " + it.Worktree
		return
	}
	switch {
	case it.Verdict.Fresh:
		it.Waiting = WaitingPR
		it.Next = "open PR from " + it.Worktree
	case it.Verdict.Verify == attest.Inconclusive && it.Verdict.Review == attest.Pass:
		it.Waiting = WaitingInconclusive
		it.Next = "review INCONCLUSIVE in " + it.Worktree
	case it.Verdict.Verify == attest.NotVerified:
		it.Next = "fix verification findings in " + it.Worktree
	case it.Verdict.Review == attest.Fix:
		it.Next = "fix review findings in " + it.Worktree
	case it.Verdict.Verify == attest.Verified || it.Verdict.Verify == attest.Inconclusive:
		it.Next = "run /kiln-review in " + it.Worktree
	case it.Verdict.Verify == StateStale || it.Verdict.Review != "":
		it.Next = "run /kiln-verify in " + it.Worktree
	default:
		it.Next = "continue in " + it.Worktree
	}
}

func relTo(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}
