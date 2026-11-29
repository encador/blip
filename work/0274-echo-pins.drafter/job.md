---
agent: drafter
files:
  - internal/cli/read_test.go
  - internal/cli/search_test.go
---

## Why

Reviewer 0273 (work/0273-search-bounds.reviewer/log.md) found that the
200-rune echo rule (DESIGN §6: "any error message echoing caller input
truncates the echo") is implemented only for the `--for` no_match
message. Two more error messages echo caller input whole, and the task's
writer scope covers their call sites. You transcribe the reviewer's
cases as failing pins — red is the deliverable. Run the project gate
first and confirm green before you start.

## Do

Two cases, in the existing files' idioms; measure each through the real
pipeline before pinning:

1. `read --allow-private --section <300-rune value>` over the standard
   readBodyPage fixture (and, if cheap, a multi-URL batch): the
   no_section `error.message` must carry the value's first 200 runes,
   nothing past rune 200, and stay bounded (echo + wording). Put a
   MARKER past rune 200 in the value and assert it never reaches the
   message. Today the whole 300-rune value is echoed (reviewer's
   measurement: views.go:280).
2. `search --time-range <300-rune value>` (isolated, no instance
   needed): exit 2 `invalid_flag`, the message carries at most the
   value's first 200 runes and no MARKER past rune 200. Today the whole
   value is echoed (cli/search.go:115). This one pin represents the
   flag-value echo rule generally (the invalid `--query %q` message is
   the same rule at another call site; note that in a comment, do not
   pin it separately).

Red is the deliverable: each new test fails for its intended reason,
everything else green.

## Read

- work/0273-search-bounds.reviewer/log.md — the findings these pins come from
- DESIGN §6's echo-truncation sentence and §7's no_section row
- internal/read/views.go (the no_section message), internal/cli/search.go
  (invalid --time-range / --query messages), the two test files' idioms
- AGENTS.md

## Done when

- Both pins fail for their intended reason; everything else green; the
  gate runs and fails only on the new cases.
- Your log records each fixture measurement.

## Stop if

- A case cannot be produced through the real pipeline, or an existing
  pin must be relaxed — report it, never relax silently.
