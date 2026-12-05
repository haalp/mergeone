# Run 12 — where the diff budget goes

Complete for R12-H1 (2026-12-05, hosted rows 20:22–20:32Z from the laptop). **Primary passes, secondary fails:**
`focused` may be offered as a selectable rendering; it does not become the default. Protocol: PROTOCOL.md R12.2
(frozen 2026-12-03, `r12-frozen`). Tables: [`tables.md`](tables.md); numbers: [`metrics.json`](metrics.json); every
number here is rebuilt by `python -m mergeone.eval.run12_report`. R12-H2 was not frozen and not run.

| | hypothesis | bar | result |
|---|---|---|---|
| R12-H1 primary | spending the 4,000-character diff budget on tests, then source, then configuration is no worse than the diff's own order | lower end of the paired 95 % CI of the eight-question mean v4 AUC Δ ≥ −0.0157 | ✅ Δ **+0.004** [−0.004, 0.011] |
| R12-H1 secondary | it reads `tests_cover_change` better | lower end of the paired 95 % CI of Δ > 0 | ❌ Δ **+0.035** [−0.001, 0.075] |

## The set and the run

Holdout-2 as collected on 2026-11-28: 2,750 PRs created after 2026-10-16 with a diff, 76 `iterated` positives, all in
the 36 repositories no earlier run has seen (2,321 PRs); run 3's 7 test repositories add 429 PRs and no positive. Both
renderings were answered for all 2,750, with 0 errors, the same UTC day, control first. The two renderings give
different text for 1,699 of the 2,750 PRs (54 of the 76 positives). Median input tokens per PR: 2,307 control, 2,334
focused (×1.012; same budget). R12.0c: the control's median is ×1.04 of run 11's 2,209; no flag.

This is the second attempt. The first, on 2026-12-03, lost its network ten minutes in: 2,625 control answers and no
treatment answer. It is kept as written in [`attempt-2026-12-03/`](attempt-2026-12-03/) and is not part of the
verdict; the rule for the second attempt was committed before it ran (CHANGELOG, 2026-12-05).

## R12-H1 — the mean holds; the question the order was meant to help does not clear zero

Mean of the eight v4 AUCs: **0.602 focused vs 0.598 control**, Δ +0.004, paired CI [−0.004, 0.011]. The lower end,
−0.004, is above −0.0157: the primary passes. No question moves by more than 0.014 except the secondary:
`tests_cover_change` **0.538 vs 0.503**, Δ +0.035, paired CI [−0.001, 0.075]. The bar was the interval's lower end
above zero, and it is −0.001: the secondary fails. The frozen text said beforehand that this bar could not detect an
effect below about 0.05. `weakens_tests` is the largest move down, −0.014 [−0.043, 0.013].

Shipping, by R12.2: `focused` may be offered as a selectable rendering. The default stays the diff's own order.

## Beside: the same two renderings on the 705 (no bar, no verdict)

698 of run 3's 705 test PRs with a diff, 58 positives, the same day: mean **0.708 focused vs 0.712 control**, Δ −0.003
[−0.011, 0.005]. Four questions have an interval that excludes zero: upward `is_logic_change` +0.023 [0.005, 0.042]
and `breaking_change` +0.028 [0.001, 0.056]; downward `touches_concurrency` −0.033 [−0.066, −0.003] and
`tests_cover_change` −0.029 [−0.055, −0.003].

## Post-hoc (not pre-registered; beside the verdict, not in its place)

- `tests_cover_change` moves in opposite directions on the two sets: +0.035 on holdout-2, −0.029 on the 705, the
  second with an interval that excludes zero. Read together they give no reason to expect the secondary to pass on a
  larger set, and none to make `focused` the default.
- The same control on the same day scores a mean AUC of 0.598 on holdout-2 and 0.712 on the 705. `tests_cover_change`
  is at 0.503 on holdout-2, which is chance. The sets differ in repositories, in period and in how positives arise
  (holdout-2's 76 are all in new repositories), and this run was not designed to say which difference matters. It
  does say that the 705's levels should not be quoted as what the gate does on PRs it has not seen; a later run has
  to ask that question with a bar.
- [`posthoc.md`](posthoc.md) (`python -m mergeone.eval.run12_posthoc`) splits that difference. Counting only pairs of
  PRs from the same repository, the control's mean AUC is 0.597 on holdout-2 and 0.607 on the 705: the two sets
  agree, and the 705's pooled 0.712 is mostly a ranking of repositories (44 of its 58 positives are in one). On
  holdout-2, within a repository, the number of files alone scores 0.701 and log churn 0.685; the best of the eight
  questions scores 0.657. None of this was a hypothesis. It is the question run 13 is drafted to ask with a bar.

## Spend

As recorded by the client per answer (`decision.cost_usd`): $0.156 for the second attempt (6,896 requests) and $0.060 for
the void attempt of 2026-12-03 (2,625 answers), $0.215 in all. The frozen text estimated $0.13 from run 11's price.
