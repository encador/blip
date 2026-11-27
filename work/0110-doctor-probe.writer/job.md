---
agent: writer
files:
  - internal/cli/doctor.go
  - internal/search/instance.go
---

# 0110 — implement `blip doctor --probe` (job 0091, task 3)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 3 of 3: the
`--probe` flow. The frozen acceptance already exists — drafter 0109
appended the 18 `--probe` cases to `internal/cli/doctor_test.go`
(commit d2d0db3), all failing against the `notImplemented` stub for
their intended reasons. You replace the stub with the probe flow and
add the one `internal/search` entry point it needs. DESIGN §8 as
edited (42105ff, ddd9c68, 9fccb08) is the contract; this job restates
everything you need, and where a detail is not restated here or in
DESIGN §8, stop and report it rather than invent it.

## Do

### 1. `internal/search/instance.go` — the preflight

Add one exported function, suggested shape:

    func Preflight(ctx context.Context, base string) error

`GET <base>/search?q=blip-doctor&format=json` — **no engines param**
— built and sent in the file's existing idiom (`instanceURL` with
`url.Values{q, format}`, `instanceGet` with the probe budgets
`probeDialTimeout`/`probeTotalTimeout`, so dial 1 s / total 20 s,
redirects never followed, the caller's ctx honoured). `nil` on pass.
On failure return a `*Error` (the package's existing taxonomy,
`search.go`):

- a 403 → `&Error{Kind: KindFormatRefused}`;
- any other non-2xx status (3xx included, never followed) →
  `&Error{Kind: KindHTTPError, Status: <status>}`;
- a transport error, a bad base URL, or a 2xx body unusable as a
  search response → `&Error{Kind: KindUnreachable}` — usability reuses
  `search.Do`'s package-internal helpers verbatim: the raw-object
  `results`-key probe (`resultsValue`/`usableResults` in
  `search.go`), so a body without the upstream-spelled `results` key,
  or a null one, is a failure.

The preflight does **not** check `unresponsive_engines`, does not cap
or decode results, and never dials outside the instance host.
`search.Do` itself stays frozen — do not touch it, `resultsValue`,
`usableResults`, `Healthz`, `Config` or `Probe`.

### 2. `internal/cli/doctor.go` — the probe flow

Replace the `if *probe { return notImplemented(...) }` stub wholesale.
Keep everything before it byte-identical in behaviour: the flag
parsing, the `--help`/`--version` rules, the URL precedence and
`checkURLFlag`, the `--engines`/`--all-engines`-without-`--probe`
rules, the blank-after-trim rule, the positional-arg rule, and the
`doctorUsage` text (the M1 pin `TestStubCommandURLPrecedence` asserts
`doctor --url=garbage --help` prints "Commands" — `doctorUsage` keeps
its Commands section). New problem-code constants join
`codeStateInvalid`'s idiom: `config.unreadable`, `settings.formats`,
`search.unavailable`.

The probe path, run after the shared state read and resolution (the
offline problems ride the probe payload) and after the shared
`/healthz` dial:

1. **Unreachable** (`reachable == false`, or nothing usable dialled)
   → the payload as offline (the four probe-only keys absent), exit
   4; nothing else dialled, no `/config` request. The unconfigured
   exception keeps its place: nothing resolved and no state finding
   → the exit-4 `no_url` hint on stderr, no payload.
2. **`/config`** via `search.Config` → on error, append the
   `config.unreadable` problem, render the payload with the four
   probe-only keys omitted, exit 5.
3. **Name validation** — trim the `--engines` values (the offline
   rules already reject blanks) and match them against the **full**
   candidate list (`cfg.Engines`, regardless of enabled); an unknown
   name → `fail(stderr, codeInvalidFlag, <message naming the engine>)`,
   exit 2, stdout empty, checked after `/config` and before any
   `/search` request.
