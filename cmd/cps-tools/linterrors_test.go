package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLintErrorsFixtures(t *testing.T) {
	cases := []struct {
		fixture  string
		wantMsgs []string
	}{
		{"swallowed.go", []string{"returns without propagating err", "returns without propagating err"}},
		{"propagated.go", nil},
		{"classified.go", nil},
		{"recover.go", []string{"recover() outside a marked boundary"}},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			diags, err := checkFile(filepath.Join("testdata", "lint", c.fixture))
			if err != nil {
				t.Fatal(err)
			}
			if len(diags) != len(c.wantMsgs) {
				t.Fatalf("got %d diags (%v), want %d", len(diags), diags, len(c.wantMsgs))
			}
			for i, want := range c.wantMsgs {
				if !strings.Contains(diags[i].Msg, want) {
					t.Fatalf("diag %d: %q, want %q", i, diags[i].Msg, want)
				}
			}
		})
	}
}

func TestLintErrorsRealRepoClean(t *testing.T) {
	if err := lintErrors([]string{"--root", ".."}); err != nil {
		t.Fatalf("repo must pass lint-errors: %v", err)
	}
}
