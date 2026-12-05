package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffOrderDefaultsToOriginalAndRefusesUnknown(t *testing.T) {
	write := func(extra string) string {
		p := filepath.Join(t.TempDir(), ".mergeone.yaml")
		if err := os.WriteFile(p, []byte("version: 1\nmodel: mock\n"+extra), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for in, want := range map[string]string{"": DiffOrderOriginal, "diff_order: original\n": DiffOrderOriginal, "diff_order: focused\n": DiffOrderFocused} {
		p, err := LoadPolicy(write(in))
		if err != nil || p.DiffOrder != want {
			t.Fatalf("%q: order %v, err %v", in, p, err)
		}
	}
	if _, err := LoadPolicy(write("diff_order: tests_first\n")); err == nil || !strings.Contains(err.Error(), "diff_order") {
		t.Fatalf("an unknown diff_order was accepted: %v", err)
	}
}
