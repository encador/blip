---
agent: writer
files:
  - internal/cli/doctor.go
---

# 0113 — fix the `--probe` exit for no-dial runs (job 0091, task 3)

## Why

Review 0111's accepted finding, pinned by drafter 0112 as
`TestDoctorProbeNothingConfiguredMalformedState` (currently failing
as intended): under `--probe`, the exit switch's `case *probe` branch
returns `exitNoConfig` (4) on every `!probing` run, so a no-dial run
whose diagnosis is a state finding exits 4 — while the identical
input without `--probe` is pinned to exit 5
(`TestDoctorNothingConfiguredMalformedState`, and
`TestDoctorStateURLNotAURL` for the unusable-state-url base). The
code's own comment says it: "with no dial, a state finding is exit
5."

## Do

Re-key the exit switch in `runDoctor` (and only there) so the exit
rules are the same with and without `--probe`: 0 healthy;
**dialled and unreachable → 4, winning over problems**;
problems found **or a probed engine failed** → 5 (a failed engine
only exists under `--probe`, and an offline problem riding a healthy
probe is still 5); anything else → 4. The `case *probe` branch with
its `!probing → exitNoConfig` arm goes away entirely — the single
switch handles both, with the failed-engine condition folded in
(the existing `enginesOK` bool). Nothing else changes: the argument
rules, the payload build, the probe flow order, `doctorUsage`, the
offline bytes — all stay exactly as they are, and every pinned case
must stay green.

The failing pin's fixture, for your own verification: a garbage
state file, nothing else configured, `doctor --probe` → exit 5,
payload with one `state.invalid` problem, `reachable:false`,
`url`/`source` null, the four probe-only keys absent, zero requests.
The neighbouring compositions the fix must not break (all pinned
green today): `--probe` + a healthy fake → 0;
`--probe` + unreachable (healthz 404 or closed port) → 4, no
`/config` request (`TestDoctorProbeUnreachable`,
`TestDoctorUnreachableWinsOverStateProblem`);
`--probe` + resolved-but-unusable base with no state problem → 4
(`TestDoctorUnusableEnvURL`'s `--probe` analog, unpinned, must stay
4); `--probe` + preflight or `/config` failure → 5; a failed engine
→ 5 (`TestDoctorProbeEngineUnresponsive`).

## Read

- `internal/cli/doctor.go` — the exit switch, `probing`, `enginesOK`.
- `internal/cli/doctor_test.go` — the failing pin
  `TestDoctorProbeNothingConfiguredMalformedState` and the pinned
  cases the fix must keep green (the 18 `--probe` cases, the offline
  pins, `TestDoctorUnreachableWinsOverStateProblem`).

## Done when

- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  green on your own run — the failing pin included.
- No behaviour change beyond the exit codes of no-dial `--probe`
  runs with a state finding: the offline cases and the probe cases
  are all byte-for-byte what they were.
- Your log records the commands and results.

## Stop if

- Making the pin green requires touching anything but the exit
  switch in `internal/cli/doctor.go` → stop and report it.
- A pinned case fails for a reason the fix does not explain → stop,
  record the commands and the failure; do not widen the change.
