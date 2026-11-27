---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0109 — freeze the doctor `--probe` tests (job 0091, task 3)

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 3 of 3:
`blip doctor --probe`. Read it in full first — its phase-0 pins plus
the contract commits (42105ff, ddd9c68, 9fccb08) are the contract;
DESIGN §8 (as edited) restates them. The probe flow does not exist
yet: `internal/cli/doctor.go` still routes `--probe` through a
`notImplemented` stub placed **after** the argument rules, so every
behavioural case you freeze here fails against today's tree for its
intended reason, and the argument-rule pins that already pass
(`TestDoctorProbeEnginesEmpty`, the offline `TestDoctorArgumentErrors`
table) must stay green untouched. You only **append** to the existing
`internal/cli/doctor_test.go`; you may not touch any existing case,
helper or comment, and you may not write implementation code. No new
testutil surface exists for this task: everything the cases reach for
already exists (`RespondHealthz`, `RespondConfig`, `RespondSearch`,
`Respond` for full-override handlers, `Requests`, `ConfigBody`,
`SearchBody`); writer and drafter scopes alike exclude
`internal/testutil`, so compose with what is there.

## The flow the cases freeze (DESIGN §8, for reading the case lines)

`/healthz` (unreachable → payload `reachable:false`, exit 4, nothing
else dialled) → `/config` (failure → problem `config.unreadable`,
exit 5, the four probe-only keys omitted) → `--engines` name
validation against the `/config` candidate list (unknown name → exit 2
`invalid_flag` naming it, before any probe request) → the preflight
(`GET /search?q=blip-doctor&format=json`, no engines param; 403 →
problem `settings.formats`, any other failure → `search.unavailable`;
`engines: []`, exit 5, no probe requests) → per-engine probes via
`search.Probe`, sequential in `/config` order. Candidates are the
`/config` engine list in order; default probes the enabled ones only;
`--all-engines` probes all; `--engines` selects from the full list
regardless of enabled; both flags together, the named set wins. The
payload carries `version`, `limiter`, `public_instance`, `engines`
(iff `/config` was read) after `instance`, before `problems`; a
per-engine entry is `{name, enabled, ok, results, error, latency_ms}`
with `error` null when ok; `problems` and `engines` are never null.
`ok` = reachable ∧ problems empty ∧ every probed engine ok. Exits: 0
healthy; 4 unreachable wins over problems; 5 problems found or a
probed engine failed — including an offline problem riding a healthy
probe; 2 argument errors.

## Do

**Measure first, in scratch `/tmp/0109/`** (a scratch Go module with
the repo's `go.mod`/`go.sum` plus copies of the packages you need),
and report the measured facts the frozen cases assume:

- **the `/config` fixture.** `search.Config` against a fake with
  `RespondConfig(version, limiter, publicInstance, engines)` for a
  three-engine list (two enabled, one disabled): report the decoded
  `Version`, `Limiter`, `PublicInstance`, `Engines` (names, enabled,
  order) — the healthy-probe cases echo these. Choose fixture values
  and report them (suggested: a non-empty version string, limiter
  true or false as measured, distinct engine names; the case list
  requires only that the two enabled ones are probed in order and the
  disabled one is not, by default).
- **the canned `/search` answer.** `RespondSearch("blip-doctor",
  results, unresponsive)` serves the preflight and every probe the
  same body: report that a `search.Do`-shaped preflight request
  (`search.Do` with `Params{Query: "blip-doctor"}`) is recorded with
  `q=blip-doctor`, `format=json` and **no engines param**, and that a
  `search.Probe` request is recorded with `engines=<name>` — the
  request-order case's recording assertions read exactly these.
- **the unresponsive fixture.** `search.Probe` against a canned body
  whose `unresponsive_engines` names one probed engine: report the
  verbatim error text the probe returns (the case asserts it
  verbatim; choose and report the reason string).
- **the full-override handler idiom.** For the cases that need a
  `/config` or preflight failure (`s.Respond` with one handler
  answering `/healthz`, `/config` and `/search` by path or param):
  measure that such a handler serves all three paths and that the
  recording still captures every request, so the "zero /search
  requests" and "no /config request" assertions are readable. Report
  the exact handler shape you will reuse.

Nothing repo-side is written by the probe — scratch only.

**Then append the frozen cases** to `internal/cli/doctor_test.go`,
below the existing file, with their own local helpers as needed (in
the file's existing idioms: `runCLI`/`decodeErr`, `isolateConfigEnv`,
`decodeDoctorRaw`/`decodeDoctorPayload`/`wantNullKey`/
`wantOneProblem`, the state-file fixtures). The payload grows four
keys under `--probe`, so decode the probe payloads with a local
probe-shaped struct or raw keys — never by editing the existing
offline `doctorPayload` struct. The frozen case list, by name:

1. **probe healthy** — `RespondHealthz(200)`, `RespondConfig` with
   three engines (two enabled, one disabled), `RespondSearch`
   answering results → `doctor --probe --url <fake>`: exit 0,
   single-line JSON on stdout, stderr empty, payload carries
   `version`, `limiter`, `public_instance` echoing the `/config`
   values, and `engines` with exactly the two enabled entries in
   `/config` order, each `{name, enabled:true, ok:true, results:N,
   error:null, latency_ms>=0}` (N the canned result count; assert
   the per-entry key order `{name, enabled, ok, results, error,
   latency_ms}` in the bytes).
2. **request order** — same fixture → the recording is exactly:
   `/healthz`, `/config`, the preflight `/search` with
   `q=blip-doctor`, `format=json` and **no engines param**, then one
   `/search` per enabled engine with `engines=<name>` in `/config`
   order. Assert the full sequence, the preflight's absent engines
   param, and each probe's `engines` value.
3. **engine in `unresponsive_engines`** — a canned body whose
   unresponsive list names one probed engine → that entry `ok:false`
   with the reason **verbatim**, exit 5; the other engine's entry
   unaffected.
4. **engine with 0 results, no unresponsive entry** — canned body
   with an empty results list → that entry `ok:true, results:0`,
   exit 0 (data, not a failure).
5. **disabled engine not probed by default** — three-engine fixture,
   no flags → `engines` carries only the two enabled entries, and no
   recorded request names the disabled engine.
6. **`--all-engines`** → the disabled engine is probed too, its
   entry `enabled:false`; three entries in `/config` order.
7. **`--engines <the disabled one>`** without `--all-engines` → it is
   probed (a named engine outranks its default), exactly that entry
   in `engines`.
8. **`--engines` subset** — two enabled engines, `--engines` names
   the second only → only it is probed (one `/search` request with
   `engines=<name>`, one entry).
9. **both flags together** — `--all-engines` plus `--engines` naming
   a subset → the named set wins.
10. **`--engines unknown`** — a name not in the `/config` list →
    exit 2, the stderr `invalid_flag` object **naming the engine**,
    stdout empty, the recording shows `/healthz` and `/config` and
    **zero `/search` requests** (checked after `/config`, before any
    probe request).
11. **preflight 403** — `/search` answers 403 → exit 5, payload
    problems exactly `[{code:"settings.formats"}]`, `engines: []`
    (present, empty), `version`/`limiter`/`public_instance` present
    (the `/config` read succeeded), no probe request recorded.
12. **preflight 500** — likewise, but problems exactly
    `[{code:"search.unavailable"}]`.
13. **preflight 200, body unusable as a search response** — a 200
    whose body has no `results` key → likewise
    `[{code:"search.unavailable"}]`, `engines: []`, no probe requests.
14. **`/config` 404** — healthz fine, `/config` answers 404 → exit 5,
    problems exactly `[{code:"config.unreadable"}]`, `reachable:true`,
    and the four keys `version`/`limiter`/`public_instance`/
    `engines` **absent from the emitted bytes**, stderr empty.
15. **`/config` malformed JSON** — likewise.
16. **`/config` 200 `{"engines": []}`** — usable, zero candidates →
    exit 0, `engines: []` present in the bytes, `version`/
    `limiter`/`public_instance` present, and the recording is
    `/healthz`, `/config`, the one preflight `/search` and nothing
    else — DESIGN §8's order (`/healthz` → `/config` → validation →
    preflight → probes) runs the preflight unconditionally; zero
    candidates only means zero probes.
