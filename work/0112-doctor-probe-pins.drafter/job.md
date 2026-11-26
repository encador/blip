---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

# 0112 — pin review 0111's accepted finding and trim case (job 0091, task 3)

Architect job 0091, task 3. Review 0111 of the `--probe` diff
(`d2d0db3..34cb7b8`) returned one accepted finding and five uncovered
cases; the runner's triage pins two of them (the finding's rule as
one representative, and the trim case) and discards three as pure
compositions. You **append** two pins to the existing
`internal/cli/doctor_test.go`; you may not touch any existing case,
helper or comment, and you may not write implementation code. Both
pins are expected to **fail against today's tree** — that is their
point: they freeze behaviour the current implementation gets wrong or
unpinned, so record the observed behaviour per pin.

## The two cases

1. **No-dial state finding under `--probe` exits 5, not 4**
   (review finding, runner-adjudicated representative). Fixture: the
   isolated XDG dir with a `garbage` state file, nothing else
   configured (no env, no flag), a healthy fake started so any stray
   dial would be recorded. `doctor --probe` → exit **5**, payload on
   stdout carrying exactly one `state.invalid` problem,
   `reachable:false`, `ok:false`, `url` and `source` **null, not
   omitted**, the four probe-only keys
   (`version`/`limiter`/`public_instance`/`engines`) **absent from the
   bytes** (no `/config` was read — nothing was dialled), stderr
   empty, and the fake recorded **zero requests**. This is the
   `--probe` analog of the frozen offline pin
   `TestDoctorNothingConfiguredMalformedState` (same fixture without
   `--probe` exits 5): with no dial, a state finding is exit 5
   whether or not `--probe` was passed; 4 is for an unreachable
   instance (or the unconfigured hint, which this is not — the state
   finding is the diagnosis). Today's code exits 4 here — the pin
   fails as intended; record the observed exit.

2. **A padded `--engines` name is trimmed, matched and probed**
   (review uncovered case 3, accepted). Fixture: the healthy
   three-engine probe fake (`startDoctorProbeFake`). `doctor --probe
   --engines " duckduckgo "` (leading and trailing spaces around the
   second enabled engine) → exit **0**, payload carries exactly one
   engines entry, named `duckduckgo` (the trimmed name),
   `enabled:true`, `ok:true`, and the fake recorded exactly one probe
   `/search` request with `engines=duckduckgo` — the trimmed value.
   DESIGN §8: "`--engines` values are trimmed"; the frozen
   blank-after-trim case pins only the negative half, so this pins
   the positive one.

## Do

Measure the fixtures in scratch `/tmp/0112/` first (the state
fixture through the real `state.Load` and `config.Resolve` idiom is
already pinned by the offline cases — reuse `writeDoctorState(t,
dir, "garbage")` and the existing helpers; confirm
`config.Resolve("")` resolves nothing for the garbage file so the
run has no base to dial, and that pflag passes `--engines " duckduckgo
"` through with its padding intact for the doctor code to trim).
Report the measured facts, append the two cases in the existing
idioms, run the freeze-honesty check:

    go test ./internal/cli/ -count=1 && go test ./... -count=1

plus `go build ./...`, `go vet ./...`, `gofmt -l .`. Both new pins
must fail for their intended reasons (pin 1: exit 4 observed, want 5;
pin 2: name the observed behaviour — the current code already trims
in `doctorProbeSet`, so pin 2 may pass against today's tree; if so,
report it as a green lock like the argument-rule pins, with the
observed values). Every pre-existing test must stay green. Report
the case → test-function map and each pin's observed behaviour.

## Read

- `work/0111-doctor-probe-review.reviewer/log.md` — the finding and
  uncovered case 3 these pins transcribe.
- `internal/cli/doctor_test.go` — the existing pins, the probe
  fixtures (`startDoctorProbeFake`, `doctorProbe*` helpers) and the
  offline pin `TestDoctorNothingConfiguredMalformedState` this pin 1
  mirrors under `--probe`.
- `internal/cli/doctor.go` — today's exit switch (the `case *probe`
  branch the finding names) and `doctorProbeSet`'s trimming.
- `DESIGN.md` §8 — the exit order and the trim rule.
- `internal/config/config.go` — `Resolve` for the scratch probe.

## Done when

- Both pins appended in the existing idioms, compiling against
  today's tree; every pre-existing test untouched and green.
- Pin 1 fails for its intended reason (observed exit 4, want 5);
  pin 2's status against today's tree is reported (expected: green
  lock with the observed values).
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean; the suite
  otherwise green.
- Your log reports the measured facts and the per-pin observed
  behaviour.

## Stop if

- A measured fact contradicts a pin's expected outcome in a way the
  case line does not cover → stop, name the measurement, write
  nothing.
- The case list needs a decision DESIGN §8 does not cover → report
  it in the log under Blocked; never invent contract.
