package store

import (
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/haalp/mergeone/gate/internal/engine"
)

// slowSync counts syncs and, for each, how many writes had completed when it started.
type slowSync struct {
	g       *groupSync
	delay   time.Duration
	calls   atomic.Int64
	fail    atomic.Bool
	covered []uint64
	mu      sync.Mutex
}

func (f *slowSync) Sync() error {
	f.g.mu.Lock()
	w := f.g.wrote
	f.g.mu.Unlock()
	f.mu.Lock()
	f.covered = append(f.covered, w)
	f.mu.Unlock()
	f.calls.Add(1)
	time.Sleep(f.delay)
	if f.fail.Load() {
		return errors.New("disk full")
	}
	return nil
}

// Every caller returns only after a sync that started after its write; concurrent callers share syncs.
func TestGroupSyncCoversEveryWriteAndCoalesces(t *testing.T) {
	g := &groupSync{}
	f := &slowSync{g: g, delay: 5 * time.Millisecond}
	const n = 64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			seq := g.written()
			if err := g.wait(f, seq); err != nil {
				t.Error(err)
				return
			}
			f.mu.Lock()
			defer f.mu.Unlock()
			ok := false
			for _, c := range f.covered {
				if c >= seq {
					ok = true
				}
			}
			if !ok {
				t.Errorf("write %d returned before any sync covered it (%v)", seq, f.covered)
			}
		}()
	}
	wg.Wait()
	if c := f.calls.Load(); c < 1 || c >= n {
		t.Fatalf("%d syncs for %d concurrent writes: expected them to be shared", c, n)
	}
	if g.synced != n {
		t.Fatalf("synced %d of %d", g.synced, n)
	}
}

// A failed sync reports its error to the writes it covered, and a later write gets a fresh sync.
func TestGroupSyncFailureReachesItsWritersOnly(t *testing.T) {
	g := &groupSync{}
	f := &slowSync{g: g}
	f.fail.Store(true)
	if err := g.wait(f, g.written()); err == nil {
		t.Fatal("a failed sync was reported as success")
	}
	f.fail.Store(false)
	if err := g.wait(f, g.written()); err != nil {
		t.Fatalf("a write after a failed sync: %v", err)
	}
}

// Through the store: concurrent Record calls all land, are readable after reopening, and share syncs.
func TestRecordConcurrentDurableAndShared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gatelog.jsonl")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := Record{Repo: "o/r", PR: i + 1, HeadSHA: itoa(i), Source: "test", Result: engine.Result{Verdict: "pass"}}
			if err := st.Record(r); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if st.sync.syncCalls > n {
		t.Fatalf("%d syncs for %d records", st.sync.syncCalls, n)
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		if again.Latest("o/r", itoa(i)) == nil {
			t.Fatalf("record %d missing after reopen", i)
		}
	}
	t.Logf("%d records, %d syncs", n, st.sync.syncCalls)
}
