---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0115 — pin the preflight results-shape guard (job 0091, follow-on of task 3)

Architect job 0091 (`work/0091-m5-doctor.architect/`), a small
follow-on of the accepted task 3. The contract line (DESIGN §8, the
ddd9c68 pin): the preflight owns body usability under **M2's
`results`-key rules** — M2's rules are two steps, the key probe
(`resultsValue`: present, non-null, exact lowercase spelling) **and**
the unmarshal of the raw value into the results list (`search.Do`'s
step). The shipped `search.Preflight`
(`internal/search/instance.go`) does only the probe: a 2xx body like
`{"results":5}` — results key present, non-null, wrongly shaped —
passes the preflight today. No real SearXNG emits such a body, but
the contract line is the contract; the fix job that follows yours
adds the unmarshal step to `Preflight` alone (`search.Do`, `Config`,
`Probe` and every existing pin stay untouched).

You **append** one pin to the existing
`internal/cli/doctor_test.go`; you may not touch any existing case,
helper or comment, and you may not write implementation code. The
pin is expected to **fail against today's tree** — that is its
point: it freezes the behaviour the current preflight gets wrong, so
record the observed behaviour.

## The case

**Preflight 200 with a wrongly-shaped results value.** Fixture: the
`respondDoctorPaths` idiom with `/healthz` 200, the measured
three-engine `/config` 200, and a `/search` handler answering 200
with body `{"results":5}` — the results key present, non-null, but
not a list. `doctor --probe --url <fake>` → exit **5**, payload
problems exactly `[{code:"search.unavailable"}]`, `engines` present
as `[]`, the three scalar keys (`version`/`limiter`/
`public_instance`) present in the bytes (the `/config` read
succeeded), stderr empty, and the fake recorded **zero per-engine
probe requests** (reuse `doctorProbeRecorded`; a preflight failure
aborts before probes). The existing neighbours
`TestDoctorProbePreflightUnusableBody` (no results key) and
`TestDoctorProbePreflightServerError` (500) are the idiom this pin
sits beside — same helpers, same assertions, only the body differs.

## Do

Measure in scratch `/tmp/0115/` first (the scratch-module idiom of
jobs 0109/0112: a module copy of the repo's `internal/` with a
`measure_test.go`, never repo test copies), and report:

- **the gap.** Today's `search.Preflight` against a fake serving
  200 `{"results":5}`: report that it returns nil (the body passes),
  and that the doctor run that follows records per-engine probe
  requests against that same body — the pin's intended failure.
  Report the observed exit and payload shape of today's full
  `doctor --probe` run (the probes each fail their own unmarshal, so
  today's exit and engines differ from the pin's want).
- **satisfiability.** The same scratch run with the guard appended
  to the scratch copy of `Preflight` (unmarshal the raw results
  value into a list; failure → `KindUnreachable` — scratch only, the
  repo fix is the next job's): report the doctor run now exits 5
  with problems `[{search.unavailable"}]`, `engines []`, and no
  probe requests recorded, so the pin's every assertion is
  satisfied by the guarded behaviour.

Then append the pin in the existing idioms and run the
freeze-honesty check:

    go test ./internal/cli/ -count=1 && go test ./... -count=1

plus `go build ./...`, `go vet ./...`, `gofmt -l .`. The new pin
must fail for its intended reason (the unguarded preflight passes a
non-list results value); every pre-existing test — the 47 doctor
pins included — must stay green. Report the case → test-function
map and the observed behaviour.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task contract and
  phase 0; DESIGN §8's preflight line this pin enforces.
- `internal/cli/doctor_test.go` — cases 11–13
  (`TestDoctorProbePreflightForbidden`/`ServerError`/
  `UnusableBody`) as the idiom to sit beside, and the probe helpers
  (`respondDoctorPaths`, `respondDoctorSearch`,
  `doctorProbeConfigBody`, `decodeDoctorProbePayload`,
  `wantOneDoctorProbeProblem`, `wantDoctorProbeEnginesEmpty`,
  `wantDoctorProbeScalarKeys`, `doctorProbeRecorded`).
- `internal/search/instance.go` — today's `Preflight`: the
  `resultsValue` probe that stops one step short.
- `internal/search/search.go` — `resultsValue` and `search.Do`'s
  unmarshal step, the M2 rules the preflight must match.

## Done when

- The scratch run has measured the gap and the guarded behaviour,
  both reported in your log.
- The pin appended in the existing idioms, compiling against
  today's tree; every pre-existing test untouched and green.
- The pin fails for its intended reason; the observed behaviour is
  reported.
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean;
  `go test ./... -count=1` green outside the new pin.

## Stop if

- A measured fact contradicts the case line → stop, name the
  measurement, write nothing.
- The case needs a decision DESIGN §8 does not cover → report it in
  the log under Blocked; never invent contract.
