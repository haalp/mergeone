#!/usr/bin/env bash
# R12-H1 — the focused rendering against its same-day full-state control, hosted pplx-flash, holdout-2.
# Run from the lab machine (data/run12/h1_full.jsonl and h1_focused.jsonl on disk; PERPLEXITY_API_KEY in .env).
#   scripts/run12_hosted.sh            # refuses until the protocol is frozen (tag r12-frozen must exist)
#   scripts/run12_hosted.sh report     # tables only
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; [ -f .env ] && source .env; set +a
# the Python package (gatebench), not the Go binary of the same name: prefer the repo's venv
PY=${PY:-$([ -x .venv/bin/python3 ] && echo .venv/bin/python3 || echo python3)}
predict() { "$PY" -m mergeone.cli predict "$@"; }
if [ "${1:-}" = "report" ]; then "$PY" -m mergeone.eval.run12_report; exit 0; fi
git rev-parse -q --verify refs/tags/r12-frozen >/dev/null || { echo "refusing: tag r12-frozen does not exist (PROTOCOL.md R12 not frozen)"; exit 2; }
for f in data/run12/h1_full.jsonl data/run12/h1_focused.jsonl data/run12/h1_renderings.json data/run12/h1_705_full.jsonl data/run12/h1_705_focused.jsonl; do
  [ -f "$f" ] || { echo "$f missing (python -m mergeone.data.prepare_holdout2 renderings)"; exit 2; }
done
[ "$(wc -l < data/run12/h1_full.jsonl)" = "$(wc -l < data/run12/h1_focused.jsonl)" ] || { echo "the two renderings do not hold the same number of PRs"; exit 2; }
[ "$(wc -l < data/run12/h1_705_full.jsonl)" = "$(wc -l < data/run12/h1_705_focused.jsonl)" ] || { echo "the two 705 renderings do not hold the same number of PRs"; exit 2; }
: "${PERPLEXITY_API_KEY:?PERPLEXITY_API_KEY not set}"
# added 2026-12-05 after the attempt of 2026-12-03 lost its network mid-run (CHANGELOG): stop instead of writing a
# file of connection errors, and never start the treatment after a control that did not reach the model
reachable() { curl -s -o /dev/null --max-time 15 https://api.perplexity.ai/ || { echo "refusing: api.perplexity.ai is not reachable"; exit 3; }; }
answered() {  # answered <predictions file>: exit 3 when 5 % or more of its rows carry no answer
  "$PY" - "$1" <<'PYEOF' || exit 3
import json, math, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
bad = sum(1 for r in rows if not isinstance(r.get("decision"), dict) or not r["decision"].get("probs")
          or any(isinstance(v, float) and math.isnan(v) for v in r["decision"]["probs"].values()))
print(f"{sys.argv[1]}: {len(rows) - bad} answered, {bad} not")
sys.exit(1 if rows and bad / len(rows) >= 0.05 or not rows else 0)
PYEOF
}
[ -e results/run12/full ] || [ -e results/run12/focused ] && { echo "refusing: results/run12/full or focused already exists; this run is made once"; exit 2; }
reachable
mkdir -p results/run12/full results/run12/focused
# control first (full state), then the treatment, the same UTC day; one run directory per rendering so neither file can overwrite the other
date -u +"%Y-%m-%dT%H:%M:%SZ control start" | tee -a results/run12/run.log
predict --model pplx-flash --qset v4 --split holdout2 --dataset data/run12/h1_full.jsonl --run run12/full --concurrency "${CONC:-4}"
answered results/run12/full/predictions_pplx-flash_holdout2_all.jsonl; reachable
date -u +"%Y-%m-%dT%H:%M:%SZ focused start" | tee -a results/run12/run.log
predict --model pplx-flash --qset v4 --split holdout2 --dataset data/run12/h1_focused.jsonl --run run12/focused --concurrency "${CONC:-4}"
answered results/run12/focused/predictions_pplx-flash_holdout2_all.jsonl; reachable
# the 705 beside (R12.0a: continuity, never the verdict): the same two renderings on run 3's test PRs, the same day
date -u +"%Y-%m-%dT%H:%M:%SZ 705 control start" | tee -a results/run12/run.log
predict --model pplx-flash --qset v4 --split test --dataset data/run12/h1_705_full.jsonl --run run12/full --concurrency "${CONC:-4}"
answered results/run12/full/predictions_pplx-flash_test_all.jsonl; reachable
date -u +"%Y-%m-%dT%H:%M:%SZ 705 focused start" | tee -a results/run12/run.log
predict --model pplx-flash --qset v4 --split test --dataset data/run12/h1_705_focused.jsonl --run run12/focused --concurrency "${CONC:-4}"
answered results/run12/focused/predictions_pplx-flash_test_all.jsonl
date -u +"%Y-%m-%dT%H:%M:%SZ done" | tee -a results/run12/run.log
"$PY" -m mergeone.eval.run12_report