17. **unreachable + `--probe`** — healthz fails (closed port or
    `RespondHealthz(404)`) → exit 4, payload `reachable:false,
    ok:false`, the four probe-only keys absent (no `/config` was
    read), and **no `/config` request recorded**; stderr empty.
18. **malformed state + healthy probe** — a garbage state file plus
    `--probe --url <healthy fake>` → exit 5, the offline
    `state.invalid` problem rides the probe payload (`problems`
    exactly `[{code:"state.invalid"}]`), the four probe-only keys
    present and populated (a healthy probe ran), `ok:false`.

The existing offline pins must stay green untouched — do not edit
them, and do not re-freeze their content; the freeze-honesty report
confirms they still pass.

**Freeze honesty — mandatory report.** After writing, run

    go test ./internal/cli/ -count=1 && go test ./... -count=1

plus `go build ./...`, `go vet ./...`, `gofmt -l .`. Against today's
tree every behavioural case above must fail for its intended reason
(`doctor --probe` hits the `notImplemented` stub: exit 2 with the
`not_implemented` stderr object — report each case's observed stub
behaviour), and every pre-existing test (the 25 offline pins included)
must stay green. Report the case → test-function map.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task 3 section and
  phase 0; the case list there is this job's source.
- `DESIGN.md` §8 — as edited by 42105ff/ddd9c68/9fccb08: the probe
  order, the selection rules, the payload and exit contracts.
- `internal/cli/doctor_test.go` — the existing pins you append after
  and must not touch; the local helpers you reuse.
- `internal/cli/doctor.go` — the argument rules and the stub the
  cases replace; the payload struct you do not decode probes with.
- `internal/search/instance.go` — `Config`, `Probe`, `Healthz`, the
  budgets; the preflight does not exist yet (task 3's writer adds it).
- `internal/testutil/testutil.go` — `RespondConfig`/`ConfigBody`,
  `RespondSearch`/`SearchBody`, `Respond`, `Requests`.
- `internal/cli/cli_test.go` / `internal/cli/config_test.go` — the
  test idioms.

## Done when

- The scratch probe has measured every fact above, reported in your
  log with the chosen fixture values.
- `internal/cli/doctor_test.go` carries all 18 cases appended in the
  existing idioms, compiling against today's tree, and every
  pre-existing test untouched and green.
- Every behavioural case fails against the stub for its intended
  reason; the report names each case's observed stub behaviour.
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean;
  `go test ./... -count=1` green outside the new cases.

## Stop if

- A measured fact contradicts a frozen case → stop, name the
  measurement, write nothing.
- The case list needs a decision DESIGN §8 does not cover → report
  it in the log under Blocked; never invent contract.
