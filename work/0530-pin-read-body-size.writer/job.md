---
agent: writer
mode: tests
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
  - internal/cli/cli_test.go
---

## Why

Freeze Task 3 behavior before implementation. Baseline offline `task check` is green at 184fbc1. Exact decoded reads, full_chars on successful body views, whitespace-only preview omission, and correct help/guide are missing; existing preview cascade, outline, links, and error behavior are controls.

## Do

Use existing public read.Extract/ExtractView or CLI test helpers; measure every new fixture through the real baseline pipeline before pinning. Read the new field from JSON (not a new Go API seam). In extract tests: exact-cap table for `# A\ntext\n# B\nmore\n`, raw Markdown with leading/trailing blank lines and excess seam newlines, similar text/plain sniffed Markdown, `line1\n\n\nline2\n\n`, and JSON without terminal LF; include CRLF and Unicode. Expect exact decoded content, chars = full_chars = decoded rune count, truncated false; retain existing charset/BOM/empty cases and cover outline and section with a fenced fake heading excluded (reuse existing coverage where it pins this). Small raw cap must retain cascade marker/bound; cap where only normalized whitespace fits must be truncated with original size; rerun at full_chars restores exact text. Existing final-terminator exception still applies where existing preview returns the original with only its final LF over cap. Measured Unicode HTML with preamble and multiple headings: small cap (chars counts markers), then exact full_chars rerun matches measured roomy rendering with separators/terminator. Reuse cases/helpers across layers where possible.

In CLI tests pin additive body-only schema, including roomy vs metadata-empty marker-only section selection with the same reverse+duplicate args (count the matched document-order joined body, no preamble/weights); use existing mixed success/failure control to pin presence on success, absence on failure, and existing array-only shape tests for absence on outline/links. Keep existing no-section and multi-URL exits. Do not add another multi-URL scenario or optional external compatibility coverage. Add focused help/guide facts: full_chars as original selected-body runes, exact normal rerun, more for section metadata, one success stdout array vs one failure empty stdout/JSON stderr/specific exit, multi-URL stdout per-entry errors and exits 0/7. Existing local CLI stream tests plus later artifact checks provide runtime comparison. Update older assertions only where exact text/additive schema/intentional help wording conflicts. Keep tests concise in existing idioms; no external services. Scratch under /tmp/0529/0530 if needed. Use GOPROXY=off GOSUMDB=off for checks.

## Read

- work/0511-read-stress-followups.architect/job.md — Task 3 and common smoke limits only.
- The three allowed test files and existing public extraction/CLI output as needed; DESIGN.md §7 for the frozen rule.

## Done when

Record fixture measurements and command/results. New tests compile; expected reds fail on exact text, missing size, whitespace omission or text advice only; unrelated controls pass. Run `task check` expecting the freeze reds and list them. Do not commit.

## Stop if

An approved fixture cannot reach its intended public pipeline path or requires a product change to build the test; report the evidence without expanding scope.
