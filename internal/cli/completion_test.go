package cli

import (
	"strings"
	"testing"
)

func TestGenerateCompletionShells(t *testing.T) {
	cases := []struct {
		shell   string
		markers []string
	}{
		{
			shell:   "bash",
			markers: []string{"_godl_completions", "complete -F _godl_completions godl", "--format-sort", "--match-filter", "--compat-options", "--cookies-from-browser", "--completion"},
		},
		{
			shell:   "zsh",
			markers: []string{"#compdef godl", "_arguments", "--format-sort", "--match-filter", "--use-postprocessor", "--cookies-from-browser"},
		},
		{
			shell:   "fish",
			markers: []string{"complete -c godl", "-l format-sort", "-l match-filter", "-l compat-options", "-l cookies-from-browser"},
		},
	}

	for _, tc := range cases {
		script, err := GenerateCompletion(tc.shell)
		if err != nil {
			t.Fatalf("GenerateCompletion(%q) failed: %v", tc.shell, err)
		}
		for _, m := range tc.markers {
			if !strings.Contains(script, m) {
				t.Errorf("completion(%s) missing expected marker %q", tc.shell, m)
			}
		}
	}

	if _, err := GenerateCompletion("tcsh"); err == nil {
		t.Fatalf("expected error for unsupported shell tcsh")
	}
}
