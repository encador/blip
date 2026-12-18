---
agent: reviewer
files: []
---

## Why

Freeze correction, no implementation. Both text surfaces must explain body-only complete selected-body rune count, default full_chars rerun, additional section metadata budget, one-success stdout array vs one-failure empty stdout/JSON stderr with specific exit (can include 2), and multi-URL ordered stdout arrays, per-entry errors, partial exit 0/all-failed exit 7. Keyword bags had accepted reversed exits and wrong definitions; test each clause directly without freezing the whole paragraphs. Keep exact decoded UTF-8 at its own cap, unchanged previews/markers, whitespace-only truncation, existing full-body terminator exception, and measured 178-rune assembled Unicode HTML rerun from the reported size. At the CLI boundary the same reverse+duplicate section args must produce full_chars 172 roomy and at cap 1 with no metadata (39 emitted marker runes). Existing mixed exit 0 still checks successful size and exact failed keys; existing exact array-only key sets/absence exclude full_chars. No additional multi-URL or external cases. Runner offline task check independently passed build/vet/format and found only the intended missing-size, exact-text, whitespace-loss, and advice reds. Review this correction for behavioral assertions and preserved coverage.

## Do

Review `51ee6a2b7ce877945c152203396b325de7535f20..b024c552b5c0d6f41a59a72372f9d82c327a7c8c` against the settled rules in this job.

Acceptance (context only): `GOPROXY=off GOSUMDB=off task check (expected red freeze)`


## Read

- `/tmp/pi-reviewer-0533-nmauyo66/diff.patch` - patch
- `internal/read/extract_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/cli/cli_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
