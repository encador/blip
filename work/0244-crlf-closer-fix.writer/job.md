---
agent: writer
files:
  - internal/read/slug.go
---

## Why

The task-3 review (work/0242) found, and the runner measured live: a
CRLF markdown body reaches `splitSections` with its `\r` line endings
intact (`decodeBody` keeps them; the HTML path renders LF, so only
the passthrough class is affected), and `splitFenceEnds` —
`strings.Trim(rest[n:], " \t") == ""` — rejects a closer that carries
the trailing `\r`. The fence never closes and every later heading is
swallowed: a body with `## Top`, a fenced block and `## After`
measures outline `[top]` only. The pin is frozen and committed
(b0ae326): `TestExtractMarkdownCRLFCloser` red on both subtests, the
rest of the suite green.

## Do

Fix `splitFenceEnds` in `internal/read/slug.go` so a closing run's
trailing CR does not keep the fence open — the closer's tail test
admits `\r` alongside spaces and tabs (a CR at line end is the
body's line-ending convention, not content). Consider the same seam
in `splitFenceStart` and `headingCandidate` while you are there: the
runner's measurements show both already tolerate a trailing `\r`
(opener: the info string carries no backtick either way; heading:
`atxHeading` receives a TrimSpace'd line) — change them only if a
measurement shows a defect, and say so in the log either way.

Change nothing else. Acceptance: the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) fully green — the CRLF test passes with both subtests and
no other pin moves. Measure the fixed CRLF outline (ids, levels,
titles) and note it; the pin asserts ids/levels/titles and
`--section` selectability, with chunk sizes deliberately unpinned, so
a green run is the bar.

## Read

- work/0243-splitter-review-pins.drafter/log.md — the frozen
  measurement and the pin's deliberate restraint calls
- internal/read/slug.go — splitFenceEnds (the seam),
  splitFenceStart, headingCandidate
- internal/read/extract_test.go — TestExtractMarkdownCRLFCloser
- internal/read/extract.go — decodeBody (why `\r` survives)

## Done when

- the project gate is fully green and the CRLF test's both subtests
  pass; every other pin unchanged

## Stop if

- the fix cannot stay within slug.go (report what the contract would
  force)
- another frozen pin moves (report the two measurements — the runner
  decides, no silent correction)
