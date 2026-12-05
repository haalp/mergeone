# Run 12 — tables

Built 2026-12-05T20:32:25+00:00 by `python -m mergeone.eval.run12_report`; every number from `results/run12/` and `data/run12/`.

| | bar | verdict |
|---|---|---|
| R12-H1 | focused − same-day full control on holdout-2: lower end of the paired 95 % CI of the mean v4 AUC Δ ≥ −0.0157 | pass |

## R12-H1 — focused rendering vs same-day full-state control (pplx-flash, holdout-2, v4)

2750 PRs answered by both (76 `iterated` positives); control 2750, focused 2750.
by origin: new 2321 PRs, 76 positives; run3_test 429 PRs, 0 positives
renderings: 2750 PRs, the two states differ for 1699 (54 of 76 positives); left out {'no_diff': 17}.

| question | control AUC | focused AUC | Δ | paired 95 % CI |
|---|---|---|---|---|
| `is_logic_change` | 0.568 | 0.577 | +0.009 | [-0.011, 0.027] |
| `weakens_tests` | 0.638 | 0.624 | -0.014 | [-0.043, 0.013] |
| `touches_concurrency` | 0.624 | 0.617 | -0.007 | [-0.031, 0.015] |
| `needs_human_review` | 0.598 | 0.598 | -0.000 | [-0.015, 0.015] |
| `exceeds_scope` | 0.649 | 0.653 | +0.004 | [-0.016, 0.025] |
| `breaking_change` | 0.604 | 0.606 | +0.002 | [-0.023, 0.026] |
| `tests_cover_change` (secondary) | 0.503 | 0.538 | +0.035 | [-0.001, 0.075] |
| `hard_to_revert` | 0.603 | 0.601 | -0.001 | [-0.023, 0.017] |
| **mean (8)** | 0.598 | 0.602 | +0.004 | [-0.004, 0.011] |

input tokens per PR (median, same PRs): control 2307, focused 2334, ratio 1.012 (reported; same budget, no clause)
R12.0c: control median vs run 11's control (2209): ×1.04

primary: lower end of the mean's CI -0.004 against −m₁ = -0.016 → pass
secondary: lower end of `tests_cover_change`'s CI -0.001 against 0 → fail
ships: selectable

## Beside: the same two renderings on the 705 (run 3's test PRs) — continuity, no bar, no verdict

698 PRs answered by both (58 positives); the two states differ for 392 of 698; left out {'no_diff': 7}.

| question | control AUC | focused AUC | Δ | paired 95 % CI |
|---|---|---|---|---|
| `is_logic_change` | 0.609 | 0.632 | +0.023 | [0.005, 0.042] |
| `weakens_tests` | 0.747 | 0.746 | -0.001 | [-0.032, 0.028] |
| `touches_concurrency` | 0.687 | 0.654 | -0.033 | [-0.066, -0.003] |
| `needs_human_review` | 0.760 | 0.757 | -0.003 | [-0.025, 0.018] |
| `exceeds_scope` | 0.752 | 0.757 | +0.005 | [-0.013, 0.025] |
| `breaking_change` | 0.719 | 0.747 | +0.028 | [0.001, 0.056] |
| `tests_cover_change` | 0.632 | 0.602 | -0.029 | [-0.055, -0.003] |
| `hard_to_revert` | 0.789 | 0.772 | -0.017 | [-0.040, 0.007] |
| **mean (8)** | 0.712 | 0.708 | -0.003 | [-0.011, 0.005] |
