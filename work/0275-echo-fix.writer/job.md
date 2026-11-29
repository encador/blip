---
agent: writer
files:
  - internal/read/views.go
  - internal/cli/search.go
---

## Why

Reviewer 0273 found that DESIGN §6's echo rule — "any error message
echoing caller input truncates the echo (200 runes)" — is implemented
only for the `--for` no_match message. Two more error messages echo
caller input whole, and drafter 0274 froze them as failing pins
(commit 1208f75). Make them green without relaxing a single assertion.

## Do

Run the frozen tests first and confirm the three failures
(`TestReadSectionNoSectionEchoBounded`,
`TestReadSectionNoSectionEchoBoundedMultiURL`,
`TestSearchTimeRangeEchoBounded`) are the only red.

Then, changing exactly the two files in `files:`:

- `internal/read/views.go`: the no_section error's echo of the
  unmatched `--section` argument truncates at 200 runes, the same
  `truncateEcho`/`maxEchoRunes` shape the no_match message already
  uses. The message still identifies which argument failed (multi-
  argument calls name the unmatched ones) — check how the current
  message composes and keep the identification honest.
- `internal/cli/search.go`: every `invalid … %q` usage message that
  echoes a caller-supplied flag value truncates the echo at 200 runes —
  the frozen pin is `invalid --time-range`, and the same rule applies
  to the other flag-value echoes in this file (the invalid `--query`
  message is the named representative composition; check every `%q` of
  caller input in runSearch's usage failures, including the ones
  outside the pins). A small local helper is fine; keep the wording
  truthful (the message may say the value is longer than shown).

Do not touch any test file, DESIGN/DECISIONS/PLAN, or anything else.
Do not relax or reword a frozen assertion.

The acceptance gate, run as written, is your close:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

## Read

- work/0274-echo-pins.drafter/job.md and log.md — the frozen pins and
  their measurements
- work/0273-search-bounds.reviewer/log.md — the findings
- DESIGN §6's echo-truncation sentence
- internal/read/views.go (no_section message, truncateEcho),
  internal/cli/search.go (runSearch's usage failures)
- the two test files (the pins' exact assertions)
- AGENTS.md

## Done when

- The three frozen pins are green, the gate passes, the tree is clean.
- Your log records the wording you chose and every `%q` site you
  changed or deliberately left alone.

## Stop if

- A frozen assertion cannot be satisfied within the two-file scope —
  report it with the measurement; never relax a pin.
