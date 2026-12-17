package status

import (
	"testing"

	"github.com/pavelsimo/kiln/internal/config"
	"github.com/pavelsimo/kiln/internal/ghx"
)

func TestClassify(t *testing.T) {
	cfg := config.Default()
	green := &PRInfo{Number: 58, Checks: ghx.CheckSummary{Passed: 3, Total: 3}, Mergeable: "MERGEABLE"}
	running := &PRInfo{Number: 57, Checks: ghx.CheckSummary{Passed: 4, Total: 6, Pending: 2}, Mergeable: "MERGEABLE"}
	conflicting := &PRInfo{Number: 59, Checks: ghx.CheckSummary{Passed: 3, Total: 3}, Mergeable: "CONFLICTING"}
	tests := []struct {
		autonomy string
		pr       *PRInfo
		waiting  string
	}{
		{"gated", green, "merge"},
		{"autopilot", green, ""},
		{"gated", running, ""},
		{"gated", conflicting, ""},
		{"gated", nil, ""},
	}
	for _, tt := range tests {
		cfg.Autonomy = tt.autonomy
		it := Item{Branch: "kiln/dark-mode", Worktree: "../app.kiln/dark-mode", PR: tt.pr}
		classify(&it, cfg)
		if it.Waiting != tt.waiting || it.Next == "" {
			t.Errorf("%s/%+v: waiting %q next %q", tt.autonomy, tt.pr, it.Waiting, it.Next)
		}
	}
}
