---
agent: worker
milestone: M4 — read views (job 0063, task 1 comment fix)
files:
  - internal/read/extract.go
---

# 0071 — fix the keepVerbatimHref comment

## Why

Review 0070's finding 1: `keepVerbatimHref`'s comment in
`internal/read/extract.go` says an href carrying another ASCII control
byte is not emitted, but the code returns the http(s) check *before*
the control-byte scan — an `http://…` href with a control byte after
the scheme terminator is kept, and the pinned case
`TestExtractLinksControlByteAfterSchemeKept`
(`internal/read/extract_test.go`) freezes that behaviour as correct
(the DECISIONS rule skips control bytes *before the scheme terminator*
only). The comment is the defect; the behaviour is contract.

## Do

Correct the comment so it states the rule as implemented and pinned:
control bytes before the scheme terminator (with no clean scheme
behind them) mean no emission; an http(s) scheme means keep as
written, whatever follows the terminator; tab/LF/CR are stripped for
classification only, never from the emitted text. No code change: the
frozen cases are green and stay green.

## Read

- `internal/read/extract.go` — `keepVerbatimHref`, `rawScheme`,
  `httpScheme`, `articleLink`.
- `internal/read/extract_test.go` —
  `TestExtractLinksControlByteAfterSchemeKept`,
  `TestExtractLinksLeadingControlByteDropped`,
  `TestExtractLinksTabInHTTPSchemeKeptAsWritten` (the pinned rule).
- `DECISIONS.md` 2026-11-25 control-byte entry — the rule's scope.

## Write

- `internal/read/extract.go` (the comment only) and the own log at
  `work/0071-fix-comment-0070.worker/log.md`. Nothing else: no code
  change, no test edits, no commits.

## Done when

- The comment matches the pinned behaviour, and
  `go build ./... && go vet ./... && gofmt -l .` is clean with the
  suite green.

## Do not

- Any code change. Test edits of any kind.
