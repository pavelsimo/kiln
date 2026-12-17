package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/gitx"
	"github.com/pavelsimo/kiln/internal/ui"
	"github.com/pavelsimo/kiln/internal/verdict"
)

var verdictFlags struct {
	ref                string
	base               string
	only               string
	acceptInconclusive bool
}

var verdictCmd = &cobra.Command{
	Use:   "verdict",
	Short: "Say whether the recorded verify and review attestations still hold",
	Long: `Read verify and review attestations from git notes (refs/notes/kiln) and say
whether they still hold for HEAD (or --ref).

An attestation is fresh when it matches the commit SHA, matches the git tree hash,
or matches the git patch-id (a clean rebase).

Exits 3 when verify isn't VERIFIED, review isn't PASS, or either is stale.`,
	Example: `  kiln verdict
  kiln verdict --only verify --json
  kiln verdict --ref origin/kiln/dark-mode`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		e, err := setup(cmd, false)
		if err != nil {
			return err
		}
		if o := verdictFlags.only; o != "" && o != "verify" && o != "review" {
			return usage("--only must be verify or review, got %q", o)
		}
		base := verdictFlags.base
		if base == "" {
			base = e.git.BaseRef(e.ctx)
		}
		rep, err := verdict.Check(e.ctx, e.git, verdict.Options{
			Rev:                verdictFlags.ref,
			Base:               base,
			AcceptInconclusive: verdictFlags.acceptInconclusive,
			Only:               verdictFlags.only,
		})
		if err != nil {
			return err
		}
		if err := e.out(rep, func() { printVerdict(e.ui, rep) }); err != nil {
			return err
		}
		if !rep.Fresh {
			return no(errors.New(""))
		}
		return nil
	},
}

func printVerdict(u *ui.UI, rep verdict.Report) {
	u.Println(u.Dim("head " + gitx.Short(rep.Head)))
	line := func(name string, r *attest.Match, want string) {
		if r == nil {
			u.Fail("%-7s none recorded", name)
			return
		}
		msg := fmt.Sprintf("%-7s %s on %s · %s", name, r.Result, gitx.Short(r.SHA), r.How)
		if r.Note != "" {
			msg += " · " + r.Note
		}
		if r.Fresh && (r.Result == want || (name == "verify" && r.Result == verdict.Inconclusive && verdictFlags.acceptInconclusive)) {
			u.OK("%s", msg)
		} else {
			u.Fail("%s", msg)
		}
	}
	if rep.Only != "review" {
		line("verify", rep.Verify, verdict.Verified)
	}
	if rep.Only != "verify" {
		line("review", rep.Review, verdict.Pass)
	}
	if rep.Fresh {
		u.Println("  " + u.Green("fresh"))
	} else {
		u.Println("  " + u.Red("not fresh: ") + strings.Join(rep.Reasons, "; "))
	}
}

func init() {
	f := verdictCmd.Flags()
	f.StringVar(&verdictFlags.ref, "ref", "HEAD", "the commit to judge")
	f.StringVar(&verdictFlags.base, "base", "", "base ref for patch-id (default: origin/<default branch>)")
	f.StringVar(&verdictFlags.only, "only", "", "judge only one result: verify or review")
	f.BoolVar(&verdictFlags.acceptInconclusive, "accept-inconclusive", false, "count an INCONCLUSIVE verify as passing (a human decision)")
	rootCmd.AddCommand(verdictCmd)
}
