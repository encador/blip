---
status: done
---
## State
Done: `keepVerbatimHref`'s doc comment now states the rule as implemented and pinned — a non-empty scheme (read after tab/LF/CR stripping) alone decides, so an http(s) href is kept as written whatever follows the terminator; an href with no clean scheme behind it falls to the raw-href control-byte scan, so a control byte before the scheme terminator means no emission and only a clean relative href is kept; tab/LF/CR strip is classification only, never from the emitted text. Comment only, no code change, `internal/read/extract_test.go` untouched. Build, vet, gofmt and the full suite are clean.
Blocked: -
## Work
- read: work/0071-fix-comment-0070.worker/job.md - the task and its `files:` list.
- read: internal/read/extract.go - `keepVerbatimHref`, `rawScheme`, `httpScheme`, `articleLink` and the comment under repair.
- read: internal/read/extract_test.go - the three pinned cases named by the job (`TestExtractLinksControlByteAfterSchemeKept`, `TestExtractLinksLeadingControlByteDropped`, `TestExtractLinksTabInHTTPSchemeKeptAsWritten`), plus `TestExtractLinksLFInMalformedRelativeKept`, `TestExtractLinksControlByteInParseableFragment` and `TestExtractLinksUppercaseSchemeKeptAsWritten` to fix the exact wording of "clean relative" and the strip-is-classification-only clause. Beyond `## Read`, but the same file/section it names and the only place the wording could be checked against.
- read: DECISIONS.md:22 (2026-11-25) - full control-byte entry: "skip any other control byte before the scheme terminator", scope confirmed; nothing about bytes after the terminator, which is why the old comment ("any href carrying another ASCII control byte ... not") was wrong.
- changed: internal/read/extract.go - replaced the `keepVerbatimHref` doc comment only. Old text claimed any href with another ASCII control byte is not emitted, which contradicts the early `return httpScheme(s)`; new text says the scheme alone decides when one is present (so an http(s) href with a control byte after the terminator is kept as written), that only a scheme-less href reaches the raw control-byte scan (so a control byte before the terminator means no emission, and a clean relative is kept), and that tab/LF/CR are stripped for classification only, never from the emitted text.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean; no vet output, no gofmt hits, all packages ok (cli, config, egress, read, search, state).
- ran: `go test ./internal/read/ -run 'TestExtractLinks(ControlByteAfterSchemeKept|LeadingControlByteDropped|TabInHTTPSchemeKeptAsWritten|LFInMalformedRelativeKept|ControlByteInParseableFragment|UppercaseSchemeKeptAsWritten)' -count=1 -v` -> all six PASS, including the three pinned cases.
