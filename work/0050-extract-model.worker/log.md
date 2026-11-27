---
status: done
---
## State
Done: read every file in `## Read`, then built a complete candidate
implementation of `Extract` in scratch (`/tmp/0050/repo`, a copy of the
tree) and ran it against all 10 frozen cases. Under the reading that
`empty` means "nothing extractable" (DESIGN §7's row), all 10 cases and
the full acceptance are green. Under the job's literal rule ("extracted
markdown body below 500 chars ... below 500 with no scripts → `empty`")
four of the frozen cases cannot pass. I did not write the implementation
into this tree.
Blocked: The job's body-threshold rule contradicts four of its own frozen
cases. Which is authoritative: the literal "below 500 with no scripts →
`empty`" rule (job.md:51-54, 0038 D3), or the cases that require success
on short pages with no scripts? Measured extracted markdown bodies (runes,
no `<script src>` in the page): `simplePage` 181 (`TestExtractDocumentShape`,
extract_test.go:45), duplicate page 91 (`TestExtractDuplicateHeadingIDs`,
extract_test.go:127), ISO-8859-1 page 32 (`TestExtractCharsetDecoded`,
extract_test.go:170), bare page 88 (`TestExtractMetadataAbsent`,
extract_test.go:284). The literal rule makes all four return
`empty: nothing extractable on the page`; the tests fail at their
"must succeed" assertions. The only rule that satisfies all 10 cases is
DESIGN §7's: `needs_js` = body < 500 chars **and** a script src present;
`empty` = nothing extractable (whitespace-only body). That candidate is
ready at `/tmp/0050/repo/internal/read/{extract,model,slug}.go` and its
runs are below. I need the architect to confirm which rule governs before
writing it into the tree; I did not resolve it myself.
## Work
- read: `work/0050-extract-model.worker/job.md` — the task.
- read: `internal/read/extract.go` — stub shapes/contract.
- read: `internal/read/fetch.go` — `FetchResult`, `Error`, `CodeTooLarge`.
- read: `internal/read/extract_test.go` — the 10 frozen cases.
- read: `internal/read/fetch_test.go` — `fetchErr`/`pageResult` idioms.
- read: `go.mod` — dependency ground rules.
- read: `DESIGN.md` §7 (lines 195-300) — beyond `## Read`; forced by the
  threshold conflict: DESIGN's taxonomy says `empty` = "nothing
  extractable", not "body < 500 without scripts", and fixes the default
  20000 cap and `… N sections omitted (N chars)` marker.
- read: `work/0038-read-core.architect/job.md` lines 90-130 and
  `work/0038-read-core.architect/log.md` D3/D7 — beyond `## Read`; to see
  whether the architect had already fixed the threshold. It did: 0038
  D3 repeats "needs_js = body < 500 chars with a script src present, else
  empty", so the conflict is inherited from 0038, not introduced by 0050.
- read: module sources of `codeberg.org/readeck/go-readability/v2@v2.1.3`
  (`article.go`, `parser-parse.go`, `parser.go`) and
  `github.com/JohannesKaufmann/html-to-markdown/v2@v2.5.2` (`convert.go`)
  — to check the API the job names. `Parser.Parse` uses `go-shiori/dom.Parse`
  (chardet), so the candidate parses with `html.Parse` and calls
  `Parser.ParseDocument` (which clones) on the decoded HTML; `Article.Node`
  is an `*html.Node` and `html2md.ConvertNode(article.Node)` renders it.
- changed: none in the repository. `go get
  codeberg.org/readeck/go-readability/v2@v2.1.3
  github.com/JohannesKaufmann/html-to-markdown/v2@v2.5.2` temporarily
  added the two modules (plus their indirect deps: `JohannesKaufmann/dom`,
  `andybalholm/cascadia`, `go-shiori/dom`, `gogs/chardet`,
  `itlightning/dateparse`); `go.mod`/`go.sum` were then restored verbatim
  to their committed content, so the tree holds only this log.
- changed (scratch only): `/tmp/0050/repo/internal/read/extract.go`,
  `model.go`, `slug.go` — candidate implementation used to prove the
  conflict; not part of the tree.
- ran: `go get codeberg.org/readeck/go-readability/v2@v2.1.3
  github.com/JohannesKaufmann/html-to-markdown/v2@v2.5.2` → added the
  modules at those versions (the proxy's `@latest` for both; every
  existing requirement kept: pflag v1.1.0, x/net v0.63.0, x/text v0.44.0).
- ran: scratch pipeline probe (html.Parse → `ParseDocument` → `ConvertNode`)
  on the four short fixtures → markdown rune counts 181 / 91 / 32 / 88,
  all below 500, none with a script src.
- ran: in `/tmp/0050/repo`, with `empty` firing only when the body is
  whitespace-only (DESIGN reading) —
  `go test ./internal/read/ -count=1 -run TestExtract -v` → all 10 PASS;
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  → clean build, no vet output, gofmt empty, every package `ok` (task 1's
  fetch cases included).
- ran: in `/tmp/0050/repo`, with the job's literal rule (`body < 500` and
  no scripts → `empty`) —
  `go test ./internal/read/ -count=1 -run TestExtract` →
  `FAIL TestExtractDocumentShape (extract_test.go:45: ... empty: nothing
  extractable on the page)`, `FAIL TestExtractDuplicateHeadingIDs (:127)`,
  `FAIL TestExtractCharsetDecoded (:170)`, `FAIL TestExtractMetadataAbsent
  (:284)`; the other six PASS.
- ran: after restoring `go.mod`/`go.sum` — `go build ./...` → clean;
  `go test ./internal/read/ -count=1 -run TestExtract` → all fail on the
  stub's `not_implemented`, i.e. the tree is back to the frozen baseline.
- note: other choices the candidate had to make that this job leaves
  unpinned (for the next job to accept or replace): a body that cannot be
  charset-decoded falls back to the raw bytes instead of a new error code
  (the taxonomy has none); a heading whose slug folds to empty becomes
  `section`; when the first section alone exceeds the cap only that
  section is kept and no marker is added (the job's wording covers the
  no-other-sections case only); the marker's chars are not charged against
  the cap (the case's bound allows cap + marker); markdown before the
  first heading is kept in `content` but belongs to no section; section
  titles come from the extracted DOM's heading text when it aligns with
  the markdown heading count, else from the markdown line.
