---
status: done
---
## State
Done: all three pinned failures fixed without touching tests; `go test ./internal/search/ -count=1` passes all 18 top-level cases, and `go test ./... -count=1`, `go build ./...`, `go vet ./...`, `gofmt -l .` are clean.
Blocked: -
## Work
- read: `work/0017-fix-review-0016.worker/job.md` - task instructions.
- read: `internal/search/search_test.go` - the three failing cases and the green cases that constrain the changes.
- read: `internal/search/sanitise.go` - current tag regex and ANSI/control passes.
- read: `internal/search/search.go` - response decode path and `rawEnvelope`.
- read: `DESIGN.md` §12 (lines 448-478) - mature-library rule for attacker-controlled HTML, x/net/html risk note.
- read: `go.mod` via shell - confirms `golang.org/x/net v0.63.0` is already a direct dependency.
- ran: `go test ./internal/search/ -count=1` before changes -> 3 failures: `TestNonSearchJSON200IsUnreachable` (body `{}`), `TestTagWithQuotedGTStrips` (got `See b">link here`), `TestC1CSIIsStripped` (got `fl31mred text`).
- changed: `internal/search/search.go` - `rawEnvelope.Results` is now `json.RawMessage`; a 2xx is usable only when that key is present (non-nil), then the raw value is unmarshalled into `[]rawResult`. `{}`, `null` and `{"query":"x"}` now give `KindUnreachable`; `"results": []` stays an empty successful search.
- changed: `internal/search/sanitise.go` - replaced `tagRE` with `stripTags`, a `golang.org/x/net/html` tokenizer loop that emits only `TextToken` raw bytes (comments and all other tokens skipped). Raw rather than `Text()` keeps entity decoding to exactly one pass in `html.UnescapeString`, preserving the old order and the escaped-tag/bare-`<` properties. Extended `ansiRE` to match C1 CSI introduced by U+009B alongside ESC CSI, so parameters and final byte are removed as one sequence.
- ran: `go test ./internal/search/ -count=1` -> `ok github.com/encador/blip/internal/search 0.010s` (18 top-level cases, 20 including subtests, all PASS).
- ran: `go build ./...` -> no output (success).
- ran: `go vet ./...` -> no output (success).
- ran: `gofmt -l .` -> no output (clean).
- ran: `go test ./... -count=1` -> all packages ok (`internal/cli`, `internal/config`, `internal/egress`, `internal/search`, `internal/state`), no failures.
