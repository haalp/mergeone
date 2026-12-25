# Changelog

Protocol changes after freeze are listed here with a reason. Metric thresholds in PROTOCOL.md §6 are never edited after results exist.

## Unreleased — the gateway fails closed on a half-read pull request

- A file list or diff that GitHub does not give (for example HTTP 406 for a diff that is too large) is now an error,
  so the verdict is `on_error`. Before, the model decided on the text of GitHub's error message.
- When a pull request can't be read, the `on_error` verdict is recorded and posted on the job's own head. Before, the
  head was lost: no status was posted and the record had no head.
- `serve`, `mcp` and `index` respect `GITHUB_API_URL`, as `pr` already did.

## Run 13 draft closed, option (c) — 2026-12-20 (no model call)

The owner chose R13.3 item 4 (c). PROTOCOL.md §R13.4: R13-H1 is never frozen and holdout-3's clock never started. The
claim that the typed questions predict which agent PRs are iterated on, beyond the size of the change, is withdrawn
from README, `docs/EVIDENCE.md` and the site. The evidence is holdout-2, in-sample and post-hoc (within a repository:
`size` 0.702, `size + questions` 0.675, difference −0.027 [−0.063, +0.013]), and is published as a reason to stop
claiming, not as a tested result. Run 3's exploratory reading stays as published, with the withdrawal beside it. The
default policy was re-read rule by rule; no rule's purpose is forecasting iteration, so none changes.

## Run 13 draft, option (d) checked — 2026-12-20 (no model call)

R13.3 option (d), pooling `iterated` with `change_requested`, was fitted on holdout-2 the same way
(`results/run13/prefit_iterated_or_change_requested.md`): 130 positives instead of 76, within-repository AUC 0.697 for
`size` and 0.677 for `size + questions`, difference −0.020 [−0.067, +0.036]. The composite is noisier, not easier: the
two-stage SE rises from 0.020 to 0.026, so the detectable difference at 200 positives is 0.058 (0.034 for `iterated`
alone). Option (d) does not buy power and is not taken. In-sample and post-hoc: not evidence.

## Run 13 draft, fit and power — 2026-12-08 (no model call)

`mergeone/eval/run13_fit.py` fits the draft's two scores on holdout-2 from run 12's control answers. Leave one
repository out, within a repository: `size` 0.702, `size + questions` 0.675, difference −0.027 [−0.063, +0.013].
The primary as drafted would detect 0.054 at 80 positives and 0.028 only near 300; by the draft's own rule it is not
frozen in this form. Four ways forward are written into R13.3 for the owner. In-sample and post-hoc: not evidence.

## Run 13 draft — 2026-12-05 (nothing frozen, no model call)

