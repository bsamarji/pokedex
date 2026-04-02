package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCleanInput(t *testing.T) {
	tests := map[string]struct {
		input  string
		output []string
	}{
		"simple input":                 {input: "Hello World", output: []string{"hello", "world"}},
		"input with extra spaces":      {input: "  Hello   World  ", output: []string{"hello", "world"}},
		"empty input":                  {input: "", output: []string{}},
		"mixed case input":             {input: "HeLLo WoRLD", output: []string{"hello", "world"}},
		"input with tabs and newlines": {input: "Hello\tWorld\n", output: []string{"hello", "world"}},
		"input with multiple words":    {input: "The quick brown fox jumps over the lazy dog", output: []string{"the", "quick", "brown", "fox", "jumps", "over", "the", "lazy", "dog"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := cleanInput(test.input)
			diff := cmp.Diff(test.output, got)
			if diff != "" {
				t.Fatalf("unexpected diff:\n%s", diff)
			}
		})
	}
}
