# Run 12 — post-hoc reading of the control (not pre-registered)

Built by `python -m mergeone.eval.run12_posthoc` from the control's answers in `results/run12/full/` and the row files.
Nothing on this page is a verdict or a tested claim. It was computed after the run's result was known, to shape run 13's
question. Label: `iterated`. Pooled = every (positive, negative) pair; within = only pairs from the same repository.

## holdout-2

2750 PRs, 76 positives, 43 repositories, 13 with at least one positive (the largest holds 36: `scylladb/scylladb`). 203,224 pairs pooled, 9,180 within a repository.

| score | pooled AUC | within-repository AUC |
|---|---|---|
| `is_logic_change` | 0.568 | 0.550 |
| `weakens_tests` | 0.638 | 0.645 |
| `touches_concurrency` | 0.624 | 0.569 |
| `needs_human_review` | 0.598 | 0.583 |
| `exceeds_scope` | 0.649 | 0.657 |
| `breaking_change` | 0.604 | 0.614 |
| `tests_cover_change` | 0.503 | 0.511 |
| `hard_to_revert` | 0.603 | 0.646 |
| log(1 + churn) (no model) | 0.618 | 0.685 |
| number of files (no model) | 0.643 | 0.701 |
| **mean of the eight questions** | 0.598 | 0.597 |

## the 705

698 PRs, 58 positives, 8 repositories, 3 with at least one positive (the largest holds 44: `compdemocracy/polis`). 37,120 pairs pooled, 4,596 within a repository.

| score | pooled AUC | within-repository AUC |
|---|---|---|
| `is_logic_change` | 0.609 | 0.542 |
| `weakens_tests` | 0.747 | 0.661 |
| `touches_concurrency` | 0.687 | 0.550 |
| `needs_human_review` | 0.760 | 0.597 |
| `exceeds_scope` | 0.752 | 0.644 |
| `breaking_change` | 0.719 | 0.583 |
| `tests_cover_change` | 0.632 | 0.606 |
| `hard_to_revert` | 0.789 | 0.671 |
| log(1 + churn) (no model) | 0.780 | 0.597 |
| number of files (no model) | 0.727 | 0.539 |
| **mean of the eight questions** | 0.712 | 0.607 |

## Spend, as recorded by the client

Second attempt (four files): $0.1555. Void attempt of 2026-12-03: $0.0597.
