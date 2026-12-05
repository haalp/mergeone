// Package engine turns typed decisions into a verdict and a route via a policy.
//
// It reads the same .mergeone.yaml and calibration_<model>_<qset>.json files
// the Python reference implementation (gatebench) produces, so a policy tuned
// with `gate replay` on history applies unchanged to the Go gateway.
package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/haalp/mergeone/gate/internal/render"
)

// QuestionsV2 is the run-2 typed-triage question set (PROTOCOL.md R2.2).
var QuestionsV2 = []string{"is_logic_change", "weakens_tests", "message_matches_diff", "touches_concurrency", "needs_human_review"}

// QuestionsV3 is the run-5 set: v2 plus five (prompts/jev_v3.json / prompts/haiku_v3.md). No calibration map
// ships for it, so the gateway asks it only when calibration_<model>_v3.json is present (CheckQuestionSet).
var QuestionsV3 = []string{"is_logic_change", "weakens_tests", "message_matches_diff", "touches_concurrency", "needs_human_review",
	"exceeds_scope", "breaking_change", "tests_cover_change", "hard_to_revert", "follows_conventions"}

// QuestionsV4 is v3 minus message_matches_diff and follows_conventions (run 8, R8-H3). The wording is
// prompts/jev_v4.json / prompts/haiku_v4.md; maps are calibration_<model>_v4.json (run-5 val, vs iterated).
var QuestionsV4 = []string{"is_logic_change", "weakens_tests", "touches_concurrency", "needs_human_review",
	"exceeds_scope", "breaking_change", "tests_cover_change", "hard_to_revert"}

// Questions is the main call's question list for a policy question_set ("" and anything else: v2).
func Questions(set string) []string {
	switch set {
	case "v3":
		return QuestionsV3
	case "v4":
		return QuestionsV4
	}
	return QuestionsV2
}

// CheckQuestionSet refuses a question set the gateway cannot score. v3 has no shipped calibration map, so it
// needs calibration_<model>_v3.json (calPath: the map the gateway resolved; "" or missing = none). Policy
// loading for a gate calls it; `mergeone calibrate` does not, since it is how such a map is made.
func CheckQuestionSet(set, calPath string) error {
	if set != "v3" {
		return nil
	}
	if calPath != "" {
		if st, err := os.Stat(calPath); err == nil && !st.IsDir() {
			return nil
		}
	}
	return fmt.Errorf("question_set v3: no calibration map for v3; use v2 or v4 (or fit calibration_<model>_v3.json with `mergeone calibrate --from-gatelog`)")
}

// Decision is what a model returns: P(true) per question plus cost/latency.
type Decision struct {
	Probs        map[string]float64 `json:"probs"`
	Confidence   map[string]float64 `json:"confidence,omitempty"`
	LatencyMS    float64            `json:"latency_ms"`
	InputTokens  int                `json:"input_tokens"`
	OutputTokens int                `json:"output_tokens"`
	CostUSD      float64            `json:"cost_usd"`
	ModelVersion string             `json:"model_version"`
	Error        string             `json:"error,omitempty"`
	// Attempts is how many times the endpoint was called for this decision (1 = no retry); set by the
	// resilience wrapper, 0 from a bare backend.
	Attempts int `json:"attempts,omitempty"`
	// RetryAfter is the endpoint's Retry-After on a 429/503, when it sent one; the resilience wrapper waits at
	// least that long (capped) before the next attempt.
	RetryAfter time.Duration `json:"-"`
}

// Model is the one interface every decision backend implements.
type Model interface {
	Name() string
	Decide(state string, questions []string) Decision
}

// Result is a gate verdict. It is what the gatelog stores and the API returns.
type Result struct {
	Verdict      string             `json:"verdict"` // pass | hold | block
	Route        string             `json:"route"`
	Reason       string             `json:"reason"`
	Rule         string             `json:"rule"`
	Probs        map[string]float64 `json:"probs"`
	RawProbs     map[string]float64 `json:"raw_probs"`
	ModelVersion string             `json:"model_version"`
	LatencyMS    float64            `json:"latency_ms"` // DecideFor with a memory: wall clock of the whole decision
	// ModelLatencySumMS is the sum of every counted model call's latency (main + pair calls) — what
	// LatencyMS recorded before pair calls ran concurrently with each other and with the main call.
	ModelLatencySumMS float64        `json:"model_latency_sum_ms,omitempty"`
	CostUSD           float64        `json:"cost_usd"`
	InputSHA256       string         `json:"input_sha256"`
	Error             string         `json:"error,omitempty"`
	TS                time.Time      `json:"ts"`
	Extra             map[string]any `json:"extra,omitempty"` // run 4: duplicate candidates, stale days
	// Drift lists the questions the drift monitor had degraded at decision time (drift.enabled only).
	Drift []string `json:"drift,omitempty"`
	// Rounds is the number of non-pass verdicts on this PR including this one (max_rounds on and PR known).
	Rounds int `json:"rounds,omitempty"`
	// CappedRule is the rule that matched before max-rounds replaced it.
	CappedRule string `json:"capped_rule,omitempty"`
	// Actions is what the verdict-action layer wrote back to GitHub (webhook/CI mode only; nil elsewhere).
	Actions *ActionsReport `json:"actions,omitempty"`
	// ChangedPaths (v0.7) is the PR's changed-file list, kept only when the policy has path rules (bounded).
	ChangedPaths []string `json:"changed_paths,omitempty"`
	// Retries is the number of extra endpoint calls the main decision needed (resilience block); omitted when 0.
	Retries int `json:"retries,omitempty"`
	// InputTokens / OutputTokens (v0.5) sum the main call and every pair call, as the endpoints reported them;
	// ModelCalls counts the calls that answered (main + pair), PairErrors the pair calls that did not.
	InputTokens  int `json:"input_tokens,omitempty"`
	OutputTokens int `json:"output_tokens,omitempty"`
	ModelCalls   int `json:"model_calls,omitempty"`
	PairErrors   int `json:"pair_errors,omitempty"`
	// PairCacheHits (v0.6) counts pair answers served from the pair cache (identical input answered before).
	PairCacheHits int `json:"pair_cache_hits,omitempty"`
}

