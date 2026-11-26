---
agent: reviewer
files: []
---

## Why

Review of the fix diff for review 0111's accepted finding (architect
job 0091, task 3): the `--probe` exit switch in `runDoctor` re-keyed
so a no-dial run with a state finding exits 5 under `--probe` as it
does offline — pinned by drafter 0112 as
`TestDoctorProbeNothingConfiguredMalformedState`.

## Do

Read the patch at `/tmp/0114/diff.patch` (range `4eda7052aa58b0ee3054dc1782edacc4341e9a16..e0b626a05b5fdc22d891950d3c0fe5f626a17958`). Judge the change
against the contract below; every finding with evidence, up to five
composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

**The contract the patch must satisfy.** The exit rules are identical
with and without `--probe`, plus one probe-only condition: 0
healthy; a **dialled** and unreachable instance → 4, winning over
problems (the payload carries both); problems found **or a probed
engine failed** → 5 — a failed engine only exists under `--probe`,
and an offline problem riding a healthy probe is still 5; everything
else → 4. With no dial, a state finding is exit 5 (the pinned
offline rule, now also the `--probe` rule); the unconfigured hint
(nothing resolved, no state finding → exit-4 `no_url` on stderr, no
payload) is decided earlier and untouched. Beyond the exit switch
nothing may change: the argument rules, the payload build and its
frozen key order, the probe flow order (`/healthz` → `/config` →
name validation → preflight → sequential probes), `doctorUsage` and
the offline bytes are all frozen by the 45 doctor cases in
`internal/cli/doctor_test.go`. Notably pinned green and expected
unchanged: unreachable + `--probe` → 4 with no `/config` request
(`TestDoctorProbeUnreachable`); unreachable + state problem → 4
(`TestDoctorUnreachableWinsOverStateProblem`); a failed engine → 5
(`TestDoctorProbeEngineUnresponsive`); a state problem riding a
healthy probe → 5 (`TestDoctorProbeMalformedStateWithHealthyProbe`).

## Read

- `/tmp/0114/diff.patch` - the patch under review
- `internal/cli/doctor.go` - changed by the patch
- internal/cli/doctor_test.go - the contract


## Done when
