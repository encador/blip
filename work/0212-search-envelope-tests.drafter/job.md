---
agent: drafter
files:
  - internal/search/search_test.go
---

## Why

Task 6 of architect job 0173 (work/0173-m8-defects.architect/job.md):
search envelope hygiene, defects D10/D11. The frozen contract is
DESIGN §6 and DECISIONS 2026-11-27 (the six-key entry): the result
set is exactly six keys (title, url, content, truncated, engines,
published — array position is the rank); `score` is deleted from
`Result`, never renamed; a result whose `url` is not a parseable
http(s) URL with a non-empty host is dropped BEFORE limit slicing, so
a drop never consumes the limit; when every result is dropped the
envelope is `results: []` and the CLI exits 3 (the zero-results
signal, not a failure).

The production code does not have these behaviours yet: today
`internal/search/sanitise.go` maps a `Score` field into `Result`, and
`internal/search/search.go` sanitises every result and slices to the
limit with no url check. The CLI already exits 3 when
`len(env.Results) == 0`, so the all-dropped exit 3 needs no CLI
change.

## Do

Write the failing tests for the frozen case list into
`internal/search/search_test.go`, in that file's existing idioms
(the fake in `internal/testutil`, `okDo`, `onlyRequest` helpers as
appropriate). Every fixture goes through the real `search.Do` against
the fake instance — measure, never assume. Run the suite: every new
case must fail for its intended reason (the field/filter/shape does
not exist yet), everything else green, EXCEPT the existing
assertions that pin today's seven-key/score shape, which must be
re-frozen as part of this change: the `wantResKeys` list and the
`r.Score` assertion in `TestEnvelopeShapeAndKeys` change from
failing-because-missing to the new six-key/no-score expectations, and
those two edits are the only pre-existing assertions you touch.

The frozen cases:

1. Ten hostless-shell results (the brave-shell class: urls like
   `http:///go/v1/dest?x=…`, plus any other hostless or non-http(s)
   shapes you want to cover — empty url, `ftp://example.com/x`,
   relative `/path`) → `results: []`, non-nil, and the envelope
   marshals with `"results":[]`. (The exit-3 half is CLI-level; pin
   the empty-envelope half here and note it.)
2. A hostless result among good ones → dropped, the good ones pass
   in upstream order.
3. `--limit 3` with one dropped among four good → exactly the three
   good results in order (the drop does not consume the limit).
4. The envelope key set is exactly six per result, asserted by
   decoding the marshalled envelope into `map[string]any` and
   comparing the key sets — never a substring grep. `score` absent,
   `title/url/content/truncated/engines/published` present. Reuse the
   existing decode-shape pattern in `TestEnvelopeShapeAndKeys`.
5. Regressions, unchanged behaviour pinned as-is: sanitising
   (`TestSanitising`-class cases stay green), bangs, and
   `unresponsive_engines` passthrough.

The fake (`internal/testutil`) may keep emitting `score` in its
rendered bodies — a real instance does, and the client must drop it;
its `Result.Score` field is fixture surface, not the envelope. Do not
edit testutil.

The Go tests use `testutil.Fill` for good results; for hostless urls
build `[]testutil.Result` literals with the URL field set to the
hostless string — the fake passes it through verbatim.

Do not run `gofmt`-changing edits outside your file scope, do not
touch production code, do not commit.

## Read

- work/0173-m8-defects.architect/job.md — task 6, the contract
- DESIGN.md §6 (around lines 180–200) — the six-key envelope and the
  url rule as frozen
- DECISIONS.md 2026-11-27 — the six-key entry
- internal/search/search_test.go — the file you extend, its idioms
- internal/search/search.go, internal/search/sanitise.go — today's
  code (the defects), for context only
- internal/testutil/testutil.go — the fake; `Result.URL` is passed
  through verbatim, so hostless urls need no fake change

## Done when

- Every new case fails for its intended reason against today's code
  (six-key shape, url filtering, drop-does-not-consume-limit); the
  two re-frozen assertions in `TestEnvelopeShapeAndKeys` fail on the
  score key; every other existing test is green.
- `go test ./internal/search/ ./internal/cli/` shows exactly that.
- Your log records each case's measured failure output.

## Stop if

- A case cannot be produced through the real pipeline — report the
  measurement, never relax the pin silently.
