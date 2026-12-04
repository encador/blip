---
status: done
---
## State
Base: 50e5b2009f21a2d5cb3f476bd0ba4d5e17c9b2c8
Done: All five cases transcribed as public pins in `internal/read/extract_test.go`; cases 1 and 3 measured red on the candidate and green on base 7ad9369, case 2 measured red on the candidate (base red on the same suffix assertion too), cases 4 and 5 measured green on the candidate. Full candidate run leaves only the four intended reds; every other package and existing pin passes.
Blocked: -
## Work
- read: work/0319-pin-fence-review-edges.drafter/job.md - the case list and baselines.
- read: work/0319-pin-fence-review-edges.drafter/log.md - the stamped log skeleton.
- read: work/0316-raw-line-fence-pins.drafter/{job,log}.md - the previous pin cases and measured base/head outputs.
- read: work/0317-share-raw-line-fences.writer/{job,log}.md - the settled raw-line rule and its measured rationale.
- read: work/0318-review-raw-line-fences.reviewer/{job,log}.md - the review findings and uncovered cases behind this job.
- read: work/0315-raw-line-fences.runner/job.md - the task-2 contract and smoke framing.
- read: internal/read/extract_test.go - pageResult/forView helpers, marker helpers, existing fence pins (lines ~1877, ~2200, ~2500, ~2600, ~3119-3196, ~3366-3470, ~3596-3695), and the whole job-0316 block (~7890-8046).
- read: internal/read/extract.go - markdownSniff/fenceIndent/fenceOpen/fenceClose (~400-520), media type and extraction flow (~290-380), plainBody.
- read: internal/read/model.go - Document fields.
- read: internal/read/views.go - ExtractView and forPayload (~35-72, ~345-390).
- read: internal/read/rank.go - splitParagraphs, rankingText, passage packing (~40-230, ~260-330).
- read: internal/read/slug.go - splitSections/atxHeading usage (via grep and the base diff; not opened whole).
- read: /tmp/0315/base/internal/read/{extract,rank,slug}.go - base 7ad9369 fence code via diff/selected regions, to confirm base is the pre-share tree.
- read: /tmp/0316/{measure_read_test.go,measure-read.out,overlay-read.json} - the earlier measurement harness and outputs.
- read: DESIGN.md lines 345-367 - the settled CR/indentation/fence rule.
- changed: internal/read/extract_test.go - added the job-0319 block after the job-0316 cap test (cases 1-5 as five public tests with their measured fixtures); no existing pin touched.
- ran: `go test ./internal/read -overlay=/tmp/0319/overlay.json -run TestMeasure0319 -v` -> fixture lint on the candidate: c1 ids=[] content verbatim; c2 --for content "## A\n\n```go\r\nslot[key](fencedtoken)\r\n```\n" (closer de-CRed), sections [a]; c3a content "    Keep this opening paragrap\n\n… 1 paragraphs omitted (299 chars)\n… 2 chars omitted\n"; c3b content "    Keep this opening paragraph.\n\nTail text\n"; c4 ids=[a], --for sections [a], content == body; c5 content "Keep this.\n\n… 1 paragraphs omitted (92 chars)\n", ids [].
- ran: `cd /tmp/0315/base && go test -overlay=/tmp/0319/overlay-base.json ...` (same measurement file on base) -> c1 ids=["section" "b"]; c2 --for content identical bare-backtick string; c3a content "Keep this opening paragraph.\n\n… 1 paragraphs omitted (299 chars)\n"; c3b content without indent; c4 --for no_match; c5 marker 90 chars.
- ran: `go test ./internal/read -run 'TestExtractRawLineFence' -count=1 -v` -> existing job-0316 pins PASS; new case 1 FAIL (outline ids []), case 2 FAIL (suffix "```\n"), case 3a FAIL (indented cut + second marker), case 3b FAIL (indent added), case 4 PASS, case 5 PASS.
- ran: `cd /tmp/0315/base && go test -overlay=/tmp/0319/overlay-base2.json ... -run '<new tests>' -v` -> case 1 PASS, case 2 FAIL (same bare-backtick suffix), case 3a PASS, case 3b PASS, case 4 FAIL (--for no_match), case 5 FAIL (90 vs measured 92).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build and vet clean, gofmt printed nothing, every package ok except internal/read's four intended reds (cases 1, 2, 3a, 3b); existing pins untouched.
- note: case 2's case line says the passage's last line still carries both CRs before LF. Measured, neither the candidate nor base 7ad9369 produces that: both emit "```\n" because the block-edge trim strips the trailing CRs. The pin keeps the case's expected output and is red on the candidate (and on base) for the stated reason, not rewritten to the current output.
- note: case 5's 92-char count is the candidate's atomic block as stored (8 + 72 + 7 + 5 bytes, both two-space indents included), not a count produced by stripping valid indentation; the exact fixture is pinned.
- note: no git command was used; only `internal/read/extract_test.go` and this log were written in the repo, scratch lives in /tmp/0319/.
