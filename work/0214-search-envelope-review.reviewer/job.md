---
agent: reviewer
files: []
---

## Why


## Do

Read the patch at `/tmp/0214/diff.patch` (range `c5dcbc2168b89d82dfa9d17d0bc7ceba5dc132a8..ef587f4aac8a155780eb5cfcdd7ff11ca4352f54`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1; grep -rn Score internal/search/ (no production-file hits)`


## Read

- `/tmp/0214/diff.patch` - the patch under review
- `internal/search/sanitise.go` - changed by the patch
- `internal/search/search.go` - changed by the patch
- internal/search/search_test.go - the contract


## Done when
