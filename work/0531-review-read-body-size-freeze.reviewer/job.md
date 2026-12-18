---
agent: reviewer
files: []
---

## Why

Test freeze, before source changes. Approved offline cases: exact decoded raw text at its own rune budget (raw and sniffed Markdown seams/edge blanks, plain blank lines, JSON no LF, CRLF and Unicode); preserve charset/BOM/empty and fence/outline/lookup behavior. Over cap retain cascade and markers; report even whitespace-only omissions when normalized content fits; preserve existing last-LF exception only when preview is whole. New integer full_chars counts the full decoded default raw body, full assembled HTML including joins/terminator, or matched deduplicated sections in document order before metadata/content allocation, even for marker-only success. chars counts emitted text including markers. No new key on outline/links/failures. Keep existing mixed success/failure control; no optional new multi-URL or external scenarios. Both text surfaces explain normal full_chars rerun, extra metadata budget for --section, one-success stdout array vs one-failure empty stdout and JSON stderr with specific exit, and multi-URL stdout array with per-entry failures and partial/all-failure exits 0/7.

Baseline gate passed. This freeze compiles: runner's offline task check passed build/vet/format and found only expected reds for missing size, changed exact content, unmarked whitespace omission and stale advice. Array-only controls, existing no-section exits, and fence controls passed. Measurements: raw 18 -> preview 41 at cap 10 with one-section marker; blank-edge body 33 -> 27 at cap 27 with false truncation pre-fix; 12-rune plain body at cap 11 is whole on baseline; Unicode HTML 178 -> preview 84 at cap 60; section pairs 345 and 172 at roomy caps, each marker-only at cap 1. Review whether pins are sufficient and lean, especially any duplicative assertions or helper logic that does not pin the semantics it claims.

## Do

Review `184fbc15ad2c0204eca43301dad1bdaa3e9685c7..d90af68b0c921970022e548d916c72b7098e8be7` against the settled rules in this job.

Acceptance (context only): `GOPROXY=off GOSUMDB=off task check (expected red freeze)`


## Read

- `/tmp/pi-reviewer-0531-fk0a2yas/diff.patch` - patch
- `internal/read/extract_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/read/views.go` - source at review head
- `internal/read/extract.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/skill.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
