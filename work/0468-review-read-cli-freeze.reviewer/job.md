---
agent: reviewer
files: []
---

## Why

Tests-only freeze; judge assertions against the new wire contract, not old
source behavior. No implementation is in this range. Runner measured
`go test ./internal/cli -count=1`: 22 failing funcs, all old extra keys,
outline-driven budget/partial links, old help, or accepted `--for`;
remaining CLI controls passed. Gofmt and diff check were clean. Baseline
full gate passed before the freeze. Old real pipeline on the new HTML
fixture at cap 120: 43 outline entries weigh 805, only 6 fit; opening
reduced to `St`, target lost, and Guide URL clipped. At old cap 925
(120+805), full opening fits, target is selected with weight 15, and Guide
link (weight 29) is intact. Unicode first-link weight is 37 runes, 42 bytes;
second/third cost 24/25. Check that caps and assertions freeze the intended
behavior independently and surviving coverage isn't lost.

Rules: successful common keys/values (URL/final URL, title, nullable dates,
lang, content type, extraction, needs_js, truncated, and unchanged routing),
plus exactly default `content,chars`; outline `outline`; section
`sections,content,chars`; links `links`. Applicable arrays are always arrays
including empty; others absent. 20000 default/0 alias; per-URL rune budget,
not JSON bytes. Outline/link longest whole-entry prefix, no marker text or
skip, truncated iff selected data was cut, including no-fit, not genuinely
empty. Link entry weighs label+URL runes. Section metadata charged first
by id/title rune widths and digits of level/chars, then existing chunk
cascade; entries paired with surviving chunks. Keep section ID-first/exact
title lookup, document order, dedup, all-or-nothing miss, heading/fence
atomicity and markers outside cap (chars includes them). Failures,
metadata, streams, and batch ordering/exits unchanged. Explicit false
selects no view, true conflicts exit 2 without fetch. Remove rank flag and
help; both unknown spellings exit 2 invalid_flag with no stdout or fetch;
read help is verbatim within top help. No fetch or redirect changes.

Review the single-file diff in slices (helpers/metadata and adaptation,
new cases, preserved unrelated cases); read the full diff using offsets
if needed. Separate extraction test freeze will review deeper cascade
coverage; this job owns CLI assertions. Work-record additions are not part
of the patch.

## Do

Review `f3e3928b0534f355958eec4c93e8f133a4ebd3ef..f21ebb792232a3b1ddded32518b243e01ee6d396` against the settled rules in this job.

Acceptance (context only): `go test ./internal/cli -count=1 (expected Task 1 reds at freeze)`


## Read

- `/tmp/pi-reviewer-0468-ikhfpuab/diff.patch` - patch
- `internal/cli/read_test.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/read/views.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
