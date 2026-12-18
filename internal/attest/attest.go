// Package attest stores and reads verify/review attestations in git notes (refs/notes/kiln).
package attest

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/pavelsimo/kiln/internal/gitx"
)

// NotesRef is the git notes namespace where kiln stores attestations.
const NotesRef = "kiln"

// Valid attestation kinds.
const (
	KindVerify = "verify"
	KindReview = "review"
)

// Valid results.
const (
	Verified     = "VERIFIED"
	NotVerified  = "NOT VERIFIED"
	Inconclusive = "INCONCLUSIVE"
	Pass         = "PASS"
	Fix          = "FIX"
)

// Entry is one verify or review outcome recorded on a commit.
type Entry struct {
	Result string `json:"result"`
	TS     string `json:"ts"`
	Note   string `json:"note,omitempty"`
}

// Record is the JSON payload written as a git note on one commit.
type Record struct {
	SHA     string `json:"sha"`
	Tree    string `json:"tree"`
	PatchID string `json:"patch_id,omitempty"`
	Branch  string `json:"branch,omitempty"`
	Verify  *Entry `json:"verify,omitempty"`
	Review  *Entry `json:"review,omitempty"`
}

// Match is a resolved verify or review entry paired with how it relates to head.
type Match struct {
	Result string `json:"result"`
	SHA    string `json:"sha"`
	TS     string `json:"ts,omitempty"`
	Note   string `json:"note,omitempty"`
	Fresh  bool   `json:"fresh"`
	How    string `json:"how"` // same-sha, same-tree, patch-id, stale
}

// Normalize canonicalizes a result string ("verified" -> "VERIFIED", "not_verified" -> "NOT VERIFIED").
func Normalize(s string) string {
	r := strings.ToUpper(strings.TrimSpace(s))
	r = strings.ReplaceAll(r, "_", " ")
	r = strings.ReplaceAll(r, "-", " ")
	return strings.Join(strings.Fields(r), " ")
}

// ValidateResult checks that result is legal for kind and returns the normalized value.
func ValidateResult(kind, result string) (string, error) {
	n := Normalize(result)
	switch kind {
	case KindVerify:
		if slices.Contains([]string{Verified, NotVerified, Inconclusive}, n) {
			return n, nil
		}
		return "", fmt.Errorf("verify result must be VERIFIED, NOT VERIFIED or INCONCLUSIVE (got %q)", result)
	case KindReview:
		if slices.Contains([]string{Pass, Fix}, n) {
			return n, nil
		}
		return "", fmt.Errorf("review result must be PASS or FIX (got %q)", result)
	default:
		return "", fmt.Errorf("kind must be verify or review (got %q)", kind)
	}
}

