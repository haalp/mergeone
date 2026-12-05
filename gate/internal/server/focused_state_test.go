package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haalp/mergeone/gate/internal/engine"
)

// RenderStateOrdered with diff_order focused writes the text gatebench's render_focused writes (the rendering
// run 12 scored); with the default order it is RenderState, unchanged.
func TestRenderStateOrderedMatchesPythonFocused(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "focused_fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		States []struct {
			Name, Title, Body, Diff, State string
			Files                          [][]any
		} `json:"states"`
	}
	if err := json.Unmarshal(b, &f); err != nil || len(f.States) < 3 {
		t.Fatalf("fixture: %v, %d states", err, len(f.States))
	}
	for _, s := range f.States {
		var files []FileStat
		for _, x := range s.Files {
			files = append(files, FileStat{x[0].(string), int(x[1].(float64)), int(x[2].(float64))})
		}
		if got := RenderStateOrdered(s.Title, s.Body, files, s.Diff, engine.DiffOrderFocused); got != s.State {
			t.Errorf("%s: focused state differs from Python's\n got: %q\nwant: %q", s.Name, firstDiff(got, s.State), firstDiff(s.State, got))
		}
		if RenderStateOrdered(s.Title, s.Body, files, s.Diff, engine.DiffOrderOriginal) != RenderState(s.Title, s.Body, files, s.Diff) {
			t.Errorf("%s: the original order is not RenderState", s.Name)
		}
	}
}

func firstDiff(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	lo := i - 60
	if lo < 0 {
		lo = 0
	}
	hi := i + 80
	if hi > len(a) {
		hi = len(a)
	}
	return strings.ToValidUTF8(a[lo:hi], "?")
}
