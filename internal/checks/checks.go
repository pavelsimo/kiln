// Package checks matches and runs standing checks from .kiln/verify/checks.yaml.
package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"gopkg.in/yaml.v3"

	"github.com/pavelsimo/kiln/internal/run"
)

// File is the standing checks file, relative to the verify dir.
const File = "checks.yaml"

// Check is one standing check.
type Check struct {
	ID   string `yaml:"id" json:"id"`
	When struct {
		Paths []string `yaml:"paths" json:"paths,omitempty"`
	} `yaml:"when" json:"when"`
	Run       string `yaml:"run,omitempty" json:"run,omitempty"`
	Predicate string `yaml:"predicate,omitempty" json:"predicate,omitempty"`
	Blocking  bool   `yaml:"blocking" json:"blocking"`
	From      string `yaml:"from,omitempty" json:"from,omitempty"`
}

// Load reads checks.yaml from the verify dir. A missing file means no checks.
func Load(verifyDir string) ([]Check, error) {
	b, err := os.ReadFile(filepath.Join(verifyDir, File))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cs []Check
	if err := yaml.Unmarshal(b, &cs); err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	seen := map[string]bool{}
	for i, c := range cs {
		if c.ID == "" {
			return nil, fmt.Errorf("%s: check %d has no id", File, i+1)
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("%s: duplicate id %q", File, c.ID)
		}
		seen[c.ID] = true
		if strings.TrimSpace(c.Run) == "" && strings.TrimSpace(c.Predicate) == "" {
			return nil, fmt.Errorf("%s: %s: needs a run command or a predicate", File, c.ID)
		}
		for _, p := range c.When.Paths {
			if !doublestar.ValidatePattern(p) {
				return nil, fmt.Errorf("%s: %s: bad glob %q", File, c.ID, p)
			}
		}
	}
	return cs, nil
}

// Result is the outcome of executing a check's Run command.
type Result struct {
	Ran      bool   `json:"ran"`
	Passed   bool   `json:"passed"`
	ExitCode int    `json:"exit_code"`
	Output   string `json:"output,omitempty"`
}

// Match is a check that applies, with the files that triggered it and optional run outcome.
type Match struct {
	Check
	Matched []string `json:"matched"`
	Result  *Result  `json:"result,omitempty"`
}

// Apply returns the checks that apply to changed files.
// A check with paths needs at least one matching file; a check with no paths always applies.
func Apply(cs []Check, changed []string) []Match {
	var out []Match
	for _, c := range cs {
		var hit []string
		if len(c.When.Paths) > 0 {
			for _, f := range changed {
				for _, p := range c.When.Paths {
					if ok, _ := doublestar.Match(p, f); ok {
						hit = append(hit, f)
						break
					}
				}
			}
			if len(hit) == 0 {
				continue
			}
		}
		if hit == nil {
			hit = []string{}
		}
		out = append(out, Match{Check: c, Matched: hit})
	}
	return out
}

// Execute runs every matching check that defines a Run command, populating each match's Result.
// Returns false if any blocking check failed.
func Execute(ctx context.Context, r run.Runner, dir string, matches []Match) bool {
	ok := true
	for i := range matches {
		cmd := strings.TrimSpace(matches[i].Run)
		if cmd == "" {
			matches[i].Result = &Result{Ran: false}
			continue
		}
		out, err := r.Run(ctx, dir, nil, "sh", "-c", cmd)
		res := &Result{Ran: true, Passed: err == nil}
		var combined []string
		if s := strings.TrimSpace(string(out)); s != "" {
			combined = append(combined, s)
		}
		if err != nil {
			res.ExitCode = 1
			var re *run.Error
			if errors.As(err, &re) {
				res.ExitCode = re.ExitCode
				if s := strings.TrimSpace(re.Stderr); s != "" {
					combined = append(combined, s)
				}
			} else {
				combined = append(combined, err.Error())
			}
			if matches[i].Blocking {
				ok = false
			}
		}
		res.Output = strings.Join(combined, "\n")
		matches[i].Result = res
	}
	return ok
}
