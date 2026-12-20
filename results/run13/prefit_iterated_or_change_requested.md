# Run 13 — fit and power on holdout-2 (before any holdout-3 PR; no model call)

Built by `python -m mergeone.eval.run13_fit`. These numbers are in-sample for the choice of inputs (they were
chosen after reading run 12's post-hoc table) and are not evidence for R13-H1; they set its power and freeze its
coefficients. Leave-one-repository-out (LORO): each repository with a positive is scored by a model fitted on the
other 42.

2750 PRs, 130 `iterated_or_change_requested` positives, 43 repositories (21 with a positive).

| score | L2 C (LORO) | within-repository AUC, LORO |
|---|---|---|
| size | 0.01 | 0.697 |
| size + questions | 0.01 | 0.677 |
| **difference** | | **-0.020** [-0.067, +0.036] (two-stage, 1000 draws) |

## Power

Two-stage SE of the difference at 130 positives: 0.0256. Smallest true difference the primary would detect 80 % of
the time, scaling the SE by √(130/N):

| positives N₃ | detectable difference |
|---|---|
| 80 | 0.091 |
| 100 | 0.082 |
| 120 | 0.075 |
| 150 | 0.067 |
| 200 | 0.058 |
| 300 | 0.047 |

Coefficients (centred inputs) are in `data/run13/fit_iterated_or_change_requested.json`.