4. **Preflight** via `search.Preflight` → on error map the kind:
   `KindFormatRefused` → the `settings.formats` problem; every other
   error → `search.unavailable`. Render the payload with the four
   probe-only keys present (`version`/`limiter`/`public_instance`
   from `/config`, `engines: []`), exit 5, no probe requests.
5. **Probes** — select the set: candidates are `cfg.Engines` in
   order; default = the enabled ones; `--all-engines` = all;
   `--engines` = the named ones (trimmed), selected from the full
   list regardless of enabled, probed in `/config` order; both flags
   together → the named set wins. Probe each sequentially via
   `search.Probe` in `/config` order, one entry per probed engine:
   `{name, enabled (the candidate's /config value), ok, results,
   error, latency_ms}` — `error` is JSON null when ok (a `*string`,
   never omitted), `latency_ms` verbatim from `ProbeResult`.

The payload: extend `doctorPayload` so the four probe-only keys sit
in DESIGN §8's frozen output order — `ok, url, source, reachable,
instance, version, limiter, public_instance, problems, engines`
(the three scalars between `instance` and `problems`, `engines`
after `problems`). Each of the four is a **pointer with `omitempty`**
(`*string`, `*bool`, `*bool`, `*[]<entry type>`), set iff `/config`
was read: a nil pointer is omitted, a non-nil one always emits — so
an empty `version`, a false `limiter` and an empty `engines` list
still appear whenever `/config` was read, `engines` is never null,
and the offline bytes are unchanged (the byte-exact offline pin
`TestDoctorOfflineHealthyViaFlag` must keep passing untouched).
`problems` stays a never-null array.

`ok` = reachable ∧ problems empty ∧ every probed engine ok. Exits: 0
healthy; 4 unreachable wins over problems; 5 problems found or a
probed engine failed — including an offline problem riding a healthy
probe; 2 argument errors. stderr carries nothing on any diagnosis
that renders a payload.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task 3 section and
  phase 0; DESIGN §8 is the contract this job transcribes.
- `DESIGN.md` §8 — the probe order, the selection rules, the payload
  and exit contracts, the budgets.
- `internal/cli/doctor_test.go` — the 18 frozen cases (and the 25
  offline pins that must stay green untouched); drafter log
  `work/0109-doctor-probe-tests.drafter/log.md` carries the measured
  fixture values (version `"2026.11.5"`, engines `google`/`duckduckgo`
  enabled, `wikipedia` disabled, the per-entry key-order prefix the
  healthy case asserts).
- `internal/search/instance.go` — the client idiom, the budgets, the
  existing `Healthz`/`Config`/`Probe`.
- `internal/search/search.go` — `Error`/`KindFormatRefused`/
  `KindHTTPError`/`KindUnreachable`, `resultsValue`/`usableResults`;
  `Do` is frozen.
- `internal/cli/cli.go` — `fail`/`failAs`, `checkURLFlag`, the exit
  constants; `internal/cli/search.go` — the flag idiom, `exitUpstream`.
- `internal/testutil/testutil.go` — read-only, to understand the
  fixtures; `internal/testutil` is **not** in your files.

## Done when

- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  green on your own run (the acceptance gate, AGENTS.md).
- All 18 new `--probe` cases pass, and every pre-existing pin stays
  green untouched: the 18 existing doctor test functions (25 pinned
  cases, including the byte-exact offline line and
  `TestStubCommandURLPrecedence`), the `internal/search` pins
  (`search.Do` frozen), the argument-rule pins.
- Your log records the commands and results, and any case you could
  not satisfy.

## Stop if

- The frozen cases need behaviour DESIGN §8 and this job do not
  cover → stop, name the case, write the question to `Blocked:`.
- A case seems unsatisfiable as frozen → stop, name it, record the
  measured behaviour; never edit a test.
- You find yourself needing a path outside `files:` (a testutil
  change, a cli.go change, a search.go change) → stop and report it.
