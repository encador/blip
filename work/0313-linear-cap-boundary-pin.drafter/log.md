---
status: done
---
## State
Base: eb470b88a3791925dd2eb0d1e287936367dea0a1
Done: restored the approved 0313 draft (draft had been reverted from the tree) and corrected the new section header from "task 2" to "task 1 (job 0313)" per runner review; all four cases re-measured green and the full gate passes.
Blocked: -
## Work
- read: work/0313-linear-cap-boundary-pin.drafter/job.md
- read: work/0313-linear-cap-boundary-pin.drafter/log.md
- read: /tmp/0309/0313-initial.patch
- read: /tmp/0309/apply_patch.py
- read: /tmp/0313-linear-cap-boundary-pin/probe_test.go
- read: internal/read/extract_test.go (lines 7770-7800 plus header grep)
- read: internal/read/extract.go
- read: internal/read/model.go
- read: internal/read/views.go
- read: internal/read/rank.go
- read: internal/read/slug.go
- changed: internal/read/extract_test.go - restored the whole job-0313 block from /tmp/0309/0313-initial.patch (verify step: the tree had no `linearCapBoundary`/`TestExtractLinearCapBoundary` symbol before the restore), then changed only the section header line `// --- task 2 (job 0313): …` to `// --- task 1 (job 0313): …` per the runner review; the header now matches the sibling `task 1 (job 0310)` pins, whose review threads nominated these boundary caps. No other line of the draft was touched, and no existing test altered.
- ran: `python3 /tmp/0309/apply_patch.py /tmp/0309/0313-initial.patch .` (git-free equivalent of `git apply`, permitted as it writes only the allowed file) -> `applied ./internal/read/extract_test.go`.
- ran: whole-tree sha256 snapshot before/after restore and after the header edit (excluding .git and work/) -> exactly one path differs, `./internal/read/extract_test.go`; 51 other files byte-identical. `internal/read/zz_probe_test.go` does not exist on disk (overlay only).
- ran: `go test ./internal/read -run TestProbe -overlay=/tmp/0313-linear-cap-boundary-pin/overlay.json -count=1 -v` (HTML probe) -> confirmed the target shape; fixture then switched to text/markdown per the job's Markdown fixture wording and re-measured.
- ran: same `TestProbe` markdown lint, re-run after the restore -> fixture re-measured through the real default pipeline: whole content 356 runes incl final LF; preamble 55; Alpha Details chunk 234 (heading 16, paragraphs 63, 77, 72; second carries café); Omega Wrap chunk 62 (heading 13, paragraph 47); outline weights 30+23=53. Per-cap extraction printed for 0/409/408/191/190.
- ran: `go test ./internal/read -run TestExtractLinearCapBoundary -count=1 -v` -> all four subtests PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean (no vet output, no gofmt hits); all packages pass.

## Case measurements

Fixture: `linearCapBoundaryBody`, `text/markdown; charset=utf-8`.

| cap | measured pipeline result |
| --- | --- |
| 409 | outline 53 + content 356: whole content incl final LF kept exactly, truncated false, needs_js false, chars 356, outline 2 |
| 408 | one under: Omega Wrap (62) dropped whole, marker `… 1 sections omitted (62 chars)`, chars 325, truncated true, outline 2 |
| 191 | outline 53 + inner width 138: preamble+heading+first paragraph kept exactly (no final LF charged), second (77) and third (72) paragraphs plus Omega Wrap (62) dropped, mixed marker `… 1 sections, 2 paragraphs omitted (211 chars)` (62+77+72), chars 187, truncated true, outline 2 |
| 190 | one under the inner width: first paragraph rune-cut by 1 (`here.` -> `here`), same mixed marker (211 chars) plus tail marker `… 1 chars omitted`, chars 204, truncated true, outline 2 |
