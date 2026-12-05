package render

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type focusedFixture struct {
	Paths [][2]string `json:"paths"`
	Cases []struct {
		Name      string  `json:"name"`
		Budget    int     `json:"budget"`
		Diff      string  `json:"diff"`
		Focused   string  `json:"focused"`
		Truncated bool    `json:"truncated"`
		Plan      [][]any `json:"plan"`
	} `json:"cases"`
}

func loadFocused(t *testing.T) focusedFixture {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "focused_fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f focusedFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Paths) < 50 || len(f.Cases) < 10 {
		t.Fatalf("fixture has %d paths and %d diffs", len(f.Paths), len(f.Cases))
	}
	return f
}

// The Go classifier and the Python one frozen with run 12 agree on every path of the fixture.
func TestClassifyPathMatchesPython(t *testing.T) {
	names := map[int]string{ClassTest: "test", ClassSource: "source", ClassConfig: "config", ClassLow: "low"}
	for _, p := range loadFocused(t).Paths {
		if got := names[ClassifyPath(p[0])]; got != p[1] {
			t.Errorf("ClassifyPath(%q) = %s, Python says %s", p[0], got, p[1])
		}
	}
}

// FocusedDiff reproduces focused_diff byte for byte, including the cut inside a multi-byte run and the paths
// SplitDiff reads from each header.
func TestFocusedDiffMatchesPython(t *testing.T) {
	for _, c := range loadFocused(t).Cases {
		got, trunc := FocusedDiff(c.Diff, c.Budget)
		if got != c.Focused || trunc != c.Truncated {
			t.Errorf("%s budget %d: truncated %v want %v; text equal: %v (len %d want %d)", c.Name, c.Budget, trunc, c.Truncated, got == c.Focused, len(got), len(c.Focused))
		}
		var joined strings.Builder
		secs := SplitDiff(c.Diff)
		for _, s := range secs {
			joined.WriteString(s.Text)
		}
		if joined.String() != c.Diff {
			t.Errorf("%s: SplitDiff does not join back to the input", c.Name)
		}
		paths := map[string]bool{}
		for _, s := range secs {
			paths[s.Path] = true
		}
		for _, p := range c.Plan {
			if name, _ := p[0].(string); !paths[name] {
				t.Errorf("%s: Python's plan has path %q, SplitDiff does not", c.Name, name)
			}
		}
	}
}
