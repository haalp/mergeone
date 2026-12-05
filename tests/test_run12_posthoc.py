from mergeone.eval.run12_posthoc import _u, aucs


def test_pairs_and_ties():
    assert _u([0.9, 0.5], [0.1, 0.5]) == 3.5          # 0.9 beats both, 0.5 beats 0.1 and ties 0.5


def test_within_repository_auc_ignores_between_repository_ranking():
    # every score in repo a is above every score in repo b, and a holds all positives but one: pooled is above a half,
    # inside each repository the ranking is below chance
    rows = [("a", True, 0.80), ("a", True, 0.80), ("a", False, 0.80), ("a", False, 0.90),
            ("b", True, 0.10), ("b", False, 0.10), ("b", False, 0.20), ("b", False, 0.20), ("b", False, 0.20)]
    a = aucs(rows)
    assert a["pairs"] == 18 and a["within_pairs"] == 2 * 2 + 1 * 4
    assert abs(a["pooled"] - 9.5 / 18) < 1e-12 and abs(a["within"] - 1.5 / 8) < 1e-12
