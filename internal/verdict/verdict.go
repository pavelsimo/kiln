// Package verdict decides whether recorded verify and review attestations still hold for a commit.
package verdict

import (
	"context"
	"fmt"

	"github.com/pavelsimo/kiln/internal/attest"
	"github.com/pavelsimo/kiln/internal/gitx"
)

// Passing and failing result constants re-exported for callers.
const (
	Verified     = attest.Verified
	NotVerified  = attest.NotVerified
	Inconclusive = attest.Inconclusive
	Pass         = attest.Pass
	Fix          = attest.Fix
)

// Report is the answer to "do the verify and review attestations still hold?".
type Report struct {
	Head    string        `json:"head"`
	Verify  *attest.Match `json:"verify"`
	Review  *attest.Match `json:"review"`
	Only    string        `json:"only,omitempty"`
	Fresh   bool          `json:"fresh"`
	Reasons []string      `json:"reasons,omitempty"`
}

// Options control Check.
type Options struct {
	Rev                string // the commit to judge (default HEAD)
	Base               string // the target branch for patch-id comparison
	Branch             string // branch name for stale-note lookup (default current branch when Rev is HEAD)
	AcceptInconclusive bool   // let INCONCLUSIVE verify count as passing
	Only               string // "", "verify" or "review"
}

// Check resolves attestations in refs/notes/kiln for opts.Rev and judges whether they pass.
func Check(ctx context.Context, g *gitx.Git, opts Options) (Report, error) {
	rev := opts.Rev
	if rev == "" {
		rev = "HEAD"
	}
	head, err := g.RevParse(ctx, rev)
	if err != nil {
		return Report{}, fmt.Errorf("can't resolve %s", rev)
	}
	v, r, err := attest.Resolve(ctx, g, head, opts.Base, opts.Branch)
	if err != nil {
		return Report{}, err
	}
	rep := Report{Head: head, Verify: v, Review: r, Only: opts.Only, Fresh: true}
	fail := func(msg string) {
		rep.Fresh = false
		rep.Reasons = append(rep.Reasons, msg)
	}
	switch {
	case opts.Only == "review":
	case v == nil:
		fail("no verify attestation recorded (run kiln attest verify VERIFIED)")
	case !v.Fresh:
		fail(fmt.Sprintf("verify ran on %s, which no longer matches head", gitx.Short(v.SHA)))
	case v.Result == Inconclusive && opts.AcceptInconclusive:
	case v.Result != Verified:
		fail("verify result is " + v.Result)
	}
	switch {
	case opts.Only == "verify":
	case r == nil:
		fail("no review attestation recorded (run kiln attest review PASS)")
	case !r.Fresh:
		fail(fmt.Sprintf("review ran on %s, which no longer matches head", gitx.Short(r.SHA)))
	case r.Result != Pass:
		fail("review result is " + r.Result)
	}
	return rep, nil
}
