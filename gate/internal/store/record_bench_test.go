package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/haalp/mergeone/gate/internal/engine"
)

// BenchmarkRecordParallel measures what a worker waits for when it writes a decision: Record appends one line and
// syncs the file while holding the store's lock, so concurrent workers queue behind every sync. CI's 100x stall
// (CHANGELOG, 2026-12-08) is this wait on a slow disk. Run it on the disk you deploy to, not on tmpfs:
//
//	go test ./internal/store -run - -bench RecordParallel -benchtime 2000x -cpu 1,8,32
//
// ns/op is per record across all goroutines; a candidate fix (one sync for the records that arrive while one is in
// flight) is judged by this number at -cpu 32 with durability per answered record unchanged.
func BenchmarkRecordParallel(b *testing.B) {
	st, err := Open(filepath.Join(b.TempDir(), "gatelog.jsonl"))
	if err != nil {
		b.Fatal(err)
	}
	rec := Record{Repo: "o/r", PR: 1, HeadSHA: "abc", Source: "bench", Result: engine.Result{Verdict: "pass", Route: "merge"},
		Context: map[string]any{"title": "bench", "files": 3}}
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		r := rec
		for pb.Next() {
			r.TS = time.Now().UTC()
			if err := st.Record(r); err != nil {
				b.Error(err)
				return
			}
		}
	})
}
