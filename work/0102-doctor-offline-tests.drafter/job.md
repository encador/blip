---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0102 — freeze the doctor offline tests (job 0091, task 2)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 2 of 3:
`blip doctor` offline — the flags, the payload, the state-problem
diagnosis, the exits per DESIGN §8. Before any writer dispatches, the
frozen acceptance must exist, and every fact the cases assume must be
measured through the real pipeline (the 0063 lesson, now your first
step). The implementation does not exist yet: the doctor branch is
still the M1 stub (`runStubCommand` in `internal/cli/cli.go`), so the
new file compiles against today's tree and the offline cases fail on
the stub. You write only `internal/cli/doctor_test.go` (a new file);
no new testutil surface is needed — everything the cases reach for
already exists.

## Do

**Measure first, in scratch `/tmp/0102/`** (a scratch Go module with
the repo's `go.mod`/`go.sum` plus copies of the packages you need),
and report the measured facts the frozen cases assume:

- **`started_at` round-trip.** Write a five-key state file
  (`url`, `container_id`, `backend`, `version`, `started_at`), load it
  with the real `state.Load`, and marshal the loaded `state.Instance`
  with `encoding/json`. Find a `started_at` fixture value whose JSON
  bytes survive the load→marshal round trip **byte-identically**, and
  report the chosen value plus the measured bytes (a value with
  trailing-zero fractions does not survive RFC3339Nano trimming —
  measure, do not assume; whole seconds or a fraction without
  trailing zeros are the likely candidates).
- **pflag StringSlice parsing.** Parse `--engines ""` and
  `--engines " a ,, b"` with `pflag.StringSlice` in scratch and report
  the exact slice values (the csv split decides whether a
  blank-after-trim value is present and detectable — the frozen cases
  pin both as exit 2).
- **`config.Resolve` against the state fixtures.** For a malformed
  file, a url-less file, and a file whose url is `"not a url"`:
  report whether Resolve resolves, and with what source. (The frozen
  "zero requests recorded" case depends on Resolve never dialling and
  on the state-url-invalid case resolving without doctor being able to
  dial.)
- **healthz via the real client.** `search.Healthz` against a
  `testutil` fake with `RespondHealthz(200)`: one request recorded to
  `/healthz`; against a closed server: false, zero requests. Confirms
  the recording the "exactly one request, no engine traffic" cases
  read.

Nothing repo-side is written by the probe — scratch only.

**Then write the frozen cases** into `internal/cli/doctor_test.go`, a
new file in package `cli_test`, in the existing test idioms
(`runCLI`/`decodeErr` from `internal/cli/cli_test.go`, the
`isolateConfigEnv` state-fixture idiom from
`internal/cli/config_test.go`, the fake-wiring idiom from
`internal/cli/search_test.go`; helpers local to the new file at its
top). Reference only symbols that exist today: `runCLI`, `decodeErr`,
`isolateConfigEnv`/`isolate`, `testutil.Start`/`RespondHealthz`/
`RespondSearch`/`Requests`, `state.DefaultPath` if needed for fixture
paths (the XDG dir from `isolateConfigEnv` plus `blip/instance.json`
is the measured idiom). Never reference `internal/cli` internals — the
CLI boundary (`runCLI`) is the whole surface. The frozen case list, by
name:

1. **offline healthy via `--url`** — `doctor --url <fake>` with
   `RespondHealthz(200)` and a canned `RespondSearch` installed (so any
   stray engine traffic is recorded and caught) → exit 0, single-line
   JSON on stdout, `{ok:true, url:<fake>, source:"flag",
   reachable:true, instance:null, problems:[]}`, and
   `version`/`limiter`/`public_instance`/`engines` **absent from the
   bytes** (assert their absence in the emitted bytes, not just a
   key-set), stderr empty, and the fake recorded **exactly one
   request, to `/healthz`** (no engine traffic offline). Pin the
   field order too: the task freezes the struct order
   `ok, url, source, reachable, instance, version, limiter,
   public_instance, problems, engines`, so the offline line's keys
   appear as `ok,url,source,reachable,instance,problems` — a
   byte-exact expected line for the known fixture is the strongest
   transcription.
2. **source env** — `BLIP_SEARXNG_URL=<fake>`, no flags, healthy →
   exit 0, `source:"env"`, `url` the env value.
3. **source state** — a five-key state file in the isolated XDG dir
   whose url points at the fake → exit 0, `source:"state"`,
   `instance` echoing the record: all five keys
   (`url`, `container_id`, `backend`, `version`, `started_at`) with
   `started_at` **byte-identical** to the fixture's (the measured
   round-trip value).
4. **`--url` overrides state** — same five-key file, plus
   `--url <fake>` → exit 0, `source:"flag"`, `url` the flag value,
   `instance` still echoing the record.
5. **no state file** — covered by case 1's `instance:null` with no
   problem; keep it as its own assertion or fold into case 1, your
   call, but the pin (instance null, no problem, exit 0) must exist.
6. **malformed state file** — `garbage` bytes in the state file,
   nothing else configured → exit 5, payload `problems` is exactly
   `[{code:"state.invalid"}]`, `instance:null`, stdout carries the
   payload (the findings are the payload), stderr empty.
