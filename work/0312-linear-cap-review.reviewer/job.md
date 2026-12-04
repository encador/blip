---
agent: reviewer
files: []
---

## Why

Performance-only: whole-section and whole-paragraph fit must be linear in the input passed through those scans (no candidate prefix joins/recounts); no separate line/rune fallback optimization. The public shared cap stays navigation-first. Keep exact old cuts, rune counts, blank-line joins, final LF, prefix/heading priority, fence atomicity, markers and omission counts. The outer whole fit counts two runes per separator and a final LF only if nonempty, skipping all-whitespace parts; the inner candidate fit omits that LF. Paragraph blocks are nonempty after trim; a privileged heading is an ATX line. Fallback searches and stop conditions should otherwise remain the same.

Frozen public cases both passed baseline: Markdown 32,000 copies of `abc def ghi\n\n` at cap 16 keeps that one paragraph, exact `… 31999 paragraphs omitted (351989 chars)` marker, chars 55, empty outline, truncated; 12,000 `## Topic i` sections each with a 12-word repeated `content ` paragraph at cap 1,500,000 keeps all 12,000 outline titles and ordered content headings 0..10712, exact `… 1287 sections omitted (144144 chars)` tail, chars 1210211, truncated. Same-machine baseline single-iteration benchmarks measured 11.40 s / 15.10 GB per op and 7.88 s / 40.35 GB per op, respectively. Strict project gate green on both the freeze and the candidate; no existing tests altered. Assess which material uncovered edge cases are reachable through public extraction and whether they need pins. Task scope excludes fence recognition and shared-budget policy changes.

## Do

Review `04f0d8c6c9a05c201d9c25a7cdf194694a02ab9d..b4f50fe42cb10f5a692a0f2810780dfa99573fb5` against the settled rules in this job.

Acceptance (context only): `go test ./internal/read -count=1`


## Read

- `/tmp/0309/pi-reviewer-0312-3df468wk/diff.patch` - patch
- `internal/read/slug.go` - source at review head
- `internal/read/extract_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
