---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0118 — pin the preflight entry-shape guard (job 0091, review 0117's accepted finding)

Architect job 0091 (`work/0091-m5-doctor.architect/`), follow-on of
task 3. Review 0117 of the results-shape guard (commit bd2e96c)
returned an accepted finding, runner-adjudicated: the contract line
(DESIGN §8, the ddd9c68 pin) says the preflight owns body usability
under **M2's `results`-key rules**, and names "`search.Do`'s step"
for the unmarshal — which in `search.Do` is the decode of the raw
results value into the **results list** (`[]rawResult`,
`internal/search/search.go`, the step whose entry-level type errors
fail as `KindUnreachable`). The shipped guard decodes into
`[]json.RawMessage` instead: a 2xx body like
`{"results":[1,"x"]}` — the results key present, non-null, a list,
but with entries no search result can be — passes today's preflight
while `search.Do` rejects the same body as unreachable. That is the
same inconsistency the follow-on exists to close, one level down.

You **append** one pin to the existing
`internal/cli/doctor_test.go`; you may not touch any existing case,
helper or comment, and you may not write implementation code. The
pin is expected to **fail against today's tree** — that is its
point: it freezes the behaviour the current guard gets wrong, so
record the observed behaviour.

## The case

**Preflight 200 with wrongly-shaped results entries.** Fixture: the
`respondDoctorPaths` idiom with `/healthz` 200, the measured
three-engine `/config` 200, and a `/search` handler answering 200
with body `{"results":[1,"x"]}` — the results key present, non-null,
a list, but entries a `search.Do` results decode rejects. `doctor
--probe --url <fake>` → exit **5**, payload problems exactly
`[{code:"search.unavailable"}]`, `engines` present as `[]`, the
three scalar keys (`version`/`limiter`/`public_instance`) present in
the bytes (the `/config` read succeeded), stderr empty, and the
fake recorded **zero per-engine probe requests** (`doctorProbeRecorded`;
a preflight failure aborts before probes). The neighbours
`TestDoctorProbePreflightWrongShapeResults` (the non-list value) and
`TestDoctorProbePreflightUnusableBody` (no results key) are the
idiom this pin sits beside — same helpers, same assertions, only
the body differs.

## Do

Measure in scratch `/tmp/0118/` first (the scratch-module idiom of
jobs 0115/0112: a module copy of the repo's `internal/` with a
`measure_test.go`, never repo test copies), and report:

- **the gap.** Today's `search.Preflight` against a fake serving
  200 `{"results":[1,"x"]}`: report that it returns nil (the
  `[]json.RawMessage` decode accepts any JSON entries), and that
  `search.Do` on the same body returns `KindUnreachable` (the
  `[]rawResult` decode rejects the entries). Report today's full
  `doctor --probe` run against that body: the preflight passes, the
  engine probes run and succeed on it (`Probe` counts raw entries),
  so today's exit is 0 with engines populated — the pin's intended
  failure.
- **satisfiability.** The same scratch run with the guard's target
  changed to `[]rawResult` in the scratch copy of `Preflight`
  (scratch only, the repo fix is the next job's): report the doctor
  run now exits 5 with problems `[{code:"search.unavailable"}]`,
  `engines []`, and no probe requests recorded, so the pin's every
  assertion is satisfied by the guarded behaviour.

Then append the pin in the existing idioms and run the
freeze-honesty check:

    go test ./internal/cli/ -count=1 && go test ./... -count=1

plus `go build ./...`, `go vet ./...`, `gofmt -l .`. The new pin
must fail for its intended reason (the entry-shaped body passes the
current guard); every pre-existing test — the 48 doctor pins
included — must stay green. Report the case → test-function map and
the observed behaviour.

## Read

- `work/0117-preflight-shape-review.reviewer/log.md` — the accepted
  finding (finding 1) and uncovered case 1 this pin transcribes.
- `internal/cli/doctor_test.go` — the neighbours
  (`TestDoctorProbePreflightWrongShapeResults`,
  `TestDoctorProbePreflightUnusableBody`) and the probe helpers
  (`respondDoctorPaths`, `respondDoctorSearch`,
  `doctorProbeConfigBody`, `decodeDoctorProbePayload`,
  `wantOneDoctorProbeProblem`, `wantDoctorProbeEnginesEmpty`,
  `wantDoctorProbeScalarKeys`, `doctorProbeRecorded`).
- `internal/search/instance.go` — today's `Preflight`: the
  `[]json.RawMessage` decode that accepts any entries.
- `internal/search/search.go` — `search.Do`'s `[]rawResult` decode,
  the M2 step the preflight must match, and `rawResult` itself.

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