PROTOCOL.md R13, a draft: does the model add anything to the size of the change, within a repository, on PRs nobody
has looked at? It comes from a post-hoc reading of run 12's control (`results/run12/posthoc.md`): within a
repository the two sets agree (mean 0.597 and 0.607; the 705's pooled 0.712 is mostly a ranking of repositories),
and on holdout-2 the number of files alone (0.701) is above every question (best 0.657). The draft makes the
within-repository AUC the measure, defines holdout-3 (PRs created after the freeze, same 48 repositories), and
leaves three questions open for the owner. Holdout-3's clock does not start until the section is frozen.

## v0.9.1 — 2026-12-20 (group commit for the gatelog, read-only MCP tools)

- The gatelog no longer syncs once per record while holding the store's lock. A record is written and indexed under
  the lock; the caller then waits for a group commit: the first waiter starts one `fsync` for everything written so
  far, the others wait for it, and the next starts as soon as it ends. A caller is still answered only after its line
  is on disk; a failed sync is returned to exactly the records it covered. `BenchmarkRecordParallel` on the build
  machine's disk, three runs each: one writer 112–122 µs per record before, 117–120 µs after (unchanged); 32 writers
  116–125 µs before, 15–17 µs after. 200 concurrent records needed 43 syncs in the test. This is the candidate fix
  named in the CI diagnosis below. The bar is not moved.
- What CI says, 2026-12-20 (first 100x run on a disk-backed gatelog; p99 / max in ms; bar p99 ≤ 500 at 100x, ≤ 600
  at 1000x). Group commit, three runs: 588 / 733, 695 / 820, 440 / 513; at 1000x 564, 769, 439. Same-day control on
  the code before it (4773b3b, re-run the same hour): 2,088 / 2,361 with 101 requests over one second; 1000x 444.
  Reading: no request went over one second in the three group-commit runs (the control had 101), but p99 still
  exceeds 500 ms in two of three and 1000x got slower in two of three. The disk is still the cause (tmpfs: 434 / 479
  in all six diagnosis runs). Three runs are not enough to call it fixed; the throughput job stays red when it fails.
- Tried and not kept: a commit window (the sync leader waits a few ms for more writes). On the build machine,
  `BenchmarkRecordParallel` per record: no window 114 µs (1 writer) / 14 µs (32); 1 ms window 1,234 / 46 µs; 3 ms
  window 3,412 / 115 µs. Every request pays the window and fewer writes join than it costs, so it is not in the code.
- MCP: `gate_board`, `gate_queue`, `gate_stats` and `gate_verdict` are marked read-only (`readOnlyHint`), so a client
  such as a Claude artifact can call them without asking each time; `gate_resolve` is marked as reaching outside
  (it writes the gateway's label and comment) and not destructive. mcp-go 0.17.0 → 0.25.0, the first version used
  here that carries tool annotations. This closes the "not done" line of v0.8.1.

## CI throughput, diagnosis — 2026-12-08 (bar unchanged; still red when it stalls)

Five CI runs of the new diagnosis step (9e828b0 … 9f7b724). The fresh gateway whose gatelog is on tmpfs never
stalled: p99 433–434 ms, max 479–480 ms in all five. The gateways writing to the runner's disk stalled in three of
five first runs (max 921, 1,196 and 1,356 ms) and were slower in two of five warm reruns (max 593 and 716 ms). The
store calls `fsync` once per record while holding its lock, so one slow sync on the runner's disk holds every worker.
Reading: the stall is the per-record `fsync` on a shared cloud disk, not the gateway's scheduling or the model mock.
The bar stays at 500 ms. Candidate fix, not made: group commit (one `fsync` for the records that arrive while one is
in flight, each caller still answered only after its record is synced), so durability per answered request is kept.

## v0.9.0 — 2026-12-08 (what run 12 allows to ship)

- Policy: **`diff_order: focused`** (default `original`): the state's 4,000 diff characters go to test files first,
  then source, then configuration, then lockfiles and generated files. Selectable and not the default, as R12.2
  decided before the run: primary ✅ (+0.004 [−0.004, 0.011] against −0.0157), secondary ❌. The Go renderer is a
  port of the frozen `mergeone/data/focused.py`, checked byte for byte against `gate/testdata/focused_fixture.json`
  (58 paths, 13 diffs, 3 whole states; `tests/test_focused_fixture.py` keeps the fixture current). Applies to
  `serve`, `pr` and the MCP tools; the gatelog records `context.diff_order` when it is set. Nothing changes for a
  policy that does not set the key.
- CI: the throughput job (red on the runner since 2026-11-17, bar unchanged) gets a diagnosis step that never gates:
  the same 100x load once more on the warm gateway, and once on a fresh gateway whose gatelog is on tmpfs. The first
  separates a once-per-process cause from a load cause; the second tests the fsync the store does for every record.

## Run 12 complete (R12-H1) — 2026-12-05

Second attempt, hosted, 20:22–20:32 UTC, 0 errors; `results/run12/README.md`, `tables.md`. **Primary ✅, secondary ❌.**
Holdout-2, 2,750 PRs, 76 positives: mean v4 AUC 0.602 `focused` vs 0.598 same-day `full` control, Δ +0.004, paired CI
[−0.004, 0.011], lower end against −m₁ = −0.0157. `tests_cover_change` 0.538 vs 0.503, Δ +0.035 [−0.001, 0.075]: the
lower end is not above zero. By R12.2 `focused` may be offered as selectable and does not become the default.
Beside, no bar: on the 705 the mean Δ is −0.003 [−0.011, 0.005] and `tests_cover_change` goes the other way
(−0.029 [−0.055, −0.003]). Post-hoc, in the README: the same control scores 0.598 on holdout-2 and 0.712 on the 705.
`data/run12/manifest.json` now says `"scored_by_any_model": true`; holdout-2 is no longer a fresh set for this model
and question set. (The results were pushed in `75c2046` a few minutes before this entry, the README, the manifest
flag and the EVIDENCE lines: a script error left them out of that commit.)

## Run 12, deviation — 2026-12-05 (the attempt of 2026-12-03 is void; the run is made again in full)

- What happened: `scripts/run12_hosted.sh` started 2026-12-03 16:00 UTC. The lab machine lost its network at about
  16:10 UTC. The control (`full`) has 2,625 answers of 2,750; the other 125 rows and every row of the three later
  steps are DNS or timeout errors written by the client: `focused` on holdout-2 0 of 2,750, the 705 control 0 of
  698, the 705 `focused` 0 of 698. No request of the treatment reached the model. The report builder says
  "not run yet"; no difference was computed or looked at.
- The files are kept as they were written, in `results/run12/attempt-2026-12-03/`. They are not part of any
  verdict.
- Decision, written before the second attempt: the frozen run (R12.2) is made again in full on one UTC day:
  control, then `focused`, then the 705 beside. Set, renderings (same row files, same hashes), model, question
  set, m₁ and bars are unchanged. The verdict is read from the second attempt alone; the first attempt's 2,625
  control answers are not pooled with it and not used to choose anything. R12.2 forbids running a rendering twice
  and choosing: here the control is run twice and the choice is made now, before the second run, for a reason that
  is not a result (the treatment has no answers, and R12.0a's same-day control cannot be met by finishing the
  first attempt on another day).
- Tooling change, no change to the hypothesis: the script now refuses when the API host is not reachable, stops when
  5 % or more of a step's rows carry no answer (so a treatment is never started after a control that did not reach
  the model), and refuses when `results/run12/full` or `focused` already exists.
- Spend of the void attempt: about $0.05 at run 11's price (2,625 requests).

## Run 12 frozen (R12-H1) — 2026-12-03

PROTOCOL.md R12.2 freezes R12-H1 (the `focused` rendering against its same-day `full` control) before any model call;
tag `r12-frozen`. Set: holdout-2 as collected on 2026-11-28, 2,750 scored PRs, 76 `iterated` positives. m₁ =
0.018·√(58/76) = 0.01572, used unrounded. Power is stated in the frozen text: a true difference of 0 passes the
primary about half the time, and the secondary cannot detect less than about 0.05. Budget ≈ $0.13 hosted
(6,896 requests). R12-H2 is not frozen (no labelled set). `mergeone/eval/run12_report.py` carries the margin;
`scripts/run12_hosted.sh` refuses without the tag.

## v0.8.1 — 2026-12-03 (a board over MCP)

- MCP: **`gate_board`** answers, in one read, what a board shows: the pull requests that wait for a person (each with
  the related check's state when `actions.related_context` is set, computed from the recorded result), the braid
  graph (`duplicate_of` edges only), the gatelog's `Stats` and the policy's mode. No model call, nothing written.
- MCP: **`gate_resolve`** records a person's answer (`approve`, `link_duplicate`, `request_rebase`) to a held or
  blocked head, the same path as `POST /api/resolve`: gatelog, then the gateway's own label and comment when
  actions are on. Recorded under the GitHub login of the gateway's token and refused without one. It never merges
  or closes.
- Not done: the MCP library in use (mcp-go v0.17.0) cannot mark a tool read-only, so a client may ask before
  `gate_board` and `gate_queue` too.

## v0.8.0 — 2026-11-26 (the cross-PR question as its own check)

- **`actions.related_context`** (with `related_threshold`, default 0.7): a second commit status that says only whether
  another open pull request looks like the same change. Fails closed (`error` when the comparison could not be
  made); needs `memory.enabled`. An `approve` resolution by a named person answers it for that head (the gateway's
  `POST /api/resolve`, or the hosted portal with that person's token); the verdict's own status is still never written
  by a resolution. The record's `actions.related` carries the check's context and state. No protocol change: it reports the `duplicate_of` answer the gate
  already computes.
- MCP: **`gate_queue`** lists the pull requests that wait for a person (verdict, rule, reason, the other pull request
  of a duplicate hold), read from the gatelog as it is on disk at the call, so a reader sees what a gateway or
  `mergeone pr` wrote after the MCP server started. No model call; rows never carry the rendered state.
- `docs/claude-ship.md`: running mergeone beside Claude Ship (Anthropic, beta 2026-11-23) — the related check as a
  required status next to its approval check. What is measured (duplicates only, runs 6B and 11) and what is
  untested (everything inside Claude Ship) is said there.

## v0.7.1 — 2026-11-22 (connecting a gateway to the portal without copying a token)

- **`mergeone connect`** (run in the clone): asks the portal for a short code, opens `/connect?code=…`, waits for the
  confirmation in the browser, and receives the repository's ingest token once. Stored in `.mergeone/portal-token`
  beside the policy (0600, `.git/info/exclude`), never printed unless `--print-env` asks; a `portal:` block is added
  to a policy that has none; one empty batch is sent so the portal shows the gateway as connected. An expired or
  refused code changes nothing on disk.
- The policy loader reads the portal token from `$MERGEONE_PORTAL_TOKEN` as before and, when that is empty, from
  `.mergeone/portal-token` beside the policy. A policy without a `portal:` block is unaffected.
- Portal side (private repository): `/api/connect/start`, `/api/connect/poll`, `/api/connect/request`, migration 0002.
- **`mergeone log`**: the gatelog as one readable line per decision, with `-n`, `--verdict`, `--repo`, `--pr`, `--since`
  and `--json` (records without the rendered state). No model, no network.
- `mergeone doctor` now sends the portal an empty batch: it reports whether the portal accepts the token and where the
  token came from (the environment, or the file `connect` wrote), never the token; `--offline` skips the call.
- `MERGEONE_STATE_DIR` / `serve --state-dir`: where PR memory is kept when the policy's own directory is not writable
  (a policy baked into a container image). Default unchanged: `.mergeone/` beside the policy.
- `mergeone loadtest` also reports the slowest request and where the requests over one second sit in the run.
- Known and open at this tag: the CI throughput job has failed since 2026-11-17 (100× load, p99 ≈ 1.3 s against a
  0.5 s bar): about 35 requests around the 21st to 24th second of the run wait one second on the GitHub runner. It
  does not reproduce on two cores locally (max 479 ms) and predates everything in this release; the cause is not
  found. The bar is not moved.

## Run 12 preparation — 2026-11-14 (draft; nothing frozen, no model call)

- Holdout-2 as first defined (later PRs in run 3's test repositories) is collected: 360 PRs, seven repositories,
  **0 `iterated` positives** (run 3: 58 of 680 in the same repositories). The label rule and the collector are unchanged
  and checked against a run-3 positive. PROTOCOL.md R12.0a is amended, dated, before any freeze: the set is widened by
  a fixed rule (fresh discovery, run-3 thresholds, all 26 run-3 repositories removed, first 40 by agent-PR count).
- `mergeone/data/focused.py`: the `focused` rendering and its path classifier (R12-H1), with tests. Both renderings
  need the PR's whole diff; the dataset's `diff_head` is not enough.
- Widened holdout-2 collected the same day (`data/run12/manifest.json`): 2,329 PRs created after 2026-10-16 from 43 of the
  48 repositories (36 new, 7 of run 3's test repositories), **50 `iterated` positives** — all 50 in new repositories,
  0 in run 3's. The amended R12.0a asks for at least 56. By its own last clause **R12-H1 is not frozen on `iterated`
  with this set**; the label rule is not changed to make the count.
- Decision, written into R12.0a before any further collection: the same 48 repositories are collected again on
  2026-11-28 and every 14 days after; R12-H1 is frozen on the first collection with ≥ 56 positives; withdrawn if
  2027-01-09 still has fewer. `prepare_holdout2 renderings` and `scripts/run12_hosted.sh` (refuses without the tag
  `r12-frozen`) are written; the report builder is not yet.
- 2026-11-15, whole diffs and the two renderings (no model): 2,315 of 2,329 diffs fetched; 14 are not served by GitHub
  and 2 changed after collection, so 16 PRs are left out of both renderings. 2,313 PRs remain, 49 `iterated`
  positives. The `focused` state differs from `full` for 1,448 PRs (36 of the 49 positives). Of the diff characters
  `focused` shows, 5.28 M of 7.98 M are from test files: tests come first and often fill the 4,000-character budget.
  Whether the rendering stays as written (one variable: order) or the budget is split between tests and source is
  open until the freeze.
- `mergeone/eval/run12_report.py`: R12-H1 on intervals (primary: lower end of the mean's paired CI ≥ −m₁; secondary:
  `tests_cover_change` lower end > 0; shipping rule; tokens against run 11's control). m₁ is unset in the code until
  the freeze, and the builder gives no verdict without it.
- 2026-11-16, decided before the freeze: the `focused` rendering stays as written — one variable, the order of the
  diff's files; no split of the budget between tests and source. A split budget is a later hypothesis if this one fails.
- 2026-11-16, the 705 beside (R12.0a): `prepare_holdout2 diffs --set run3test` fetches the whole diffs of run 3's test
  PRs, `renderings --set run3test` writes the same two states for them, the hosted script scores both the same day and
  the report prints them in their own section with no bar and no verdict.
- 2026-11-16, the 705's whole diffs (no model): 698 of 705 fetched, 7 not served by GitHub. 130 of the 698 no longer
  start with the stored `diff_head` — in every one the only difference is the abbreviated blob hash on `index` lines,
  one hex digit longer than in October (104 of them in `microsoft/vscode`). Rule, written before the freeze: such a
  diff is the same diff; for those PRs both states are built from the fetched text, so the pair still differs in file
  order alone, and the count is reported (`control_rebuilt_index_hash_length`). 698 PRs, all 58 positives; the two
  states differ for 392 (46 of the 58). The same rule returns 2 PRs to holdout-2: 2,315 PRs, 49 positives, 1,449 differ.

- 2026-11-28, scheduled recollection (same 48 repositories, same rule, same collector; no model call): 2,767 PRs
  from 43 repositories (2,335 from 36 new, 432 from 7 of run 3's test repositories), **77 `iterated` positives**,
  all in new repositories. 17 PRs whose diff GitHub does not serve are left out of the scorable set: 2,750 PRs,
  **76 positives**. The rule asks for 56, so the count condition of R12.0a is met on this collection. The two
  renderings differ for 1,699 of 2,750 PRs (54 of the 76 positives). R12.1's formula gives
  m₁ = 0.018·√(58/76) = 0.0157. **Nothing is frozen by this line**: the freeze commit and the tag `r12-frozen`
  are still to be made, and no model is called before them.

## Run 11 complete (H1, H2) — 2026-11-08

Two fails; H3 waits for its precondition. Hosted rows from the laptop 15:41:13Z (control) – 15:44:11Z (compact), 705/705
each, 0 errors; H2 from run 9's recorded answers, no model call. Every number from `mergeone.eval.run11_report`;
write-up `results/run11/README.md`.
- R11-H1 ❌ compact main call: mean v4 Δ −0.003 [−0.020, 0.015] ✓, tokens 0.675× ✓, `tests_cover_change` −0.032 against
  the −0.03 per-question clause ✗. Full state stays for the main call.
- R11-H2 ❌ retrieval-order prefilter keeps the adjudicated duplicate for 0.913 (k'=5) / 0.891 (k'=3) of A's (bar 0.95).
  Ten pair calls stay.
- Spend $0.026. Observation, beside: the hosted endpoint reported 2,209 median input tokens per joint request (run 9:
  17,050) — the provider's request handling moved again; same-day AUCs match run 10's control.

## Run 11 frozen — 2026-11-08

PROTOCOL.md §R11 (compact main call, model-free pair prefilter on run 9's recorded answers, conditional team
recalibration) frozen before any model call; tag `r11-frozen`. Tooling committed first: `mergeone/eval/run11_prefilter.py`
(scores and weights fixed; refuses to run without `--i-have-frozen-the-protocol`), `mergeone/eval/run11_report.py`,
`scripts/run11_hosted.sh` (refuses without the tag), `docs/run11-tooling.md`. Budget ≈ $0.10 hosted.

## v0.7.0 — 2026-11-14 (rules that know where a change is, and a CLI that says why)

No model input, question or threshold changes. Reference: `docs/POLICY.md`, "Path rules", "Reading a verdict",
"Checking a setup".

- 2026-11-12 engine: **path rules**. A rule takes `paths` (at least one changed file matches) and `paths_only`
  (every changed file matches) beside `when`; globs with `*`, `**`, `?`, trailing `/`. A path rule never matches
  when the changed files are unknown. The record keeps `changed_paths` (≤ 300) when the policy has path rules; a
  policy without them hashes and records exactly as before. `replay --gatelog`, `policy test` and `policy scaffold`
  understand them.
- 2026-11-12 cli: **`mergeone explain [ref]`** — a recorded decision's verdict with every rule in order, each
  condition's probability and margin, the path conditions, and the nearest rule that did not fire; evaluated on the
  policy as it is now, with a note when that differs from the record. No model call.
- 2026-11-12 cli: **`mergeone pr` prints a readable verdict block on a terminal** (rule, because, nearest, answers,
  model line). Pipes, CI and `--json` get the same JSON as before; `--human` forces the block; exit codes unchanged.
- 2026-11-12 cli: **`mergeone doctor`** — policy, calibration map, model key, one real model call on a fixed README
  diff, GitHub token access to a repository and its pull requests, gatelog, portal; with `--url`, a running gateway's
  health and whether it verifies webhook signatures with this environment's secret. Never prints a secret.

## v0.6.0 — 2026-11-10 (the same answers for less)

No model input, question, threshold or rule changes; what changes is how many calls are made and paid for.
Reference: `docs/POLICY.md`, "Spending less on the same answers".

- 2026-11-10 engine: **pair cache** (`memory.pair_cache`, default true). A `same_change` answer is reused for 24 h
  when the pair input is byte-identical (key: sha256 of model name and pair state). Record field `pair_cache_hits`;
  `model_calls` counts only calls made. Why: with `top_k: 10` the pair calls are ten of a decision's eleven calls,
  and between two pushes of one PR most candidates do not change.
- 2026-11-10 gateway: **cancellation and one decision per PR**. A newer head cancels the decision in flight for
  the older one (on the push webhook, at the newer job's start, on close): requests are abandoned through
  `context`, unstarted pair calls are not made, nothing is recorded or written for the superseded head. A duplicate
  job for a head already in flight is dropped. Cancelled calls do not count for the breaker. Before this, a head
  replaced after the debounce window ran all its calls to the end.
- 2026-11-10 gateway: **`budget:`** — `daily_usd` and `per_repo_daily_usd` ceilings per UTC day; beyond them a head
  is held (`on_exceeded`, rule `budget`, error `BudgetExceeded: …`) instead of sent to the model; never a pass.
  `/stats` gains `budget`, `/metrics` gains `mergeone_pair_cache_hits_total`,
  `mergeone_decisions_superseded_total`, `mergeone_jobs_joined_total`.
- 2026-11-10 note: the worry that "a stale job decides a stale head" did not hold. A webhook job
  fetches the PR when it runs and decides the head it finds, and a second decision of that head is served from the
  gatelog. What was missing — and is now there — is the two cases above: a decision already running for the old
  head, and two jobs for one head running at once.

## v0.5.1 — 2026-11-09 (fixes found by reading v0.5.0 back the day after)

Five defects in the v0.5.0 hardening code, one privacy switch, and the three changes the plugin work asked for.
Nothing changes a verdict rule or a threshold.

- 2026-11-09 webhook **fix**: a delivery refused with 429 (or a bad payload) was remembered by the replay check, so
  GitHub's redelivery was answered `duplicate` and never decided. Refused deliveries are now forgotten.
- 2026-11-09 resilience **fix**: every failed pair call counted toward the circuit breaker, so one PR whose ten pair
  calls failed together opened it for every repository. Only main calls count now; pair calls are still retried and
  still refused while it is open.
- 2026-11-09 resilience **fix**: `Retry-After` on a 429/503 was ignored (first retry after ≈ 0.5 s whatever the
  endpoint asked). It is honoured, capped at 30 s.
- 2026-11-09 keys **removed**: `MERGEONE_MODEL_KEY` (added 2026-11-08, never released) — one override for every
  provider would send a key to whichever endpoint the policy names. `MERGEONE_GITHUB_TOKEN` stays.
- 2026-11-09 server **fix**: `/metrics` was open on any bind. Off loopback it needs
  `Authorization: Bearer $MERGEONE_METRICS_TOKEN`.
- 2026-11-09 gatelog: `log_state: hash` keeps only the title and summary lines of the model's input in the gatelog and
  the portal record (default `full`, unchanged: the rendered PR state with its bounded diff). The plugin README had
  said the gatelog held no diff; it does by default, and the README now says so.

- 2026-11-09 init: `mergeone init --mcp --write` writes the `mergeone` stdio server into the repository's `.mcp.json`
  (project scope, merged into an existing file, idempotent) instead of only printing a `claude mcp add` command. The
  Claude Code plugin no longer bundles the server (the directory accepts local MCP servers only from verified
  organisations); the repository's own `.mcp.json` is where it belongs anyway — teammates get it on checkout and can
  review it.

- 2026-11-08 cli: `mergeone pr` prints `repo`, `pr` and `head_sha` with the verdict (found by the Claude Code plugin's
  `/mergeone:pr`, which could not show which commit was decided).
- 2026-11-08 keys: `MERGEONE_GITHUB_TOKEN`, used instead of `GITHUB_TOKEN` when set and non-empty.

## v0.5.0 — 2026-11-08 (gateway hardening; no protocol change; nothing from runs 10–11 ships)

The gateway as a thing a team can run for a week without reading its code: a defined failure mode, a shadow mode,
two policy test commands, one comment per PR, metrics, a hardened webhook, and signed, reproducible distribution.
No verdict rule, threshold or model changes; every new number is a gatelog field or an in-process counter.
Runs 10 and 11 closed the same day with nothing to ship (`results/run10/README.md`, `results/run11/README.md`). Reference: `docs/POLICY.md` ("Failure handling", "Shadow mode", "Policy tests", "Policy regression check",
"Observability", "Webhook hardening", "Verdict actions"). Default behaviour changes, each dated below: the verdict
comment is edited in place per PR (was one per head); a non-loopback bind without `MERGEONE_WEBHOOK_SECRET` answers
401 (was: accepted unsigned); transient model failures are retried (were: one call, then `on_error`).

Dated changes:

- 2026-11-08 gateway: **retries and a circuit breaker** around every model call (`resilience:`; defaults retries 2,
  backoff 500 ms doubling to 8 s with jitter, breaker after 5 consecutive failed decisions, 30 s cooldown, one probe).
  Retried: connection errors and timeouts, HTTP 429, HTTP 5xx; not retried: other 4xx and malformed replies. While
  the breaker is open a PR is held at once (`on_error`, error `CircuitOpen: …`) instead of waiting through timeouts.
  Record field `retries`; `breaker` on `/healthz` and `/stats`. The engine's `on_error` default (hold → human) is
  unchanged. Why now: run 9 saw 19 hosted 429s in 724 requests; before this each would have been a held PR.
- 2026-11-08 gateway: **`mode: shadow`**. Decides and records every PR exactly as `enforce` does and writes nothing to
  GitHub (no status, label, comment, pending status or check-run). Records carry `shadow: true`; `/stats` and
  `mergeone stats` count them. Switching to `enforce` applies the recorded verdicts on the next event without a
  model call. Why: a team's first week should be "what would it have done", not labels.
- 2026-11-08 gateway: **`mergeone replay --gatelog`** re-runs recorded decisions through the current policy and
  calibration (no model call) and reports verdict flips by transition and by rule; exit 1 on a flip. Records that
  never reached the model (`on_error`, `always_human_paths`, `max_rounds`) are counted, not replayed.
- 2026-11-08 gateway: **observability**. `GET /metrics` (Prometheus text: decisions by verdict/rule/source, model
  errors by kind, calls, retries, pair errors, tokens, cost, reused, debounced, shadow, webhooks by action, a
  decision-latency histogram, queue depth, mode, breaker). Record fields `input_tokens`, `output_tokens`,
  `model_calls`, `pair_errors`, `delivery_id` (the webhook's `X-GitHub-Delivery`). `/stats` gains `mode`, `shadow`
  and a `model` block (`errors_by_kind`, token p50/p99 per decision, `cost_per_decision_usd`, model latency p50/p99).
- 2026-11-08 gateway: **one verdict comment per PR** (`actions.comment_mode: update`, the new default): the first head
  posts it, every later head edits it in place and lists the earlier heads with their verdicts (up to 8). `per_head`
  keeps the v0.4 behaviour. Why: an agent pushing twenty heads left twenty comments.
- 2026-11-08 gateway: **webhook hardening**. Unsigned deliveries are refused (401) on a non-loopback bind unless
  `serve --allow-unsigned-webhooks`; `X-GitHub-Delivery` ids are remembered 24 h and a redelivery answers
  `{"duplicate": true}` without a decision; one token bucket per repository (`--webhook-rate`, default 300/min; 429 +
  `Retry-After`). The policy parser is fuzzed (`FuzzLoadPolicy`, 25 s in CI-equivalent local run, no crasher).
- 2026-11-08 gateway: **`mergeone policy check | test | scaffold`**. `check` prints the rules in order with the hash
  and every switch; `test` runs `.mergeone-tests.yaml` (cases of probabilities or paths with the expected verdict,
  route, rule; exit 1 on a failure); `scaffold` writes a starter from the policy (one case per rule, default,
  protected paths). No model call.
- 2026-11-08 distribution: `Dockerfile` (distroless, `ghcr.io/haalp/mergeone:<tag>` built for amd64/arm64 and
  signed keyless on release), composite GitHub Action (`uses: haalp/mergeone@<tag>`; outputs verdict, rule,
  reason; `args: --mock` for a keyless dry run), release `checksums.txt` signed with Sigstore (`cosign sign-blob`,
  bundle attached), SPDX SBOM per release, `MERGEONE_ASSETS` honoured by the asset search, Homebrew tap
  `haalp/homebrew-tap` (`brew install haalp/tap/mergeone`; formula template in `packaging/homebrew/`). CI builds the image and runs the
  action on every PR.
- 2026-11-08 init: the fallback registry knows `d3-flash-local` (run 10 added the row to `models.yaml`; the test
  that keeps the two equal had been failing since 2026-11-07).

## Run 10 complete — 2026-11-08

One pass, three fails. All four rows on 2026-11-08 UTC: hosted control / full / haiku from the laptop 00:03:23Z –
00:06:53Z (0 errors); d3-flash on one A40 (RunPod Secure, EU-SE-1, $0.59/h), server up 00:05:51Z, warm 12/12, timed
v4 test 705/705 in 1,907 s (0.370 PR/s, c = 32), val 1,491, relation2 100, pod part done 01:47Z. Every table from
`mergeone.eval.run10_report`; write-up `results/run10/README.md`.
- R10-H2 ✅ d3-flash `needs_human_review` AUC 0.792 vs control 0.759 (+0.034, paired CI [0.003, 0.068]); full −0.016.
- R10-H3 ❌ d3 per-PR cost $0.0025 = 10.2× the control (bar ≤ 5×) → the H2 pass does not ship; full 2.0×, haiku 15.5×.
- R10-H1 ❌ competing + same-area: full 6/17, haiku 5/17, d3 3/17, control 2/17 (bar 0.40). Competing is read by the
  stronger rows (4/7, 5/7); same-area by none (≤ 2/10).
- R10-H4 ❌ d3-flash 7/8 questions ≥ control − 0.02 but 0.370 PR/s (bar 1.0).
- Nothing ships. Spend: GPU ≈ $2.1 + $0.23 (pre-freeze check), Perplexity $0.052, Anthropic $0.038.
- Tooling note, dated: `rsync` was not on the pod (the prep script's `apt-get` failed silently), so the Mac's 5-minute
  pull copied nothing during the run; results were pulled with `scp` at the end and matched the pod byte for byte.

## Run 10 tooling — 2026-11-08 (after the freeze, before any run-10 model call)

- 2026-11-07 22:30Z pod up (RunPod Secure 1 × A40, EU-SE-1, $0.59/h) for the `setup` stage only, ahead of the
  00:00Z same-UTC-day start; snapshot `vllm-sr/d3-flash@67e03e1b`; `flash-linear-attention` 0.5.2 (pip's pick) does
  not import against triton 3.9 (torch 2.15), 0.6.0 does — pinned in `run10_gpu.sh`. No model call.
- 2026-11-08 tooling commit (no model call): `d3-flash-local` registry row, `mergeone.eval.run10_rows` (one resumable,
  guarded command per row), `scripts/run10_gpu.sh` + `scripts/run10_warm.py` (pod), `mergeone.eval.run10_report`
  (R10-H1…H4 from `results/run10/` only), `docs/run10-tooling.md`, tests. Scoring rules are fixed in the report's
  docstring before any number exists.

## v0.4.0 — 2026-11-07 (gateway release; no protocol change)

Two model-free optimisations measurable from the gatelog — verdict reuse by patch id and webhook debounce — plus
`mergeone stats` and the v0.3.1 fix (`mergeone pr` fetches the PR from GitHub). Nothing from run 9 ships: the
self-hosted row stays vendor BF16, one request per candidate (`results/run9/README.md`). Binaries and assets as
v0.3.0; config keys `reuse_verdict_on_same_patch` (default `true`) and `debounce` (default `45s`) documented in
`docs/POLICY.md`; new record fields `patch_id`, `policy_hash`, `reused_from`, `debounced_shas` in the README API table.

Dated changes:

- 2026-11-02 gateway: **verdict reuse by patch id** (`reuse_verdict_on_same_patch`, default `true`). Every record now
  carries `patch_id` (SHA-256 over the diff's normalised hunks, as `git patch-id --stable`: index lines and hunk
  headers dropped, context whitespace ignored, file order ignored) and `policy_hash` (verdict-relevant policy keys,
  model name, calibration file). A new head of a PR with the same `patch_id`, `policy_hash`, served model version and
  drift state as an earlier error-free decision gets that verdict, probabilities, rule and route without a model call;
  the record is the new head's, with `reused_from: <old sha>`, cost 0. Status and comment are posted as usual. Reused
  records are not counted by the drift monitor. `/stats` gains `reused`; new `mergeone stats` prints it. Measurement
  enabled: share of decisions with no model call (`reused / decisions`), and rebases per PR (same `patch_id`,
  different `head_sha`), first evaluations included.
- 2026-11-02 gateway: **webhook debounce** (`debounce`, default `45s`, `0` off). `synchronize` events on one PR start
  or extend a timer; when it fires only the PR's current head is decided. Each pushed SHA gets a `pending` status
  ("mergeone: waiting for pushes to settle"); the decision sets the final status on the head that ran. The record
  carries `debounced_shas`; `/stats` gains `debounced`. Measurement enabled: pushes never sent to the model. Timers are
  in memory: a restart drops open windows and the next push re-triggers. `on_error` / fail-closed unchanged; a `hold`
  still never closes a PR and the gateway never merges. No protocol change, no model call.

## v0.3.1 — folded into v0.4.0

- 2026-10-28 gateway: `mergeone pr` with a PR and `GITHUB_TOKEN` fetches the PR from GitHub through the webhook's
  path (`PRStateMetaAt`: title, body, files and diff for that head SHA; an older `--head-sha` is rendered from the
  compare API) and fills `Record.context` (`author, base, created_at, title, additions, deletions, files`) as the
  webhook does, deciding with the PR metadata (`DecideFor`). Before, the CLI rendered the local diff with the local
  HEAD commit subject as the title and left `context` empty, so the portal showed a wrong title and "unknown agent".
  Without a token (or when the fetch fails) the local rendering stays, one stderr line says context is partial, and
  `context` holds only what git knows (`base` when `--base` names a branch, `additions, deletions, files`; `title`
  and `author` empty, never a commit's); `/api/graph` no longer falls back to the state's title when `context.title`
  is present. `mergeone pr owner/name N` is sugar for `--gh-repo owner/name --pr N` (head SHA from GitHub when
  omitted); `GITHUB_API_URL` overrides the API base. `mergeone init --ci` without actions now grants
  `pull-requests: read`. No protocol change, no model call.

## Run 9 complete — 2026-11-06

One pass, three fails, H1 deferred at freeze. Second pod (RunPod Secure 1 × L4, US-MO-2, $0.59/h): up 2026-11-05
22:48Z, first model call 22:53Z (bf16 `equiv`), pod part done 03:30Z; the hosted half of R9-H5 from the laptop
03:09–03:12Z, the same UTC day as the local single-question pass (both 2026-11-06). Every table from
`mergeone.eval.run9_report` (`results/run9/tables.md`, `metrics.json`); write-up `results/run9/README.md`.
- R9-H5 ✅ hosted joint = local single-question: agreement 0.990, mean |Δp| 0.014, median token ratio 7.27 (bars
  0.95 / 0.02 / 6). `docs/EVIDENCE.md` carries the reading beside run 7's verdicts: the provider's request
  decomposition changed, not the weights.
- R9-H3 ❌ FP8: agreement 0.963, mean |Δp| 0.036 (bar 0.02), throughput 0.64× (bar 1.3×). BF16 stays; no FP8 map.
- R9-H4 ❌ shared-A pair call: 2.46× candidates/s (bar 2.5×), set-(a) AUC −0.031, dup-vs-rest AUC −0.136 (bar −0.02).
  One request per candidate stays.
- R9-H2 ❌ bucket row chosen by the rule (equivalent, 0.993 / 0.008): ×10 p99 447,918 ms vs 1,432 + 200; the control
  174 s; saturation ×10 for both. The load client ran under the 900 s client timeout set on 2026-11-06 (below), so
  its 0 errors are not comparable with run 6A's 535; the p99 clause fails under either timeout.
- Nothing ships. Spend: pod 1 $3.77 (results lost), pod 2 ≈ $2.8, one idle pod on 2026-11-05 ≈ $0.6 (opened on
  L4 stock, released after an hour without the laptop), Perplexity $0.12.
- Retries, dated: the hosted pass hit 19 HTTP 429s (rate limit) at the default concurrency; those 19 rows were
  re-requested at concurrency 2 within four minutes, the same UTC day, and the file keeps both rows (724 rows, 705
  error-free; the report takes the error-free row per PR).

## Run 9 — 2026-11-02 … 11-06 (log)

- 2026-11-02 00:04Z pod up (RunPod Secure, 1 × L4, US-MO-2, $0.59/h; driver 595.91.07; torch 2.14.0+cu130; vendor
  package 0.3.0 with `FastOptions(compile="layer", cuda_graphs=True, buckets=(2048, 4096, 8192, 16384, 32768),
  token_budget=32768, prune_last=True, fp8=False, prefetch=True)` as the defaults — `results/run9/logs/vendor_api.json`).
  Checkpoint resolved to the frozen revision `6d771ad7…` (§R9.2). The image's system Python could not resolve the
  package set (`ResolutionImpossible` against its pre-installed packages); the run uses a uv venv (Python 3.12.16) as
  `docs/run6-gpu.md` §2 says. First model call 00:13Z (bf16 control `equiv`).
- 2026-11-02 **deviation, tooling only — bf16 `equiv` pass 1 repeated.** The vendor defaults compile each length
  bucket on its first request; `warmup()` covers one bucket. With 32 concurrent timed requests on the cold server,
  the first request of every bucket took longer than the client's 30 s read timeout and its neighbours queued behind it:
  96 of 705 rows ended in `ReadTimeout`, the throughput number counted compile time, and an equivalence set with
  96 holes cannot pair against the FP8 arm. Fix: the `serve` stage now ends with `scripts/run9_warm.py` — one request
  at a time, no client timeout, 24 val rows spread over the state-length quantiles plus 8 pair rows, so every bucket
  is compiled before the first timed request of any arm (`<arm>/warm.json` records the per-request time). The bf16
  `equiv` pass is repeated with `FORCE=1`; pass 1 stays under `results/run9/bf16/equiv/passes/` and the report
  shows both (§R9.4: a repeated pass is reported, not substituted). No bar, no prompt, no model input changes.
  Same day, pass 2 still lost exactly 32 rows (= one full batch): `cuda_graphs` are captured per (bucket, batch)
  shape and the sequential warm only made batches of one. The warm pass gained a second phase, the same rows with
  32 in flight (`--concurrency 32`, the timed steps' maximum); bf16 `equiv` repeated once more, passes 1 and 2 kept.
- 2026-11-02 **the first pod's results are lost.** The pod sequence finished (bf16 `equiv` pass 3: 705/705, 0 errors,
  360.7 s wall, 1.95 PR/s — the only number that survives, read from the log) and the pod then idled waiting for the
  hosted half; RunPod stopped it at 06:19Z (account credit exhausted; audit log actor `runpod`), which wipes the
  container disk where `results/run9/` lived, and no copy had been taken off the pod. Every pod-side step is run again
  on a new pod; the repeat is dated here and in `results/run9/README.md`, and the passes above (1, 2 and 3 of bf16
  `equiv`, kept under `passes/` on the lost disk) are no longer available to report. Tooling change so this cannot
  repeat: `scripts/run9_gpu.sh` writes `results/run9/` through a symlink to the pod's persistent volume
  (`/workspace/run9`, survives a stop), and the Mac pulls it every five minutes while the pod is up. Spend: $3.77.
- 2026-11-06 (second pod, up 2026-11-05 22:48Z, L4 Secure US-MO-2, $0.59/h; first model call 22:53Z) **two tooling
  deviations, no bar changes.** (1) The shared-A timed set (b) lost 840 of 1,000 rows to `ReadTimeout`: a shared
  request carries A plus ten candidates (up to 32k tokens) and with 32 in flight each waits minutes in the server's
  queue, past the adapter's 30 s client timeout — a client limit, not a serving one (set (a), 29 requests at 16 in
  flight, had no errors). The self-hosted steps now run with `MERGEONE_HTTP_TIMEOUT=900`; the warm pass also sends
  two shared requests (median and longest group) so the long bucket is compiled before the timed step. (2) The
  `stop` stage returned five seconds after SIGTERM while the old server still held 18.5 GiB, and the next arm's
  server died on `CUDA out of memory`; `stop` now waits for the process to exit and the GPU to drop under 2 GB. The
  bf16 and fp8 arms (equiv, val, pairs) and shared set (a) stand; shared set (b), both load curves and h5 are run
  from the resumed sequence, the shared (b) pass 1 kept under `passes/`.

## Run 9 frozen — 2026-10-27

- 2026-10-27 16:55Z PROTOCOL.md §R9 committed (serving row, transcribed from `docs/research/inference.md` §8 with the
  decisions in §R9.6). No run-9 model call has been made before this commit. Frozen with it:
  - R9-H2 (L4 carries ×10 with p99 ≤ ×1 p99 + 200 ms, 0 errors; steps ×1 / ×10 / ×30, 600 decisions each; ×100 / ×300
    not run, cost), R9-H3 (vendor FP8 vs same-day BF16: agreement ≥ 0.95, mean |Δp| ≤ 0.02, throughput ≥ 1.3×), R9-H4
    (shared-A pair call at k = 10: ≥ 2.5× candidates/s, `same_change` and duplicate-vs-rest AUC ≥ per-candidate − 0.02),
    R9-H5 (hosted pplx-flash v3 vs same-day local one-question-per-request: agreement ≥ 0.95, mean |Δp| ≤ 0.02, token
    ratio ≥ 6; ≈ $0.2);
  - `prompts/jev_pair_shared.json` (A once, candidates B1…Bk, one `same_change_<i>` question each; wording from
    `prompts/jev_pair.json`). The vendor encoder answers every named question of a request in one sequence, so the
    shared request is one call with k answers; the batch call `decide(list)` shares nothing between requests and is
    not an arm;
  - serving knobs: `--batch-tokens 131072`, batch ≤ 32 / 20 ms, client concurrency 32 for timed passes.
- R9-H1 (non-vendor engine port) **deferred**: no port exists at freeze; it is not a run-9 hypothesis.
- 2026-10-27 R6A.4 exception: "No quantised weights" (§R6A.4) is lifted for the R9-H3 row only — the vendor's own FP8
  path, `FastOptions(fp8=True)`. Reason: the research note found the L4 at ≈ 22–30 % of its BF16 peak and FP8 is the
  only arithmetic lever with a vendor path; Ada has FP8 tensor cores. Bars unchanged (§R6A.3's 0.95 / 0.02 and the
  drafted 1.3×); R6A verdicts untouched; every other row stays BF16. The draft's INT8 fallback is dropped (no vendor
  path).
- Tooling still to write before the pod (no model call; `docs/run9-tooling.md` §1): the server's `--fast-options` flag,
  `predict --qset pair_shared`, `mergeone.eval.run9_pairs`, `scripts/run9_gpu.sh`; `mergeone.eval.run9_report` before
  any run-9 number is scored. Budget: one L4 ≈ 2–3 h (≈ $1.8), Perplexity ≈ $0.2.
- 2026-10-28 run-9 tooling written (no model or GPU call; `docs/run9-tooling.md` §1): `serve/systemone_server.py
  --fast-options` (→ `Decider.from_pretrained(…, fast=FastOptions(**options))`, read from the Hub copy of `pplx_decider`
  0.3.0; options in effect in `serve_meta.json` and `GET /meta`), `predict --qset pair_shared`, `mergeone.eval.run9_pairs`
  (`groups`, `score`), `mergeone.eval.run9_step` (throughput), `loadtest` errors per step, `scripts/run9_gpu.sh`
  (`sequence`, `--dry-run`), `mergeone.eval.run9_report`. Not a protocol change; bars and sets as frozen. Tooling names
  differ from the freeze-time draft of the runbook: `groups_{a,b}.jsonl` (was `pair_groups_{a,b}`), `slot` (was
  `position`), one directory per step under each arm. The optional pair-inclusive load curve (§R9.3, no bar) has no
  loader mode and will be reported "not run". Open until the pod: FP8 on sm_89, the pinned revision, the installed
  vendor API (`results/run9/logs/vendor_api.json`).

## v0.3.0 — 2026-10-26 (gateway release; no protocol change)

- Compact pair call: PR memory sends the `same_change` call a compact rendering by default (`memory.pair_state: compact | full`, PROTOCOL.md §R8 C1, R8-H1); the main call stays full.
- Drift monitor on by default (R8-H5): fast signal (mean shift > 0.20 or spread halved, n ≥ 200) plus a slow signal (AUC vs `iterated` drops > 0.05); `mergeone drift-replay` replays it on prediction files.
- Calibrate from the gatelog: `mergeone calibrate --from-gatelog` and `POST /api/calibrate` refit the isotonic maps from decided PRs with outcomes (≥ 200); nothing refits by itself.
- Portal API and ingest: `/api/queue|graph|verdict|stats`, `POST /api/resolve|outcome`, outbound `POST <portal>/ingest` with records and events, `mergeone init --portal <token>`; never merges or closes.
- `question_set: v4` is opt-in with calibration maps for jev, haiku and pplx-flash (`v2` stays the default; `v3` needs a map of your own); `memory.top_k` defaults to 10 (run 6B).

Dated changes:

- 2026-10-25 gateway: portal read API under `/api/` (`queue`, `graph`, `verdict/{sha}`, `stats` with `history.daily`,
  `resolutions`, `calibration`; `POST /api/resolve` records a `store.Resolution` per head SHA and, with actions on,
  mirrors it as a `mergeone:*` label and one comment — never a merge, close or status change; `POST /api/calibrate` is
  501), bearer `portal.api_token` (or loopback only) and CORS for `portal.origin`; `Record.context` filled from the
  fetched PR (`author, base, created_at, title, additions, deletions, files`); outbound ingest behind
  `portal: {url, token}` (batched, async, retried, dropped and counted in `/stats`); `mergeone init --portal <token>`.
  No protocol change, no model call.
- 2026-10-26 gateway (`36333eb`): compact state for the PR-memory pair call by default — `memory.pair_state:
  compact|full`, compact per PROTOCOL.md §R8 C1 (A: diff 2,000 chars, body 600, 20 files; B: body 600, 20 files; run-4
  caps re-applied), as R8-H1 decided; the main call stays full; `extra.render` records it. `gate/internal/render` ports
  `features.compact_state` / `compact_pair_state` and matches their output byte for byte on three run-3 PRs
  (`gate/testdata/compact_fixture.json`). `memory.PairState` now cuts by characters like `run4.pair_state`; with byte
  cuts it rendered a different B for a non-ASCII candidate body (fixture row 103).
- 2026-10-26 gateway (`ffcb251`): `drift.enabled` defaults to true (R8-H5 pass); `on_drift` stays `{verdict: hold,
  route: human}`. `policy.yaml`, the `init` template and `docs/POLICY.md` changed with it.
- 2026-10-26 gateway (`0d7db9f`): slow drift signal in Go — per model and question, ROC-AUC of the raw answer vs
  `iterated` on the trailing 7 days vs the 28 before, flagged at a drop > 0.05 with n ≥ 200 (the §R8 threshold), in
  `/stats.drift.<model>.slow` and acted on like the fast signal. Outcome recorder: the webhook's `closed` event
  (`merged`; `iterated` = decided on ≥ 3 heads, the gateway's proxy for ≥ 2 force pushes) and `POST /api/outcome`.
  `mergeone drift-replay --labels … --label iterated` replays it.
- 2026-10-26 finding while porting the slow signal, no result changed: `scripts/drift_slow.py` keeps the last row per
  PR of every request mode, so its run-6A comparison (`pplx-flash_test_run5hosted_to_run6Alocal` in
  `results/run8/drift_slow.json`) reads the 6A **single-question** rows, while the fast-signal replay
  (`drift_replay.json`, "6A flags nothing") reads the **joint** rows. The Go replay reproduces the Python file exactly
  with `--mode any` (all four comparisons: flags, n, every AUC within 5e-5). On the joint 6A rows the slow signal
  flags `hard_to_revert` instead (ΔAUC −0.0556, `mergeone drift-replay --mode joint` output), and the fast signal on the single-question rows flags
  `follows_conventions` and `message_matches_diff`. R8-H5's verdict is unchanged here; the two halves of its 6A row
  read different request modes, and that belongs beside the verdict in `results/run8/README.md`.
- 2026-10-26 gateway (`d8d8ff9`): `mergeone calibrate --from-gatelog --since 28d [--model m] [--label iterated]
  [--out …] [--force]` — isotonic per question (sklearn's fit, matched to 1e-9 on `gate/testdata/isotonic_fixture.json`)
  from gatelog decisions with outcomes, written with `fit_stats` and `fit_meta`; refuses under 200 labelled decisions;
  `POST /api/calibrate` (was 501) runs it, writes a timestamped file beside the gatelog and returns the fit summary.
  Nothing refits automatically; a refit inside the last 35 days becomes the drift reference.
- 2026-10-26 gateway (`9d4cfaa`): portal ingest completeness — `POST /ingest` carries `events` (PR `closed` with
  `merged`, `resolution`, `outcome`) beside `records`, so the portal queue drops closed PRs. `mergeone init --portal`
  writes `token: "${MERGEONE_PORTAL_TOKEN}"` and prints the export line; `--inline-token` keeps the token in the file.
- 2026-10-26 docs: `docs/POLICY.md` (`memory.pair_state`, slow signal, outcomes, recalibration, `/api/outcome`,
  `/api/calibrate`, ingest events, `init --portal`), `docs/portal.md` (events), `docs/drift-monitor.md` (status).
  No protocol change, no model call.
- 2026-10-26 merge (`71633d7`): `v0.3-gateway` merged into main; `memory.top_k: 10` in `policy.yaml`, the `init`
  template, README and `docs/POLICY.md`, per run 6B (R6B-H1: pool size not the lever; k = 10 default); post-hoc note in
  `results/run8/README.md` beside R8-H5 on the slow signal's row selection (the finding above). No verdict changed.
- 2026-10-26 gateway: the check-run summary and the verdict comment list the policy's question set
  (`engine.Questions(question_set)`) instead of the five v2 questions, so `question_set: v4` shows all eight.
- 2026-10-26 gateway: `question_set: v3` asks the ten v3 questions (it asked the five v2 ones) when
  `calibration_<model>_v3.json` resolves (or `calibration:` names an existing file); otherwise the gateway refuses at
  policy load: `no calibration map for v3; use v2 or v4`. `mergeone calibrate` is exempt, since it makes such a map.
  `memory.top_k` absent from a policy now means 10 (was 5 in code; the shipped files already said 10). README policy
  section and the `docs/POLICY.md` key table (checked key by key against `policy.yaml`) updated; the release workflow
  ships the v3/v4 prompts and takes its notes from this summary. No protocol change, no model call.

## Run 8 complete — 2026-10-25

- Model calls 00:19:08Z–00:41:54Z (`961b86d`, v4-compact at 00:40–00:42Z). **R8-H1 ✅** (compact vs same-day control:
  v4 +0.010 / −0.001, pair −0.018 / −0.015, tokens −32 % / −42 %) → `--compact` becomes the pair-call default (v0.3).
  **R8-H2 ❌** (relation v2 0.740 / 0.570 vs baseline 0.740 / 0.722; competing 0/7, 2/7) → `duplicate_of` stays the only
  edge. **R8-H3** reported (v4 = control on the eight questions, +0.001 / +0.000). **R8-H4** deferred (no candidate
  named). **R8-H5 ✅** (`mergeone drift-replay` flags exactly the two run-7 questions, nothing on jev / 6A; slow signal
  flags jev `tests_cover_change`) → `drift.enabled` defaults to true in v0.3. Perplexity spend ≈ $0.40.
- 00:56Z `mergeone.eval.run8_report` (`12146cd`) run after all calls; the Go replay written to
  `results/run8/drift_replay.json`; the slow signal computed by `scripts/drift_slow.py` (Python reference — the Go
  path is not built; declared as such in the report). Write-up: `results/run8/README.md`.

## Run 8 frozen — 2026-10-25

- 2026-10-25 01:0xZ research note `docs/research/inference.md` (`ce1f397`): the hosted pplx-flash run-7 answers match our run-6A one-question-per-request rows (agreement 0.990, mean |Δp| 0.014) and their token count — the run-7 "drift" is more likely a request-handling change at the provider than a weight change; recorded as a post-hoc reading in `results/run7/README.md`, verdicts untouched, pre-registered as R9-H5. Two text corrections noted in the same doc: run 6A pass 2's FLOP estimate assumed 16k tokens per request (the self-hosted joint request is ≈2.3k), and R7.2's 16.9k figure is the hosted endpoint's count, not the local one.
- 2026-10-25 00:40Z–00:42Z the §R8 C1 v4-compact calls (jev, pplx-flash, 705 each) were made after the main script, same day, into `results/run8/v4/` — they were pre-registered but missing from the first script.
- 2026-10-25 00:40Z two corrections to the frozen text, bars unchanged: (a) §R8.2/§R8.3 give the competing + same-area baseline as 0/17 for both models; `results/run8/relation_metrics.json` (the pre-registered baseline file) has jev at 2/17 (2 of 7 competing), pplx-flash at 0/17 — the file is authoritative. (b) §R8.2 C1 names a v4 compact treatment but `docs/run8-tooling.md` §2 listed only the full-state v4 call; the two `--qset v4 --compact` calls (jev, pplx-flash) were added to the run order and made after the pair and relation calls, their control being the full-state v4 rows already in `results/run8/v4/`.
- 2026-10-25 00:19:08Z first run-8 model call (`/tmp/r8.sh` on the operator's Mac): v4 + v3 control, pair compact + control, relation2 + relation control, in that order, each treatment with its same-day control in the same directory. Expected Perplexity spend ≈ $0.40 (pair calls cost ≈ $0.00002 each).
- 2026-10-24 23:12Z (02:12 on 2026-10-25 at +03:00) PROTOCOL.md §R8 committed (C1 compact with same-day control, C2 relation v2 with bar 0.80 and its same-day
  control, C3 v4 question set, C4 registry row, C5 drift replay; routing not run, a negative pre-result). No run-8 model
  call has been made before this commit. Frozen with it:
  - prompts `prompts/jev_v4.json`, `prompts/haiku_v4.md`, `prompts/jev_relation2.json`, `prompts/haiku_relation2.md`;
  - the relation2 class rule constants HIGH 0.5, LOW 0.25 (LOW is the one constant not derived from a run) and the
    rule order (`mergeone/eval/run8_relation.py`);
  - the drift-monitor thresholds: raw-mean shift > 0.20, spread halved (n ≥ 200), slow AUC signal > 0.05;
  - the relation2 baseline `results/run8/relation_metrics.json` (0.722 pplx-flash / 0.740 jev).
- C4 candidate: the 26B-MoE / ~4B-active open-weight decider named in ROADMAP; repository id and licence to be recorded
  here before the first C4 call, else C4 is deferred again (R8.6).
- 2026-10-24 23:14Z policy consequence of v4 (R8 C3): the `message-mismatch` rule is removed from `mergeone/gate/policy.yaml` and
  from the `mergeone init` template; `docs/POLICY.md` says why (run 7 drift on `message_matches_diff` and
  `follows_conventions`; no shipped rule ever read `follows_conventions`; the mismatch rule never fired under the drifted
  model). The default `question_set` stays `v2` until a v4 calibration map exists; v2/v3 scoring is unchanged, and the
  run-3/4/5 report builders re-derive historical verdicts with the rule restored (`report_run3.historical_policy`).
- 2026-10-24 23:22Z drift monitor in the gateway behind `drift.enabled` (default false): fast signal only (raw-mean shift > 0.20 or
  spread halved, n ≥ 200), `on_drift` outcome, `/stats` drift block, optional `fit_stats` in the calibration file
  (written by `gate fit-calibration` from now on; the shipped v2 maps have none). `mergeone drift-replay` over the
  committed predictions (no model call) flags `follows_conventions` and `message_matches_diff` for pplx-flash run 5 →
  run 7 (val and test) and nothing for jev or for the run-6A self-hosted row — the fast-signal half of R8-H5. The slow
  AUC signal is not implemented yet.

## Run 7 complete — 2026-10-24

All four run-7 hypotheses fail their pre-registered bars (R7-H1 compact state, R7-H2 prompt tuning, R7-H3 evidence
floor, R7-H5 typed relation; R7-H4 was deferred to run 8). The verdicts stand as computed from the pre-registered
inputs; the items below are the dated deviations and the one finding that changes how the next run must be designed.

- 2026-10-23 20:16Z–21:31Z C2 rounds 0–2 on val (`d23072a`, `0b31fc6`, `f9212cf`): round 1 rejected (primary
  0.581 < 0.695), round 2 kept by the letter of the rule (0.698 > 0.695; the larger iteration eval fell 0.719 → 0.702,
  inside the 0.01 tolerance only because the revert eval held). Rounds 3–5 **not run**: the only remaining lever for the
  R7-H2 mean would have been rewording questions that are not about review iteration toward that label. Frozen at round 2
  2026-10-24 16:16Z (`3c5ae88`, tag `r7-tuned`). No test-split call before the tag.
- 16:16Z–16:52Z test-split calls (`8d4bd05`): C1 compact (jev, pplx-flash; v3 and pair), C2 tuned test call (once),
  C3 scoring, C5 relation predict + report. Perplexity 429s (~4 % of calls) were back-filled with `--only-errors-from
  --append`; the tuning log keeps the last row per PR.
- **Tooling error, corrected (C1):** the v3 and pair compact calls wrote the same file
  (`predictions_<model>_test_all_compact.jsonl`, mode `w`); the pair call overwrote the 705 v3 rows made at 16:16–16:18Z.
  The v3 compact calls were re-run at 16:58Z with `--append`. Same prompt, same rows; the lost rows were never scored.
- **Tooling error, corrected (C1 pair):** `docs/run7-tooling.md` pointed the compact pair call at `results/run6/pairs.jsonl`
  (the run-6B candidate pool, 13,600 test rows), but the 187 pre-registered pair-eval ids are run 4's
  (`results/run4/pairs.jsonl`); only 132 of them exist in the run-6 file. The compact pair call was re-run on the run-4
  file (3,343 test rows) at 16:59Z and appended; the 13,600-row run is kept in the same file, unused by the report.
- **Finding — provider-side drift under an unchanged version string.** The untuned `prompts/jev_v3.json` on the same 1,491
  val rows gives different answers from pplx-flash than it did in run 5 (`pplx-decider-flash-v1.2` both times):
  `follows_conventions` mean probability 0.26 → 0.82 (AUC vs iterated 0.660 → 0.430), `message_matches_diff` 0.67 → 0.93
  (0.525 → 0.423); `needs_human_review` unchanged (0.694 → 0.713). Jev answers as `jev-1.14.0` (runs 1–6: 1.13.0). The
  pre-registered C1 and C2 comparisons therefore mix weeks of drift with the change under test.
- **Deviation (post-hoc, not pre-registered):** 17:19Z same-day full-state control calls — untuned v3 on the run-3 test
  split and the pair question on the run-4 test pairs, jev and pplx-flash, `results/run7/control/`. R7.4 forbids
  re-running the untuned prompt on test; this is that re-run, made after the verdicts were computed and reported beside
  them as a drift-adjusted reading, never in their place. Cost ≈ $1.5. Drift-adjusted: compact − control mean v3 AUC
  +0.014 (jev) / +0.007 (pplx-flash), pair −0.015 / −0.015, tokens per request −30 % / −42 % — inside the −0.02 bar;
  tuned − untuned (same day) mean −0.008, `needs_human_review` −0.037. The verdict rows stay fail.
- C5 reading: the frozen class rule derives duplicate vs backport from the model's `same_branch` answer, and the
  confusion matrices show neither model can tell branches (pplx-flash calls 26 of 27 backports duplicate; jev calls 42 of
  46 duplicates backport). `same_branch` is metadata; a post-hoc reading with the metadata fact is in the report tables,
  labelled as such. The next relation question must not ask the model for facts the gateway already has.
- Spend: **$4.56** Perplexity summed from `decision.cost_usd` over every run-7 pplx-flash row (the three tuning rounds ≈ $4.0 of it; the 13,600-row pair call only $0.31 — the earlier "≈ $9" estimate in this file was wrong by 2×), Jev on credit; no GPU.

## Run 7 frozen — 2026-10-23

- 19:45Z PROTOCOL.md §R7 committed (C1 compact state, C2 prompt tuning with the revert/iteration keep-rule, C3 structural
  evidence floor, C5 typed relation question on the 6B pairs; C4 deferred to run 8; `haiku` not a candidate; R7-H2 primary
  = mean v3 AUC vs judge labels). No run-7 model call has been made before this commit; the tooling commit `931fe9e`
  precedes it and calls nothing. Order from here: C3 patterns and the tuning set (val only) → C2 rounds (val only) →
  `r7-tuned` tag → test calls (C1, C2, C3 scoring) → C5 on the 6B pairs → report.
- `5af0a4f` `results/run7/evidence_features.jsonl` (2,196 rows, patterns sha per row, no labels) and
  `data/run7/tuning_set.jsonl` (400 val PRs, seed 7) committed; `scripts/smoke_api.sh` passed (Jev answered as
  `jev-1.14.0`, runs 1–6 recorded `jev-1.13.0`: version drift to be reported with every run-7 Jev number).
- 19:41:03Z first run-7 model call: C2 round 0 (untuned `prompts/jev_v3.json`, pplx-flash, val only — tuning set,
  iteration eval, k8s revert eval). Still no test-split call.
- 20:00Z report builder `mergeone/eval/run7_report.py` (`74d54e0`); writing it exposed two wording errors in the frozen
  §R7, both resolved before any test-split call and without moving a bar: (a) §R7.6 says "run-5 judge labels" — run 5
  has no judge labels (those are run 2's); the R7-H2 primary is read as the mean v3 AUC against the label run 5 scored
  v3 with, `iterated` on the run-3 test split, bar unchanged (+0.02). (b) R7-H2's "test revert/iteration eval" has no
  untuned test number on the k8s revert slice and R7.4 forbids re-running the untuned prompt on test, so that clause is
  checked on the iteration half only (`needs_human_review` vs `iterated`, drop ≤ 0.01); the revert half is reported as
  unavailable, not passed.

## Run 6B complete — 2026-10-23

- 17:08Z the 100th human label written; `data/run6/hold_labels.jsonl` committed (`393cb21`, then `3c23f0a` for item 54, a
  promote pair re-read under the labeller's own rule). `report --run6b` run after the file was complete (R6B.2-B2 (6)).
  R6B-H2 ✅ 0.98 / 0.44; R6B-H1 ❌ (pool not the lever; k = 10 default); R6B-H3 ✅ $0.0004/PR; R6B-H4 reported.
- 17:20Z post-hoc adjudication of the 12 human/second-labeller disagreements → `data/run6/hold_labels_adjudicated.jsonl`
  (46 / 52 / 2); the pre-registered number remains the human final file. Consequence recorded: dedup rule stays `hold`,
  no hold closes a PR, `top_k: 10` default; the relation question goes to run 7 (C5).

## v0.2.1 — 2026-10-21 (gateway release; no protocol change)

- Gateway, 2026-10-20: `max_rounds: N` in the policy (default 0 = off), a convergence cap for review loops on agent-authored PRs: after N non-pass verdicts on one PR (distinct head SHAs in the gatelog), a non-pass verdict is routed to a human under rule `max-rounds`; `pass` is never overridden; verdicts carry `rounds`. Needs a PR number. `mergeone pr` with a known PR now logs under `--gh-repo` and the real head SHA. See docs/POLICY.md.
- Run 6B labelling, dated (reporting only; no threshold, rule or default changed): (a) 2026-10-19 22:56Z, at item 35 of 100, the human labeller wrote the taxonomy down: `duplicate` = same change / B makes A unnecessary (incl. a revision superseded by B); `pointer` = A's author should have looked at B first — backport, promote edge→stable, competing fix (same problem, different method), follow-up, revert, same area; `unrelated` = file overlap only. (b) 2026-10-20: promote-edge→stable pairs are `pointer` (same change moving to a second branch, both PRs merge); items 1, 40, 47 re-labelled accordingly. (c) 2026-10-20 13:50Z: 11 first-pass items noted "need to check B first" were re-read under the written rule and found to be `duplicate` (same method, B covers A); the re-reads were appended as rows with note prefix `pass2`, the first-pass rows were kept, and `report --run6b` shows precision for both. (d) An interim look at n = 50 was taken on 2026-10-20 (`results/run6/b_interim_n50.md`); the pre-registered number is the one at n = 100. (e) A second labeller (fable-5.1, blind, all 100, `data/run6/hold_labels_fable.jsonl`, 2026-10-18) exists; agreement and Cohen κ are reported per R6B.2-B2, with its promote pairs mapped to `pointer` and the as-written reading beside it.

## v0.2.0 — 2026-10-19 (gateway release; no protocol change)

- `mergeone init` (one-command setup, purple banner, `--ci`/`--mcp`/`--all`), interactive session on a bare `mergeone`, verdict actions (`actions:` in the policy: commit status, exclusive labels, one comment per head SHA, reviewers — off by default, never merges), decision-model registry (`prompts/models.yaml`, `mergeone models`), retrieval v2 default in the Go store, parallel pair calls and HTTP transport reuse (gate/BENCH.md), `serve/systemone_server.py` for self-hosted open weights.
- Benchmark since v0.1.0: runs 4, 5, 6A (+ pass 2 on L4 and H100); leaderboard; `results/figures/decision_models_under_load.png`.
- `pr`/`decide`: a bad flag now exits 3 (error) instead of 2 (which means block).

- 2026-10-13: protocol frozen (PROTOCOL.md).
- 2026-10-13 (before any model call): dataset window set to the most recent 15,000 merged PRs instead of the protocol's minimum of 4,000. Reason: pilot on 1,500 merges showed a positive (revert-within-30d) rate of ~0.3–0.5%, too few positives for stable PR-AUC. Thresholds unchanged.
- 2026-10-13 (before any model call): revert matching extended to match the quoted title against the PR's own commit subjects, because Kubernetes revert PRs quote the squashed commit subject rather than the PR title in some cases. Pilot: 5/7 revert PRs matched; of the 2 unmatched, one is outside the 30-day horizon by design and one uses a free-text revert title.
- 2026-10-13 (before any model call): dataset window widened again, 15,000 → 40,000 merged PRs. Reason: with 15,000 merges the chronological test split held only 12 positives (train 64 / val 27 / test 12), too few for a stable PR-AUC or R@FPR5. Split ratios (60/20/20) and thresholds unchanged. The 15,000-merge `prepare` output is discarded; no model predictions were produced on it except a sanity run of `rules`/`gbm` which is not reported.
- 2026-10-14 (after haiku predictions, before any load-test result is reported): load-test replay redefined. The first implementation compressed the historical merge stream into a fixed wall-clock window, which made 1x and 10x identical (both capped at ~2/s). New definition: open-loop replay at base_rate × multiplier, base_rate = 30,000/day (the Anthropic post's figure) = 0.347/s. So 1x/10x/100x = 30k/300k/3M decisions per day. H5 thresholds unchanged. The two earlier haiku load-test files were deleted.
- 2026-10-15: run1 complete; all five hypotheses evaluated with thresholds unchanged (H1 false for all, H2 false, H3 true, H4 false, H5 false for haiku; jev 10x/1x load tests pending).
- 2026-10-15: run2 addendum added to PROTOCOL.md *after* run1 results. It does not alter run1. Its criteria (R2-H1..H4) were written before any run2 model call.
- 2026-10-15: run3 addendum (agent-authored PRs, outcome labels, repo-level splits) added to PROTOCOL.md before any run3 data was fetched. Fable 5.1 may classify close reasons on a sample for reporting only.

## 2026-10-16 — run3 tooling (before any run3 model call)

- `prepare-run3`: builds `data/run3/dataset.jsonl` from fetched agent PRs; repo-level split 70/30 stratified by dominant agent, seed 3 (R3.2).
- `report --run3` implements R3-H1..H5. Calibration note: only `needs_human_review` is refit on val repos (isotonic vs `rejected`), because run3 has outcome labels, not per-question judge labels; the other four questions keep the run2 calibration maps shipped in `mergeone/gate/`. This is a deviation from the literal "calibration refit on val repos" in R3.5 and is recorded here.
- `rules` model gets a v2 heuristic floor (`RulesModel._v2`), written before any run3 prediction, weights unfitted.
- R3-H4 stack linking uses `base` ref → another PR's `head_ref` in the same repo (GitHub REST has no stack object). `head_ref` was added to the fetcher after the first ~100 rows had been fetched; rows without it cannot be linked and are counted but not evaluated.
- `close-reasons`: Claude Fable 5.1 classifies a sample of closed-unmerged test PRs into six reasons. Reporting only (R3.4).
- Discover/fetch were made resumable (checkpoints) and robust to renamed repos (301/422) after the first collection attempt failed on `dotnet/aspire → microsoft/aspire`. `per_repo` was lowered from 150 (R3.2) to 120 to fit the API budget in one night; the balance rule (half merged / half closed where available) is unchanged.

## 2026-10-17 — run3 results

- Negative result on R3-H1/H2/H3 for every candidate (AUC 0.55 Jev, 0.55 Haiku, 0.53 rules; bar 0.70, "not transferring" line 0.60). R3-H5 passes for Jev (p99 417 ms, 0 errors at 100×), fails for Haiku (p99 2,880 ms, 0.3% errors). R3-H4 not evaluable (no linkable stacks via REST). See `results/run3/README.md`.
- Close-reason classification (Fable 5.1, 200 PRs, reporting only): 67% of closures are superseded/duplicate/direction, 19% quality.
- Exploratory, not pre-registered: the questions track review iteration (force-pushes ≥ 2) at AUC 0.70–0.81. Candidate outcome for run 4.
- Housekeeping: 825 Haiku val rows that errored with HTTP 401 (bad key on first attempt) were dropped; coverage verified 1491/1491. Jev predictions produced in two batches with identical rendering; verified.

## 2026-10-17 — decision-model registry and leaderboard (tooling; no protocol change)

- `prompts/models.yaml` replaces per-model classes: Jev, Perplexity (`pplx`, `pplx-flash`), Haiku and a set of open-weight candidates (`clef`, `clef-flash`, `open-jev-9b/27b`, `h2o-lightning-4b`, `laya`, `local`) are rows with a wire dialect (`systemone` | `decide` | `anthropic`). Python (`mergeone.models.registry`) and Go (`gate/internal/models/registry.go`) read the same file; the policy accepts any row as `model:` plus an inline `provider:` override. `JevModel` / `PplxModel` / `PplxFlashModel` remain as aliases so run 1–4 scripts are unchanged.
- `mergeone leaderboard` → `results/leaderboard.md`: reporting-only ranking of every model with frozen run artefacts (Borda over AUC, ECE, p99 at 100×, $/1k; scale pass as hard gate). It copies numbers from `results/run*/`, never re-scores. Not a pre-registered hypothesis.
- Release assets now include `jev_pair.json`, `haiku_pair.md`, `models.yaml`.

## 2026-10-17 — run4 results

- R4-H2 passes for pplx-decider (0.87), pplx-flash (0.84) and Jev (0.83); fails for Haiku (0.76). R4-H1 fails (recall@5 0.55 test, 0.73 val). R4-H3 fails for Jev (0.355, bar 0.234) and Haiku; R4-H4 fails for Jev (+8.2 pp) and Haiku (+10.8), passes for rules (+18.0) with a worse pass-group bad rate. R4-H5 fails (Python retrieval p99 198 ms). pplx candidates have no run-3 verdicts, so H3/H4 are not evaluable for them. See `results/run4/README.md`.
- Housekeeping: Perplexity's first pass hit HTTP 429 on 75% of pairs (8 concurrent calls vs 10 rps/org). Fixed by 429 backoff in the adapter and concurrency 2 for pplx; errored rows re-predicted, files compacted to one row per pair (`mergeone compact`). Prompts, questions and thresholds unchanged between passes. TypeSafe returned 402 (billing) after Jev's predictions were complete; no effect.
- `data/run4/labels.jsonl` (maintainer-comment labels) is now committed; memory/comments dumps are not (rebuildable).
- Product: `memory` stays opt-in in the default policy; `duplicate_of ≥ 0.7` remains a hold. Retrieval to be replaced before any default-on.


## 2026-10-17/18 — run 5, component C (question set v3, review iteration)

- 2026-10-17 23:15Z (commit c3bbb40): v3 wired before any v3 prediction run: `QUESTION_SETS["v3"]` = v2 + {exceeds_scope, breaking_change, tests_cover_change, hard_to_revert, follows_conventions}, `PRIMARY_V3 = needs_human_review`; Haiku `SCHEMA_V3` + `prompts/haiku_v3.md`; System One dialect reads `prompts/jev_v3.json`; `rules` v3 floor = v2 heuristics + 0.5 for the five new questions. `predict --qset v3`, `loadtest --qset v3 --no-retry` (or `MERGEONE_NO_RETRY=1`: adapter 429 retry off, R5-H6). `--only-missing-from` and `compact` are now keyed by (pr_number, qset), because run 5 writes v3, pair and pair_assume rows into the same `predictions_<model>_<split>_all.jsonl` and a pair_assume row shares its pr_number with the same_change row of the same pair. Run-1..4 files have one qset per file, so their behaviour is unchanged. Meta files for v3/pair_assume get a `_<qset>` suffix.
- 2026-10-17 23:14Z: one 3-PR Haiku v3 smoke call on val (scratch directory, discarded, never reported) to check the schema, 20 s before the wiring commit.
- 2026-10-17 23:15Z → 23:20Z: Haiku v3 predictions, val 1,491 + test 705, concurrency 8, 0 errors (`results/run5/predictions_haiku_*_all.jsonl`); `rules` v3 floor on val+test at 23:21Z.
- 2026-10-17 ~23:25Z: `mergeone/eval/run5.py` + `report --run5` (R5-H5 per-question isotonic on val vs `iterated`, logistic stack with val-only pruning; R5-H3 via `run4._verdict_level` with component-A top-5; R5-H6 load tests) and `python -m mergeone.eval.run5 pairs` (run 4's builder, parameterised by candidates/out/top_k; byte-identical run-4 output verified). Choices fixed in code before the first report on test: stack = StandardScaler + L2 logistic (C=1) on raw answers; marginal gain = pooled 5-fold out-of-fold AUC on val (seed 5) with vs without the question; only the five questions new in v3 are prunable (reading of "a v3 question"); R5-H3 verdicts for pplx/pplx-flash = run-3 rule applied to their v3 answers (no shipped calibration maps, so their four non-primary questions are uncalibrated); R5-H6 decides on the R3-H5 comparator (in-run p99), with the ×1 retry-off p99 reported alongside. Leaderboard: run 5 adds quality = AUC of v3-calibrated needs_human_review vs `iterated`, its ECE, v3-only in-run latency/cost, and the R5-H6 scale result.
- `scripts/run5_mac.sh` (v3 for jev/pplx/pplx-flash → component B script → same_change on new pairs only → pplx load tests 1×/10×/100× with retry off → compact/report/leaderboard; stages skippable, all resumable) and `scripts/run5_v3_predict.sh`.

## 2026-10-17/18 — run 5, component A (retrieval v2)

- 2026-10-17 23:18Z: A1 weights fit on the 22 val gold pairs only (826-point grid, R5.1-A1) and frozen in `mergeone/memory/retrieval_v2.py`: issue 0.5, dir 0.1, file 0.2, text 0.2, author 0.0. Val (tuned): recall@20 0.909, recall@5 0.864; 4 grid points tied on (recall@20, recall@5), broken by val MRR@20 (0.582), a tie-break the protocol does not specify. Grid in `results/run5/a1_weight_grid.json`. No test PR scored before this commit. Same-author compares logins lower-cased with `[bot]` stripped (dataset has `claude[bot]`, memory `claude`). `IDENT_STOP` (A2 keyword stop-list) committed in the same file before any patch fetch.
- 2026-10-17 23:21Z: A1 on val PRs only with the frozen weights (`results/run5/a1_val_metrics.json`, reproduces the grid), committed (4ee562f) before any test PR was scored.
- 2026-10-17 23:26:08Z: first test retrieval — A1 top-20 for all 2,196 PRs (`results/run5/a1_top20.jsonl`, not committed). Test A1: recall@5 0.655, recall@20 0.862 (29 gold). Python A1 p99 1,229 ms (reference only).
- 2026-10-17 23:26Z: A2 patch fetch started for the 17,421 unique top-20 candidates (`mergeone.data.patches`) and stopped at once: every `GET /repos/{o}/{r}/pulls/{n}/files` from this session returns 403 "GitHub access to this repository is not enabled for this session" (the session's GitHub proxy, not a rate limit). 0 patches fetched; nothing written under `data/run5/patches/`. Not replaced by a git-based diff, which would not be the REST endpoint R5.1-A2 names. A2 and R5-H1 (A1+A2) are not evaluated until the fetch runs where the API is reachable; `retrieve` then writes `results/run5/candidates.jsonl` (until then the A1-only list is `candidates_a1_only.jsonl`).
- 2026-10-17 23:47Z: Go A1 (`gate/internal/memory/retrieval_v2.go`, time-ranged postings): p99 3.3 ms over 2,196 PRs (`results/run5/retrieval_timing_go.json`, 2-CPU sandbox, not run-3 hardware); identical top-20 lists to Python on all 2,196 PRs, max score difference 1.1e-16 (`results/run5/go_python_agreement.json`); fixture test of 238 pairs at 1e-6.

## 2026-10-17/18 — run 5, component B (declared assumptions)

- 2026-10-17 23:13Z (commit fbc0eb7): `pr_memory comments --merged` (same GraphQL query and row format, merged PRs, written to `data/run5/comments_merged.jsonl`; the run-4 closed-PR file is untouched). **Fetch started and blocked:** the sandbox proxy answers 403 to GraphQL ("not available from Claude Code sessions") and to REST for repositories not attached to the session. Nothing was fetched; step 1 of `scripts/run5_assumptions_predict.sh` runs it on the other machine. Until then the merged PRs are `comments_not_fetched` and every relation label comes from the 942 closed-unmerged PRs.
- 2026-10-17 23:20Z: relation labels (`data/run5/relation_labels.jsonl`, frozen regex): closed-unmerged PRs only — related_to 4 (val: conflicts 2, depends 2; test 0), related_to_outside_memory 2, relation_unknown 52, not_marked 884, comments_not_fetched 1,254 (all merged PRs). H4/H4b on test are not evaluable until the merged comments exist.
- 2026-10-17 23:21Z → 23:36Z: assumption extraction (`data/run5/assumptions.jsonl`), Haiku 5.5, `prompts/assumptions_v1.md`, title + body only (parsed from the rendered state; file list and diff never sent). 2,196 dataset PRs (2 empty bodies → empty list, no call; 2,185 with ≥ 1 assumption; mean 6.32) + 44 memory PRs that are side B of a pair (body cut at 1,500 chars like the dataset renderer). 0 errors, $0.84 total (2.99 M in / 1.08 M out tokens), p50 2.6 s. **Deviations from R5.1-B, forced by the API:** (1) `temperature` is rejected for Haiku 5.5 ("deprecated for this model"), so the model default is used, as in every Haiku prediction path since run 1; (2) structured output rejects `maxItems`, so the cap of 8 is stated in the frozen prompt and enforced by truncation in the client (25 of 2,240 responses truncated). Smoke calls before the run: 7 rejected with HTTP 400 (the two API issues above, discarded); the next 4 succeeded with the final configuration and were kept as the first 4 rows (resume).
- Pairs (`results/run5/pairs_assumptions.jsonl`, rebuilt by `pairs`): choices fixed before any pair prediction — random negatives = as many per PR as its retrieved negatives (reading "an equal number" in R5-H4 as equal to the top-5 negatives), same repo, created within ±90 days, seeded per PR with `5:<repo>#<n>` so existing pairs stay identical when labels are added; each side's `DECLARED ASSUMPTIONS:` block is appended after the run-4 truncation (A 6,000 / B 3,000 chars) so a long diff never cuts it; `dir_jaccard` = Jaccard of depth-2 directories, `shares_file` = changed-file intersection non-empty (memory file lists, ≤ 100 files). Candidates: `results/run5/candidates.jsonl` when present; it was not, so the run-4 retrieval was recomputed in-process (results/run4/candidates.jsonl is uncommitted and is not overwritten). First build: 44 pairs (4 labelled, 20 retrieved, 20 random), all val.
- 2026-10-17 23:37Z: first `pair_assume` prediction — Haiku, val, 44 pairs, 0 errors → `results/run5_assume/` (kept apart from the run-5 `results/run5/predictions_*` files). No test call yet: there are no test pairs. `models`: `pair_assume` version asks only `assumption_conflict` (the CLI's question tuple is overridden in the model, because `cli.py` got only the one-line `--qset` choice); same_change parsing is unchanged.

## 2026-10-18 — run5 results

- R5-H1 ❌ recall@5 0.655 test (run 4: 0.55; bar 0.70); A1+A2 identical to A1 on test. R5-H2 ✅ Go A1 p99 3.3 ms. R5-H3a ❌ all models (pass-group bad rate 0.35–0.43, bar 0.234); R5-H3b ✅ pplx +21.6 pp, pplx-flash +18.4 pp, ❌ jev +8.5, haiku +10.5, rules +12.5. R5-H4 not evaluable (9 labelled relations; 3 test positives). R5-H5 ❌ as written: single-question bar ✅ jev 0.756, pplx-flash 0.758, ❌ pplx 0.686; stack ❌ all System One (best 0.737, bar 0.75). R5-H6 ❌ pplx and pplx-flash: 71% HTTP 429 at 100× (10 rps/org), p99 flat. See `results/run5/README.md`.
- Run on the Mac (`scripts/run5_mac.sh`): patches 00:05–03:10Z (17,421 targets, 16,664 ok, 597 HTTP 301 = kentcdodds/kody renamed, val only, kept A1 rank), retrieve 03:13Z, v3 jev/pplx/pplx-flash, merged-PR comments (84 GraphQL calls), relation labels 2,196 PRs, assumption pairs + predictions, new same_change pairs (2,118 test), load tests 04:00–06:15Z, report 06:16Z.
- Retrieval v2 becomes the Go store's default: `Store.Candidates` (`gate/internal/memory/adapter.go`) runs A1 (`retrieval_v2.go`) and fills the v1 `Candidate` from the stored entry, so `PairState` renders unchanged; default `top_k` stays 5; the v2 index is rebuilt lazily after each `Upsert`. v1 kept for reproduction via `Store.RetrievalVersion = 1`. Test `TestStoreCandidatesUsesV2`. Default question set stays v2.


## 2026-10-18 — run6 A tooling committed before any self-hosted call

- 2026-10-18 ~14:45Z, after the run-6A addendum (commit e7aea6d) and before any self-hosted call (R6A.5 step 2). No GPU was available in this session; the server is unit-tested with a fake decider only.
- `serve/systemone_server.py` (FastAPI + uvicorn; deps in `serve/requirements.txt`, not the package): `POST /v1/systemone` with the run 1–5 schema, answers as `pplx-decider-flash-v1.2@<commit>`; micro-batcher (≤ 32 requests or 20 ms after the oldest queued request) → one `decider.decide(list)` per flush on one worker thread; a failed batch is retried request by request so one bad request cannot fail the others; vendor `RequestError`/`LengthError` and malformed requests → 400, anything else → 500. `pplx_decider` is imported lazily. On startup: `warmup()`, then `results/run6/serve_meta.json` (revision = snapshot commit, GPU, torch/transformers/pplx_decider versions, VM type from `--vm-type` or EC2 IMDSv2, `--usd-per-hour`). The wrapper adds a `type` field to answers that lack one and drops the request's `model` field (the vendor request has none); nothing else is changed.
- Registry row `pplx-flash-local` (systemone, `${MERGEONE_LOCAL_ENDPOINT}`, no key, price 0). `local` kept.
- `predict --single-question` (R6A-H4): one request per question, sequential, merged into one row; latency = wall-clock of the PR, tokens/cost summed, `raw.mode = "single"`. Every new prediction row carries `mode` (`joint` | `single`); rows without it (runs 1–5) are joint. `--only-missing-from` and `compact` key on (pr_number, qset, mode); meta files of single runs get a `_single` suffix.
- `loadtest`: the System One client's HTTP pool is sized to `max(100, --concurrency)` (httpx's default of 100 connections would have capped in-flight requests below the 512 workers used for ×300); recorded as `http_max_connections` in the summary. Multipliers 30 and 300 need no change (float flag). Runs 1–5 behaviour is unchanged (pool 100 for concurrency ≤ 100).
- `report --run6` (`mergeone/eval/run6.py`): H1 equivalence, H3 via `run5._h5_model` unchanged (raw AUC marked "val not run" if no self-hosted val rows), pair AUC on the run-4 R4-H2 test pair rule (needs the gitignored `results/run4/pairs.jsonl`), H4, H2 + saturation, cost row. Leaderboard gains `run6` (self-hosted kind, x100 load-test p99, compute $/1k in place of the 0 list price; single-question rows excluded from in-run latency).
- Readings fixed here, before any self-hosted call: (1) H4 compares calibrated AUCs only if both modes have their own val rows; the runbook asks single-question on test only, so H4 compares **raw** AUCs on the PRs answered in both modes. (2) If H1 fails, H3 is reported with pass = n/a ("a different model"). (3) The pair AUC carries the same 0.02 tolerance for reference; R6A-H3's verdict is the needs_human_review AUC. (4) Saturation = first multiplier with p99 > 2 × ×1 p99 (errors reported separately); cost uses the highest multiplier with 0 errors even if p99 has saturated, as R6A.3 words it. (5) `predict` single-question calls run sequentially per PR.
- `scripts/run6_gpu.sh` (resumable VM runbook; revision pinned at first download; `FORCE_LOADTEST=1` keeps earlier load-test passes under `results/run6/loadtest_passes/`, R6A.4) and `docs/run6-gpu.md` (g6.xlarge / Base OSS Nvidia Driver AMI Ubuntu 22.04 / 60 GB gp3 / SSH only; RunPod alternative). `results/run6/logs/` is gitignored.
- Sanity check (no new model call): feeding the hosted run-5 pplx-flash v3 rows to `report --run6` as if self-hosted gives agreement 1.000, mean |Δp| 0, AUC 0.758 [0.690, 0.819] — the run-5 number. Recomputing ECE with the current code gives 0.056 for the hosted row vs 0.053 in the frozen `results/run5/metrics.json` (`run5._h5_model` itself now returns 0.056); AUC and CI are identical. Not investigated further; ECE is not a run-6 criterion.

## 2026-10-18 — run6 B tooling committed before any part-B retrieval or call

- 2026-10-18 ~15:45Z, after the run-6B addendum (commit 68b22b5) and before any part-B retrieval, pair prediction, sample draw or label (R6B.5 step 1 done; this is the tooling for steps 2–5). Tests use synthetic data only; no k-specific candidate list was computed in this session.
- `mergeone/eval/run6b.py`: `retrieve --k {5,10,20}` (k=20 = A1 top-20 re-ordered by A2 when `data/run5/patches/` is present, else A1 order with `a2_status` "not run" in `results/run6/retrieval_k.json` and a warning; k=10/5 are written as prefixes of the k=20 file and the prefix property is asserted on every write and in the report), `pairs --k 20` (run 4's builder; `pairs_todo_<model>.jsonl` = retrieved pairs with no error-free `same_change` row for that model in runs 4–5; counts per k and a list-price cost estimate in `pairs_summary.json`), `sample` (refuses unless every k=20 test pair has a prediction for jev, pplx-flash and haiku; refuses to overwrite a different existing sample), `label` (stdlib HTTP app on 127.0.0.1:8765; `--export`), `report` (also `python -m mergeone.cli report results/run6 --run6b`). `scripts/run6b_mac.sh` runs retrieve → pairs → predict → compact → sample.
- Readings fixed here, before any part-B number exists: (1) Only **retrieved** (A, candidate) pairs are asked; the run-4 builder's `gold_not_retrieved` / `random_negative` rows stay in `pairs.jsonl` but are not in the todo lists (R6B.2-B1 asks for every (PR, candidate)). (2) Pair predictions are joined by pair id across runs, run 4 first, then 5, then 6. (3) B of a hold = the top-scoring of the k candidates, ties → better rank. (4) Strata: `superseded` = any `superseded*` label in `data/run4/labels.jsonl` (superseded_by, superseded_by_outside_memory, superseded_unknown); `closed_unmarked` = other closed-unmerged; `merged`. Proportional allocation by largest remainder (so the unweighted sample share is the precision estimate); seed 6 draws within strata, then the 100 are shuffled with the same generator so the labelling order does not reveal the stratum. If fewer than 100 PRs are held, all are labelled. (5) The labeller sees repository, PR A (title, body, files, diff excerpt from the run-3 rendered state) and PR B (title, body, files from the memory, GitHub link); no link to A (its GitHub page shows the maintainer's close comment, i.e. the stratum), no state of B, no score, rank or model name; the app refuses a sample file with any field beyond pr_number, repo, a_number, b_number. (6) `report` computes no precision number until every sample row has a label (R6B.2-B2). (7) R6B-H4: the primary number is the subset of the 100 that pplx-flash also holds at k=5, using the k=20 labels as they are; the subset whose k=5 top candidate is the same B is reported beside it. (8) The threshold sweep runs on the sample, which only contains duplicate_of ≥ 0.7, so 0.6 equals 0.7 there (stated in the table). (9) Haiku's and Jev's precision are reported on the sample PRs each also holds at k=20, with the count where its top B is the same. (10) R6B-H1/R4-H3 per k: verdicts as R5-H3 (jev/haiku replay run-3 v2 predictions, pplx-flash its run-5 v3 answers, run-3 rule). (11) R6B-H3 $/PR = mean list-price cost of the model's run-5 v3 gate call + the PR's own k pair-call costs (tokens × `results/prices.json`; a missing pair costs the model's mean).
- `.gitignore`: `results/run6/candidates_k*.jsonl`, `results/run6/pairs.jsonl` (rebuildable, large).

## 2026-10-18 — run6 B data stage (Mac)

- 17:49Z retrieval v2 at k=20/10/5 (A2 ran): test recall@5/10/20 = 0.655 / 0.862 / 0.862 (R6B-H1 recall bar 0.80 ✅ at k=20); val 0.818 / 0.864 / 0.909 (tuned).
- 42,984 retrieved pairs; new same_change predictions: jev 29,788 ($3.07 est.), pplx-flash 29,788, haiku 29,788 (running, ~400/min). pplx-flash and jev complete with 0 errors at 17:15Z.
- 17:20Z blind hold sample drawn per R6B.2-B2 from pplx-flash holds at k=20 (195 held test PRs; strata superseded 39 / closed-unmarked 75 / merged 81 → sampled 20 / 38 / 42, seed 6) with `--max-missing` so haiku predictions (continuity only, still running) were not waited for. `data/run6/hold_sample.jsonl` committed before any label exists.

## 2026-10-18 — run6 A executed (RunPod L4, EU-RO-1, pod b9nme44vl2gh5i, 16:20Z–18:46Z, $1.44)

- Served `pplx-decider-flash-v1.2@6d771ad7` with the vendor package (torch 2.14.0+cu130, transformers 5.17.0, fast path); client on the same pod. No protocol change; thresholds unchanged.
- Deviations, reporting only: (1) the first H1 pass lost 32 requests to 30 s client timeouts during warm-up; the h1 stage alone was re-run and filled exactly those 32 (0 errors). (2) The ×30/×100/×300 load steps started with the ×10 backlog still queued; the curve was not re-run (R6A.4 allows it) since ×10 is already past capacity. (3) `serve_meta.json` `region` is null; the data centre is in `vm_type`.
- Results: R6A-H1 ❌ (agreement 0.952, mean |Δp| 0.047) → row reported as a different model; H3 0.747 (pair 0.840) reported, not compared; H4 ❌ (+0.000, joint stays); H2 ❌ (saturation at ×10, ×100 error rate 1.0); cost $0.472/1k PRs at ×1. `results/run6/README.md` part A.
- `mergeone/eval/leaderboard.py`: `_loadtest_p99` returned `float(None)` when every ×100 request failed; now returns None (row keeps its scale ❌). Found when the runbook's leaderboard step crashed; fixed after the run, reporting only.

## 2026-10-18 ~19:20Z — run6 A pass 2 (serve change, before any pass-2 measurement)

- Pass 1 served ~5k tokens/s on the L4 against ~15k possible: batches formed in arrival order are padded to their longest request. `serve/systemone_server.py --batch-tokens N` (off by default = pass 1) picks, from everything queued, the requests nearest in length to the oldest one while `count × longest ≤ N` (chars/4 estimate). The vendor call, prompts, questions, temperature and the model are unchanged; only which requests share a forward pass. R6A.4 allows re-running the saturation curve as a VM measurement; pass-2 files go to `results/run6/<PASS>/` (pass-1 files stay and remain the run-6A verdict). A `probe` stage reports closed-loop requests/s per budget so the choice of N is logged, not tuned on anything scored. H1/H3/H4 are not re-run (same model, same answers).
- Planned: pass2-l4 (same pod class) and pass2-h100 (one H100 80 GB) — cost rows beside the pass-1 one.

## 2026-10-18 — run6 A pass 2 executed (RunPod L4 EU-RO-1, pod 31ayow6p3cx1lb, 19:02Z–20:10Z, $0.69)

- Length-aware batching raised padding efficiency 0.64 → 0.91 at 16k budget with no throughput gain; best probe 2.33 req/s at 128k vs 1.54 at pass-1 batching (closed loop, noisy). Load curve unchanged: saturation ×10, ×1 p99 1,487 ms, $0.472/1k PRs. Server counters: ~1 s per request inside a 30-request batch = the single-request latency → the vendor `decide(list)` gives no batch speed-up on an L4; compute per request is the limit. Pass-1 numbers remain the verdict. Files `results/run6/pass2-l4/`.
- H100 80 GB (Secure, $3.99/h) not run: above the $3.50/h cap set for the agent; PCIe/NVL variants out of stock. Decision left to the operator.
- The 120 s gap between load steps was again not enough to drain the ×10 backlog; later steps queued behind it. Reported as measured.

## 2026-10-18 — run6 A pass 2 on one H100 80 GB (RunPod Secure AP-IN-1, pod h56ajj6bdk1pzn, 21:17Z–22:18Z, ≈$4.04)

- Same server and budget sweep (probe 4.05 / 6.67 / 9.68 req/s at 0 / 32k / 128k). Load curve: ×1 p99 1,921 ms (six slow requests: three cold-start, one 8 s stall; 185 ms without the first three), ×10 p99 159 ms, ×30 p99 160 ms, all 0 errors; ×100 29.7% client timeouts, ×300 41.8%. Saturation ×100 by the protocol rule. $0.106/1k PRs at ×30 (highest 0-error multiplier). Per-request time inside batches flat (88–98 ms vs 65–110 ms alone) → no batch speed-up on either card. R6A-H2 remains ❌; pass-1 numbers remain the verdict. Files `results/run6/pass2-h100/`. Operator approved the $3.99/h price.

## 2026-10-19 — gateway v0.2 — verdict actions (tooling; no protocol change)

- Policy block `actions:` (off by default): commit status (`status_context`, per-verdict `success|failure|pending|error`), exclusive `mergeone:pass|hold|block` labels, one comment per head sha (hidden `<!-- mergeone:<sha> -->` marker), reviewers / team reviewers on hold or block routed to `human`. Deterministic, no model call, never merges; the status is what branch protection or auto-merge reads.
- Runs in webhook mode (worker, `POST /decide` with a PR number) and CI mode (`mergeone pr`, PR and sha from `GITHUB_EVENT_PATH`), never from the MCP tools. No retries; failures go to `actions.errors[]` in the gatelog entry and the response and never change the verdict.
- With actions enabled the status and `mergeone:*` labels replace the existing check-run and `gate:*` / `route:*` labels; with actions off the gateway writes exactly what it wrote before. `/decide` and `mergeone pr` responses gain an `actions` object (`skipped` when disabled); the load generator sends `"actions": false`.
- GitHub permissions: statuses:write, pull_requests:write, issues:write. Tests: fake GitHub over httptest (pass/hold/block, label exclusivity, comment idempotency, reviewers on hold+human only, disabled = no calls, API error keeps the verdict, worker path, MCP path never acts).

## 2026-10-19 — gateway v0.2 — mergeone init (tooling; no protocol change)

- `mergeone init` sets a repository up in one command: prints the wordmark, a checklist of what it found (git repository, `origin` as owner/name from ssh or https URLs, default branch from `origin/HEAD` with `main` as fallback, existing `.mergeone.yaml`, `.github/workflows/mergeone.yml`, `CLAUDE.md`, and which of `TYPESAFE_API_KEY` / `PERPLEXITY_API_KEY` / `ANTHROPIC_API_KEY` / `GITHUB_TOKEN` are set, never their values), writes `.mergeone.yaml`, and ends with numbered next steps that name a missing key by its env var.
- The policy comes from a template embedded in the binary, derived from `mergeone/gate/policy.yaml`: `model:` from `--model` (default `jev`, validated against `prompts/models.yaml`, with a built-in copy of the model names when the file cannot be found), `always_human_paths` as commented examples instead of the Kubernetes paths, `memory.enabled: false`, the `actions:` block present with `enabled: false`, comments on every rule. `--model local` adds a commented `provider:` example for `http://127.0.0.1:8080/v1/systemone`.
- Flags: `--model`, `--ci` (writes `.github/workflows/mergeone.yml`: install.sh, `mergeone pr` on pull_request with `GITHUB_TOKEN` and the model key from secrets; hold warns, block and error fail; the `statuses` / `pull-requests` / `issues: write` permissions are listed, commented, for when actions are enabled), `--mcp` (prints `claude mcp add …` and the CLAUDE.md snippet), `--write` (appends the snippet to CLAUDE.md once, marker `<!-- mergeone:init -->`), `--all` (= `--ci --mcp --write`), `--force`, `--dir`, `--quiet`. Exit 0 ok, 1 refused (an existing file without `--force`; nothing is written), 2 bad flag or model.
- `mergeone` with no arguments and `mergeone --help` print the same wordmark before the usage line; colour only on a terminal, 24-bit when `COLORTERM` says so, 256 colours otherwise, none with `NO_COLOR`. `mergeone version` is unchanged.
- Package `gate/internal/initcmd`, tests: template accepted by `engine.LoadPolicy` for every registry model, built-in model list equals the registry, refusal without `--force`, `--force` overwrites, remote URL parsing, CLAUDE.md append idempotent, plain banner under `NO_COLOR`, key values never printed, workflow is valid YAML.

## 2026-10-19 — gateway v0.2 — interactive session (tooling; no protocol change)

- `mergeone` with no arguments on a terminal (stdin and stdout both TTYs) prints the wordmark and opens a session: prompt `mergeone ›`, a one-line hint (plus "no .mergeone.yaml here yet — run init" when there is none), and the same commands with the same flags — `init`, `pr`, `decide`, `replay`, `models`, `index`, `serve`, `mcp`, `loadtest`, `version` — plus `help`, `status` (init's "Detected" checklist, key values never printed), `cd <dir>`, `clear`. `quit` / `exit` / `q`, Ctrl-D, or Ctrl-C at the prompt leave. Plain `bufio` line reading, no new dependency.
- Not a terminal, or `mergeone --no-session`: unchanged (wordmark, usage on stderr, exit 2).
- Every subcommand handler now returns its exit code instead of calling `os.Exit`; a session prints a non-zero code as `↳ exit N`, and for `pr` / `decide` as `↳ exit 1 (hold)` / `↳ exit 2 (block)`. One-shot exit codes are unchanged, except that a bad flag to `pr` or `decide` now exits 3 (error) instead of 2, which meant "block".
- `serve`, `mcp` and `loadtest` run in the foreground inside a session; Ctrl-C stops them and returns to the prompt (`loadtest` prints its report for the requests issued, with `"interrupted": true`; `mcp` reads the session's stdin until Ctrl-C or Ctrl-D). Ctrl-C during any other command still ends mergeone, as one-shot. New: `mcp.ServeIO` (caller-owned context and streams), `server.LoadtestContext`; one-shot `mcp` and `loadtest` behave as before.
- `initcmd.Status` / `initcmd.WriteDetected` (the checklist, factored out of `init`), `initcmd.Brand` / `initcmd.Dim`. Tests: a scripted session (`help`, `status`, `version`, `quit`; nothing after `quit` runs), `pr --mock` reports `↳ exit 1 (hold)` and the session continues, Ctrl-D and unknown commands, `cd` moves `status`, and the real binary without a TTY still exits 2 with the usage line.
