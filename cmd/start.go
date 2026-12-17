package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pavelsimo/kiln/internal/gitx"
)

var startFlags struct {
	branch  string
	base    string
	noFetch bool
}

type startReport struct {
	Branch   string `json:"branch"`
	Worktree string `json:"worktree"`
	Base     string `json:"base,omitempty"`
	Issue    int    `json:"issue,omitempty"`
	Existed  bool   `json:"existed"`
}

var startCmd = &cobra.Command{
	Use:   "start <slug-or-issue>",
	Short: "Create or reuse an isolated git worktree and branch for a task",
	Long: `Create (or reuse) an isolated git worktree and branch for a task.

Pass a short slug (for example "dark-mode") or an issue number ("42" or "#42").
If a worktree for that branch already exists, kiln prints its path and exits 0.
Exits 3 when worktrees.max_in_flight is already reached.`,
	Example: `  kiln start dark-mode
  kiln start 42
  kiln start "fix login loop" --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		e, err := setup(cmd, false)
		if err != nil {
			return err
		}
		mainRoot, err := e.git.MainWorktree(e.ctx)
		if err != nil {
			mainRoot = e.root
		}
		mg := gitx.New(e.run, mainRoot)

		raw := strings.TrimSpace(args[0])
		var issue int
		slug := ""
		if n, err := parseNumber(raw, "issue"); err == nil {
			issue = n
			slug = itoa(n)
			if is, err := e.gh.Issue(e.ctx, n); err == nil {
				if s := gitx.Slug(is.Title); s != "" {
					slug = itoa(n) + "-" + s
				}
			}
		} else {
			slug = gitx.Slug(raw)
			if slug == "" {
				return usage("can't turn %q into a branch slug", raw)
			}
		}

		branch := startFlags.branch
		if branch == "" {
			branch = strings.ReplaceAll(e.cfg.Conventions.Branch, "{slug}", slug)
		}
		dirName := strings.TrimPrefix(branch, "kiln/")
		dirName = strings.ReplaceAll(dirName, "/", "-")
		wtPath := filepath.Join(e.cfg.WorktreeDir(mainRoot), dirName)

		wts, err := mg.Worktrees(e.ctx)
		if err != nil {
			return err
		}
		active := 0
		for _, w := range wts {
			if w.IsPrimary || w.Prunable {
				continue
			}
			if w.Branch == branch {
				rep := startReport{Branch: branch, Worktree: w.Path, Issue: issue, Existed: true}
				return e.out(rep, func() {
					e.ui.OK("worktree already exists · %s (%s)", relPath(e.root, w.Path), branch)
				})
			}
			active++
		}
		if active >= e.cfg.Worktrees.MaxInFlight {
			return no(fmt.Errorf("%d worktrees already in flight (max %d); finish or remove one first", active, e.cfg.Worktrees.MaxInFlight))
		}

		if !startFlags.noFetch && mg.RemoteURL(e.ctx, "origin") != "" {
			_, _ = mg.Run(e.ctx, "fetch", "--quiet", "origin", "--prune")
		}
		base := startFlags.base
		if base == "" {
			base = mg.BaseRef(e.ctx)
		}

		if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
			return err
		}
		if mg.RefExists(e.ctx, "refs/heads/"+branch) || mg.RefExists(e.ctx, "refs/remotes/origin/"+branch) {
			if _, err := mg.Run(e.ctx, "worktree", "add", wtPath, branch); err != nil {
				return err
			}
		} else {
			if _, err := mg.Run(e.ctx, "worktree", "add", wtPath, "-b", branch, base); err != nil {
				return err
			}
		}

		rep := startReport{Branch: branch, Worktree: wtPath, Base: base, Issue: issue}
		return e.out(rep, func() {
			e.ui.OK("worktree %s · branch %s (from %s)", relPath(e.root, wtPath), branch, base)
		})
	},
}

func relPath(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}

func init() {
	f := startCmd.Flags()
	f.StringVar(&startFlags.branch, "branch", "", "explicit branch name (default: conventions.branch)")
	f.StringVar(&startFlags.base, "base", "", "base ref to branch from (default: origin/<default branch>)")
	f.BoolVar(&startFlags.noFetch, "no-fetch", false, "skip git fetch origin before creating the worktree")
	rootCmd.AddCommand(startCmd)
}
