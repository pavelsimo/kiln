package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/ghx"
	"github.com/pavelsimo/kiln/internal/gitx"
	"github.com/pavelsimo/kiln/internal/status"
	"github.com/pavelsimo/kiln/internal/ui"
)

var statusNoGitHub bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show active worktrees, open PRs, attestations, and what's waiting on you",
	Long:  `Show active worktrees, open PRs, CI checks, local attestations, and what is waiting on you. Writes nothing, so it's safe anywhere.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		e, err := setup(cmd, false)
		if err != nil {
			return err
		}
		var gh *ghx.GH
		repo := filepath.Base(e.root)
		if !statusNoGitHub {
			if r, err := e.repoName(); err == nil {
				repo = r
				gh = e.gh
			}
		}
		rep, err := status.Build(e.ctx, gh, e.git, e.root, repo, e.cfg)
		if err != nil {
			return err
		}
		return e.out(rep, func() { printStatus(e.ui, rep) })
	},
}

func printStatus(u *ui.UI, rep status.Report) {
	head := fmt.Sprintf("KILN · %s · %d active", rep.Repo, len(rep.Work))
	if w := rep.WaitingOnYou(); w > 0 {
		head += fmt.Sprintf(" · %d waiting on you", w)
	}
	u.Println(u.Ember(head))
	if len(rep.Work) == 0 {
		u.Println(u.Dim("nothing in flight"))
	}
	width := 0
	for _, it := range rep.Work {
		width = max(width, len([]rune(it.Title)))
	}
	width = min(width, 38)
	for _, it := range rep.Work {
		title := it.Title
		if r := []rune(title); len(r) > width {
			title = string(r[:width-1]) + "…"
		}
		pr := "no PR"
		var parts []string
		if it.PR != nil {
			pr = fmt.Sprintf("PR #%d", it.PR.Number)
			c := it.PR.Checks
			switch {
			case c.Total == 0:
				parts = append(parts, u.Dim("no checks"))
			case c.Failing > 0:
				parts = append(parts, u.Red(fmt.Sprintf("✗ CI %d failing", c.Failing)))
			case c.Pending > 0:
				parts = append(parts, u.Yellow(fmt.Sprintf("● CI %d/%d", c.Passed, c.Total)))
			default:
				parts = append(parts, u.Green("✓ green"))
			}
		}
		if badge := verdictBadge(u, it); badge != "" {
			parts = append(parts, badge)
		}
		if w := waitingLabel(u, it.Waiting); w != "" {
			parts = append(parts, w)
		}
		if it.Worktree != "" && it.PR == nil {
			parts = append(parts, u.Dim(it.Worktree))
		}
		cols := []string{ui.Pad(pr, 7), ui.Pad(title, width)}
		if len(parts) > 0 {
			cols = append(cols, strings.Join(parts, " · "))
		}
		u.Println(strings.Join(cols, " "))
	}
	if len(rep.Stale) > 0 {
		u.Println(u.Dim("stale    " + strings.Join(rep.Stale, ", ") + " (git worktree prune)"))
	}
}

func verdictBadge(u *ui.UI, it status.Item) string {
	v := it.Verdict
	if v == nil {
		if it.PR != nil && !gitx.IsHousekeepingBranch(it.Branch) {
			return u.Dim("not fetched")
		}
		return ""
	}
	switch {
	case v.Fresh:
		return u.Green("✓ attested")
	case v.Verify == attest.Inconclusive && v.Review == attest.Pass:
		return u.Yellow("! inconclusive")
	case v.Verify == attest.NotVerified:
		return u.Red("✗ not verified")
	case v.Review == attest.Fix:
		return u.Red("✗ review fix")
	case v.Verify == status.StateStale || v.Review == status.StateStale:
		return u.Yellow("● stale")
	case v.Verify == attest.Verified || v.Verify == attest.Inconclusive:
		return u.Yellow("● needs review")
	case v.Verify == "" && v.Review == "":
		return u.Dim("unverified")
	default:
		return u.Yellow("● needs verify")
	}
}

func waitingLabel(u *ui.UI, waiting string) string {
	switch waiting {
	case status.WaitingMerge:
		return u.Ember("ready to merge")
	case status.WaitingInconclusive:
		return u.Ember("accept inconclusive?")
	case status.WaitingPR:
		return u.Ember("ready for PR")
	default:
		return ""
	}
}

func init() {
	statusCmd.Flags().BoolVar(&statusNoGitHub, "no-github", false, "show local worktrees only, without calling gh")
	rootCmd.AddCommand(statusCmd)
}
