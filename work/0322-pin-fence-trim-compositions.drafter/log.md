---
status: working
---
## State
Base: 1c97b7fc70a45214064692240dbeaf4b521dbc27
Done: Both cases pinned in internal/read/extract_test.go, measured through read.Extract/read.ExtractView; two intended reds only, no other package failures, vet/gofmt/build clean.
Blocked: -
## Work
- read: `work/0322-pin-fence-trim-compositions.drafter/{job,log}.md`, `work/0315-raw-line-fences.runner/log.md`, `work/0316-raw-line-fence-pins.drafter/job.md`, `work/0319-pin-fence-review-edges.drafter/{job,log}.md`, `internal/read/{extract,rank,slug,views}.go`, `internal/read/extract_test.go` (full fence/cap pin region and helpers), `/tmp/0315/base/internal/read/{rank,slug}.go`.
- changed: `internal/read/extract_test.go` - added the job 0322 section with `TestExtractForFenceMarkerProseTrim` (case A) and `TestExtractCapIndentedInlineSpanKeepsIndent` (case B) after the 0319 pins, no existing pin touched.
- ran: scratch `TestScratchMeasure0322` through the candidate -> fixture lint, candidate baseline A content="    Keep this opening paragraph.\n    ```\n\nTail text\n" chars=52 truncated=false outline=[] sections=[{ 0 51}]; B content="```long inline\n\n… 128 chars omitted\n" chars=36 truncated=true outline=[] sections=[], body 147 runes. Both cases produce one ranked passage / empty outline / within-item marker as their lines assume; the differing compositions are the intended reds.
- ran: `go test ./internal/read -run 'TestExtractForFenceMarkerProseTrim|TestExtractCapIndentedInlineSpanKeepsIndent' -count=1 -v` -> A fails "content \"    Keep this opening paragraph.…\" want exactly \"Keep this opening paragraph.…\"" (candidate adds the first prose line's four spaces); B fails "content first line \"```long inline\", want the rune-cut prefix \"    ```long inl\"" (candidate strips the indent and synthesizes a fence). Both red for the case lines' reasons.
- ran: `go test ./internal/read -count=1` -> only the two new pins fail; every existing check in the package passes.
- ran: `go vet ./... && gofmt -l . && go build ./...` -> clean (no vet output, no gofmt hit, build OK).
- ran: base overlay measurement on `/tmp/0315/base` (`go test -overlay=/tmp/0315/overlay0322.json`) -> A content="Keep this opening paragraph.\n    ```\n\nTail text\n" chars=48, exactly the pinned want; B content="```long inline\n\n… 128 chars omitted\n" (unindented on base too, so B's green comes from the delivery fix the runner decision names, not from base).
