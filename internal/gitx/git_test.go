package gitx

import "testing"

func TestParseGitHubRemote(t *testing.T) {
	for url, want := range map[string]string{
		"git@github.com:acme/app.git":       "acme/app",
		"https://github.com/acme/app":       "acme/app",
		"https://github.com/acme/app.git/":  "acme/app",
		"ssh://git@github.com/acme/my.repo": "acme/my.repo",
		"git@gitlab.com:acme/app.git":       "",
	} {
		o, n, ok := ParseGitHubRemote(url)
		got := ""
		if ok {
			got = o + "/" + n
		}
		if got != want {
			t.Errorf("ParseGitHubRemote(%q) = %q, want %q", url, got, want)
		}
	}
}

func TestBranchesAndSlug(t *testing.T) {
	if n, ok := BranchIssue("kiln/42-dark-mode"); !ok || n != 42 {
		t.Errorf("got %d %v", n, ok)
	}
	for _, b := range []string{"main", "kiln/dark-mode", "kiln/release-v1.4.0", "feature/42-x"} {
		if _, ok := BranchIssue(b); ok {
			t.Errorf("%s should not have a branch issue number", b)
		}
	}
	for _, b := range []string{"kiln/release-v1.4.0", "kiln/retro-2026-10-28", "kiln/onboard", "kiln/verify-2026-10-28"} {
		if !IsHousekeepingBranch(b) {
			t.Errorf("%s should be a housekeeping branch", b)
		}
	}
	for _, b := range []string{"kiln/dark-mode", "kiln/42-x", "main", "feat/foo"} {
		if IsHousekeepingBranch(b) {
			t.Errorf("%s should not be a housekeeping branch", b)
		}
	}
	if got := Slug("✨ Add Dark Mode to Settings!"); got != "add-dark-mode-to-settings" {
		t.Errorf("Slug = %q", got)
	}
}