// Write records a verify or review attestation on rev (typically HEAD) in refs/notes/kiln.
func Write(ctx context.Context, g *gitx.Git, kind, result, rev, base, note string) (Record, error) {
	norm, err := ValidateResult(kind, result)
	if err != nil {
		return Record{}, err
	}
	if rev == "" {
		rev = "HEAD"
	}
	sha, err := g.RevParse(ctx, rev)
	if err != nil {
		return Record{}, fmt.Errorf("can't resolve %s", rev)
	}
	tree, err := g.Tree(ctx, sha)
	if err != nil {
		return Record{}, fmt.Errorf("can't read tree for %s: %w", gitx.Short(sha), err)
	}
	rec, _, _ := Read(ctx, g, sha)
	rec.SHA = sha
	rec.Tree = tree
	if base != "" {
		if pid, err := g.PatchID(ctx, base, sha); err == nil {
			rec.PatchID = pid
		}
	}
	if b := g.CurrentBranch(ctx); b != "" {
		rec.Branch = b
	}
	e := &Entry{
		Result: norm,
		TS:     time.Now().UTC().Format(time.RFC3339),
		Note:   strings.TrimSpace(note),
	}
	if kind == KindVerify {
		rec.Verify = e
	} else {
		rec.Review = e
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return Record{}, err
	}
	if err := g.NoteWrite(ctx, NotesRef, sha, string(raw)+"\n"); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// Read reads the attestation record directly attached to sha.
func Read(ctx context.Context, g *gitx.Git, sha string) (Record, bool, error) {
	body, ok := g.NoteShow(ctx, NotesRef, sha)
	if !ok {
		return Record{}, false, nil
	}
	var rec Record
	if err := json.Unmarshal([]byte(body), &rec); err != nil {
		return Record{}, false, fmt.Errorf("malformed kiln note on %s: %w", gitx.Short(sha), err)
	}
	if rec.SHA == "" {
		rec.SHA = sha
	}
	return rec, true, nil
}

// Resolve finds the best matching verify and review attestations for head.
// Exact SHA wins, then same-tree, then same patch-id (clean rebase), then the
// newest stale attestation on an ancestor or same branch so callers can report it.
// When branch is empty, the checked-out branch is used only if head equals HEAD.
func Resolve(ctx context.Context, g *gitx.Git, head, base, branch string) (verify, review *Match, err error) {
	headTree, err := g.Tree(ctx, head)
	if err != nil {
		return nil, nil, fmt.Errorf("can't read tree for %s: %w", gitx.Short(head), err)
	}
	var headPatchID string
	if base != "" {
		headPatchID, _ = g.PatchID(ctx, base, head)
	}
	if branch == "" {
		if curHead, err := g.RevParse(ctx, "HEAD"); err == nil && curHead == head {
			branch = g.CurrentBranch(ctx)
		}
	}

	// Fast path: note directly on head.
	if rec, ok, err := Read(ctx, g, head); err == nil && ok {
		if rec.Verify != nil {
			verify = toMatch(rec.Verify, head, true, "same-sha")
		}
		if rec.Review != nil {
			review = toMatch(rec.Review, head, true, "same-sha")
		}
		if verify != nil && review != nil {
			return verify, review, nil
		}
	}

	commits := g.NoteList(ctx, NotesRef)
	if len(commits) == 0 {
		return verify, review, nil
	}

	// Rank candidates: same-tree (3) > patch-id (2) > stale ancestor/branch (1).
	vRank, rRank := 0, 0
	if verify != nil {
		vRank = 4
	}
	if review != nil {
		rRank = 4
	}

	consider := func(cur **Match, curRank *int, e *Entry, rec Record, rank int, fresh bool, how string) {
		if e == nil || rank < *curRank {
			return
		}
		if rank == *curRank && *cur != nil && e.TS <= (*cur).TS {
			return
		}
		*cur = toMatch(e, rec.SHA, fresh, how)
		*curRank = rank
	}

	for _, c := range commits {
		if c == head {
			continue
		}
		rec, ok, err := Read(ctx, g, c)
		if err != nil || !ok {
			continue
		}
		rank, fresh, how := 0, false, ""
		switch {
		case rec.Tree != "" && rec.Tree == headTree:
			rank, fresh, how = 3, true, "same-tree"
		case headPatchID != "" && rec.PatchID != "" && rec.PatchID == headPatchID:
			rank, fresh, how = 2, true, "patch-id"
		case g.IsAncestor(ctx, c, head) || (branch != "" && rec.Branch == branch):
			rank, fresh, how = 1, false, "stale"
		default:
			continue
		}
		consider(&verify, &vRank, rec.Verify, rec, rank, fresh, how)
		consider(&review, &rRank, rec.Review, rec, rank, fresh, how)
	}
	return verify, review, nil
}

func toMatch(e *Entry, sha string, fresh bool, how string) *Match {
	return &Match{
		Result: Normalize(e.Result),
		SHA:    sha,
		TS:     e.TS,
		Note:   e.Note,
		Fresh:  fresh,
		How:    how,
	}
}
