package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/haalp/mergeone/gate/internal/engine"
	"github.com/haalp/mergeone/gate/internal/server"
	"github.com/haalp/mergeone/gate/internal/store"
)

// call runs one tools/call over stdio and returns the tool's text and whether it was reported as an error.
func call(t *testing.T, gw *server.Gateway, tool string, args map[string]any) (string, bool) {
	t.Helper()
	req := func(id int, method string, params any) string {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
		return string(b) + "\n"
	}
	in := req(1, "initialize", map[string]any{"protocolVersion": "2024-11-05", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "t", "version": "0"}}) +
		req(2, "tools/call", map[string]any{"name": tool, "arguments": args})
	var out bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = ServeIO(ctx, gw, nil, strings.NewReader(in), &out)
	sc := bufio.NewScanner(&out)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var m struct {
			ID     int `json:"id"`
			Result struct {
				IsError bool `json:"isError"`
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"result"`
		}
		if json.Unmarshal(sc.Bytes(), &m) == nil && m.ID == 2 && len(m.Result.Content) > 0 {
			return m.Result.Content[0].Text, m.Result.IsError
		}
	}
	t.Fatalf("no answer to %s in %q", tool, out.String())
	return "", false
}

func TestBoardReadsWhatAnotherProcessWroteAndResolveNeedsALogin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gatelog.jsonl")
	mine, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	gw := server.New(&engine.Gate{Policy: &engine.Policy{Mode: "shadow"}}, mine, nil, 1, "")

	// Another process (a gateway, or `mergeone pr`) writes a hold after this server opened its store.
	other, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Record(store.Record{TS: time.Now().UTC(), Repo: "o/r", PR: 7, HeadSHA: "abc", Source: "test",
		Result: engine.Result{Verdict: "hold", Route: "human", Rule: "weak-tests"}, Context: map[string]any{"title": "t"}}); err != nil {
		t.Fatal(err)
	}

	text, isErr := call(t, gw, "gate_board", map[string]any{})
	var board struct {
		Holds       []server.QueueRow `json:"holds"`
		NeverMerges bool              `json:"never_merges"`
		Policy      map[string]any    `json:"policy"`
	}
	if isErr || json.Unmarshal([]byte(text), &board) != nil {
		t.Fatalf("gate_board: err=%v %s", isErr, text)
	}
	if len(board.Holds) != 1 || board.Holds[0].PR != 7 || !board.NeverMerges || board.Policy["mode"] != "shadow" {
		t.Fatalf("board: %s", text)
	}

	// No GitHub token, so no login to record the answer under: refused, and the hold still waits.
	text, isErr = call(t, gw, "gate_resolve", map[string]any{"repo": "o/r", "pr": 7, "head_sha": "abc", "action": "approve"})
	if !isErr || !strings.Contains(text, "GITHUB_TOKEN") {
		t.Fatalf("gate_resolve without a token: err=%v %s", isErr, text)
	}
	if rows := server.QueueRows(store.View(path), ""); len(rows) != 1 {
		t.Fatalf("a refused answer changed the queue: %+v", rows)
	}
}
