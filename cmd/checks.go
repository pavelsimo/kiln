package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pavelsimo/kiln/internal/checks"
)

var checksFlags struct {
	base string
	run  bool
}

type checksReport struct {
	Base    string         `json:"base"`
	Changed []string       `json:"changed"`
	Checks  []checks.Match `json:"checks"`
	Ran     bool           `json:"ran"`
	Passed  bool           `json:"passed"`
}

var checksCmd = &cobra.Command{
	Use:   "checks",
	Short: "List or run the standing checks that apply to this branch",
	Long: `Match standing checks in .kiln/verify/checks.yaml against files changed on this
branch (git diff --name-only <base>...HEAD).

Pass --run to execute every matching check that defines a run command. Exits 3 if
any blocking check fails.`,
	Example: `  kiln checks
  kiln checks --run
  kiln checks --base origin/main --run --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		e, err := setup(cmd, false)
		if err != nil {
			return err
		}
		base := checksFlags.base
		if base == "" {
			base = e.git.BaseRef(e.ctx)
		}
		changed, err := e.git.ChangedFiles(e.ctx, base, "HEAD")
		if err != nil {
			return err
		}
		cs, err := checks.Load(filepath.Join(e.root, e.cfg.Verify.Dir))
		if err != nil {
			return err
		}
		matched := checks.Apply(cs, changed)
		passed := true
		if checksFlags.run {
			passed = checks.Execute(e.ctx, e.run, e.root, matched)
		}
		rep := checksReport{Base: base, Changed: changed, Checks: matched, Ran: checksFlags.run, Passed: passed}
		if rep.Changed == nil {
			rep.Changed = []string{}
		}
		if rep.Checks == nil {
			rep.Checks = []checks.Match{}
		}
		if err := e.out(rep, func() {
			u := e.ui
			u.Println(u.Dim(fmt.Sprintf("%d files changed since %s · %d of %d standing checks apply", len(changed), base, len(rep.Checks), len(cs))))
			for _, m := range rep.Checks {
				tag := "advisory"
				if m.Blocking {
					tag = "blocking"
				}
				desc := m.Predicate
				if desc == "" {
					desc = m.Run
				}
				if m.Result != nil && m.Result.Ran {
					if m.Result.Passed {
						u.OK("%s  %s  %s", u.Bold(m.ID), u.Dim(tag), desc)
					} else {
						u.Fail("%s  %s  exit %d · %s", u.Bold(m.ID), u.Dim(tag), m.Result.ExitCode, desc)
						if m.Result.Output != "" {
							for _, l := range strings.Split(m.Result.Output, "\n") {
								u.Note("%s", l)
							}
						}
					}
				} else {
					u.Println(fmt.Sprintf("%s  %s  %s", u.Bold(m.ID), u.Dim(tag), desc))
				}
				if len(m.Matched) > 0 {
					u.Note("matched %s", strings.Join(first(m.Matched, 3), ", "))
				}
			}
		}); err != nil {
			return err
		}
		if checksFlags.run && !passed {
			return no(errors.New(""))
		}
		return nil
	},
}

func first(xs []string, n int) []string {
	if len(xs) > n {
		return append(xs[:n:n], fmt.Sprintf("and %d more", len(xs)-n))
	}
	return xs
}

func init() {
	f := checksCmd.Flags()
	f.StringVar(&checksFlags.base, "base", "", "compare against this ref (default: origin/<default branch>)")
	f.BoolVar(&checksFlags.run, "run", false, "execute every matching check that defines a run command")
	rootCmd.AddCommand(checksCmd)
}
