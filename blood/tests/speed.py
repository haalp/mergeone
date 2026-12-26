"""Time and memory of the Go gateway and the Blood gateway for the same decisions: python3 blood/tests/speed.py

A small Go program stands in for the model and answers at once, so what is left is the gateways' own work and one local
round trip each. The two run one after the other, in turns, and must give the same verdict on every request.
"""
import argparse, http.client, json, os, pathlib, random, statistics, subprocess, sys, tempfile, time

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import parity

MODEL = '''package main
import ("encoding/json"; "fmt"; "net"; "net/http"; "os")
func main() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { panic(err) }
	fmt.Println(l.Addr().(*net.TCPAddr).Port); os.Stdout.Sync()
	http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct { State string; Questions map[string]any }
		json.NewDecoder(r.Body).Decode(&in)
		out := map[string]any{}
		n := len(in.State)
		for q := range in.Questions { out[q] = map[string]any{"type": "noul", "noul": float64((n*31+len(q)*17)%101) / 100} }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"model": "stand-in-1", "answers": out, "usage": map[string]int{"input_tokens": n / 4, "output_tokens": 7}})
	}))
}
'''


def memory(pid):
    return int(next(l for l in open(f"/proc/{pid}/status") if l.startswith("VmRSS")).split()[1]) / 1024


def main():
    o = argparse.ArgumentParser()
    o.add_argument("--requests", type=int, default=2000)
    o.add_argument("--rounds", type=int, default=5)
    o = o.parse_args()
    rng = random.Random(1)
    with tempfile.TemporaryDirectory() as d:
        work = pathlib.Path(d)
        (work / "assets").mkdir()
        for path in [*(parity.ROOT / "prompts").glob("*"), *(parity.ROOT / "mergeone/gate").glob("calibration_*.json")]: (work / "assets" / path.name).write_bytes(path.read_bytes())
        (work / "model.go").write_text(MODEL)
        subprocess.run(["go", "build", "-o", work / "model", work / "model.go"], check=True)
        subprocess.run(["go", "build", "-trimpath", "-ldflags", "-s -w", "-o", work / "go-gate", "./cmd/mergeone"], cwd=parity.ROOT / "gate", check=True, env={**os.environ, "CGO_ENABLED": "0"})
        subprocess.run(["blood", "build", "--release", "app.main", "-o", work / "blood-gate"], cwd=HERE.parent, check=True)
        subprocess.run(["strip", work / "blood-gate"], check=True)
        model = subprocess.Popen([work / "model"], stdout=subprocess.PIPE, text=True)
        two = parity.Two(work, work / "go-gate", work / "blood-gate", int(model.stdout.readline()))
        shipped = (parity.ROOT / "mergeone/gate/policy.yaml").read_text()
        two.policy("model: jev\nalways_human_paths: ['pkg/apis/']\n" + shipped[shipped.index("\nrules:"):shipped.index("# When the model errors")])
        words = ["func", "return", "if err != nil {", "+", "-", "\n", "\"a string\"", "// a comment", "x := 1", "@@ -1,7 +1,9 @@"]
        bodies = [json.dumps({"repo": "a/b", "pr": i + 1, "head_sha": f"{i:040x}", "paths": rng.choice([["docs/a.md"], ["pkg/apis/core/types.go", "src/a.go"], []]),
                              "state": f"PULL REQUEST TITLE: {i}\n" + " ".join(rng.choice(words) for _ in range(rng.randint(200, 5000)))}).encode() for i in range(o.requests)]
        print(f"{o.requests} requests of {statistics.median(map(len, bodies)) / 1024:.0f} KB (median), {o.rounds} rounds")
        try:
            starts = {"Go": [], "Blood": []}
            for _ in range(20):
                for name, program in (("Go", two.go), ("Blood", two.blood)):
                    at = time.perf_counter()
                    p = subprocess.Popen([program, "serve", "--policy", "policy.yaml", *(["--addr", "127.0.0.1:18790"] if name == "Go" else ["--port", "18790"])], cwd=work, env=two.env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                    while True:
                        try:
                            c = http.client.HTTPConnection("127.0.0.1", 18790, timeout=5); c.request("GET", "/healthz"); c.getresponse().read(); c.close(); break
                        except OSError: time.sleep(0.0005)
                    starts[name].append((time.perf_counter() - at) * 1000)
                    p.kill(); p.wait()
            both, ports = parity.served(two, [two.go, two.blood])
            idle = [memory(p.pid) for p in both]
            times, verdicts, peak = [[], []], [[], []], [0, 0]
            for r in range(o.rounds):
                for k in ((0, 1) if r % 2 == 0 else (1, 0)):
                    answers = []
                    for body in bodies:
                        at = time.perf_counter()
                        c = http.client.HTTPConnection("127.0.0.1", ports[k], timeout=30)
                        c.request("POST", "/decide", body, {"Content-Type": "application/json"})
                        got = json.loads(c.getresponse().read())
                        times[k].append((time.perf_counter() - at) * 1000)
                        c.close()
                        answers.append([got.get(x) for x in parity.SAME])
                    verdicts[k] = answers
                    peak[k] = max(peak[k], memory(both[k].pid))
            if verdicts[0] != verdicts[1]: sys.exit("the verdicts differ")
            parity.ended(both)
        finally: model.terminate()
        for k, name in enumerate(("Go", "Blood")):
            t = sorted(times[k])
            print(f"{name:6} decision p50 {t[len(t) // 2]:.3f} ms, p99 {t[len(t) * 99 // 100]:.3f} ms | ready in {statistics.median(starts[name]):.1f} ms | memory {idle[k]:.1f} MB idle, {peak[k]:.1f} MB after {len(t)} | binary {(two.go if k == 0 else two.blood).stat().st_size / 1e6:.1f} MB")


if __name__ == "__main__":
    main()