7. **state file without a url** — a record with no `url` key →
   `state.invalid`, exit 5, likewise.
8. **state url `"not a url"`** — a five-key-shaped record whose url
   is `"not a url"` → problems `[{code:"state.invalid"}]`, exit 5,
   and **zero requests recorded** (no dial). Do not pin `url`/`source`
   values in this payload — the case line does not name them.
9. **unreachable** — server closed or `RespondHealthz(404)` (either,
   or both as subtests, your call) → exit 4, payload
   `reachable:false, ok:false` on stdout, **stderr empty** (no error
   object — the findings are the payload).
10. **nothing configured, no state file** — exit 4, stderr the
    `no_url` JSON error object, **stdout empty**.
11. **nothing configured + malformed state file** — exit 5, payload
    `{ok:false, url:null, source:null, reachable:false,
    instance:null, problems:[{code:"state.invalid"}]}` — the state
    problem is the diagnosis; `url` and `source` are **null, not
    omitted** (assert the nulls in the bytes or the decoded object's
    presence, your call, but the null must be pinned).
12. **positional arg** — `doctor foo` → exit 2, `invalid_flag`.
13. **`--engines a` without `--probe`** → exit 2, `invalid_flag`.
14. **`--all-engines` without `--probe`** → exit 2, `invalid_flag`.
15. **`--engines ""`** → exit 2, `invalid_flag`.
16. **`--engines " a ,, b"`** → exit 2, `invalid_flag` (blank after
    trim).
17. **bad `--url`** — `doctor --url=garbage` → exit 2,
    `invalid_flag` (the `checkURLFlag` idiom).
18. **unknown flag** — `doctor --bogus` → exit 2, `invalid_flag`.
19. **`--help`** — `doctor --help` → exit 0, stdout is text (never
    JSON), naming `--probe`, `--engines`, `--all-engines`; stderr
    empty.

Cases 12–18 may be table-driven where the shape repeats (all are
exit 2 + `invalid_flag`); the `--help` case stands apart. Cases 6–8
and 11 may likewise share a state-fixture table. `--probe`'s own flow
is **not** frozen here (task 3 replaces a transitional stub); no case
may run `--probe` and assert its message or payload.

**Freeze honesty — mandatory report.** After writing, run

    go test ./internal/cli/ -count=1 && go test ./... -count=1

plus `go build ./...`, `go vet ./...`, `gofmt -l .` (the project gate
minus the failing new cases). Against the current M1 stub, the
behavioural cases (1–11, 19) must fail for their intended reason. The
flag-error cases (13–17) and the unknown-flag case (18) will **pass**
against the stub — the stub's globals-only flagset already rejects
`--engines`/`--all-engines`/`--bogus` as unknown flags, and the bad
`--url` check is already wired — and case 10 passes because the stub
keeps the exit-4 hint. Report exactly which cases pass against the
stub and why, so the runner can judge the lock (they pin behaviour
that must survive the rewrite; a writer could otherwise silently drop
the flag rules). Confirm by inspection that no behavioural case can
pass against the stub.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task 2 section: the
  flags, the flow (state read precedes the unconfigured decision), the
  payload shape and this same case list.
- `DESIGN.md` §8 — the payload semantics (findings are the payload,
  the unconfigured exception), the exit order, the problem registry.
- `internal/cli/cli_test.go` — `runCLI`, `decodeErr`; the JSON-error
  assertion idiom.
- `internal/cli/config_test.go` — `isolateConfigEnv` and the
  state-file fixture idiom (mkdir `blip`, write `instance.json`).
- `internal/cli/search_test.go` — the fake-wiring idiom and the
  single-line JSON assertions.
- `internal/state/state.go` — `Instance`'s five json keys, `Load`'s
  error cases, `DefaultPath`.
- `internal/config/config.go` — `Resolve`'s precedence and its
  state fallback.
- `internal/testutil/testutil.go` — `Start`, `RespondHealthz`,
  `RespondSearch`, `Requests`.
- `internal/search/instance.go` — `Healthz`, for the scratch probe.

## Done when

- The scratch probe has measured every fact above, reported in your
  log with the numbers and the chosen `started_at` value.
- `internal/cli/doctor_test.go` carries all 19 cases in the existing
  test idioms, compiling against today's tree.
- Every behavioural case fails against the M1 stub for its intended
  reason; the flag-error cases' pass-against-stub status is reported
  case by case.
- The whole tree otherwise stays green: `go build ./...`,
  `go vet ./...`, `gofmt -l .` empty, `go test ./... -count=1` green
  outside the new file.
- Your log lists: the measured facts, any case you found
  unsatisfiable or ambiguous (report it — do not relax or invent),
  and the freeze-honesty report.

## Stop if

- A measured fact contradicts a frozen case (e.g. no `started_at`
  value round-trips byte-identically, or pflag's csv split makes
  `--engines " a ,, b"` undetectable) → stop, name the measurement,
  write nothing.
- The case list needs a decision the job does not cover → report it
  in the log under Blocked; never invent contract.
