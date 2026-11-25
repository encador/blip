---
agent: worker
milestone: M4 — read views (job 0063, task 2 verification)
files: []
---

# 0074 — verify the task 2 frozen fixtures against the real pipeline

## Why

Read-only verification before the task 2 writer dispatches (architect
job 0063): the 17 frozen `--section`/`--for` cases were written
against contract rules; only a probe through the real readability and
markdown pipeline can prove the fixtures satisfiable.

## Do

In scratch only (`/tmp/0074/` — a scratch Go module on the repo's
pinned `go.mod`/`go.sum` versions), run the frozen fixtures through
the pipeline and report measured results:

- `sectionPage` (`internal/read/extract_test.go`, copy verbatim):
  the outline as `splitSections`+`idSink` build it — confirm the ids
  are exactly `service, setup, service-2, service-2-2, using-service,
  using-service-2`, all six sections survive readability, and report
  each section chunk's char count (the `--section` small-cap pin
  expects one chunk ≤ 120 and two chunks' sum > 120).
- `forRankPage`: three chunks, one paragraph each; report the passage
  char counts (heading line included — the 200-char cap pin expects
  exactly one passage kept and two dropped); confirm a BM25 with
  k1=1.2, b=0.75, idf=ln(1+(N-df+0.5)/(df+0.5)) over
  lowercase letter/digit/mark terms ranks the containers passage
  first under the query `containers image engine`.
- The chunking fixture of `TestExtractForChunking`: report whether
  greedy packing joins the first two paragraphs into one passage
  (heading included ≤ 900) and leaves the third as its own chunk, and
  whether the sentinel query hits only the packed chunk.
- The oversize fixture of `TestExtractForOversizeParagraphWhole`:
  the single paragraph's char count (must exceed 900 as one chunk).
- The preamble fixture of `TestExtractForPreambleRankable`: confirm
  readability keeps the pre-heading paragraph as article text, that
  the pipeline can build a heading-less chunk from it, and that a
  `quokkas` query can rank it.
- `TestExtractForTiesByDocumentOrder` and
  `TestExtractForFewerThanThree` fixtures: chunk counts and the tie
  behaviour under a two-term-free `alpha` query.
- Then, for each of the 17 frozen cases by name, state whether a real
  implementation can satisfy it, and name any place where
  `work/0073-section-for.worker/job.md`'s rules contradict the
  measurements.

Report the measured numbers; no conclusions without them.

## Read

- `internal/read/extract_test.go` — the 17 frozen cases and fixtures
  (copy the constants verbatim into scratch).
- `internal/read/extract.go`, `internal/read/slug.go`,
  `internal/read/views.go` — the pipeline being mirrored;
  `go.mod`/`go.sum` — the pinned versions.
- `work/0073-section-for.worker/job.md` — the task text being
  verified.

## Done when

- A measured report for every point above in the own log at
  `work/0074-verify-views2-probe.worker/log.md`, stating which frozen
  cases a real implementation can satisfy and where the job text
  contradicts the cases.
