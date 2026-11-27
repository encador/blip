---
agent: architect
milestone: M5 — doctor
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
---

# 0091 — doctor (M5)

## Why

M5 is the next open milestone (PLAN row): offline diagnosis + `--probe`
per DESIGN §8. The ground is already laid: `config.Resolve` returns
the source (`flag|env|state`), `state.Load` errors on every unusable
record (DECISIONS 2026-11-23 named doctor as the surface for those),
`testutil` records every request (the "no engine traffic offline"
assertion is one `Requests()` read away), and the CLI routes doctor
through the M1 stub with `needsInstance: true` — the exit-4 hint flow
doctor inherits.

DESIGN §8 pins the output shape, the flags, the preflight and the
exit classes, but leaves open everything a writer would otherwise
invent: whether the payload is written when the diagnosis *is* a
failure, what `ok` means, the problem-code registry beyond
`settings.formats`, what an engine probe counts as a failure, which
engines `--engines` may name, the budgets, and what "state
inconsistency" means before M6's container checks exist. Three
contract pins of 2026-11-25 close those before any test freezes; two
SearXNG facts are verified in source, not assumed:

- **`/search` takes an `engines` request param** (searxng/searxng
  `searx/webadapter.py:181-199`, `parse_generic`: an explicit engine
  list in the form selects exactly those engines; unknown names are
  dropped silently) — so the per-engine probe is one
  `GET /search?q=blip-doctor&format=json&engines=<name>`.
- **`/config`'s `limiter` is an object** (`{enabled, botdetection…}`,
  `webapp.py:1323-1327`), not a bool, and token-protected engines are
  omitted from `/config` entirely — so the payload's `limiter` is
  `limiter.enabled`, and an engine absent from `/config` is an
  unknown name.

## Do

Phase 0 — contract edits, my own commit, before any task:

- DESIGN §8, payload semantics: **the findings are the payload.**
  doctor writes its single-line JSON to stdout on every diagnosis it
  can make, including the failing ones — unreachable, problems,
  failed engines — and never renders those as the stderr error
  object; the exit code carries the severity. stderr carries nothing
  in v1 doctor. The one exception: nothing configured and no state
  file at all → the shared exit-4 `no_url` hint on stderr, no
  payload, like every instance command.
- DESIGN §8, `ok` and exit order: `ok` = reachable ∧ problems empty ∧
  (with `--probe`) every probed engine ok. Exit: 0 healthy; **4
  unreachable wins over problems** (the payload carries both); 5
  problems found or a probed engine failed; 2 argument errors, which
  win over resolution as ever.
- DESIGN §8, problem codes: `state.invalid` (offline: the state file
  exists but is unusable — unreadable, malformed, no url, or a url
  that is not a usable http(s) URL; v1's whole definition, container
  checks are M6's), `config.unreadable` (`/config` not a usable
  response; then version/limiter/public_instance/engines are
  omitted), `settings.formats` (preflight 403, as pinned), and
  `search.unavailable` (preflight failed otherwise). Unreachable is
  *not* a problem entry (`reachable: false` carries it); a failed
  engine is *not* a problem entry (`engines[].ok` carries it) but
  still flips `ok` and the exit to 5. `problems` and `engines` are
  never null — empty arrays.
- DESIGN §8, engine probe semantics: ok is request-level — 2xx and
  the engine absent from `unresponsive_engines`; `results` is the raw
  result count (no cap), and **0 results with no unresponsive entry
  is data, not a failure** (the probe query is no ground truth);
  `error` is the unresponsive reason verbatim, else `http <status>`
  or the transport error; `latency_ms` the whole request's wall time.
  Probes run sequentially in `/config` order, 20 s each; `q=blip-doctor`
  everywhere (preflight and per-engine, the preflight without an
  `engines` param). A preflight failure aborts before engine probes
  (`engines: []`). Order: `/healthz` → `/config` → name validation →
  preflight → probes.
- DESIGN §8, probe-set selection: candidates are the `/config` engine
  list in order; default probes the enabled ones; `--all-engines`
  probes all; `--engines` selects from the **full** list regardless of
  enabled (the user naming an engine outranks its default), unknown
  names → exit 2 `invalid_flag` naming them, checked after `/config`
  and before any probe request; `--engines`/`--all-engines` without
  `--probe` → exit 2; both together allowed, the named set wins;
  `--engines` values are trimmed and a blank-after-trim value is
  `invalid_flag`.
- DESIGN §8, budgets and fields: healthz dial 1 s / total 5 s;
  `/config`, preflight and each engine probe dial 1 s / total 20 s
  (the constants live in `internal/search`, the caller's ctx is
  always honoured); the payload's `limiter` is `/config`'s
  `limiter.enabled`; `instance` is the state record's five keys as
  read (`url, container_id, backend, version, started_at`) or null,
  reported whenever the file is usable, whatever resolved the URL.
