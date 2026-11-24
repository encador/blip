---
status: done
---
## State
Done: both pinned failures fixed; all 27 cases in `internal/search/search_test.go` pass, full `go test ./...` green, build/vet/gofmt clean. No test, testutil or egress file touched.
Blocked: -
## Work
- read: work/0021-fix-review-0020.worker/job.md - the task
- read: internal/search/sanitise.go - `ansiRE` is the first fix target
- read: internal/search/search.go - `rawEnvelope` / `usableResults` are the second
- read: internal/search/search_test.go - the two pinned cases plus every ANSI, results-key and JSON-shape neighbour they could regress (`TestSanitising`, `TestC1CSIIsStripped`, `TestUnterminatedCSISwallowsTail`, `TestResultsNullIsUnreachable`, `TestResultsWrongShapeIsUnreachable`, `TestWhitespaceAroundNullResultsIsUnreachable`, `TestNonSearchJSON200IsUnreachable`, `TestHTMLOnly200IsUnreachable`)
- changed: internal/search/sanitise.go - CSI tail is now `(?:[@-~]|[\s\S]*)`: the final byte is preferred (Go regexp is leftmost-first, so the ordered alternation commits to it), and only when no final byte follows the parameters/intermediates does the sequence consume the rest of the text. Terminated cases are untouched because `[@-~]` matches first; `TestC1CSIIsStripped` (`fl\u009b31mred text` → `flred text`) and `fl\x1b[31` → `fl` still pass. The three new cases (`é`, `文`, entity-decoded `é`) now yield `fl`/`a`/`fl`. Comment rewritten to state the terminal semantics.
- changed: internal/search/search.go - dropped `Results json.RawMessage` from `rawEnvelope` (the case-insensitive struct tag was the bug), read the body once with `io.ReadAll`, and added `resultsValue(body)`: unmarshal into `map[string]json.RawMessage`, then require the literal `"results"` key and `usableResults` (present, non-null). `usableResults` kept unchanged and now called from `resultsValue`; `rawEnvelope` still decodes `query`/`unresponsive_engines` leniently, so no other field's behaviour changed. `{"Results":[]}` now returns `KindUnreachable`.
- note: two unmarshals of the body (map probe, then `rawEnvelope`) plus one of the results value; chosen over a custom `UnmarshalJSON` to keep the diff small. No new dependencies.
- ran: `gofmt -l .` -> no output (clean)
- ran: `go build ./...` -> clean
- ran: `go vet ./...` -> clean
- ran: `go test ./internal/search/ -count=1 -v` -> PASS, `ok github.com/encador/blip/internal/search 0.013s`; `--- PASS` count = 27, including `TestUnterminatedCSIConsumesTrailingText` (all 4 subtests) and `TestResultsKeyIsCaseSensitive`
- ran: `go test ./... -count=1` -> all packages ok: cli, config, egress, search, state; no test files for blip, build, testutil
