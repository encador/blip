---
agent: writer
files:
  - internal/read/extract.go
---

## Why

Review 0250's surviving finding, frozen red as
`TestExtractNeedsJSShellMessageHedged`: the shell branch of
`buildExtraction` returns "the page has almost no text; its content is
built by scripts" for a placeholder-shell body blip did extract (≤20
plain runes). The contract (DECISIONS 2026-11-28) says the message
never claims script-built text for a body blip actually extracted.

## Do

Hedge the shell branch's message to exactly: "the page has almost no
text; its content is likely built by scripts". The empty branch (no
body at all) keeps today's unhedged message — pinned green by
`TestExtractNeedsJSShellEmptyMessageUnhedged`, do not touch it. One
line plus any comment it needs; nothing else changes.

The failing pin: `TestExtractNeedsJSShellMessageHedged`
(internal/read/extract_test.go) asserts the hedged string on the
scripted "Waiting for the app." shell page.

## Read

- work/0251-needs-js-review-pins.drafter/log.md - the frozen pin
- internal/read/extract.go - the two message sites in
  buildExtraction's threshold block
- work/0221-m9-bounded-truths.architect/job.md - task 4, the contract

## Done when

- the full gate passes:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
- your log records the change

## Stop if

- the hedged message cannot satisfy the pin without touching the
  empty branch's pinned wording
