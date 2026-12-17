// Package status summarizes active worktrees and open PRs.
package status

import (
	"context"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/pavelsimo/kiln/internal/config"
	"github.com/pavelsimo/kiln/internal/ghx"
	"github.com/pavelsimo/kiln/internal/gitx"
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

// Item is one active branch, worktree, or open PR.
type Item struct {
	Branch   string  `json:"branch"`
	Title    string  `json:"title"`
	Worktree string  `json:"worktree,omitempty"`
	PR       *PRInfo `json:"pr,omitempty"`
	Waiting  string  `json:"waiting,omitempty"` // "" or "merge"
	Next     string  `json:"next"`
}

// Report is the full status view.
type Report struct {
	Repo        string   `json:"repo"`
	Autonomy    string   `json:"autonomy"`
	MaxInFlight int      `json:"max_in_flight"`
	Work        []Item   `json:"work"`
	Stale       []string `json:"stale_worktrees,omitempty"`
}

// WaitingOnYou counts items waiting for human approval.
func (r Report) WaitingOnYou() int {
	n := 0
	for _, it := range r.Work {
		if it.Waiting != "" {
			n++
		}
	}
	return n
}

// Build reads open PRs and git worktrees. Works even without GitHub if gh is nil.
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
	}

	for _, it := range byBranch {
		classify(it, cfg)
		rep.Work = append(rep.Work, *it)
	}
	sort.Slice(rep.Work, func(i, j int) bool {
		a, b := rep.Work[i], rep.Work[j]
		if a.Waiting != b.Waiting {
			return a.Waiting != ""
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

func classify(it *Item, cfg config.Config) {
	if it.PR == nil {
		it.Next = "continue in " + it.Worktree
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
	default:
		if cfg.GateActive("merge", "M") {
			it.Waiting = "merge"
			it.Next = "kiln ready " + prNum + ", then kiln merge " + prNum
		} else {
			it.Next = "kiln merge " + prNum
		}
	}
}

func relTo(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}
