package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/haalp/mergeone/gate/internal/engine"
	"github.com/haalp/mergeone/gate/internal/patchid"
	"github.com/haalp/mergeone/gate/internal/render"
)

// GitHub is a minimal REST client: PR state in, check-runs and labels out.
type GitHub struct {
	Token  string
	API    string
	Client *http.Client
	diffs  *diffCache // files + diff by repo#pr@sha (512 heads); nil = no cache
	// DiffOrder is the policy's diff_order: "" or "original" shows the diff in its own order, "focused" spends
	// the same budget on tests, then source, then configuration (render.FocusedDiff; run 12).
	DiffOrder string
}

// InvalidateHead drops cached files/diffs of repo#pr for every head other than sha (webhook synchronize).
func (g *GitHub) InvalidateHead(repo string, pr int, sha string) {
	if g != nil {
		g.diffs.invalidate(repo, pr, sha)
	}
}

// PatchID is the patch id (internal/patchid) of the full diff cached for repo#pr@sha by the last
// PRStateMeta(At) call, or "" when no complete diff is cached (the caller then derives it from the state).
func (g *GitHub) PatchID(repo string, pr int, sha string) string {
	if g == nil {
		return ""
	}
	if _, d, ok := g.diffs.get(repo, pr, sha); ok {
		return patchid.Diff(d)
	}
	return ""
}

// NewGitHub returns nil when token is empty (gateway then runs API-only).
func NewGitHub(token string) *GitHub {
	if token == "" {
		return nil
	}
	return &GitHub{Token: token, API: "https://api.github.com", Client: &http.Client{Timeout: 30 * time.Second}, diffs: newDiffCache(512)}
}

func (g *GitHub) do(method, url, accept string, body any) ([]byte, int, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, rd)
	req.Header.Set("Authorization", "Bearer "+g.Token)
	req.Header.Set("Accept", accept)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := g.Client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil { // a body that was cut off is not an answer
		return nil, resp.StatusCode, err
	}
	return b, resp.StatusCode, nil
}

// FileStat mirrors gatebench's per-file numstat.
type FileStat struct {
	Path                  string
	Insertions, Deletions int
}

// PRState fetches a PR and renders it exactly as gatebench renders history,
// so shipped calibration maps apply. No clone is needed (the Scion idea).
func (g *GitHub) PRState(repo string, pr int) (state string, paths []string, headSHA string, err error) {
	state, paths, headSHA, _, _, err = g.PRStateMeta(repo, pr)
	return
}

// PRStateMeta is PRState plus the PR metadata the memory needs and the file stats.
func (g *GitHub) PRStateMeta(repo string, pr int) (state string, paths []string, headSHA string, pm engine.PRMeta, files []FileStat, err error) {
	return g.PRStateMetaAt(repo, pr, "")
}

