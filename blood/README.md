# The gateway in Blood

An experiment: mergeone's decision path written natively in [Blood](https://github.com/anomalyco/blood), a pre-alpha language.
It reads the same `.mergeone.yaml`, calibration maps and prompts as the Go gateway, sends the model the same text and gives the
same verdict.

**Not for production.** Blood 0.0.22 is pre-alpha, and its TLS and cryptography are unaudited. The Go gateway in [`gate/`](../gate/) stays
the product.

## Run it

```sh
cd blood && blood pkg fetch && blood build app.main -o mergeone-blood
./mergeone-blood pr --policy ../.mergeone.yaml --assets DIR --repo .. --base main --head HEAD
./mergeone-blood serve --policy ../.mergeone.yaml --assets DIR --port 8787
```

`DIR` holds `models.yaml`, `jev_v2.json` and the calibration map (they are in `prompts/` and `mergeone/gate/`). `pr` and `decide` exit with 0 for
pass, 1 hold, 2 block, 3 error. `serve` listens on this machine only and answers `POST /decide`, `POST /webhook/github` and `GET /healthz`.

An `https` model or GitHub needs `--unaudited-tls`, because your keys would travel over Blood's TLS. A model that you serve
yourself over `http` doesn't.

## What it does

- Rules with conditions and path patterns, `always_human_paths`, `default`, `on_error`, calibration, question sets v2 and v4.
- Any System One endpoint, from `models.yaml` or the policy's `provider:` block. 429, 5xx and connection errors are retried.
- Webhooks signed by GitHub, for opened, reopened, ready and pushed-to pull requests. It reads the pull request and answers with
  the verdict. It writes nothing to GitHub.

## What it refuses

A policy that asks for something missing here is refused at the start, so it never means less than it says: PR memory, the drift
monitor, `max_rounds`, `budget`, `actions`, `diff_order: focused`, question set v3 and the `anthropic` dialect. The shipped `policy.yaml` turns memory and
drift on, so it needs those two switched off.

Also missing: the gatelog, the portal, MCP, the circuit breaker and debouncing. It handles one request at a time.

## Where it differs on purpose

- If GitHub can't give a pull request's files or diff, for example because the diff is too large, the verdict is `on_error`. The Go gateway
  goes on with what it got.
- A path pattern with letters outside ASCII matches. In Go it doesn't.
- A key said twice in the policy is refused.

## The same verdict

```sh
(cd blood && blood pkg fetch); python3 blood/tests/parity.py        # needs go, git and blood
```

This builds both gateways and compares every field of the verdict, including the hash of the text the model reads. A stand-in answers
as the model, so it costs nothing and needs no key. It covers:

- the 1,200 pull requests with recorded answers from run 2, under the shipped rules and map (memory and drift off)
- 300 invented policies with answers that often sit exactly on a limit
- 100 commits of this repository, rendered by both
- a model that fails, and a signed webhook

`--seed` repeats a run. `blood test` runs the unit tests.
