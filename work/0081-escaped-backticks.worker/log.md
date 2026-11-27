---
status: done
---
## State
Done: `TestExtractForEscapedBackticksNotSpans` green, full suite green, `go build ./... && go vet ./... && gofmt -l .` clean. Only `internal/read/rank.go` changed; no test touched.
Blocked: -
## Work
- read: work/0081-escaped-backticks.worker/job.md - the task itself.
- read: internal/read/rank.go - `stripDestinations`, `codeSpanEnd` (the only place the span rule is applied to prose).
- read: internal/read/extract_test.go (around lines 1856-2120) - the failing `TestExtractForEscapedBackticksNotSpans` contract and the green `TestExtractForInlineCodeSpansScore`/`TestExtractForCodeTextScores` neighbours.
- read: internal/read/slug.go (grep `escapable`, lines 162-166, 234, 370) - the escape-consumption idiom the job points at.
- ran: `go test ./internal/read -run 'TestExtractForEscapedBackticksNotSpans|TestExtractForInlineCodeSpansScore|TestExtractForCodeTextScores' -count=1` -> FAIL before the fix, only `TestExtractForEscapedBackticksNotSpans` (`extract_test.go:2106: error is not *read.Error: <nil>`), the two span pins green.
- changed: internal/read/rank.go - `stripDestinations` consumes `\` + `escapable` char as literal output before the backtick branch, so an escaped tick never opens a span (the pin's two `\`` no longer pair over the link destination, which now strips).
- changed: internal/read/rank.go - `codeSpanEnd` skips `\` + `escapable` pairs while hunting the closing run, so an escaped tick inside a real span cannot close it; same rule on both sides of the span scan.
- ran: `go test ./internal/read -run 'TestExtractForEscapedBackticksNotSpans|TestExtractForInlineCodeSpansScore|TestExtractForCodeTextScores' -count=1` -> ok (pin green, both span pins still green).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build clean, vet silent, gofmt no output, all packages ok (cli, config, egress, read, search, state).
