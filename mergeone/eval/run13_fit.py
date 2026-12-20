"""Run 13 (PROTOCOL.md R13, draft): fit the two scores on holdout-2 and state the power, before any holdout-3 PR is
scored. No model call: the eight answers are run 12's same-day control (`results/run12/full/`), already published.

  size              logistic regression of `iterated` on log(1 + churn) and log(1 + number of files)
  size + questions  the same with the logits of the eight v4 probabilities added

Every input is centred within its repository (repository fixed effects removed), so a score can only rank PRs
inside one repository, which is what the measure (R13.0a, within-repository AUC) counts. L2 strength is chosen by
leave-one-repository-out (LORO) on holdout-2. The LORO out-of-fold scores give the difference the frozen text's
power statement is computed from; the final coefficients are fitted on all of holdout-2 and written for the freeze.

    python -m mergeone.eval.run13_fit     # writes data/run13/fit.json and results/run13/prefit.md
"""
from __future__ import annotations

import json
import math
from collections import defaultdict
from pathlib import Path

import numpy as np
from sklearn.linear_model import LogisticRegression

from ..models.base import DECISIONS_V4

PRED = Path("results/run12/full/predictions_pplx-flash_holdout2_all.jsonl")
ROWS = Path("data/run12/h1_full.jsonl")
OUT_FIT = Path("data/run13/fit.json")
OUT_MD = Path("results/run13/prefit.md")
LABEL = "iterated"
LABELS = {"iterated": ("iterated",), "iterated_or_change_requested": ("iterated", "change_requested")}  # R13.3 option (d)
CS = [0.01, 0.03, 0.1, 0.3, 1.0, 3.0]
SIZE = ["log1p_churn", "log1p_files"]
QUESTIONS = [f"logit_{q}" for q in DECISIONS_V4]
BOOT = 1000
Z = 1.959964 + 0.841621          # two-sided 95 % and 80 % power


def load(pred: Path = PRED, rows: Path = ROWS, label: str = LABEL):
    feats = {str(json.loads(l)["pr_number"]): json.loads(l).get("features") or {} for l in rows.open()}
    repos, y, X = [], [], []
    for line in pred.open():
        r = json.loads(line)
        probs = (r.get("decision") or {}).get("probs") or {}
        if len(probs) < len(DECISIONS_V4) or any(isinstance(v, float) and math.isnan(v) for v in probs.values()):
            continue
        f = feats.get(str(r["pr_number"]), {})
        row = [math.log1p(float(f.get("churn") or 0)), math.log1p(float(f.get("n_files") or 0))]
        for q in DECISIONS_V4:
            p = min(max(float(probs[q]), 1e-4), 1 - 1e-4)
            row.append(math.log(p / (1 - p)))
        repos.append(r["labels"].get("repo", "")); y.append(any(bool(r["labels"].get(k)) for k in LABELS[label])); X.append(row)
    return np.array(repos), np.array(y), np.array(X, dtype=float)


def centre(repos: np.ndarray, X: np.ndarray) -> np.ndarray:
    out = X.copy()
    for r in np.unique(repos):
        m = repos == r
        out[m] -= X[m].mean(axis=0)
    return out


def _u(pos: np.ndarray, neg: np.ndarray) -> float:
    if not len(pos) or not len(neg):
        return 0.0
    allv = np.concatenate([pos, neg])
    order = allv.argsort(kind="mergesort")
    ranks = np.empty(len(allv))
    sv = allv[order]
    i = 0
    while i < len(sv):                      # average ranks for ties
        j = i
        while j + 1 < len(sv) and sv[j + 1] == sv[i]:
            j += 1
        ranks[order[i:j + 1]] = (i + j) / 2 + 1
        i = j + 1
    return float(ranks[:len(pos)].sum() - len(pos) * (len(pos) + 1) / 2)


def within_auc(repos, y, s) -> float:
    u = pairs = 0.0
    for r in np.unique(repos):
        m = repos == r
        p, n = s[m & y], s[m & ~y]
        u += _u(p, n); pairs += len(p) * len(n)
    return u / pairs if pairs else float("nan")


def loro_scores(repos, y, Xc, cols, C) -> np.ndarray:
    """Out-of-fold scores: each repository with a positive is scored by a model fitted on all other repositories."""
    s = np.zeros(len(y))
    for r in np.unique(repos[y]):
        tr, te = repos != r, repos == r
        m = LogisticRegression(C=C, max_iter=2000).fit(Xc[tr][:, cols], y[tr])
        s[te] = m.decision_function(Xc[te][:, cols])
    return s


