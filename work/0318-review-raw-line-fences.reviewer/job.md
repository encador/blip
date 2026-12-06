---
agent: reviewer
files: []
---

## Why

One rule for raw lines across sniff, ATX sections, paragraph packing, scoring and cap: 0–3 ASCII spaces, no leading tab, 3+ identical backticks or tildes, no later backtick for a backtick opener only. Closer uses same indent rule, mark and at least opener length, with only spaces/tabs after the run. Ignore one line-ending CR for classification, not by stripping content to make it parse. An indented non-fence must keep indentation when retained; real fences stay atomic (even exceeding 900-char packing target), code tokenizable, and ordinary prose link destinations remain excluded. Preserve ATX, inline code at start of line, HTML/readability, GFM row packing, cap accounting and needs_js heuristic; no new parser. Check edge trimming and composed transformations, including whether they synthesize delimiters or move the cap/ranking on unrelated content.

Measured at base: LF and CRLF/tab-closer tilde info with a backtick invented `not-a-section`, lost `closing`, and gave CLI exit 3 `no_match`; text/plain variant stopping at closer invented second heading and gave same no_match; long four-backtick block with ` not a closer` until real five-backtick closer also gave no_match. Four-space/tab non-fence at cap 50 dropped the opening prose and emitted only a marker. Unfenced destination stays no_match. At head all 12 previous reds and negative control green; independent project gate clean. Audit shows shared opener/closer at six named consumers; the lone prefix heuristic in `plainBody` is excluded by design. Review behavior and test coverage; note concrete uncovered inputs and observables.

## Do

Review `7ad936922b9f79b8cea72871082aebc0a967e7ca..0d949376949bf85c9a67f329e738a64cdf8eb642` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0318-79bdyjtw/diff.patch` - patch
- `internal/read/extract.go` - source at review head
- `internal/read/slug.go` - source at review head
- `internal/read/rank.go` - source at review head
- `internal/read/extract_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
