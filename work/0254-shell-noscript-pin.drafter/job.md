---
agent: drafter
files:
  - internal/cli/read_test.go
---

## Why

Fix review 0253's remaining uncovered case: a body of placeholder-shell
shape (≤20 plain runes) on a page with no script src returns normally —
the hedged shell error keys on `script src` alone. Not yet pinned at the
boundary; the existing pins cover the 20-rune shell only with a script.

## Do

Pin one CLI case: the "Waiting for the app." article body (20 plain
runes, the existing fixture shape) with no script tag anywhere →
exit 0, content returned, `needs_js: false`. Measure the fixture through
the real pipeline first; it must be green today. Join the 0251/0248
idioms in read_test.go.

The other two uncovered cases from 0253 are skipped by the runner: the
21-rune upper side is already pinned (0248's 23-rune stub,
TestReadNeedsJSPlaceholderAboveCutReturns), and the inline-script guard
is already pinned (0251's TestReadInlineScriptNeedsJSFalse).

## Read

- work/0253-shell-message-fix-review.reviewer/log.md - the case
- internal/cli/read_test.go - the existing needs_js cases' idioms

## Done when

- the pin is green today and the full gate passes:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
- your log records the measured fixture

## Stop if

- the fixture measures differently than the case assumes (report it)