- DECISIONS: three entries dated 2026-11-25 — findings-are-the-payload
  (with the unconfigured exception), the problem-code registry with
  engine-ok/results-0-is-data and the exit order, probe-set selection
  (evidence: webadapter.py:181-199, webapp.py:1274-1331).
- PLAN M5 row: "backend, container id, port, started_at" → the
  record's actual keys (there is no port in the state record;
  `version` is the fifth). Done rows stay untouched.

Then three tasks, one runner dispatch each (`agentScope: "both"`);
the task section below is the runner's whole input, and the runner owns
the drafter → writer → reviewer cycle, including the fixture
verification through the real pipeline before anything freezes (the
0063 lesson, now the drafter's first step rather than my probe jobs;
ids 0092+ for the jobs it scaffolds). Contract decisions any task
needs are mine, made before its dispatch. The library surface the
tasks share (so no writer invents it): `search.Do` is
frozen as-is (M2 pins stay green); doctor's requests go through new
exported entry points in `internal/search` — suggested
`Healthz(ctx, base) bool` (every failure folds into false),
`Config(ctx, base) (*InstanceConfig, error)` with
`{Version string, Limiter bool, PublicInstance bool, Engines
[]{Name, Enabled}}` (extra keys dropped by not being decoded), and
`Probe(ctx, base, name) ProbeResult` with
`{OK bool, Results int, Error string, LatencyMS int}` — all built on
the egress client with the instance host rule (`egress.NewWithTimeout`,
`egress.NewRequest`), redirects never followed (a 3xx is `http 3xx`).

**Task 1 — instance client surface: `/healthz`, `/config`, the
per-engine probe** (writer files: `internal/search/instance.go`
(new), `internal/testutil/testutil.go`; drafter files:
`internal/search/search_test.go`):

- The three entry points above with the pinned budgets; testutil
  grows `/healthz` and `/config` support — canned bodies in the
  `SearchBody` idiom (`Healthz` status, `ConfigBody` with a few
  extra keys per engine so decoding must drop them), servable
  concurrently with `/search`; the recording covers them already
  (Path, Params, UserAgent).

