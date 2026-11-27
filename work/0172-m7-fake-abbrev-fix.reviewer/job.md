---
agent: reviewer
files: []
---

## Why


## Why

Cold audit of the M7 fix round: the Fake's Start/Stop/Remove now
resolve abbreviated ids through the same either-direction prefix
rule as Inspect, closing the reviewer's finding that `down`'s sweep
passed the listed 12-char id to exact-key lookups. The frozen pin
is `TestDownSweepsLabelledShortListedID`.

## Do

Read the patch at `/tmp/0172/diff.patch` (range `4069b8a63c4b66f59689243f5a0962301ff76863..69ee0fb61c6b538d9add0a3dd1a60c5075e4d43f`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0172/diff.patch` - the patch under review
- `internal/runtime/fake.go` - changed by the patch
- internal/instance/instance_test.go - the contract


## Done when

- every finding carries measured evidence and names the case or pin
  it breaks; at most five composed uncovered cases
