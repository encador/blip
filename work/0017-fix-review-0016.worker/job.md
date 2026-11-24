# 0017 — M2 task 1 fix-forward: review 0016 cases

agent: worker
files:
  - internal/search/ (implementation files only; never internal/search/search_test.go)

## Why

Fix-forward for worker job 0015 (named in
`work/0015-search-client.worker/job.md`): its run is rejected on three
cases pinned by review 0016 (test commit cebf470); the other ten-plus
cases remain green and are not yours to touch.

## Do

Three failures to fix, and nothing else:

1. `TestNonSearchJSON200IsUnreachable` — a 200 body that decodes as JSON
   but is not a search response (`{}`, `null`, an object with no
   `results` key) must be `KindUnreachable`, exactly like a non-JSON
   body. Decide usability at the presence of the upstream `results` key,
   not at decode success. A response carrying `"results": []` is a
   valid empty search and stays a success.
2. `TestTagWithQuotedGTStrips` — a `>` inside a quoted attribute value
   is part of the tag: `<a title="a>b">link</a>` must strip to nothing.
   Replace the regular-expression tag stripping with the
   `golang.org/x/net/html` tokenizer (`html.NewTokenizer`): emit only
   text tokens (and the text of comments never), skipping every other
   token. DESIGN §12 requires a mature library for attacker-controlled
   HTML; the module is already a direct dependency. Keep the existing
   property the current code has: a bare `<` that does not start a tag
   stays visible text (the tokenizer gives you this for free).
3. `TestC1CSIIsStripped` — the C1 form of CSI, U+009B, introduces an
   ANSI sequence just like ESC: `fl\u009b31mred text` sanitises to
   `flred text`. Extend the ANSI matching to U+009B-introduced CSI
   sequences (parameters and final byte included); U+009B alone is not
   a control rune Go's `unicode.IsControl` keeps... check: it *is*
   removed by the existing control pass, but its parameters survive —
   the sequence must match and go whole.

Then run the full suite: all of `internal/search/search_test.go` (the
11 frozen cases plus the 7 pinned cases) must pass in
`go test ./... -count=1`, with build, vet and gofmt clean.

## Do not

- Do not touch any test, `internal/testutil/`, `internal/egress/`
  (nothing there is yours in this job), or any behaviour beyond the
  three cases; do not add dependencies (x/net is already direct).

## Read

- `internal/search/search_test.go` — the three failing cases and the
  green ones you must not regress
- `internal/search/sanitise.go` — the current sanitiser
- `internal/search/search.go` — the response handling (`rawEnvelope`)
- `DESIGN.md` §12 — the mature-library rule for attacker-controlled
  HTML parsing

## Write

- `internal/search/` implementation files
- your log at `work/0017-fix-review-0016.worker/log.md`

## Done when

- `go test ./internal/search/ -count=1` is fully green (18 cases) and
  `go test ./... -count=1` too
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a pinned case seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- the tokenizer change would alter any green case's behaviour → stop
  and report which, rather than adjusting the case
- the same failure survives two fixes → stop, report the commands you ran
