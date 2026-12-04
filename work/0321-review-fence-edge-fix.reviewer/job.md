---
agent: reviewer
files: []
---

## Why

Follow-up review of trim fix and public pins. Same raw opener (0–3 ASCII spaces, same mark 3+, forbid later backtick only for backticks), closer (same indent/mark, at least as long, only trailing spaces/tabs, ignore one ending CR). Classify raw input, preserve a retained indented marker's leading indentation, do not trim delimiter data into a valid fence, keep recognized fences atomic and code rankable, and leave prose link targets excluded. Preserve ATX, inline code, table rows, needs_js and existing prose cap/pack behavior. The fix's hypothetical opener call on trimmed text informs preservation, not fence state; check trimming and cap fallback compositions.

Measured before fix: bare CRLF `text/plain` headings gave `[]` instead of original `[section b]`; a headed `--for` result turned a terminal three-backtick line with two CRs into bare backticks; four-space ordinary prose gained indent in rank output and went from whole opening paragraph at cap 30 to a rune cut. Four failing pins now green, plus green unclosed-fence-with-indented-closer and two-space atomic-over-cap (92 original runes) controls; full format-gated project run passed. Keep review to actionable deviations from the settled boundary (not adding a list parser or changing the cap policy).

## Do

Review `50e5b2009f21a2d5cb3f476bd0ba4d5e17c9b2c8..c5cc14f5fae0f87d5049886c9495d01b5d42db78` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0321-rxq3l4q3/diff.patch` - patch
- `internal/read/extract.go` - source at review head
- `internal/read/slug.go` - source at review head
- `internal/read/rank.go` - source at review head
- `internal/read/extract_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
