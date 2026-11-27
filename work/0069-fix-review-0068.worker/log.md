---
status: done
---
## State
Done: `java&#x09;script:` hrefs are classified before the verbatim rule (strip tab/LF/CR, scheme run decides, otherwise the other-control-byte scan), so `TestExtractLinksControlByteSchemeDropped` is green alongside every frozen link pin; full suite, build, vet and gofmt are clean. The `articleLink` comment parenthetical now names control bytes, invalid hosts and bad fragment escapes.
Blocked: -
## Work
- read: work/0069-fix-review-0068.worker/job.md - the task.
- read: internal/read/extract.go - `articleLink`, `rawScheme`, `httpScheme`, `articleLinks`.
- read: internal/read/extract_test.go (lines ~1009-1146, via grep with context) - the six frozen link pins.
- read: DESIGN.md (lines 260-290) - §7 links bullet, the classification rule.
- read: DECISIONS.md (grep `2026-11-25`, rows 20-24) - the verbatim-href and control-byte entries.
- changed: internal/read/extract.go - replaced the error-path `rawScheme` check with `keepVerbatimHref`: `rawScheme(stripURLSpace(raw))` decides the effective scheme (http(s) kept as written, any other skipped), no scheme falls back to `!hasOtherControlByte(raw)` so `/deal%2` stays kept and a C0/DEL smuggled relative is dropped; added `stripURLSpace` and `hasOtherControlByte`; rewrote the `articleLink` parenthetical and the `rawScheme` doc comment.
- ran: `go test ./internal/read/ -run 'TestExtractLinks' -count=1` before the change -> FAIL `TestExtractLinksControlByteSchemeDropped`, `links [{here java\tscript:alert(1)}]` (the defect reproduced).
- ran: `go test ./internal/read/ -count=1 -run 'TestExtractLinks(ControlByteSchemeDropped|UnparseableFTPDropped|InArticleNavKept|InArticleAsideDropped|UppercaseSchemeKeptAsWritten|MalformedHrefKept)$' -v` -> all six PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./internal/read/ -count=1 && go test ./... -count=1` -> clean build/vet/gofmt (no output), `internal/read` ok, whole suite ok (cli, config, egress, read, search, state).
- note: no test files touched; behaviour beyond the classification and the comment parenthetical was not changed (the parseable-href path is byte-for-byte the old code).