def two_stage(repos, y, a, b, n=BOOT, seed=0) -> np.ndarray:
    """Bootstrap of within-AUC(a) − within-AUC(b): repositories with replacement, then PRs within each."""
    rng = np.random.default_rng(seed)
    groups = [np.flatnonzero(repos == r) for r in np.unique(repos) if y[repos == r].any() and (~y[repos == r]).any()]
    out = np.empty(n)
    for k in range(n):
        ua = ub = pairs = 0.0
        for g in rng.choice(len(groups), size=len(groups), replace=True):
            idx = rng.choice(groups[g], size=len(groups[g]), replace=True)
            yy = y[idx]
            p, q = yy.sum(), (~yy).sum()
            if not p or not q:
                continue
            ua += _u(a[idx][yy], a[idx][~yy]); ub += _u(b[idx][yy], b[idx][~yy]); pairs += p * q
        out[k] = (ua - ub) / pairs if pairs else 0.0
    return out


def main(label: str = LABEL) -> None:
    out_fit = OUT_FIT if label == LABEL else OUT_FIT.with_name(f"fit_{label}.json")
    out_md = OUT_MD if label == LABEL else OUT_MD.with_name(f"prefit_{label}.md")
    repos, y, X = load(label=label)
    Xc = centre(repos, X)
    size_cols = [0, 1]
    full_cols = list(range(X.shape[1]))
    pick = {}
    for name, cols in (("size", size_cols), ("size_questions", full_cols)):
        best = max(CS, key=lambda C: within_auc(repos, y, loro_scores(repos, y, Xc, cols, C)))
        pick[name] = best
    s_size = loro_scores(repos, y, Xc, size_cols, pick["size"])
    s_full = loro_scores(repos, y, Xc, full_cols, pick["size_questions"])
    a_size, a_full = within_auc(repos, y, s_size), within_auc(repos, y, s_full)
    d = two_stage(repos, y, s_full, s_size)
    se = float(d.std(ddof=1))
    pos = int(y.sum())
    power = {n: Z * se * math.sqrt(pos / n) for n in (80, 100, 120, 150, 200, 300)}
    fits = {}
    for name, cols in (("size", size_cols), ("size_questions", full_cols)):
        m = LogisticRegression(C=pick[name], max_iter=2000).fit(Xc[:, cols], y)
        fits[name] = {"inputs": [(SIZE + QUESTIONS)[c] for c in cols], "C": pick[name],
                      "coef": [round(float(c), 6) for c in m.coef_[0]], "intercept": round(float(m.intercept_[0]), 6)}
    doc = {"protocol": "PROTOCOL.md R13 (draft); fitted on holdout-2, run 12's control answers; no model call",
           "label": label, "n": int(len(y)), "positives": pos, "repositories": int(len(np.unique(repos))),
           "repositories_with_positive": int(len(np.unique(repos[y]))),
           "centring": "every input minus its repository's mean on the data it is scored on",
           "fits": fits,
           "loro": {"within_auc_size": a_size, "within_auc_size_questions": a_full, "difference": a_full - a_size,
                    "two_stage_ci95": [float(np.quantile(d, 0.025)), float(np.quantile(d, 0.975))], "two_stage_se": se, "boot": BOOT},
           "power": {"rule": f"smallest true difference detected 80 % of the time, two-sided 95 %, SE scaled by sqrt({pos}/N)",
                     "mde_by_positives": {str(k): round(v, 4) for k, v in power.items()}}}
    out_fit.parent.mkdir(parents=True, exist_ok=True); out_md.parent.mkdir(parents=True, exist_ok=True)
    out_fit.write_text(json.dumps(doc, indent=2) + "\n")
    lo, hi = doc["loro"]["two_stage_ci95"]
    md = ["# Run 13 — fit and power on holdout-2 (before any holdout-3 PR; no model call)", "",
          "Built by `python -m mergeone.eval.run13_fit`. These numbers are in-sample for the choice of inputs (they were",
          "chosen after reading run 12's post-hoc table) and are not evidence for R13-H1; they set its power and freeze its",
          "coefficients. Leave-one-repository-out (LORO): each repository with a positive is scored by a model fitted on the",
          "other 42.", "",
          f"{doc['n']} PRs, {pos} `{label}` positives, {doc['repositories']} repositories ({doc['repositories_with_positive']} with a positive).", "",
          "| score | L2 C (LORO) | within-repository AUC, LORO |", "|---|---|---|",
          f"| size | {pick['size']} | {a_size:.3f} |", f"| size + questions | {pick['size_questions']} | {a_full:.3f} |",
          f"| **difference** | | **{a_full - a_size:+.3f}** [{lo:+.3f}, {hi:+.3f}] (two-stage, {BOOT} draws) |", "",
          "## Power", "",
          f"Two-stage SE of the difference at {pos} positives: {se:.4f}. Smallest true difference the primary would detect 80 % of",
          f"the time, scaling the SE by √({pos}/N):", "", "| positives N₃ | detectable difference |", "|---|---|"]
    md += [f"| {k} | {v:.3f} |" for k, v in power.items()]
    md += ["", "Coefficients (centred inputs) are in `data/run13/fit.json`."]
    out_md.write_text("\n".join(md) + "\n")
    print("\n".join(md))


if __name__ == "__main__":
    import sys
    main(sys.argv[1] if len(sys.argv) > 1 else LABEL)