Cases (`internal/search/search_test.go`): healthz 200 → reachable;
healthz 404 → not; a handler asleep past a 50 ms ctx → not, fast
(ctx honoured, no budget wait); config decode — version,
limiter.enabled, public_instance, engines `[{name, enabled}]` from a
body carrying extra keys, engine order preserved; config 404 and
malformed JSON → error; config asleep past a short ctx → error;
probe request shape — recorded `q=blip-doctor`, `format=json`,
`engines=<name>`, UA `blip/<version>`, no time_range; probe 200 with
15 results → ok, **results 15** (raw count, never search.Do's 10-cap);
probe 200 with the engine in `unresponsive_engines` → ok false,
error the reason verbatim; probe 500 → ok false, error `http 500`;
probe 302 → ok false (never followed), error `http 302`; probe
asleep past a short ctx → ok false, error `context deadline exceeded`;
probe latency_ms ≥ 0 on both ok and failed.

**Task 2 — doctor offline** (writer files: `internal/cli/doctor.go`
(new), `internal/cli/cli.go` (the doctor branch leaves the stub);
drafter files: `internal/cli/doctor_test.go`):

- Flags: `--probe`, `--engines` (comma list), `--all-engines`, plus
  the repeated globals in the search idiom; positional args → 2; the
  probe-set flag errors without `--probe` → 2; `--help` → a
  doctorUsage text.
- Offline flow: resolve (unconfigured + no state file → exit-4
  hint, no payload) → read the state file at `state.DefaultPath`
  (absence vs unusability distinguished — `os.Stat` + `state.Load`;
  unusable → `state.invalid`; a state url that fails the usable-URL
  check → `state.invalid` and **no dial**) → healthz → payload,
  exits per phase 0. `instance` echoes `state.Instance` as read.

Cases (`internal/cli/doctor_test.go`): offline healthy via `--url` →
exit 0, single-line JSON `{ok, url, source:"flag", reachable:true,
instance:null, problems:[]}`, version/limiter/public_instance/engines
**absent**, stderr empty, and the fake recorded exactly one request
(/healthz — no engine traffic offline); source env; source state
(five-key file in the isolated XDG dir) with `instance` echoing the
record and `--url` still resolving → source flag, `instance` still
echoed; no state file → instance null, no problem; malformed state
file → problems `[{code:"state.invalid"}]`, instance null, exit 5;
state file without a url → `state.invalid`, exit 5; state url
`"not a url"` → `state.invalid`, exit 5, zero requests recorded;
unreachable (server closed or healthz 404) → exit 4, payload
`reachable:false, ok:false`, **stderr empty** (no error object); nothing
configured, no state file → exit 4, stderr `no_url` object, stdout
empty; nothing configured + malformed state file → exit 5, payload
`{url:null, source:null, reachable:false, instance:null,
problems:[state.invalid]}` — the state problem is the diagnosis;
positional arg → 2; `--engines a` without `--probe` → 2;
`--all-engines` without `--probe` → 2; `--engines ""` → 2;
`--engines " a ,, b"` → 2 (blank after trim); bad `--url` → 2;
unknown flag → 2; `--help` → usage text, exit 0.

**Task 3 — `--probe`** (writer files: `internal/cli/doctor.go` (the
probe path); drafter files: `internal/cli/doctor_test.go`):

- The probe order and aborts per phase 0; the payload's four
  probe-only keys populated iff `/config` was read; `--engines` /
  `--all-engines` selection; exits per phase 0.

Cases (`internal/cli/doctor_test.go`): probe healthy — fake
`/config` with three engines (two enabled, one disabled), every
enabled probe answering results → exit 0, payload carries version,
limiter (the bool), public_instance and engines in `/config` order
(each `{name, enabled:true, ok:true, results:N, error:null,
latency_ms≥0}`); request order — `/healthz`, `/config`, preflight
(`q=blip-doctor`, `format=json`, no engines param), then one probe
per enabled engine `engines=<name>` in `/config` order; engine in
`unresponsive_engines` → ok false, error verbatim, exit 5; engine
with 0 results and no unresponsive entry → ok true, results 0, exit
0; disabled engine not probed by default (absent from engines, no
request); `--all-engines` → the disabled engine probed, entry
`enabled:false`; `--engines <the disabled one>` without
`--all-engines` → probed (names outrank defaults); `--engines`
subset → only those probed; both flags together → the named set;
`--engines unknown` → exit 2 naming it, checked after `/config`,
zero `/search` requests recorded; preflight 403 → problems
`[{code:"settings.formats"}]`, engines `[]`, exit 5, no probe
requests; preflight 500 → `search.unavailable` likewise; `/config`
404 → `config.unreadable`, exit 5, the four keys omitted,
reachable still true; `/config` malformed → likewise; unreachable +
`--probe` → exit 4, no `/config` request; malformed state + healthy
probe → the offline problem rides the probe payload, exit 5.

Out of scope: M6 (`instance up|down`, `internal/runtime`,
`internal/instance`, state writes — doctor only reads state);
no new dependencies (net/http + the pinned egress client); nothing
beyond your role file.

## Read

- DESIGN §8 (as edited in phase 0), §3–§5 — the output, flag and
  exit contracts doctor inherits; PLAN M5 row (as edited); the three
  new DECISIONS entries.
- `internal/search/search.go` — the client idiom: searchURL building,
  `egress.NewWithTimeout` + `CheckRedirect`, the raw-envelope
  decode-with-dropping pattern (extra keys dropped by not being
  decoded), the `*Error` taxonomy doctor does not reuse.
- `internal/egress/egress.go` — `NewWithTimeout`, `NewRequest`
  (the UA pin is automatic).
- `internal/testutil/testutil.go` — `Start`, `Respond`,
  `RespondSearch`, `SearchBody`, `Requests` — the recording that the
  no-engine-traffic and request-order assertions read.
- `internal/config/config.go` — `Resolve` returns the source;
  `internal/state/state.go` — `Load`'s error cases, `DefaultPath`,
  `Instance`'s json keys.
- `internal/cli/cli.go` — `Run`'s doctor branch (the stub it
  replaces), `checkURLFlag`, `requireInstance`, `fail`/`failAs`;
  `internal/cli/search.go` — the flag idiom, usage text shape,
  `exitUpstream`; `internal/cli/config_test.go` — `isolateConfig`,
  the state-file fixtures; `internal/cli/search_test.go` — the
  fake-wiring test idiom.

## Done when

- Every case above is green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` green, tree clean.
- The M1–M4 pins stay green untouched (search.Do frozen).
- One live smoke against the local instance: `blip doctor` → exit 0
  payload naming url/source/reachable; `blip doctor --probe` →
  version/limiter/public_instance/engines populated, every enabled
  engine probed, exit 0; the offline payload carries no engines.
- Closing commit: PLAN M5 row → done, log `status: done`, scratch
  removed.

## Stop if

- The live `--probe` smoke contradicts a frozen pin — the `engines`
  request param behaves other than `webadapter.py:181-199` reads
  (dropped names, wrong attribution), or `/config`'s field names
  differ from `webapp.py:1274-1331` on the instance's version —
  stop, name the measured difference in `Blocked:`, re-pin before
  any retry; do not let a worker improvise against a live instance.
- `/config`'s engine order turns out unstable across calls — the
  order pin and the request-order cases re-freeze on the measured
  behaviour first.
- A drafter pipeline run proves a frozen case unsatisfiable — the
  runner reports it, the pin is corrected in place before the writer
  runs (the 0063/0074 lesson: no writer cycle on an unsatisfiable
  pin).
- A task fails a third time at the same point — `Blocked:`, no
  further replacement job.
- The live smoke cannot run (no local instance reachable from this
  machine) — record it, stop with `Blocked:` naming what is
  unverified.
