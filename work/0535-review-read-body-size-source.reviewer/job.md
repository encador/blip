---
agent: reviewer
files: []
---

## Why

Interim source review for Task 3, no test edits. Default pass-through emits the decoded bytes unchanged when they fit; decoding, BOM, empty check, invalid UTF-8 JSON replacement, sniff/fences/IDs/view behavior stay. When it does not fit, preserve old cascade joins/marker/cap rules (including whole-body final-LF exception), but flag even whitespace-only loss. HTML rendering/cascade unchanged. full_chars is a body-only integer: raw decoded runes, assembled HTML with own joins/terminator, or all matched deduplicated sections in document order before allocation, even marker-only; no counts for other views or failed entries. Reuse existing join/count rules, linear and without a second full rendering or unnecessary duplicate work. chars counts emitted runes with markers. Both help/guide should clearly distinguish after validation: single success one stdout array, single failure empty stdout/JSON stderr and own exit (2/3/4/5), multiple URLs stdout ordered with per-entry errors and 0/7, plus full_chars normal rerun and section metadata budget; guide should stay concise and not contradict itself.

Runner offline task check passed build/vet/format and all new behavior pins. It failed only the two older assertions expecting normalized pass-through: TestExtractLinearCapKeepsWholeSections measured 1,356,890 exact runes vs 1,356,889 (formerly trimmed final LF), and TestReadPassthroughNeedsJSKeyPresentAndFalse expects a synthetic final LF. Runner confirmed contradictions with approved intentional change, will assign the two obsolete expectations to a separate tests-only job. Review this source return, including whether the HTML count reuses the cascade's own width and whether remaining help/guide wording contradicts the measured streams. No optional external or multi-URL additions.

## Do

Review `b46ee2a33c1ac7366c9b0044c62d1cb6bbdc9e56..6ed78855475448d1ff9a77cfc58cf8e6991e102d` against the settled rules in this job.

Acceptance (context only): `GOPROXY=off GOSUMDB=off task check`


## Read

- `/tmp/pi-reviewer-0535-jevxqw40/diff.patch` - patch
- `internal/cli/help.go` - source at review head
- `internal/cli/skill.go` - source at review head
- `internal/read/extract.go` - source at review head
- `internal/read/model.go` - source at review head
- `internal/read/views.go` - source at review head
- `internal/read/slug.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/read/extract_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
