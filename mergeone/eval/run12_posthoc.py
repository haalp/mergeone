"""Post-hoc reading of run 12's control answers. Not pre-registered: nothing here is a verdict, and nothing here may
be quoted in place of one. It exists to shape run 13's question (PROTOCOL.md R13, draft).

Run 12's same-day control scores a mean v4 AUC of 0.598 on holdout-2 and 0.712 on run 3's 705. Two readings that need
no model call:
  pooled vs within-repository  an AUC over all PRs mixes two things: ranking PRs inside a repository, and ranking
                               repositories (one with many positives lifts every score that is high there). The
                               within-repository AUC counts only pairs (positive, negative) from the same repository.
  the model vs the size of the change  the same two AUCs for log(1 + churn) and for the number of files, which cost nothing.

    python -m mergeone.eval.run12_posthoc          # writes results/run12/posthoc.md (needs the row files on disk)
"""
from __future__ import annotations

import json
import math
from collections import defaultdict
from pathlib import Path

from ..models.base import DECISIONS_V4

RUN = Path("results/run12")
SETS = {
    "holdout-2": (RUN / "full" / "predictions_pplx-flash_holdout2_all.jsonl", Path("data/run12/h1_full.jsonl")),
    "the 705": (RUN / "full" / "predictions_pplx-flash_test_all.jsonl", Path("data/run12/h1_705_full.jsonl")),
}
LABEL = "iterated"


def _u(pos: list[float], neg: list[float]) -> float:
    """Number of (positive, negative) pairs ranked correctly, ties counting one half."""
    order = sorted([(v, 1) for v in pos] + [(v, 0) for v in neg])
    u, seen_neg, i = 0.0, 0, 0
    while i < len(order):
        j = i
        while j < len(order) and order[j][0] == order[i][0]:
            j += 1
        p = sum(k for _, k in order[i:j])
        n = (j - i) - p
        u += p * (seen_neg + n / 2)
        seen_neg += n
        i = j
    return u


def aucs(rows: list[tuple[str, bool, float]]) -> dict:
    """rows: (repo, label, score). Pooled AUC, and the AUC over same-repository pairs only."""
    pos = [s for _, y, s in rows if y]
    neg = [s for _, y, s in rows if not y]
    by = defaultdict(lambda: ([], []))
    for r, y, s in rows:
        by[r][0 if y else 1].append(s)
    wu = sum(_u(p, n) for p, n in by.values() if p and n)
    wpairs = sum(len(p) * len(n) for p, n in by.values())
    return {"pooled": _u(pos, neg) / (len(pos) * len(neg)) if pos and neg else None,
            "within": wu / wpairs if wpairs else None, "pairs": len(pos) * len(neg), "within_pairs": wpairs}


def read(pred: Path, rows_file: Path) -> dict:
    feats = {}
    for line in rows_file.open():
        r = json.loads(line)
        feats[str(r["pr_number"])] = r.get("features") or {}
    rows, cost = [], 0.0
    for line in pred.open():
        r = json.loads(line)
        d = r.get("decision") or {}
        probs = d.get("probs") or {}
        if not probs or any(isinstance(v, float) and math.isnan(v) for v in probs.values()):
            continue
        cost += float(d.get("cost_usd") or 0)
        f = feats.get(str(r["pr_number"]), {})
        rows.append({"repo": r["labels"].get("repo", ""), "y": bool(r["labels"].get(LABEL)), "probs": probs,
                     "churn": math.log1p(float(f.get("churn") or 0)), "n_files": float(f.get("n_files") or 0)})
    repos = defaultdict(lambda: [0, 0])
    for r in rows:
        repos[r["repo"]][0 if r["y"] else 1] += 1
    out = {"n": len(rows), "positives": sum(r["y"] for r in rows), "repos": len(repos),
           "repos_with_positive": sum(1 for p, _ in repos.values() if p), "cost_usd": cost,
           "largest_positive_repo": max(((p, k) for k, (p, _) in repos.items()), default=(0, ""))}
    score = {q: aucs([(r["repo"], r["y"], r["probs"][q]) for r in rows]) for q in DECISIONS_V4}
    for name, key in (("log(1 + churn)", "churn"), ("number of files", "n_files")):
        score[name] = aucs([(r["repo"], r["y"], r[key]) for r in rows])
    out["scores"] = score
    out["mean"] = {k: sum(score[q][k] for q in DECISIONS_V4) / len(DECISIONS_V4) for k in ("pooled", "within")}
    return out


def _f(v) -> str:
    return "—" if v is None else f"{v:.3f}"


def main() -> None:
    lines = ["# Run 12 — post-hoc reading of the control (not pre-registered)", "",
             "Built by `python -m mergeone.eval.run12_posthoc` from the control's answers in `results/run12/full/` and the row files.",
             "Nothing on this page is a verdict or a tested claim. It was computed after the run's result was known, to shape run 13's",
             "question. Label: `iterated`. Pooled = every (positive, negative) pair; within = only pairs from the same repository.", ""]
    void = RUN / "attempt-2026-12-03" / "full" / "predictions_pplx-flash_holdout2_all.jsonl"
    spend = 0.0
    for name, (pred, rows_file) in SETS.items():
        s = read(pred, rows_file)
        spend += s["cost_usd"]
        p, k = s["largest_positive_repo"]
        any_pair = next(iter(s["scores"].values()))
        lines += [f"## {name}", "",
                  f"{s['n']} PRs, {s['positives']} positives, {s['repos']} repositories, {s['repos_with_positive']} with at least one positive "
                  f"(the largest holds {p}: `{k}`). {any_pair['pairs']:,} pairs pooled, {any_pair['within_pairs']:,} within a repository.", "",
                  "| score | pooled AUC | within-repository AUC |", "|---|---|---|"]
        for q, a in s["scores"].items():
            lines.append(f"| `{q}` | {_f(a['pooled'])} | {_f(a['within'])} |" if q in DECISIONS_V4 else f"| {q} (no model) | {_f(a['pooled'])} | {_f(a['within'])} |")
        lines += [f"| **mean of the eight questions** | {_f(s['mean']['pooled'])} | {_f(s['mean']['within'])} |", ""]
    for d in ("focused",):
        for pred, rows_file in ((RUN / d / SETS["holdout-2"][0].name, SETS["holdout-2"][1]), (RUN / d / SETS["the 705"][0].name, SETS["the 705"][1])):
            spend += read(pred, rows_file)["cost_usd"]
    void_cost = sum(float((json.loads(l).get("decision") or {}).get("cost_usd") or 0) for l in void.open()) if void.exists() else 0.0
    lines += ["## Spend, as recorded by the client", "",
              f"Second attempt (four files): ${spend:.4f}. Void attempt of 2026-12-03: ${void_cost:.4f}.", ""]
    (RUN / "posthoc.md").write_text("\n".join(lines), encoding="utf-8")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
