"""gate/testdata/focused_fixture.json is the golden file the Go port of the `focused` renderer is tested against.
It must be what gen_focused_fixture.py writes from the frozen Python functions, or the Go test proves nothing."""
import importlib.util
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_committed_fixture_is_current(tmp_path, monkeypatch):
    spec = importlib.util.spec_from_file_location("gen_focused_fixture", ROOT / "gate/testdata/gen_focused_fixture.py")
    gen = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(gen)
    out = tmp_path / "focused_fixture.json"
    monkeypatch.setattr(gen, "OUT", out)
    gen.main()
    assert json.loads(out.read_text(encoding="utf-8")) == json.loads((ROOT / "gate/testdata/focused_fixture.json").read_text(encoding="utf-8"))
