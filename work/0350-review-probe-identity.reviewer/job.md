---
agent: reviewer
files: []
---

## Why

Decoded Config engine names are exact identity; keep body order and enabled bit, existing usability and 8 MiB cap. Doctor's default set is enabled, all set includes disabled, and explicit names (parsed and trimmed by existing rules) override all and match exact decoded names, including disabled. Unknown names fail after config and before preflight. Probe sends full name and matches only its exact unresponsive entry. Only displayed names/reasons have 500-rune markerless cap; duplicate displayed rows are intentional. Preserve JSON envelope, explicit null on success, exit taxonomy, request order, budgets, offline and ordinary search behaviour. No new flags, fields, or dependencies.

Measured: exactly 8,388,608-byte Config contains 8,388,319-rune name, and 501-rune enabled name precedes disabled brave in second Config fixture. CLI fixture has 500×é shared unadvertised prefix and 501-rune A/B (enabled/disabled), healthz 204, empty results preflight without failures, engine responses always list full A with 501×界. Seven pins failed solely on identity loss at base (two Config names returned as 500; five CLI exits 0/0/2/2/0); exact expected exits 5/5/5/0/2 and both lengths fully retained on candidate, complete project gate green and no formatter hits. CLI pins verify decoded trace with full values, distinct health/enable despite duplicate echoes, reason cap, explicit null success, and no /search on prefix rejection. Review only listed patch/source/tests; no plan or worker logs needed.

## Do

Review `8f693b626733e7450e9ea13030886c4d15c896b1..4eec5e6a654a9346c163a607a7ed0bb4bc1d04f9` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0346/pi-reviewer-0350-9e_k8c9z/diff.patch` - patch
- `internal/search/instance.go` - source at review head
- `internal/cli/doctor.go` - source at review head
- `internal/search/search_test.go` - frozen test at review head
- `internal/cli/doctor_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