// PRStateMetaAt is PRStateMeta for a given head sha. With sha empty or equal to the PR's current head it is
// exactly PRStateMeta (files and diff of the PR); for an older head it renders the same PR metadata over
// base...sha (the compare API, as the PR's own diff is base...head), so the state matches the sha it is keyed on.
// Files or a diff that GitHub does not give (HTTP 406 for a diff that is too large) are an error, never a state
// with a gap in it: the model would otherwise decide on the text of GitHub's error message.
func (g *GitHub) PRStateMetaAt(repo string, pr int, sha string) (state string, paths []string, headSHA string, pm engine.PRMeta, files []FileStat, err error) {
	meta, code, err := g.do("GET", fmt.Sprintf("%s/repos/%s/pulls/%d", g.API, repo, pr), "application/vnd.github+json", nil)
	if err != nil || code != 200 {
		return "", nil, "", pm, nil, fmt.Errorf("GET pull %d: %d %v", pr, code, err)
	}
	var m struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		Head  struct {
			SHA   string `json:"sha"`
			Label string `json:"label"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
		User struct {
			Login string `json:"login"`
		} `json:"user"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	_ = json.Unmarshal(meta, &m)
	if sha == "" {
		sha = m.Head.SHA
	}
	var diff string
	if cf, cd, ok := g.diffs.get(repo, pr, sha); ok {
		files, diff = cf, cd
	} else if sha == m.Head.SHA {
		for page := 1; page <= 30; page++ {
			b, code, err := g.do("GET", fmt.Sprintf("%s/repos/%s/pulls/%d/files?per_page=100&page=%d", g.API, repo, pr, page), "application/vnd.github+json", nil)
			if err != nil || code != 200 {
				return "", nil, "", pm, nil, fmt.Errorf("GET files of pull %d: %d %v", pr, code, err)
			}
			var fs []ghFile
			_ = json.Unmarshal(b, &fs)
			for _, f := range fs {
				files = append(files, FileStat{f.Filename, f.Additions, f.Deletions})
			}
			if len(fs) < 100 {
				break
			}
		}
		d, code, err := g.do("GET", fmt.Sprintf("%s/repos/%s/pulls/%d", g.API, repo, pr), "application/vnd.github.diff", nil)
		if err != nil || code != 200 {
			return "", nil, "", pm, nil, fmt.Errorf("GET diff of pull %d: %d %v", pr, code, err)
		}
		diff = string(d)
		g.diffs.put(repo, pr, sha, files, diff)
	} else {
		cmp := fmt.Sprintf("%s/repos/%s/compare/%s...%s", g.API, repo, m.Base.Ref, sha)
		b, code, err := g.do("GET", cmp, "application/vnd.github+json", nil)
		if err != nil || code != 200 {
			return "", nil, "", pm, nil, fmt.Errorf("GET compare %s...%s: %d %v", m.Base.Ref, sha, code, err)
		}
		var c struct {
			Files []ghFile `json:"files"`
		}
		_ = json.Unmarshal(b, &c)
		for _, f := range c.Files {
			files = append(files, FileStat{f.Filename, f.Additions, f.Deletions})
		}
		d, code, err := g.do("GET", cmp, "application/vnd.github.diff", nil)
		if err != nil || code != 200 {
			return "", nil, "", pm, nil, fmt.Errorf("GET diff %s...%s: %d %v", m.Base.Ref, sha, code, err)
		}
		diff = string(d)
		g.diffs.put(repo, pr, sha, files, diff)
	}
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	pm = engine.PRMeta{Repo: repo, Number: pr, Title: m.Title, Body: m.Body, Author: m.User.Login, Base: m.Base.Ref, Paths: paths, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
	return RenderStateOrdered(m.Title, m.Body, files, diff, g.DiffOrder), paths, sha, pm, files, nil
}

type ghFile struct {
	Filename  string `json:"filename"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

// RenderState is the byte-for-byte equivalent of gatebench's render_state().
func RenderState(title, body string, files []FileStat, diff string) string {
	return RenderStateOrdered(title, body, files, diff, "")
}

// RenderStateOrdered is RenderState with the policy's diff_order. "focused" fills the DIFF block with
// render.FocusedDiff (the text of gatebench's render_focused); anything else is the diff's own order. Title, body,
// SUMMARY, FILES CHANGED and the DIFF header's wording are the same in both.
func RenderStateOrdered(title, body string, files []FileStat, diff, order string) string {
	const diffLimit, maxFiles = 4000, 60
	ins, dels := 0, 0
	tops := map[string]bool{}
	for _, f := range files {
		ins += f.Insertions
		dels += f.Deletions
		tops[topDir(f.Path)] = true
	}
	if len(body) > 1500 {
		body = body[:1500]
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "PULL REQUEST TITLE: %s\n", title)
	fmt.Fprintf(&sb, "MERGE MESSAGE BODY:\n%s\n\n", strings.TrimSpace(body))
	fmt.Fprintf(&sb, "SUMMARY: %d files changed, +%d / -%d lines, %d top-level areas touched.\n\n", len(files), ins, dels, len(tops))
	sb.WriteString("FILES CHANGED (path +ins -del):\n")
	for i, f := range files {
		if i >= maxFiles {
			fmt.Fprintf(&sb, "  ... and %d more files\n", len(files)-maxFiles)
			break
		}
		fmt.Fprintf(&sb, "  %s +%d -%d\n", f.Path, f.Insertions, f.Deletions)
	}
	var truncated bool
	shown := 0
	if order == engine.DiffOrderFocused {
		diff, truncated = render.FocusedDiff(diff, render.FocusedBudget)
		shown = render.CharLen(diff)
	} else {
		truncated = len(diff) > diffLimit
		if truncated {
			diff = diff[:diffLimit]
		}
		shown = len(diff)
	}
	tr := ""
	if truncated {
		tr = ", truncated"
	}
	fmt.Fprintf(&sb, "\nDIFF (first %d chars%s):\n%s", shown, tr, diff)
	return sb.String()
}

func topDir(p string) string {
	parts := strings.Split(p, "/")
	switch {
	case parts[0] == "staging" && len(parts) > 3:
		return strings.Join(parts[:3], "/")
	case (parts[0] == "pkg" || parts[0] == "cmd" || parts[0] == "plugin" || parts[0] == "test") && len(parts) > 1:
		return strings.Join(parts[:2], "/")
	}
	return parts[0]
}

// PostCheck writes a check-run for the head sha. The summary lists the questions of the policy's
// question set qset (engine.Questions) that carry a probability.
func (g *GitHub) PostCheck(repo, sha, qset string, res engine.Result, detailsURL string) {
	concl := map[string]string{"pass": "success", "hold": "neutral", "block": "failure"}[res.Verdict]
	var sb strings.Builder
	fmt.Fprintf(&sb, "**%s** → route `%s` (rule `%s`)\n\n%s\n\n", strings.ToUpper(res.Verdict), res.Route, res.Rule, res.Reason)
	for _, q := range engine.Questions(qset) {
		if p, ok := res.Probs[q]; ok {
			fmt.Fprintf(&sb, "- `%s`: %.2f\n", q, p)
		}
	}
	fmt.Fprintf(&sb, "\nmodel `%s` · %.0f ms", res.ModelVersion, res.LatencyMS)
	body := map[string]any{"name": "mergeone", "head_sha": sha, "status": "completed", "conclusion": concl,
		"output": map[string]any{"title": res.Verdict + " · " + res.Route, "summary": sb.String()}}
	if detailsURL != "" {
		body["details_url"] = detailsURL
	}
	_, _, _ = g.do("POST", fmt.Sprintf("%s/repos/%s/check-runs", g.API, repo), "application/vnd.github+json", body)
}

// SetLabels replaces gate:* and route:* labels on the PR.
func (g *GitHub) SetLabels(repo string, pr int, res engine.Result) {
	b, code, err := g.do("GET", fmt.Sprintf("%s/repos/%s/issues/%d/labels", g.API, repo, pr), "application/vnd.github+json", nil)
	if err != nil || code != 200 {
		return
	}
	var cur []struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(b, &cur)
	keep := []string{}
	for _, l := range cur {
		if !strings.HasPrefix(l.Name, "gate:") && !strings.HasPrefix(l.Name, "route:") {
			keep = append(keep, l.Name)
		}
	}
	keep = append(keep, "gate:"+res.Verdict, "route:"+res.Route)
	_, _, _ = g.do("PUT", fmt.Sprintf("%s/repos/%s/issues/%d/labels", g.API, repo, pr), "application/vnd.github+json", map[string]any{"labels": keep})
}

var _ = path.Dir

// Login is the GitHub login the gateway's token belongs to: the person (or bot) a local resolution is recorded as.
func (g *GitHub) Login() (string, error) {
	b, code, err := g.do("GET", g.API+"/user", "application/vnd.github+json", nil)
	if err != nil {
		return "", err
	}
	var u struct {
		Login string `json:"login"`
	}
	if code != 200 || json.Unmarshal(b, &u) != nil || u.Login == "" {
		return "", fmt.Errorf("GitHub did not name the token's user (HTTP %d)", code)
	}
	return u.Login, nil
}
