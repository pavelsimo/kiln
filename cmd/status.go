package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pavelsimo/kiln/internal/ghx"
	"github.com/pavelsimo/kiln/internal/status"
	"github.com/pavelsimo/kiln/internal/ui"
)

var statusNoGitHub bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show active worktrees, open PRs, and what's ready to merge",
	Long:  `Show active worktrees, open PRs and their CI checks, and what is waiting on you. Writes nothing, so it's safe anywhere.`,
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
		head += fmt.Sprintf(" · %d ready to merge", w)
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
		ci := ""
		if it.PR != nil {
			pr = fmt.Sprintf("PR #%d", it.PR.Number)
			c := it.PR.Checks
			switch {
			case c.Total == 0:
				ci = u.Dim("no checks")
			case c.Failing > 0:
				ci = u.Red(fmt.Sprintf("✗ CI %d failing", c.Failing))
			case c.Pending > 0:
				ci = u.Yellow(fmt.Sprintf("● CI %d/%d", c.Passed, c.Total))
			default:
				ci = u.Green("✓ green")
			}
		}
		cols := []string{ui.Pad(pr, 7), ui.Pad(title, width)}
		if ci != "" {
			cols = append(cols, ci)
		}
		if it.Waiting == "merge" {
			cols = append(cols, "·", u.Ember("ready to merge"))
		} else if it.Worktree != "" && it.PR == nil {
			cols = append(cols, u.Dim(it.Worktree))
		}
		u.Println(strings.Join(cols, " "))
	}
	if len(rep.Stale) > 0 {
		u.Println(u.Dim("stale    " + strings.Join(rep.Stale, ", ") + " (git worktree prune)"))
	}
}

func init() {
	statusCmd.Flags().BoolVar(&statusNoGitHub, "no-github", false, "show local worktrees only, without calling gh")
	rootCmd.AddCommand(statusCmd)
}
