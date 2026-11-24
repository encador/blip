---
status: done
---
## State
Done: replaced the `internal/read` extraction stub with the corrected-rule
implementation (the job's four-case contradiction resolved in favour of the
frozen cases: `empty` only for a whitespace-only body, `needs_js` only for a
below-500 body that carries a `<script src>`), split the document model and
slug/splitting helpers into `model.go`/`slug.go`, added the two pinned
dependency versions, and turned all 10 frozen extraction cases green while
task 1's fetch cases stay green. `go build ./...`, `go vet ./...`,
`gofmt -l .` (empty) and `go test ./... -count=1` are all clean; no
`not_implemented` value remains in `internal/read`.
Blocked: -
## Work
- read: `internal/read/extract.go` - the stub whose exported shapes are the
  contract; replaced, its model types moved to `model.go`.
- read: `internal/read/extract_test.go` - the 10 frozen cases and the exact
  marker/caps they pin.
- read: `work/0050-extract-model.worker/log.md` - the measured rule
  contradiction and the API findings.
- read: `go.mod` - existing requirements to preserve.
- read: `internal/read/fetch.go` - `FetchResult`, `Error`, `CodeTooLarge`
  (needed to build the result and emit the pre-scan error; not modified).
- read: `DESIGN.md` §7 (196-300) - beyond `## Read`; forced by the exact
  marker spelling, section-id/duplicate-suffix and cap semantics that the
  job states in shorthand. Confirms the taxonomy and the 20000 default.
- read: `/tmp/0050/repo/internal/read/{extract,model,slug}.go` - the
  candidate the job names; reviewed against every 0051 decision
  (html.Parse -> `Parser.ParseDocument`, `html2md.ConvertNode`, raw-bytes
  fallback, `section` for empty slugs, whole-first-oversize + no marker,
  marker outside the cap, preamble kept, DOM heading text with markdown
  fallback) and reused verbatim except one comment naming the wrong type.
- read: `/tmp/0050/repo/go.mod` - the resolved dependency set and versions.
- changed: `internal/read/extract.go` - the extraction pipeline: charset
  pre-decode, 50,000-start-tag hostile pre-scan -> `too_large`, metadata
  read, readability parse, markdown conversion, corrected threshold rule,
  truncation and document assembly.
- changed: `internal/read/model.go` - `Section`, `Link`, `Document`,
  `CodeNeedsJS`, `CodeEmpty`, moved out of the stub unchanged.
- changed: `internal/read/slug.go` - slug ids with `-2` duplicate suffixes,
  markdown section splitting at ATX headings outside fences, and the
  structural truncation assembler with the exact
  `… N sections omitted (N chars)` marker.
- changed: `go.mod`/`go.sum` - added
  `codeberg.org/readeck/go-readability/v2 v2.1.3` and
  `github.com/JohannesKaufmann/html-to-markdown/v2 v2.5.2` (plus their
  indirect deps) via `go get`, then `go mod tidy`; pflag v1.1.0, x/net
  v0.63.0 and x/text v0.44.0 untouched.
- ran: `go get codeberg.org/readeck/go-readability/v2@v2.1.3
  github.com/JohannesKaufmann/html-to-markdown/v2@v2.5.2` -> added at those
  versions.
- ran: `go mod tidy` -> new modules recorded as direct, existing
  requirements unchanged.
- ran: `go build ./...` -> clean.
- ran: `go vet ./...` -> no output.
- ran: `gofmt -l .` -> no output.
- ran: `go test ./internal/read/ -count=1 -run TestExtract -v` -> all 10
  PASS.
- ran: `go test ./... -count=1` -> every package ok (fetch cases, cli,
  config, egress, search, state), no failures.
- note: precedence between `needs_js` and `empty` when a below-500 body is
  whitespace-only *and* carries a `<script src>` is not pinned by any case;
  implemented as the referenced 0050 candidate does (the script check is
  evaluated first, so such a page is `needs_js`). No other choice was left
  open by the job's Decision list.
