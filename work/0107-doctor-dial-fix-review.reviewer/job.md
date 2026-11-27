---
agent: reviewer
files: []
---

## Why

Review of the task 2 fix diff (architect job 0091): the dial in
`blip doctor` re-keyed from the state file's url usability to the
resolved base's — the fix for review 0104's finding 2, pinned by
job 0105 as `TestDoctorStateNotAURLWithHealthyFlagURL`.

## Do

Read the patch at `/tmp/0107/diff.patch` (range `f3fd07bd55f98f8bd22999a2d0e1e16fb328ca91..b265dc9f83ae9b8ce030e2663bcf6cb041792ccf`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

Contract the patch must satisfy: the dial condition is
`resolved && usableHTTPURL(base)` — `stateURLUnusable` no longer
gates it, but `readDoctorState` still returns it and the unusable
state url still raises exactly one `state.invalid` problem with
`instance:nil` and no dial *when it is the resolved base* (frozen
case 8, `TestDoctorStateURLNotAURL`: zero requests). A usable
flag/env base is dialled regardless of any state problem
(`TestDoctorStateNotAURLWithHealthyFlagURL`, previously failing:
reachable true, one `/healthz` request, exit 5;
`TestDoctorMalformedStateWithHealthyFlagURL` likewise). The exit
switch is unchanged: 0 healthy; dialled and unreachable → 4, winning
over problems; problems → 5; the exit-4 `no_url` hint only when
nothing resolved and no state problem exists. No test changed; no
file but `internal/cli/doctor.go` touched.

Measured fact a corner's constructibility depends on (job 0102's
scratch probe): `config.Resolve` resolves a state url `"not a url"`
with source "state" and never dials; `search.Healthz` against
`"not a url"` records zero requests.

## Read

- `/tmp/0107/diff.patch` - the patch under review
- `internal/cli/doctor.go` - changed by the patch
- `internal/cli/doctor_test.go` - the contract: the fix pin, frozen
  case 8's zero-request pin, and the malformed-state pins that must
  stay green


## Done when
