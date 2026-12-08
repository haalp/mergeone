import numpy as np

from mergeone.eval.run13_fit import _u, centre, two_stage, within_auc


def test_u_with_ties():
    assert _u(np.array([0.9, 0.5]), np.array([0.1, 0.5])) == 3.5


def test_within_auc_only_counts_same_repository_pairs():
    repos = np.array(["a", "a", "b", "b"]); y = np.array([True, False, True, False])
    s = np.array([10.0, 9.0, 1.0, 0.0])          # pooled would rank b's positive below a's negative
    assert within_auc(repos, y, s) == 1.0


def test_centring_removes_repository_level():
    repos = np.array(["a", "a", "b", "b"]); X = np.array([[10.0], [12.0], [0.0], [2.0]])
    assert np.allclose(centre(repos, X)[:, 0], [-1, 1, -1, 1])


def test_two_stage_is_zero_for_identical_scores():
    rng = np.random.default_rng(1)
    repos = np.repeat(np.array(["a", "b", "c"]), 20); y = rng.random(60) < 0.3; s = rng.random(60)
    assert np.allclose(two_stage(repos, y, s, s, n=20), 0)
