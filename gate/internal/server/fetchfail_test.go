package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/haalp/mergeone/gate/internal/store"
)

// partialGH serves PR 7 of o/r except for the requests that broken picks, which get HTTP 406 as a diff that is
// too large does. It keeps the commit statuses it is sent.
func partialGH(t *testing.T, broken func(*http.Request) bool) (*GitHub, *[]string) {
	statuses := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && strings.Contains(r.URL.Path, "/statuses/"):
			*statuses = append(*statuses, r.URL.Path)
			w.WriteHeader(201)
			fmt.Fprint(w, `{}`)
		case broken(r):
			w.WriteHeader(406)
			fmt.Fprint(w, `{"message":"Sorry, the diff exceeded the maximum number of lines (20000)"}`)
		case r.Header.Get("Accept") == "application/vnd.github.diff":
			fmt.Fprint(w, "diff --git a/x.go b/x.go\n+pass\n")
		case strings.HasSuffix(r.URL.Path, "/files"):
			fmt.Fprint(w, `[{"filename":"x.go","additions":1,"deletions":0}]`)
		case strings.Contains(r.URL.Path, "/compare/"):
			fmt.Fprint(w, `{"files":[{"filename":"x.go","additions":1,"deletions":0}]}`)
		default:
			fmt.Fprint(w, `{"title":"t","body":"b","head":{"sha":"head1"},"base":{"ref":"main"},"user":{"login":"u"}}`)
		}
	}))
	t.Cleanup(srv.Close)
	g := NewGitHub("tok")
	g.API = srv.URL
	return g, statuses
}

func isDiff(r *http.Request) bool  { return r.Header.Get("Accept") == "application/vnd.github.diff" }
func isFiles(r *http.Request) bool { return strings.HasSuffix(r.URL.Path, "/files") }
func isPull(r *http.Request) bool {
	return strings.HasSuffix(r.URL.Path, "/pulls/7") && !isDiff(r)
}

// TestPRStateIncompleteIsAnError: a missing diff or file list is an error for the head and for an older sha, and
// it is not cached.
func TestPRStateIncompleteIsAnError(t *testing.T) {
	for _, c := range []struct {
		name, sha string
		broken    func(*http.Request) bool
	}{{"diff", "", isDiff}, {"files", "", isFiles}, {"older diff", "old1", isDiff}} {
		g, _ := partialGH(t, c.broken)
		state, _, _, _, _, err := g.PRStateMetaAt("o/r", 7, c.sha)
		if err == nil || !strings.Contains(err.Error(), "406") || state != "" {
			t.Errorf("%s: want an error with 406 and no state, got %v and %q", c.name, err, state)
		}
		if g.diffs.len() != 0 {
			t.Errorf("%s: an incomplete fetch was cached", c.name)
		}
	}
	g, _ := partialGH(t, func(*http.Request) bool { return false })
	for _, sha := range []string{"", "old1"} {
		if state, _, _, _, _, err := g.PRStateMetaAt("o/r", 7, sha); err != nil || !strings.Contains(state, "+pass") {
			t.Errorf("a complete fetch of %q: %v %q", sha, err, state)
		}
	}
}

// TestWorkerFetchFailureKeepsTheHead: whatever part of the PR can't be read, the verdict is on_error, recorded and
// posted on the head that the job is for.
func TestWorkerFetchFailureKeepsTheHead(t *testing.T) {
	for name, broken := range map[string]func(*http.Request) bool{"pull": isPull, "files": isFiles, "diff": isDiff} {
		gh, statuses := partialGH(t, broken)
		gw, _ := newTestGateway(t, testRules+testActions, gh)
		err := gw.run(&store.Job{Payload: map[string]any{"repo": "o/r", "pr": float64(7), "head_sha": "head1", "source": "webhook"}})
		if err == nil {
			t.Fatalf("%s: want an error", name)
		}
		rec := gw.Store.Latest("o/r", "head1")
		if rec == nil || rec.Result.Rule != "on_error" || rec.Result.Verdict == "pass" {
			t.Fatalf("%s: want an on_error verdict on head1, got %+v", name, rec)
		}
		if len(*statuses) != 1 || !strings.HasSuffix((*statuses)[0], "/statuses/head1") {
			t.Fatalf("%s: want one status on head1, got %v", name, *statuses)
		}
	}
}
