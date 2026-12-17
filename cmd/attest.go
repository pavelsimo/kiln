package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/gitx"
)

var attestFlags struct {
	ref  string
	base string
	note string
}

var attestCmd = &cobra.Command{
	Use:   "attest <verify|review> <result>",
	Short: "Record a verify or review result on the current commit",
	Long: `Attach a verify or review attestation to HEAD (or --ref) in git notes (refs/notes/kiln).

Verify results: VERIFIED, NOT VERIFIED, INCONCLUSIVE.
Review results: PASS, FIX.

Notes live in git's notes ref rather than tracked files, so recording an attestation
adds zero files and zero extra commits to your branch.`,
	Example: `  kiln attest verify VERIFIED --note "4/4 predicates, self"
  kiln attest review PASS --note "independent reviewer"
  kiln attest verify "NOT VERIFIED" --note "P2 failed"`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		e, err := setup(cmd, false)
		if err != nil {
			return err
		}
		kind := strings.ToLower(strings.TrimSpace(args[0]))
		result := args[1]
		if _, err := attest.ValidateResult(kind, result); err != nil {
			return usage("%s", err.Error())
		}
		base := attestFlags.base
		if base == "" {
			base = e.git.BaseRef(e.ctx)
		}
		rec, err := attest.Write(e.ctx, e.git, kind, result, attestFlags.ref, base, attestFlags.note)
		if err != nil {
			return err
		}
		return e.out(rec, func() {
			norm := attest.Normalize(result)
			msg := kind + " " + norm + " on " + gitx.Short(rec.SHA)
			if attestFlags.note != "" {
				msg += " · " + attestFlags.note
			}
			e.ui.OK("%s", msg)
		})
	},
}

func init() {
	f := attestCmd.Flags()
	f.StringVar(&attestFlags.ref, "ref", "HEAD", "the commit to attest")
	f.StringVar(&attestFlags.base, "base", "", "base ref for patch-id (default: origin/<default branch>)")
	f.StringVarP(&attestFlags.note, "note", "m", "", "short summary of what ran or who reviewed")
	rootCmd.AddCommand(attestCmd)
}
