---
agent: writer
files:
  - internal/instance/down.go
---

## Why

The first fix round of task 4 (runner 0150): review 0153 found
down's sweep aborts at the first backend failure, and the
recorded-container branch returns before the state delete and the
label sweep. Drafter 0154 froze the cases; two red pins on the
current tree, everything else green. Only `internal/instance/down.go`
changes.

## Do

Make `down` the universal cleaner it is pinned to be — best-effort
through and through, reporting the first failure after attempting
everything:

1. **The sweep attempts every labelled container**
   (`TestDownSweepBestEffortAcrossContainers`): a stop or remove
   failure on one id must not skip the rest; attempt stop+remove of
   every id, remember the first failure, render it as the 4
   `runtime_error` object only after the loop. NotFound tolerance
   unchanged.
2. **A recorded-container failure does not strand the record or the
   sweep** (`TestDownRecordedFailureStillCleans`): a failed
   stop/remove of the recorded container still deletes
   `instance.json` (an absent file stays fine, a failed delete is
   still `runtime_error` 4) and still runs the label sweep; the
   first failure among recorded/sweep ops is the one reported, one
   JSON object, exit 4. Success at every step stays exit 0 with no
   JSON on stderr.

Keep the §9 order (recorded container, state delete, sweep), the
plain-text mutation lines, the `-t 5` stop and Up's shared
`stopAndRemove`. Do not touch `instance.go` or the CLI files; the
two CLI pins 0154 added are already green. Run the whole-tree gate
after: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1` fully green. Do not commit; report per Done when.

## Read

- `internal/instance/instance_test.go` — the two red pins and the
  green down cases that must stay green
- `internal/instance/down.go` — the flow under fix
- `work/0153-m6-down-cli-review.reviewer/log.md`,
  `work/0154-m6-down-cli-review-pins.drafter/log.md`

## Done when

- both pins green, gate fully green, no other behaviour changed
- your log records the fix per point

## Stop if

- a green case would have to change — report the contradiction