// ActionsReport records the GitHub writes made for one verdict. Errors never change the verdict.
type ActionsReport struct {
	Applied []string `json:"applied"`           // writes performed, e.g. "status:failure", "label+:mergeone:hold"
	Skipped string   `json:"skipped,omitempty"` // why the whole layer did nothing (disabled, no token, no PR number)
	Errors  []string `json:"errors"`
	// Related (v0.8) is the cross-PR check as it was written for this head: its status context and state. A portal
	// that answers the check for a person ("not a duplicate") needs the context's name; nil when the policy has none.
	Related *RelatedCheck `json:"related,omitempty"`
}

// RelatedCheck is the cross-PR commit status of one head (actions.related_context).
type RelatedCheck struct {
	Context string `json:"context"`
	State   string `json:"state"` // success | failure | error
}

// PRMeta is what the PR memory needs about the change under decision (all optional).
type PRMeta struct {
	Repo      string
	Number    int
	Title     string
	Body      string
	Author    string
	Base      string // base branch the PR targets
	Paths     []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Candidate is a memory hit as the engine sees it (decoupled from the memory package).
type Candidate struct {
	Number    int     `json:"number"`
	Score     float64 `json:"score"`
	State     string  `json:"state"`
	Title     string  `json:"title"`
	PairState string  `json:"-"`
}

// Memory is the optional PR-memory hook (run 4). Returns top-k candidates with rendered pair states.
type Memory interface {
	Candidates(meta PRMeta, aState string, k int) []Candidate
}

// Outcome is a (verdict, route, reason) triple used by rules, default and on_error.
type Outcome struct {
	Verdict string `yaml:"verdict" json:"verdict"`
	Route   string `yaml:"route" json:"route"`
	Reason  string `yaml:"reason" json:"reason"`
}

// Rule is one policy rule: all conditions must hold (AND); first match wins.
type Rule struct {
	Name string            `yaml:"name"`
	When map[string]string `yaml:"when"`
	// Paths / PathsOnly (v0.7, pathrules.go): at least one changed file matches / every changed file matches.
	Paths     []string `yaml:"paths"`
	PathsOnly []string `yaml:"paths_only"`
	Verdict   string   `yaml:"verdict"`
	Route     string   `yaml:"route"`
	Reason    string   `yaml:"reason"`
	conds     []cond
	pathAny   []pathGlob
	pathOnly  []pathGlob
}

type cond struct {
	q   string
	op  string
	val float64
}

// Policy mirrors mergeone/gate/policy.yaml.
type Policy struct {
	Version int    `yaml:"version"`
	Model   string `yaml:"model"`    // key in prompts/models.yaml, or mock
	ModelID string `yaml:"model_id"` // optional pin, e.g. pplx-decider-flash-v1.2
	// Provider overrides or replaces the registry row for Model: a private endpoint, a local llama.cpp
	// server, a model that is not in models.yaml yet. Same keys as a models.yaml entry.
	Provider         map[string]any `yaml:"provider"`
	QuestionSet      string         `yaml:"question_set"`
	Calibration      string         `yaml:"calibration"`
	AlwaysHumanPaths []string       `yaml:"always_human_paths"`
	Rules            []Rule         `yaml:"rules"`
	Default          Outcome        `yaml:"default"`
	OnError          Outcome        `yaml:"on_error"`
	Memory           struct {
		Enabled bool `yaml:"enabled"`
		TopK    int  `yaml:"top_k"`
		// PairState is how A and B are rendered for the same_change pair call: "compact" (default from
		// v0.3; PROTOCOL.md §R8 C1, R8-H1) or "full" (the run-4 rendering). The main call is always full.
		PairState string `yaml:"pair_state"`
		// PairCache (v0.6, default true): reuse a same_change answer when the identical pair input was answered
		// in the last 24 h. false = every pair call is made on every decision.
		PairCache *bool `yaml:"pair_cache"`
	} `yaml:"memory"`
	// DiffOrder (v0.9): which part of a diff longer than the state's 4,000 characters is shown. "original" (the
	// default) is the diff's own order; "focused" shows test files first, then source, then configuration and
	// docs, then lockfiles and generated files. Run 12 (R12-H1): focused is no worse on the eight-question mean
	// and is not shown to be better, so it is an option and not the default.
	DiffOrder string `yaml:"diff_order"`
	// Budget (v0.6): a ceiling on model spend per UTC day; see BudgetSpec.
	Budget  BudgetSpec `yaml:"budget"`
	Actions Actions    `yaml:"actions"`
	// MaxRounds caps review loops: after this many non-pass verdicts on one PR, route to a human (0 = off).
	MaxRounds int `yaml:"max_rounds"`
	// Drift monitor (docs/drift-monitor.md): on by default since v0.3 (run 8 R8-H5; LoadPolicy sets it when the
	// key is absent). When on, rules reading a degraded question are not evaluated and the PR gets OnDrift
	// (default hold → human; `ignore` keeps the rules).
	Drift struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"drift"`
	OnDrift DriftOutcome `yaml:"on_drift"`
	// Portal (docs/portal.md): outbound ingest to the hosted portal (URL + Token) and the gateway's own
	// /api/* read API (APIToken, Origin for CORS). Values may name environment variables (${VAR}).
	Portal Portal `yaml:"portal"`
	// ReuseVerdictOnSamePatch (v0.4, default true): a new head whose patch id, policy hash and served model
	// version match an earlier error-free decision on the same PR copies that verdict instead of calling the
	// model (the record carries reused_from). `false` asks the model on every head.
	ReuseVerdictOnSamePatch bool `yaml:"reuse_verdict_on_same_patch"`
	// Debounce (v0.4, top-level `debounce:`, default 45s; 0 disables): synchronize events on one PR within
	// this window are coalesced and only the PR's head when the timer fires is decided.
	Debounce time.Duration `yaml:"-"`
	// Mode (v0.5): "enforce" (default) writes verdicts to GitHub as the actions block says; "shadow" decides
	// and records every PR exactly the same way and writes nothing to GitHub — no status, label, comment,
	// pending status or check-run. The gatelog, /stats and the portal show what the gate would have done.
	Mode string `yaml:"mode"`
	// LogState (v0.5.1): what of the model's input the gatelog (and so the portal) keeps. "full" (default) keeps the
	// rendered PR state, bounded diff included — the audit trail. "hash" keeps only the title and summary lines
	// (what the portal's rows show); the input's sha256 is on every record either way.
	LogState string `yaml:"log_state"`
	// Resilience (v0.5, top-level `resilience:`): retries and the circuit breaker around every model call.
	// Durations are Go strings ("500ms", "30s"). Absent keys take the defaults in the comments.
	Resilience ResilienceSpec `yaml:"resilience"`
}

// BudgetSpec is the `budget:` block: ceilings on model spend at list price per UTC day, for the whole gateway
// and per repository. 0 = no ceiling. When a ceiling is reached new heads are not sent to the model: they get
// OnExceeded (default hold → human, "Daily model budget reached") until 00:00 UTC. Verdict reuse and the pair
// cache cost nothing and keep working.
type BudgetSpec struct {
	DailyUSD        float64 `yaml:"daily_usd" json:"daily_usd"`
	PerRepoDailyUSD float64 `yaml:"per_repo_daily_usd" json:"per_repo_daily_usd"`
	OnExceeded      Outcome `yaml:"on_exceeded" json:"on_exceeded"`
}

// ResilienceSpec is the `resilience:` block as written in policy.yaml.
type ResilienceSpec struct {
	Retries         *int   `yaml:"retries" json:"retries"`                             // extra attempts on a transient failure; default 2
	Backoff         string `yaml:"backoff" json:"backoff,omitempty"`                   // first wait, doubled per attempt; default 500ms
	MaxBackoff      string `yaml:"max_backoff" json:"max_backoff,omitempty"`           // cap; default 8s
	BreakerFailures *int   `yaml:"breaker_failures" json:"breaker_failures"`           // consecutive failed decisions that open it; 0 off; default 5
	BreakerCooldown string `yaml:"breaker_cooldown" json:"breaker_cooldown,omitempty"` // default 30s
}

// Durations parses the block's duration strings; an unparsable one is an error named for its key.
func (r ResilienceSpec) Durations() (backoff, maxBackoff, cooldown time.Duration, err error) {
	parse := func(key, v string) (time.Duration, error) {
		if v == "" {
			return 0, nil
		}
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			return 0, fmt.Errorf("resilience.%s %q: want a duration such as 500ms or 30s", key, v)
		}
		return d, nil
	}
	if backoff, err = parse("backoff", r.Backoff); err != nil {
		return
	}
	if maxBackoff, err = parse("max_backoff", r.MaxBackoff); err != nil {
		return
	}
	cooldown, err = parse("breaker_cooldown", r.BreakerCooldown)
	return
}

// Policy modes.
const (
	ModeEnforce = "enforce"
	ModeShadow  = "shadow"
)

// LoggedState is what Record.State holds for a rendered state under the policy's log_state.
func (p *Policy) LoggedState(state string) string {
	if p == nil || p.LogState != "hash" {
		return state
	}
	var keep []string
	for _, l := range strings.Split(state, "\n") {
		if strings.HasPrefix(l, "PULL REQUEST TITLE: ") || strings.HasPrefix(l, "SUMMARY: ") {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "\n")
}

// Shadow reports whether the gateway must not write to GitHub.
func (p *Policy) Shadow() bool { return p != nil && p.Mode == ModeShadow }

// DefaultDebounce is the debounce window when the policy has no `debounce:` key.
const DefaultDebounce = 45 * time.Second

// parseDebounce reads `debounce:` as a Go duration ("45s", "2m", "0") or a number of seconds.
func parseDebounce(v any) (time.Duration, error) {
	switch x := v.(type) {
	case string:
		if n, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
			return time.Duration(n * float64(time.Second)), nil
		}
		return time.ParseDuration(strings.TrimSpace(x))
	case int:
		return time.Duration(x) * time.Second, nil
	case int64:
		return time.Duration(x) * time.Second, nil
	case uint64:
		return time.Duration(x) * time.Second, nil
	case float64:
		return time.Duration(x * float64(time.Second)), nil
	}
	return 0, fmt.Errorf("want a duration such as 45s, or 0")
}

// Hash is a SHA-256 over every policy key that can change a verdict (rules, default, on_error,
// always_human_paths, question_set, model, model_id, provider, calibration, memory, max_rounds, drift,
// on_drift). Verdict reuse (reuse_verdict_on_same_patch) only copies across decisions with the same hash.
func (p *Policy) Hash() string {
	if p == nil {
		return ""
	}
	type rule struct {
		Name, Verdict, Route, Reason string
		When                         map[string]string
		// omitted when empty, so a policy without path rules hashes exactly as it did before v0.7
		Paths     []string `json:",omitempty"`
		PathsOnly []string `json:",omitempty"`
	}
	rules := make([]rule, len(p.Rules))
	for i, r := range p.Rules {
		rules[i] = rule{r.Name, r.Verdict, r.Route, r.Reason, r.When, r.Paths, r.PathsOnly}
	}
	b, _ := json.Marshal(map[string]any{
		"version": p.Version, "model": p.Model, "model_id": p.ModelID, "provider": p.Provider,
		"question_set": p.QuestionSet, "calibration": p.Calibration, "always_human_paths": p.AlwaysHumanPaths,
		"rules": rules, "default": p.Default, "on_error": p.OnError, "memory": p.Memory, "max_rounds": p.MaxRounds,
		"drift": p.Drift.Enabled, "on_drift": map[string]any{"ignore": p.OnDrift.Ignore, "outcome": p.OnDrift.Outcome},
	})
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Portal is the policy's `portal:` block. All fields are optional; an empty block changes nothing.
type Portal struct {
	URL      string `yaml:"url"`       // outbound: every gatelog record is POSTed to <url>/ingest
	Token    string `yaml:"token"`     // outbound bearer token, issued by the portal per repository
	APIToken string `yaml:"api_token"` // inbound: bearer token required on /api/* ("" = only on a localhost bind)
	Origin   string `yaml:"origin"`    // CORS origin allowed on /api/* (default: the origin of url)
}

// PortalTokenFile is where `mergeone connect` stores a repository's portal token: .mergeone/portal-token beside the
// policy, mode 0600. The policy's own token (usually ${MERGEONE_PORTAL_TOKEN}) wins when it is set.
func PortalTokenFile(policyPath string) string {
	return filepath.Join(filepath.Dir(policyPath), ".mergeone", "portal-token")
}

// ReadPortalTokenFile returns the stored token, or "" when there is none.
func ReadPortalTokenFile(policyPath string) string {
	b, err := os.ReadFile(PortalTokenFile(policyPath))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// CORSOrigin is the origin /api/* answers CORS requests for: Origin, else scheme://host of URL.
func (p Portal) CORSOrigin() string {
	if p.Origin != "" {
		return strings.TrimRight(p.Origin, "/")
	}
	if i := strings.Index(p.URL, "://"); i > 0 {
		rest := p.URL[i+3:]
		if j := strings.Index(rest, "/"); j >= 0 {
			rest = rest[:j]
		}
		return p.URL[:i+3] + rest
	}
	return ""
}

// Actions is the policy's `actions:` block: deterministic GitHub write-back of a verdict (commit status,
// exclusive labels, one comment per head sha, reviewers). Off by default; used only in webhook/CI mode.
type Actions struct {
	Enabled       bool   `yaml:"enabled"`
	StatusContext string `yaml:"status_context"` // default "mergeone"
	Comment       *bool  `yaml:"comment"`        // default true
	// CommentMode (v0.5): "update" (default) keeps one verdict comment per PR and edits it on every new head
	// (the earlier heads are listed in it); "per_head" posts a new comment for every head, as v0.4 did.
	CommentMode string `yaml:"comment_mode"`
	// RelatedContext (v0.8, optional): a second commit status that answers one question only: does another open
	// pull request look like the same change? Set it (e.g. "mergeone/related") to require that check in a branch
	// rule beside another reviewer's or approver's own checks, without adopting the whole verdict. It is success
	// when nothing related was found, failure when the duplicate answer is at or above RelatedThreshold (or the
	// decision's route is dedup), error when the comparison could not be made. Needs memory.enabled.
	RelatedContext string `yaml:"related_context"`
	// RelatedThreshold is the calibrated duplicate_of probability from which the related check fails (default 0.7,
	// the shipped duplicate-of rule's own threshold).
	RelatedThreshold float64       `yaml:"related_threshold"`
	OnPass           VerdictAction `yaml:"on_pass"`
	OnHold           VerdictAction `yaml:"on_hold"`
	OnBlock          VerdictAction `yaml:"on_block"`
	// QuestionSet is the policy's question_set (not a YAML key; LoadPolicy copies it here) so the verdict
	// comment lists the questions the gate asked.
	QuestionSet string `yaml:"-"`
}

// VerdictAction is what one verdict writes. A missing labels key takes the default label; `labels: []` sets none.
type VerdictAction struct {
	Status        string   `yaml:"status"` // success | failure | pending | error
	Labels        []string `yaml:"labels"`
	Reviewers     []string `yaml:"reviewers"`      // hold/block only, and only when route == "human"
	TeamReviewers []string `yaml:"team_reviewers"` // team slugs, same rule
}

// For returns the action for a verdict (false for an unknown verdict).
func (a Actions) For(verdict string) (VerdictAction, bool) {
	switch verdict {
	case "pass":
		return a.OnPass, true
	case "hold":
		return a.OnHold, true
	case "block":
		return a.OnBlock, true
	}
	return VerdictAction{}, false
}

// CommentEnabled reports whether the per-sha comment is posted (default true).
func (a Actions) CommentEnabled() bool { return a.Comment == nil || *a.Comment }

// Normalize fills defaults and validates statuses (LoadPolicy calls it; idempotent).
func (a *Actions) Normalize() error {
	if a.StatusContext == "" {
		a.StatusContext = "mergeone"
	}
	defaults := []struct {
		name   string
		va     *VerdictAction
		status string
	}{{"on_pass", &a.OnPass, "success"}, {"on_hold", &a.OnHold, "failure"}, {"on_block", &a.OnBlock, "failure"}}
	for _, d := range defaults {
		if d.va.Status == "" {
			d.va.Status = d.status
		}
		switch d.va.Status {
		case "success", "failure", "pending", "error":
		default:
			return fmt.Errorf("actions.%s.status %q: want success|failure|pending|error", d.name, d.va.Status)
		}
		if d.va.Labels == nil {
			d.va.Labels = []string{"mergeone:" + strings.TrimPrefix(d.name, "on_")}
		}
	}
	if len(a.OnPass.Reviewers)+len(a.OnPass.TeamReviewers) > 0 {
		return fmt.Errorf("actions.on_pass: reviewers are only requested on hold/block")
	}
	if a.RelatedThreshold == 0 {
		a.RelatedThreshold = 0.7
	}
	if a.RelatedThreshold < 0 || a.RelatedThreshold > 1 {
		return fmt.Errorf("actions.related_threshold %v: want a probability in (0, 1]", a.RelatedThreshold)
	}
	if a.RelatedContext != "" && a.RelatedContext == a.StatusContext {
		return fmt.Errorf("actions.related_context %q is the verdict's own status_context: give the related check its own name", a.RelatedContext)
	}
	switch a.CommentMode {
	case "":
		a.CommentMode = CommentUpdate
	case CommentUpdate, CommentPerHead:
	default:
		return fmt.Errorf("actions.comment_mode %q: want update or per_head", a.CommentMode)
	}
	return nil
}

// Comment modes.
const (
	CommentUpdate  = "update"
	CommentPerHead = "per_head"
)

var condRE = regexp.MustCompile(`^\s*(>=|<=|>|<|==)\s*([0-9.]+)\s*$`)

// LoadPolicy parses a policy file and compiles its rule conditions.
func LoadPolicy(path string) (*Policy, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Policy
	if err := yaml.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("policy %s: %w", path, err)
	}
	var keys struct {
		Drift struct {
			Enabled *bool `yaml:"enabled"`
		} `yaml:"drift"`
		Reuse    *bool `yaml:"reuse_verdict_on_same_patch"`
		Debounce any   `yaml:"debounce"`
	}
	if err := yaml.Unmarshal(b, &keys); err == nil {
		if keys.Drift.Enabled == nil {
			p.Drift.Enabled = true // v0.3 default (R8-H5 passed); `drift: {enabled: false}` turns it off
		}
		if keys.Reuse == nil {
			p.ReuseVerdictOnSamePatch = true // v0.4 default
		}
		p.Debounce = DefaultDebounce
		if keys.Debounce != nil {
			d, err := parseDebounce(keys.Debounce)
			if err != nil || d < 0 {
				return nil, fmt.Errorf("policy %s: debounce %v: want a duration such as 45s, or 0 to disable", path, keys.Debounce)
			}
			p.Debounce = d
		}
	}
	if p.QuestionSet == "" {
		p.QuestionSet = "v2" // v0.3: v4 (once calibration_<model>_v4.json exists)
	}
	if p.Model == "" {
		p.Model = "jev"
	}
	if p.Memory.TopK <= 0 {
		p.Memory.TopK = 10 // v0.3 default (run 6B); the shipped policy.yaml says so too
	}
	if p.Default.Verdict == "" {
		p.Default = Outcome{"pass", "auto-merge", ""}
	}
	if p.OnError.Verdict == "" {
		p.OnError = Outcome{"hold", "human", "Decision model unavailable"}
	}
	if !p.OnDrift.Ignore && p.OnDrift.Verdict == "" {
		p.OnDrift.Outcome = Outcome{Verdict: "hold", Route: "human"}
	}
	p.Portal.URL = strings.TrimRight(os.ExpandEnv(p.Portal.URL), "/")
	p.Portal.Token = os.ExpandEnv(p.Portal.Token)
	if p.Portal.URL != "" && p.Portal.Token == "" {
		// `mergeone connect` keeps the repository's portal token beside the policy, outside the repository's history
		p.Portal.Token = ReadPortalTokenFile(path)
	}
	p.Portal.APIToken = os.ExpandEnv(p.Portal.APIToken)
	p.Portal.Origin = os.ExpandEnv(p.Portal.Origin)
	switch p.DiffOrder {
	case "":
		p.DiffOrder = DiffOrderOriginal
	case DiffOrderOriginal, DiffOrderFocused:
	default:
		return nil, fmt.Errorf("policy %s: diff_order %q: want original or focused", path, p.DiffOrder)
	}
	switch p.Memory.PairState {
	case "":
		p.Memory.PairState = PairStateCompact
	case PairStateCompact, PairStateFull:
	default:
		return nil, fmt.Errorf("policy %s: memory.pair_state %q: want compact or full", path, p.Memory.PairState)
	}
	if p.MaxRounds < 0 {
		return nil, fmt.Errorf("policy %s: max_rounds %d: want >= 0", path, p.MaxRounds)
	}
	if p.Budget.DailyUSD < 0 || p.Budget.PerRepoDailyUSD < 0 {
		return nil, fmt.Errorf("policy %s: budget.daily_usd and per_repo_daily_usd want >= 0", path)
	}
	if p.Budget.OnExceeded.Verdict == "" {
		p.Budget.OnExceeded = Outcome{Verdict: "hold", Route: "human", Reason: "Daily model budget reached"}
	}
	if v := p.Budget.OnExceeded.Verdict; v != "hold" && v != "block" {
		return nil, fmt.Errorf("policy %s: budget.on_exceeded.verdict %q: want hold or block (a budget never passes a PR)", path, v)
	}
	switch p.LogState {
	case "":
		p.LogState = "full"
	case "full", "hash":
	default:
		return nil, fmt.Errorf("policy %s: log_state %q: want full or hash", path, p.LogState)
	}
	switch p.Mode {
	case "":
		p.Mode = ModeEnforce
	case ModeEnforce, ModeShadow:
	default:
		return nil, fmt.Errorf("policy %s: mode %q: want enforce or shadow", path, p.Mode)
	}
	if _, _, _, err := p.Resilience.Durations(); err != nil {
		return nil, fmt.Errorf("policy %s: %w", path, err)
	}
	if p.Resilience.Retries != nil && *p.Resilience.Retries < 0 || p.Resilience.BreakerFailures != nil && *p.Resilience.BreakerFailures < 0 {
		return nil, fmt.Errorf("policy %s: resilience.retries and breaker_failures want >= 0", path)
	}
	if err := p.compile(); err != nil {
		return nil, err
	}
	if err := p.Actions.Normalize(); err != nil {
		return nil, fmt.Errorf("policy %s: %w", path, err)
	}
	p.Actions.QuestionSet = p.QuestionSet
	if p.Actions.RelatedContext != "" && !p.Memory.Enabled {
		return nil, fmt.Errorf("actions.related_context needs memory.enabled: true (without PR memory the check would report nothing related for every pull request)")
	}
	return &p, nil
}

// compile parses rule conditions; exported behaviour is unchanged.
func (p *Policy) compile() error {
	for i := range p.Rules {
		r := &p.Rules[i]
		var gerr error
		if r.pathAny, gerr = compileGlobs(r.Paths); gerr != nil {
			return fmt.Errorf("rule %q: paths: %w", r.Name, gerr)
		}
		if r.pathOnly, gerr = compileGlobs(r.PathsOnly); gerr != nil {
			return fmt.Errorf("rule %q: paths_only: %w", r.Name, gerr)
		}
		r.conds = r.conds[:0]
		keys := make([]string, 0, len(r.When))
		for k := range r.When {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, q := range keys {
			m := condRE.FindStringSubmatch(r.When[q])
			if m == nil {
				return fmt.Errorf("rule %q: bad condition %q for %s", r.Name, r.When[q], q)
			}
			v, _ := strconv.ParseFloat(m[2], 64)
			r.conds = append(r.conds, cond{q, m[1], v})
		}
	}
	return nil
}

// Calibrator is a per-question piecewise-linear map (isotonic fit from gatebench).
type Calibrator struct {
	maps map[string]calMap
	// FitStats is the optional `fit_stats` block of the calibration file: the raw answers the map was fit
	// on, per question. The drift monitor's reference while the gatelog is younger than 35 days.
	FitStats map[string]QStats
	// Path is the file the map came from ("" = identity map); FitAt is its modification time.
	Path  string
	FitAt time.Time
	// Meta is the optional `fit_meta` block `mergeone calibrate --from-gatelog` writes (nil otherwise).
	Meta *FitMeta
}

// FitMeta records where a calibration map came from when it was refit from the gatelog.
type FitMeta struct {
	Source        string    `json:"source"` // gatelog
	Label         string    `json:"label"`
	Since         time.Time `json:"since"`
	FitAt         time.Time `json:"fit_at"`
	N             int       `json:"n"`
	ModelVersions []string  `json:"model_versions"`
}

type calMap struct {
	X []float64 `json:"x"`
	Y []float64 `json:"y"`
}

// LoadCalibration reads calibration_<model>_<qset>.json; a missing file is the identity map.
func LoadCalibration(path string) (*Calibrator, error) {
	c := &Calibrator{}
	if path == "" {
		return c, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("calibration %s: %w", path, err)
	}
	c.Path = path
	if fi, err := os.Stat(path); err == nil {
		c.FitAt = fi.ModTime().UTC()
	}
	if fs, ok := raw["fit_stats"]; ok {
		if err := json.Unmarshal(fs, &c.FitStats); err != nil {
			return nil, fmt.Errorf("calibration %s: fit_stats: %w", path, err)
		}
		delete(raw, "fit_stats")
	}
	if fm, ok := raw["fit_meta"]; ok {
		c.Meta = &FitMeta{}
		if err := json.Unmarshal(fm, c.Meta); err != nil {
			return nil, fmt.Errorf("calibration %s: fit_meta: %w", path, err)
		}
		delete(raw, "fit_meta")
	}
	c.maps = make(map[string]calMap, len(raw))
	for q, m := range raw {
		var cm calMap
		if err := json.Unmarshal(m, &cm); err != nil {
			return nil, fmt.Errorf("calibration %s: %s: %w", path, q, err)
		}
		c.maps[q] = cm
	}
	return c, nil
}

// Apply maps raw probabilities through the calibration tables.
func (c *Calibrator) Apply(raw map[string]float64) map[string]float64 {
	out := make(map[string]float64, len(raw))
	for q, p := range raw {
		m, ok := c.maps[q]
		if !ok || len(m.X) == 0 || math.IsNaN(p) {
			out[q] = p
			continue
		}
		out[q] = interp(p, m.X, m.Y)
	}
	return out
}

func interp(x float64, xs, ys []float64) float64 {
	if x <= xs[0] {
		return ys[0]
	}
	if x >= xs[len(xs)-1] {
		return ys[len(ys)-1]
	}
	i := sort.SearchFloat64s(xs, x)
	if xs[i] == x {
		return ys[i]
	}
	x0, x1, y0, y1 := xs[i-1], xs[i], ys[i-1], ys[i]
	return y0 + (y1-y0)*(x-x0)/(x1-x0)
}

// Gate = policy + model + calibrator (+ optional PR memory for duplicate_of).
type Gate struct {
	Policy *Policy
	Model  Model
	Cal    *Calibrator
	Memory Memory // nil → duplicate_of is never set and dedup rules never fire
	PairK  int    // candidates asked per PR (default 5 when unset here; LoadPolicy fills memory.top_k = 10)
	// PairConcurrency bounds the same_change calls in flight for one decision (default 8; 1 = sequential).
	// It changes latency only: aggregation is in candidate order whatever the completion order.
	PairConcurrency int
	// PairCache (v0.6) answers a pair call whose exact input was answered before; nil = every pair call is made.
	PairCache *PairCache
	// Degraded returns the questions the drift monitor currently flags (nil = none). Read only when
	// policy drift.enabled is true.
	Degraded func() map[string]bool
}

// PolicyHash is Policy.Hash plus the model behind the gate and the calibration map it applies (path and
// modification time): the `policy_hash` field of every gatelog record.
func (g *Gate) PolicyHash() string {
	if g == nil || g.Policy == nil {
		return ""
	}
	name, cal := "", ""
	if g.Model != nil {
		name = g.Model.Name()
	}
	if g.Cal != nil {
		cal = g.Cal.Path + "@" + g.Cal.FitAt.UTC().Format(time.RFC3339Nano)
	}
	s := sha256.Sum256([]byte(g.Policy.Hash() + "\x00" + name + "\x00" + cal))
	return hex.EncodeToString(s[:])
}

// DegradedNow is the sorted list of questions the drift monitor flags right now (nil when off or none):
// what Result.Drift would carry for a decision made now.
func (g *Gate) DegradedNow() []string {
	if deg := sortedKeys(g.degradedSet()); len(deg) > 0 {
		return deg
	}
	return nil
}

// questions is the policy's main question list (v2 when no policy is set).
func (g *Gate) questions() []string {
	if g.Policy == nil {
		return QuestionsV2
	}
	return Questions(g.Policy.QuestionSet)
}

// precheck returns the result for a change that never reaches the model (protected path, no model).
func (g *Gate) precheck(sha string, now time.Time, paths []string) *Result {
	for _, prefix := range g.Policy.AlwaysHumanPaths {
		for _, p := range paths {
			if strings.HasPrefix(p, prefix) {
				return &Result{Verdict: "hold", Route: "human", Reason: "touches protected path " + prefix, Rule: "always_human_paths",
					Probs: map[string]float64{}, RawProbs: map[string]float64{}, InputSHA256: sha, TS: now}
			}
		}
	}
	if g.Model == nil {
		return &Result{Verdict: g.Policy.OnError.Verdict, Route: g.Policy.OnError.Route, Reason: g.Policy.OnError.Reason + ": no model", Rule: "on_error",
			Probs: map[string]float64{}, RawProbs: map[string]float64{}, InputSHA256: sha, Error: "no model configured", TS: now}
	}
	return nil
}

// finish turns the main (policy question set) decision into a result (on_error on model failure).
func (g *Gate) finish(d Decision, sha string, now time.Time, files []string) Result {
	if d.Error != "" {
		return Result{Verdict: g.Policy.OnError.Verdict, Route: g.Policy.OnError.Route, Reason: g.Policy.OnError.Reason, Rule: "on_error",
			Probs: map[string]float64{}, RawProbs: map[string]float64{}, ModelVersion: d.ModelVersion, LatencyMS: d.LatencyMS, ModelLatencySumMS: d.LatencyMS,
			CostUSD: d.CostUSD, InputSHA256: sha, Error: d.Error, TS: now, Retries: max(0, d.Attempts-1),
			InputTokens: d.InputTokens, OutputTokens: d.OutputTokens}
	}
	cal := g.Cal.Apply(d.Probs)
	rule, out := g.MatchPaths(cal, files)
	res := Result{Verdict: out.Verdict, Route: out.Route, Reason: out.Reason, Rule: rule, Probs: cal, RawProbs: d.Probs,
		ModelVersion: d.ModelVersion, LatencyMS: d.LatencyMS, ModelLatencySumMS: d.LatencyMS, CostUSD: d.CostUSD, InputSHA256: sha, TS: now, Retries: max(0, d.Attempts-1),
		InputTokens: d.InputTokens, OutputTokens: d.OutputTokens, ModelCalls: 1}
	if deg := sortedKeys(g.degradedSet()); len(deg) > 0 {
		res.Drift = deg
	}
	if g.Policy.HasPathRules() { // kept so the verdict can be explained and replayed; bounded
		res.ChangedPaths = files
		if len(files) > MaxChangedPaths {
			res.ChangedPaths = files[:MaxChangedPaths]
		}
	}
	return res
}

func inputSHA(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

// Decide runs the full pipeline for one change. It never panics on model
// failure: on_error applies (fail closed).
func (g *Gate) Decide(state string, paths []string) Result {
	return g.DecideCtx(context.Background(), state, paths)
}

// DecideCtx is Decide with a context (see DecideForCtx).
func (g *Gate) DecideCtx(ctx context.Context, state string, paths []string) Result {
	sha := inputSHA(state)
	now := time.Now().UTC()
	if r := g.precheck(sha, now, paths); r != nil {
		return *r
	}
	res := g.finish(g.callMain(ctx, state), sha, now, paths)
	if ctx.Err() != nil {
		res.Error = ErrCanceled
	}
	return res
}

// Pair-call renderings (policy memory.pair_state).
const (
	DiffOrderOriginal = "original"
	DiffOrderFocused  = "focused"
	PairStateCompact  = "compact"
	PairStateFull     = "full"
)

// pairStage is the memory half of DecideFor: retrieval + one same_change call per candidate.
type pairStage struct {
	cands    []Candidate
	ds       []Decision // ds[i] answers cands[i]
	render   string     // compact | full: what the pair calls were sent
	fallback int        // candidates sent full under compact because the state is not a render_state text
	cached   []bool     // cached[i]: ds[i] came from the pair cache (no call was made)
}

// pairRender is the policy's pair-call rendering ("" = compact, the default).
func (g *Gate) pairRender() string {
	if g.Policy != nil && g.Policy.Memory.PairState == PairStateFull {
		return PairStateFull
	}
	return PairStateCompact
}

// renderPairs rewrites each candidate's full pair state with the C1 compact rules (render.CompactPairState,
// A compacted from the full state). A state the compact rules cannot parse (not a render_state text, e.g.
// a caller-supplied MCP state) is sent full and counted, never dropped.
func (g *Gate) renderPairs(state string, cands []Candidate) (string, int) {
	if g.pairRender() == PairStateFull {
		return PairStateFull, 0
	}
	fallback := 0
	for i := range cands {
		if cs, err := render.CompactPairState(cands[i].PairState, state); err == nil {
			cands[i].PairState = cs
		} else {
			fallback++
		}
	}
	return PairStateCompact, fallback
}

// pairs retrieves the top-k candidates and asks same_change for each, at most PairConcurrency at a time.
// Results are indexed by candidate, so the caller aggregates in candidate order.
func (g *Gate) pairs(ctx context.Context, state string, meta PRMeta) pairStage {
	k := g.PairK
	if k <= 0 {
		k = 5
	}
	cands := g.Memory.Candidates(meta, state, k)
	rend, fallback := g.renderPairs(state, cands)
	ds := make([]Decision, len(cands))
	hit := make([]bool, len(cands))
	conc := g.PairConcurrency
	if conc <= 0 {
		conc = 8
	}
	if conc == 1 || len(cands) <= 1 {
		for i, c := range cands {
			ds[i], hit[i] = g.decidePair(ctx, c.PairState)
		}
		return pairStage{cands, ds, rend, fallback, hit}
	}
	sem := make(chan struct{}, conc)
	var wg sync.WaitGroup
	for i := range cands {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			ds[i], hit[i] = g.decidePair(ctx, cands[i].PairState)
		}(i)
	}
	wg.Wait()
	return pairStage{cands, ds, rend, fallback, hit}
}

// PairDecider is implemented by a model wrapper that treats pair calls differently from the main call (the
// resilience wrapper: a failed pair call does not count toward the circuit breaker).
type PairDecider interface {
	DecidePair(state string, questions []string) Decision
}

// DecideFor is Decide plus the run-4 signals when a PR memory is configured:
// duplicate_of = max over top-k candidates of same_change, silent_days from UpdatedAt.
// Both are added to the probability map so policy rules can reference them.
//
// With a memory, the main call and the pair stage (retrieval + same_change calls, which need
// only state and meta) run at the same time and are joined before policy matching; pair calls run
// PairConcurrency at a time. Result.LatencyMS is then the wall clock of the whole decision and
// Result.ModelLatencySumMS the sum over every model call counted (the pre-parallel LatencyMS).
func (g *Gate) DecideFor(state string, meta PRMeta) Result {
	return g.DecideForCtx(context.Background(), state, meta)
}

// DecideForCtx is DecideFor with a context: when ctx is cancelled the calls in flight are abandoned, the ones
// not yet started are not made, and the result carries Error == ErrCanceled (the caller drops it).
func (g *Gate) DecideForCtx(ctx context.Context, state string, meta PRMeta) Result {
	if g.Memory == nil || meta.Repo == "" {
		return g.decideForNoMemory(ctx, state, meta)
	}
	t0 := time.Now()
	sha := inputSHA(state)
	now := time.Now().UTC()
	if r := g.precheck(sha, now, meta.Paths); r != nil {
		return *r
	}
	mainCh := make(chan Decision, 1)
	go func() { mainCh <- g.callMain(ctx, state) }()
	ps := g.pairs(ctx, state, meta)
	res := g.finish(<-mainCh, sha, now, meta.Paths)
	if ctx.Err() != nil {
		res.Error = ErrCanceled
	}
	if res.Error != "" {
		res.LatencyMS = wallMS(t0)
		return res // pair answers are discarded, as when they were never asked
	}
	extra := map[string]any{}
	g.silentDays(&res, meta, extra)
	best, bestN := 0.0, 0
	var seen []map[string]any
	for i, c := range ps.cands {
		d := ps.ds[i]
		res.ModelLatencySumMS += d.LatencyMS
		res.CostUSD += d.CostUSD
		res.InputTokens += d.InputTokens
		res.OutputTokens += d.OutputTokens
		switch {
		case ps.cached[i]:
			res.PairCacheHits++
		case d.Error != "":
			res.PairErrors++
		default:
			res.ModelCalls++
		}
		p := d.Probs["same_change"]
		if d.Error != "" || math.IsNaN(p) {
			p = 0
		}
		seen = append(seen, map[string]any{"number": c.Number, "state": c.State, "title": c.Title, "retrieval": c.Score, "duplicate_of": math.Round(p*1000) / 1000})
		if p > best {
			best, bestN = p, c.Number
		}
	}
	res.Probs["duplicate_of"] = math.Round(best*1000) / 1000
	extra["candidates"] = seen
	if len(ps.cands) > 0 {
		extra["render"] = ps.render
		if ps.fallback > 0 {
			extra["render_fallback"] = ps.fallback
		}
	}
	if bestN != 0 {
		extra["duplicate_candidate"] = bestN
	}
	g.rematch(&res, extra)
	res.LatencyMS = wallMS(t0)
	return res
}

// decideForNoMemory is DecideFor without a memory (or without a repo): unchanged from before the pair stage
// was parallelised, LatencyMS is the main call's latency.
func (g *Gate) decideForNoMemory(ctx context.Context, state string, meta PRMeta) Result {
	res := g.DecideCtx(ctx, state, meta.Paths)
	if res.Error != "" || res.Rule == "always_human_paths" || g.Model == nil {
		return res
	}
	extra := map[string]any{}
	g.silentDays(&res, meta, extra)
	g.rematch(&res, extra)
	return res
}

func (g *Gate) silentDays(res *Result, meta PRMeta, extra map[string]any) {
	if !meta.UpdatedAt.IsZero() {
		days := time.Since(meta.UpdatedAt).Hours() / 24
		res.Probs["silent_days"] = math.Round(days*10) / 10
		extra["silent_days"] = res.Probs["silent_days"]
	}
}

func (g *Gate) rematch(res *Result, extra map[string]any) {
	if len(extra) == 0 {
		return
	}
	res.Extra = extra
	rule, out := g.MatchPaths(res.Probs, res.ChangedPaths)
	res.Rule, res.Verdict, res.Route, res.Reason = rule, out.Verdict, out.Route, out.Reason
	if n, ok := extra["duplicate_candidate"].(int); ok && rule == "duplicate-of" {
		res.Reason = fmt.Sprintf("%s (#%d)", out.Reason, n)
	}
}

// ApplyMaxRounds is the convergence cap. prior is the PR's earlier non-pass verdicts (the caller counts them;
// see store.NonPassRounds). A pass, an error result or max_rounds 0 is left alone; otherwise Rounds is set and,
// once prior >= max_rounds, the route becomes human under rule max-rounds (verdict and probs unchanged).
func (g *Gate) ApplyMaxRounds(res *Result, prior int) {
	n := g.Policy.MaxRounds
	if n <= 0 || res.Verdict == "pass" || res.Error != "" {
		return
	}
	res.Rounds = prior + 1
	if prior >= n {
		res.CappedRule = res.Rule
		res.Route, res.Rule = "human", "max-rounds"
		res.Reason = fmt.Sprintf("%d verdicts without pass on this PR; routed to a human (max_rounds; last rule: %s)", res.Rounds, res.CappedRule)
	}
}

func wallMS(t0 time.Time) float64 { return float64(time.Since(t0).Microseconds()) / 1000 }

// Match applies the rules to (calibrated) probabilities. Exported for `gate replay`.
// With the drift monitor on, the first rule (in order) that reads a degraded question is not evaluated:
// the PR gets on_drift with reason drift:<question>. Rules above it ran as usual; with on_drift: ignore
// every rule runs.
func (g *Gate) Match(probs map[string]float64) (string, Outcome) {
	return g.MatchPaths(probs, nil)
}

// MatchPaths is Match with the PR's changed files, for rules that carry `paths` / `paths_only`. A rule with a
// path condition does not match when files is empty.
func (g *Gate) MatchPaths(probs map[string]float64, files []string) (string, Outcome) {
	degraded := g.degradedSet()
	for i := range g.Policy.Rules {
		r := &g.Policy.Rules[i]
		if od := g.Policy.OnDrift; len(degraded) > 0 && !od.Ignore {
			if q := r.readsDegraded(degraded); q != "" {
				reason := "drift:" + q
				if od.Reason != "" {
					reason += ": " + od.Reason
				}
				return "on_drift", Outcome{od.Verdict, od.Route, reason}
			}
		}
		ok := true
		for _, c := range r.conds {
			p, has := probs[c.q]
			if !has || math.IsNaN(p) || !cmp(c.op, p, c.val) {
				ok = false
				break
			}
		}
		if ok {
			ok, _ = r.pathsOK(files)
		}
		if ok {
			return r.Name, Outcome{r.Verdict, r.Route, r.Reason}
		}
	}
	return "default", g.Policy.Default
}

func cmp(op string, a, b float64) bool {
	switch op {
	case ">=":
		return a >= b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case "<":
		return a < b
	case "==":
		return a == b
	}
	return false
}
