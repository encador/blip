---
status: done
---
## State
Done: both pinned cases fixed; all 24 cases in `internal/search/search_test.go`
green, full `./...` suite green, build/vet/gofmt clean. No test, fixture or
other package touched.
Blocked: -

## Work
- read: `work/0019-fix-review-0018.worker/job.md` - the task.
- read: `internal/search/search.go` - the 2xx usability check
  (`rawEnvelope`, `Do`) to find why `"results":null` passed.
- read: `internal/search/sanitise.go` - `ansiRE`, the CSI/OSC matcher.
- read: `internal/search/search_test.go` (the two pinned cases at 523-542 and
  606-621, plus the neighbouring ANSI/sanitising cases at 155-219 and
  460-521) - to see the required outputs and which green cases the ANSI change
  could regress. Beyond `## Read` only in that it covers the ANSI-adjacent
  green cases I had to prove untouched, not other files.
- changed: `internal/search/search.go` - added `bytes` import and a
  `usableResults` helper; the 2xx gate now requires a present, non-null
  `results` RawMessage (`bytes.TrimSpace` + compare to `null`). A `null` value
  decodes into `json.RawMessage` as the four bytes `null` (not nil) and then
  unmarshals into a nil slice without error, which is why the old
  `raw.Results == nil` presence check let it through. Wrong shapes are still
  rejected by the existing `json.Unmarshal` into `[]rawResult`; `[]` still
  yields an empty envelope (TestZeroResults green).
- changed: `internal/search/sanitise.go` - made the CSI final byte optional
  (`[@-~]?`) in `ansiRE` and documented why: an unterminated CSI has no final
  byte, so it consumes parameters to the end of the text and nothing leaks.
  Terminated sequences are matched exactly as before, because the optional
  final byte is greedy and is consumed whenever one is present.
- ran: `go test ./internal/search/ -count=1 -run 'TestResultsNullIsUnreachable|TestUnterminatedCSISwallowsTail|TestZeroResults|TestC1CSIIsStripped|TestSanitising' -v` before the fix -> 5 run: the two pinned cases failed
  (`search_test.go:536: 200 with "results":null: no error, want unreachable`;
  `search_test.go:619: content "fl31", want "fl"`), the three green controls
  passed.
- ran: `go test ./internal/search/ -count=1 -v` -> PASS, 24 top-level cases
  (including both pinned ones and the ANSI neighbours `TestSanitising` and
  `TestC1CSIIsStripped`), `ok github.com/encador/blip/internal/search 0.012s`.
- ran: `go test ./... -count=1` -> all packages ok
  (cli, config, egress, search, state; three `[no test files]` packages).
- ran: `go build ./...` -> clean.
- ran: `go vet ./...` -> clean.
- ran: `gofmt -l .` -> no output (clean).
