---
status: done
---
## State
Done: `failAs`'s `json.Marshal` error branch in `internal/cli/cli.go` no longer emits text; it writes a hand-built single-line JSON object. Acceptance (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`, plus `grep -n '"blip:' internal/cli/cli.go`) passes, grep empty. Frozen suite green before and after, same package set.
Blocked: -
## Work
- read: internal/cli/cli.go - failAs (line 74) and the errorPayload/errorBody structs (lines 55-66)
- read: DESIGN.md §3 (lines 60-100) - errors always a single-line JSON object; warnings stay text; "the mode does not exist"
- changed: internal/cli/cli.go - failAs's unreachable `json.Marshal` error branch now prints `{"error":{"code":<code>,"message":"blip internal: error rendering failed"}}` instead of `blip: <message>`; code goes through %q so it stays a JSON string, message is fixed text. Comment records why the branch is unreachable. No other line touched; the success path (`fmt.Fprintf(stderr, "%s\n", payload)`) is byte-identical and warnings in search.go are untouched.
- ran: baseline before the change, `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> all ok (cli, config, egress, search, state); no gofmt output
- ran: after the change, `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, same packages ok (cli 0.014s, config 0.002s, egress 0.006s, search 0.016s, state 0.004s), no gofmt output
- ran: `grep -n '"blip:' internal/cli/cli.go` -> no output, exit 1 (empty, as required)
- ran: `grep -n 'blip: ' internal/cli/*.go` -> only search.go:205 and search.go:211 warnings (plus their test expectations); no `blip: ` left in cli.go
- ran: scratch check in /tmp/0036-fix-review-0035 (a throwaway program, not added to the repo): formatted the new fallback with each of the five error-code constants and checked `json.Valid` -> valid=true for all five, confirming the replacement line is itself valid single-line JSON
- note: no test reaches the branch (marshalling a struct of two strings cannot fail), so no test was added or needed; no reachable output byte changes.
