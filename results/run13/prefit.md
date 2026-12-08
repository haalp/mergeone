# Run 13 — fit and power on holdout-2 (before any holdout-3 PR; no model call)

Built by `python -m mergeone.eval.run13_fit`. These numbers are in-sample for the choice of inputs (they were
chosen after reading run 12's post-hoc table) and are not evidence for R13-H1; they set its power and freeze its
coefficients. Leave-one-repository-out (LORO): each repository with a positive is scored by a model fitted on the
other 42.

2750 PRs, 76 `iterated` positives, 43 repositories (13 with a positive).

| score | L2 C (LORO) | within-repository AUC, LORO |
|---|---|---|
| size | 0.3 | 0.702 |
| size + questions | 0.03 | 0.675 |
| **difference** | | **-0.027** [-0.063, +0.013] (two-stage, 1000 draws) |

## Power

Two-stage SE of the difference at 76 positives: 0.0199. Smallest true difference the primary would detect 80 % of
the time, scaling the SE by √(76/N):

| positives N₃ | detectable difference |
|---|---|
| 80 | 0.054 |
| 100 | 0.049 |
| 120 | 0.044 |
| 150 | 0.040 |
| 200 | 0.034 |
| 300 | 0.028 |

Coefficients (centred inputs) are in `data/run13/fit.json`.
