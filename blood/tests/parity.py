"""The Go gateway and the Blood gateway must decide the same: python3 blood/tests/parity.py (needs go, git and blood 0.0.23).

A stand-in for the model answers both on this machine. Nothing here calls a real one.
"""
import argparse, hashlib, hmac, http.server, json, os, pathlib, random, socket, subprocess, sys, tempfile, threading, time, urllib.error, urllib.request

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parent.parent
V2 = ["is_logic_change", "weakens_tests", "message_matches_diff", "touches_concurrency", "needs_human_review"]
V4 = ["is_logic_change", "weakens_tests", "touches_concurrency", "needs_human_review", "exceeds_scope", "breaking_change", "tests_cover_change", "hard_to_revert"]
# `drift` differs on purpose: Blood reports nothing about it.
SAME = ["verdict", "route", "reason", "rule", "probs", "raw_probs", "model_version", "cost_usd", "input_sha256", "input_tokens", "output_tokens", "retries", "head_sha"]


class Model(http.server.BaseHTTPRequestHandler):
    """Speaks System One. `answers` says what to give for a state, `trouble` how often to fail first."""
    answers, trouble, seen = None, {}, {}
    protocol_version = "HTTP/1.1"

    def do_POST(self):
        asked = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        Model.seen.setdefault(json.dumps(asked, sort_keys=True), []).append(self.headers.get("Authorization"))
        code = 200
        if Model.trouble.get("left", 0) > 0:
            Model.trouble["left"] -= 1
            code = Model.trouble["code"]
        probs = Model.answers(asked["state"], sorted(asked["questions"]))
        body = json.dumps({"model": "stand-in-1", "answers": probs, "usage": {"input_tokens": len(asked["state"]) // 4, "output_tokens": 7}} if code == 200 else {"error": "busy"}).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args): pass


class GitHub(http.server.BaseHTTPRequestHandler):
    """Two pull requests, one of them too large for GitHub to give its diff."""
    head, writes = "a" * 40, []
    diff = ("diff --git a/ş.go b/ş.go\n" + "+çalış 🩸\n" * 500).encode()
    files = [{"filename": f"pkg/dir{i % 7}/f{i}.go", "additions": i, "deletions": i % 3} for i in range(130)]

    def do_GET(self):
        path, _, query = self.path.partition("?")
        code, body = 200, None
        if path == "/repos/a/b/pulls/2" and "diff" in self.headers["Accept"]: code, body = 406, b'{"message": "diff too large"}'
        elif path in ("/repos/a/b/pulls/1", "/repos/a/b/pulls/2") and "diff" in self.headers["Accept"]: body = self.diff
        elif path in ("/repos/a/b/pulls/1", "/repos/a/b/pulls/2"):
            body = {"title": "Fix ş & <tags>", "body": "\r\n Ünlü body\u00a0\n\n" + "é" * 900, "head": {"sha": self.head}, "base": {"ref": "main"}, "user": {"login": "x"}, "created_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-01T00:00:00Z"}
        elif path.endswith("/files"):
            page = int(query.rpartition("page=")[2])
            body = self.files[(page - 1) * 100: page * 100]
        elif path.endswith("/labels"): body = []
        else: code, body = 404, {}
        assert self.headers["Authorization"] == "Bearer not-a-real-token"
        self.reply(code, body if isinstance(body, bytes) else json.dumps(body).encode())

    def write(self):
        self.rfile.read(int(self.headers.get("Content-Length") or 0))
        GitHub.writes.append(self.path)
        self.reply(201, b"{}")
    do_POST = do_PUT = do_PATCH = write

    def reply(self, code, body):
        self.send_response(code)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args): pass


def noul(probs): return {q: {"type": "noul", "noul": p} for q, p in probs.items()}


class Two:
    def __init__(self, work, go, blood, port):
        self.work, self.go, self.blood, self.port, self.count = work, go, blood, port, 0
        # On GitHub's own machines these would tell the gateways which pull request to look at.
        clean = {k: v for k, v in os.environ.items() if not k.startswith(("GITHUB_", "MERGEONE_"))}
        self.env = {**clean, "PARITY_KEY": "not-a-real-key", "MERGEONE_ASSETS": str(work / "assets")}

    def policy(self, text):
        path = self.work / "policy.yaml"
        head = f"provider: {{endpoint: 'http://127.0.0.1:{self.port}/v1/systemone', key_env: PARITY_KEY, input_per_mtok: 0.042, output_per_mtok: 0.5, model_id: stand-in}}\nresilience: {{retries: 2, backoff: 5ms, max_backoff: 20ms}}\ndrift: {{enabled: false}}\n"
        path.write_text(head + text)
        return path

    def run(self, *args, again=lambda: None):
        out = []
        for program in (self.go, self.blood):
            again()
            done = subprocess.run([program, *map(str, args)], capture_output=True, text=True, env=self.env, cwd=self.work)
            out.append((done.returncode, done.stdout, done.stderr))
        return out

    def same(self, name, *args, **more):
        (gc, go, ge), (bc, blood, be) = self.run(*args, **more)
        self.count += 1
        if gc == 3 and bc == 3: return None
        try: g, b = json.loads(go), json.loads(blood)
        except ValueError: sys.exit(f"{name}: no verdict\nGo {gc}: {go}{ge}\nBlood {bc}: {blood}{be}")
        for key in SAME:
            x, y = g.get(key), b.get(key)
            if x != y and not (key == "cost_usd" and abs((x or 0) - (y or 0)) < 1e-15): sys.exit(f"{name}: {key} differs\nGo    {x}\nBlood {y}\n{args}")
        if gc != bc: sys.exit(f"{name}: exit code {gc} from Go, {bc} from Blood")
        return g


def recorded(two):
    """Every recorded answer of run 2's 1,200 pull requests, under the shipped rules and calibration map."""
    rows = [json.loads(line) for line in open(ROOT / "results/run2/predictions_jev_test_all.jsonl")]
    shipped = (ROOT / "mergeone/gate/policy.yaml").read_text()
    rules = shipped[shipped.index("\nrules:"):shipped.index("# When the model errors")]
    two.policy("model: jev\nalways_human_paths: ['pkg/apis/']\n" + rules)
    probs = {}
    Model.answers = lambda state, asked: noul(probs[state])
    both, ports = served(two, [two.go, two.blood])
    try:
        verdicts = {}
        for i, row in enumerate(rows):
            state = f"PULL REQUEST TITLE: recorded {row['pr_number']}\n"
            probs[state] = row["decision"]["probs"]
            files = [["pkg/apis/core/types.go"], ["docs/a.md"], []][i % 3 if i % 10 == 0 else 1]
            got = []
            for port in ports:
                body = json.dumps({"repo": "a/b", "pr": i + 1, "head_sha": f"{i:040x}", "state": state, "paths": files}).encode()
                got.append(ask(port, "/decide", body))
            for key in SAME:
                if got[0].get(key) != got[1].get(key): sys.exit(f"recorded pull request {row['pr_number']}: {key} differs\nGo    {got[0].get(key)}\nBlood {got[1].get(key)}")
            verdicts[got[0]["verdict"]] = verdicts.get(got[0]["verdict"], 0) + 1
            two.count += 1
        print(f"{len(rows)} recorded pull requests over HTTP: the same {verdicts}")
    finally: ended(both)


def invented(two, rng, n):
    """Policies, answers and files made up at random."""
    files = ["a.md", "docs/x/y.md", "src/main.go", "db/migrations/01.sql", "auth/login.go", "pkg/apis/v1/t.go", "x/ş.c", "README.md", "a b/c.txt", "deep/er/and/deeper/f.py"]
    globs = ["*.md", "docs/**", "**/*.sql", "auth/", "src/*.go", "**/deeper/*", "x/?.c", "*", "a b/", "db/**/01.sql", "./src/", "**"]
    fired = {}
    for i in range(n):
        asked = V4 if rng.random() < 0.4 else V2
        lines = [f"question_set: {'v4' if asked is V4 else 'v2'}", f"model: {rng.choice(['jev', 'jev', 'haiku'])}", f"calibration: {rng.choice(['auto', 'none'])}"]
        if "haiku" in lines[1]: lines[1] = "model: jev"
        if rng.random() < 0.3: lines.append(f"always_human_paths: {json.dumps(rng.sample(['auth/', 'db/', 'docs', 'pkg/apis/'], 2))}")
        lines.append("rules:")
        for r in range(rng.randint(0, 5)):
            when = {q: f"{rng.choice(['>=', '<=', '>', '<', '=='])}{rng.choice([' ', '', '  '])}{rng.choice([0.05, 0.2, 0.5, 0.6, 0.9, 1, 0])}" for q in rng.sample(asked + ["duplicate_of"] * (rng.random() < 0.1), rng.randint(0, 2))}
            rule = {"name": f"rule-{r}", "when": when, "verdict": rng.choice(["pass", "hold", "block"]), "route": rng.choice(["human", "auto-merge"]), "reason": rng.choice(["because", "Ünlü: \"x\"", ""])}
            if rng.random() < 0.4: rule["paths"] = rng.sample(globs, rng.randint(1, 3))
            if rng.random() < 0.2: rule["paths_only"] = rng.sample(globs, rng.randint(1, 4))
            lines.append("  - " + json.dumps(rule, ensure_ascii=False))
        if lines[-1] == "rules:": lines[-1] = "rules: []"
        if rng.random() < 0.5: lines.append("default: {verdict: hold, route: human, reason: nothing matched}")
        two.policy("\n".join(lines) + "\n")
        given = {q: rng.choice([0, 1, 0.05, 0.2, 0.5, 0.6, 0.9, 0.5, 0.6, round(rng.random(), 2), rng.random()]) for q in asked}  # often right on a limit
        Model.answers = lambda state, asked: noul(given)
        kinds = rng.random()
        if kinds < 0.1: Model.answers = lambda state, asked: {q: {"probabilities": {"yes": p, "no": 1 - p}} for q, p in given.items()}
        state = two.work / "state.txt"
        state.write_bytes("".join(rng.choice(["x", "é", "🩸", "\n", "\"", "\\", "\t", "<b>", "\u2028", "\x01"]) for _ in range(rng.randint(1, 300))).encode()[: rng.randint(1, 900)])
        some = rng.sample(files, rng.randint(0, 4))
        got = two.same(f"invented policy {i}", "decide", "--policy", "policy.yaml", "--state", state, *(["--paths", ",".join(some)] if some else []))
        fired[got["rule"]] = fired.get(got["rule"], 0) + 1
    print(f"{n} invented policies: the same, by rule {dict(sorted(fired.items()))}")


def failing(two):
    two.policy("model: jev\nrules: []\non_error: {verdict: block, route: human, reason: down}\n")
    Model.answers = lambda state, asked: noul({q: 0.5 for q in asked})
    (two.work / "state.txt").write_text("a state")
    for code, times in ((503, 1), (429, 2), (500, 9), (400, 1), (401, 9)):
        def again(): Model.trouble.update(code=code, left=times)
        got = two.same(f"HTTP {code} {times} times", "decide", "--policy", "policy.yaml", "--state", "state.txt", again=again)
        assert (got["rule"] == "default") == (code in (503, 429)), got
    Model.trouble.clear()
    two.policy("provider: {}\n")
    print("5 kinds of failing model: the same, and a failure never passes")


def history(two, rng, n):
    """The text the model reads, rendered from this repository's own commits: `input_sha256` is its hash."""
    two.policy("model: jev\nrules: [{name: tests, when: {weakens_tests: '>= 0.6'}, paths: ['**/*_test.go', 'tests/'], verdict: hold, route: human}]\n")
    Model.answers = lambda state, asked: noul({q: (sum(state.encode()) * (i + 3) % 101) / 100 for i, q in enumerate(asked)})
    commits = subprocess.run(["git", "-C", ROOT, "rev-list", "--no-merges", "HEAD"], capture_output=True, text=True, check=True).stdout.split()[:-2]
    done = 0
    for head in rng.sample(commits, min(n, len(commits))):
        two.same(f"commit {head}", "pr", "--policy", "policy.yaml", "--repo", ROOT, "--base", f"{head}~1", "--head", head)
        done += 1
    print(f"{done} commits of this repository: the same text for the model, byte for byte, and the same verdict")


def served(two, programs, extra=()):
    """Gateways on ports of their own."""
    ports = [18787 + i for i in range(len(programs))]
    running = [subprocess.Popen([p, "serve", "--policy", "policy.yaml", *(["--addr", f"127.0.0.1:{port}"] if p == two.go else ["--port", str(port)])],
                                cwd=two.work, env={**two.env, **dict(extra)}, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL) for p, port in zip(programs, ports)]
    for port in ports:
        for _ in range(100):
            try: socket.create_connection(("127.0.0.1", port), 1).close(); break
            except OSError: time.sleep(0.05)
    return running, ports


def ended(both):
    for p in both: p.terminate()
    for p in both: p.wait()


def ask(port, path, body, headers=None):
    try: return json.load(urllib.request.urlopen(urllib.request.Request(f"http://127.0.0.1:{port}{path}", body, {"Content-Type": "application/json", **(headers or {})}), timeout=30))
    except urllib.error.HTTPError as e: return {"status": e.code, **json.loads(e.read() or b"{}")}


def webhook(two):
    two.policy("model: jev\nrules: [{name: dir3, when: {is_logic_change: '>= 0'}, paths: ['pkg/dir3/'], verdict: hold, route: human, reason: here}]\n")
    Model.answers = lambda state, asked: noul({q: 0.5 for q in asked})
    github = http.server.ThreadingHTTPServer(("127.0.0.1", 0), GitHub)
    threading.Thread(target=github.serve_forever, daemon=True).start()
    secret = "a secret for this test"
    env = {"MERGEONE_WEBHOOK_SECRET": secret, "GITHUB_TOKEN": "not-a-real-token", "GITHUB_API_URL": f"http://127.0.0.1:{github.server_port}"}
    # The Go gateway's `serve` always asks api.github.com, so its `pr` stands in for it: the two read a pull request the same way.
    both, (blood,) = served(two, [two.blood], env)
    try:
        def send(port, body, delivery, kind="pull_request", key=secret, **change):
            raw = json.dumps(body).encode()
            sign = "sha256=" + hmac.new(key.encode(), raw, hashlib.sha256).hexdigest()
            return ask(port, "/webhook/github", raw, {"X-GitHub-Event": kind, "X-GitHub-Delivery": delivery, "X-Hub-Signature-256": sign, **change})
        def opened(number, sha=GitHub.head): return {"action": "opened", "repository": {"full_name": "a/b"}, "pull_request": {"number": number, "head": {"sha": sha}}}
        assert send(blood, opened(1), "d0", key="another secret")["status"] == 401
        assert send(blood, opened(1), "d0", **{"X-Hub-Signature-256": ""})["status"] == 401
        assert send(blood, {}, "d1", kind="ping") == {"ignored": "ping"}
        before = len(Model.seen)
        got = send(blood, opened(1), "d2")
        done = subprocess.run([two.go, "pr", "a/b", "1", "--policy", "policy.yaml", "--json"], capture_output=True, text=True, env={**two.env, **env}, cwd=two.work)
        want = json.loads(done.stdout)
        want["probs"].pop("silent_days", None)
        for key in SAME:
            if want.get(key) != got.get(key): sys.exit(f"webhook: {key} differs\nGo    {want.get(key)}\nBlood {got.get(key)}")
        assert got["rule"] == "dir3" and got["head_sha"] == GitHub.head and got["pr"] == 1, got
        assert len(Model.seen) == before + 1, "the two asked the model different things"
        assert send(blood, opened(1), "d2") == {"duplicate": "d2"}
        assert send(blood, opened(1, "b" * 40), "d3") == {"superseded": GitHub.head}
        # Where a part of the pull request can't be read, Blood fails closed.
        late = send(blood, opened(2), "d4")
        assert (late["verdict"], late["rule"]) == ("hold", "on_error") and "406" in late["error"], late
        for name in ("a/../b", "a/b/c", "a", "../x", "a/b?x"):
            assert send(blood, {**opened(1), "repository": {"full_name": name}}, "e" + name)["status"] == 400
        assert not GitHub.writes, "something was written to GitHub"
        two.count += 1
        print("a signed webhook: the same verdict on the same text; bad signatures, repeats, old heads and missing diffs are handled")
    finally:
        ended(both)
        github.shutdown()


def main():
    options = argparse.ArgumentParser()
    options.add_argument("--seed", type=int, default=random.randrange(10 ** 6))
    options.add_argument("--policies", type=int, default=300)
    options.add_argument("--commits", type=int, default=100)
    o = options.parse_args()
    rng = random.Random(o.seed)
    print(f"seed {o.seed}")
    with tempfile.TemporaryDirectory() as d:
        work = pathlib.Path(d)
        (work / "assets").mkdir()
        for path in [*(ROOT / "prompts").glob("*"), *(ROOT / "mergeone/gate").glob("calibration_*.json")]: (work / "assets" / path.name).write_bytes(path.read_bytes())
        subprocess.run(["go", "build", "-o", work / "go-gate", "./cmd/mergeone"], cwd=ROOT / "gate", check=True)
        subprocess.run(["blood", "build", "app.main", "-o", work / "blood-gate"], cwd=HERE.parent, check=True)
        server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Model)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        two = Two(work, work / "go-gate", work / "blood-gate", server.server_port)
        failing(two)
        invented(two, rng, o.policies)
        history(two, rng, o.commits)
        webhook(two)
        recorded(two)
        for body, auth in Model.seen.items():
            assert set(auth) == {"Bearer not-a-real-key"}
        print(f"{two.count} decisions, no difference")


if __name__ == "__main__":
    main()
