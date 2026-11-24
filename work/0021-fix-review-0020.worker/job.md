# 0021 — M2 task 1 fix-forward: review 0020 cases

agent: worker
files:
  - internal/search/ (implementation files only; never internal/search/search_test.go)

## Why

Fix-forward for worker job 0019 (named in
`work/0019-fix-review-0018.worker/job.md`): its run is rejected on two
cases pinned by review 0020 (test commit a98c1c7); every other case is
green and not yours to touch.

## Do

Two failures to fix, and nothing else:

1. `TestUnterminatedCSIConsumesTrailingText` — terminal semantics for
   an unterminated CSI mean consume-to-end, not stop-at-first-non-class
   rune: `fl\u009b31é après` sanitises to `fl` (everything from the
   introducer to the end of the text goes), `a\x1b[31文b` to `a`, and
   the entity-decoded tail `fl\u009b31&#233;` to `fl` (entities decode
   before the ANSI pass). A *terminated* sequence still strips exactly
   itself: the pinned green cases `fl\u009b31mred text` → `flred text`
   and `fl\x1b[31` → `fl` must not regress. Prefer the final byte
   (`[@-~]`) when one is present; only when none arrives before the end
   of the text does the sequence consume the rest of the text. One way
   with RE2 semantics: make the tail alternative
   `[@-~]|[\s\S]*` (final byte first, then everything).
2. `TestResultsKeyIsCaseSensitive` — usability requires the upstream
   `results` key exactly as the instance writes it (lowercase). Go's
   `encoding/json` matches struct fields case-insensitively, so
   `{"Results":[]}` currently passes as an empty search; it is
   `KindUnreachable`. Probe the raw body (e.g. decode into
   `map[string]json.RawMessage` and check the literal `"results"` key)
   instead of relying on the struct tag alone.

Then run the full suite: all of `internal/search/search_test.go` (27
cases) must pass in `go test ./... -count=1`, with build, vet and gofmt
clean.

## Do not

- Do not touch any test, `internal/testutil/`, `internal/egress/`, or
  any behaviour beyond the two cases; do not add dependencies.

## Read

- `internal/search/search_test.go` — the two failing cases and the 25
  green ones you must not regress
- `internal/search/sanitise.go` — the ANSI matching
- `internal/search/search.go` — the usability gate (`usableResults`,
  `rawEnvelope`)

## Write

- `internal/search/` implementation files
- your log at `work/0021-fix-review-0020.worker/log.md`

## Done when

- `go test ./internal/search/ -count=1` fully green (27 cases) and
  `go test ./... -count=1` too
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a pinned case seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- a fix would alter any green case's behaviour → stop and report which
- the same failure survives two fixes → stop, report the commands you ran
