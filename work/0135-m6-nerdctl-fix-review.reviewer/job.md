---
agent: reviewer
files: []
---

## Why

The fix for review finding 1 of job 0132: Start/Stop/Remove now map nerdctl's missing-container stderr to the NotFound sentinel (docker 404-parity, required by task 4's down which tolerates NotFound at every step), via a shared classifier over both measured phrases (inspect: "no such object"; start/stop/rm, measured on real nerdctl 2.4.2: "no such container"). The patch also drops allocationShaped's bare "bind:" marker (no measured real failure carries bind: without an allocation phrase — job 0133's green pin guards the name-clash single-invocation case).

## Do

Read the patch at `/tmp/0135/diff.patch` (range `acb9b55aa0c17e8f055eeaa41e3b188640bf56c6..19fcf751614801ea13cf9331faf75897328a7843`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0135/diff.patch` - the patch under review
- `internal/runtime/nerdctl.go` - changed by the patch
- internal/runtime/nerdctl_test.go - the contract


## Done when

- every in-scope constructible corner is either pinned or named in a finding with evidence
- no finding proposes editing a frozen test or a file outside the patch's scope

## Stop if

- the patch contradicts a frozen pin — name the pin and the evidence
