---
agent: writer
files:
  - internal/cli/help.go
---

## Why

The 0303 review found two defects in the 0302 fix, now frozen as two red
pins by job 0304: read's exit-5 line omits `http_error` (DESIGN SS7 pins it,
cli/read.go emits it at 5), and the search example `:de !so` uses a bang that
stock SearXNG does not define (measured: stackoverflow's shortcut is `st`).

## Do

Two line edits in internal/cli/help.go, nothing else:

1. helpSearch's language-bang example (~:93): swap `!so` for the measured
   shortcut `st` - e.g.
   `    :de !st string formatting  German results, Stack Overflow`.
   Keep the column layout and the `!gh` / `!images` lines byte-identical.
2. helpRead's exit-5 line (~:152): add the missing cause - a non-2xx final
   status (`http_error`) - alongside the existing three. While touching the
   line, the redirects/too-large wording may generalize within the same line
   if it helps (the codes `redirect_blocked` and `too_large` must stay
   spelled), but no other change.

The freeze goldens exclude these lines; every other region must stay
byte-for-byte. Acceptance: build/vet/gofmt clean and
`go test ./internal/cli/... -count=1` fully green - the two 0304 pins are
`TestSearchHelpExampleBangsAreKeptEngines` and
`TestReadHelpExitFiveNamesItsDesignCauses`. Do not commit.

## Read

- work/0303-help-truth-review.reviewer/log.md - the findings
- work/0304-review-triage.drafter/job.md - the red pins and the measured
  shortcut map
- internal/cli/help.go - the two lines

## Done when

- the two 0304 pins green, the whole suite green, gate clean

## Stop if

- a green fix seems to need any file beyond internal/cli/help.go - report
  instead
