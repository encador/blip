# 0019 — M2 task 1 fix-forward: review 0018 cases

agent: worker
files:
  - internal/search/ (implementation files only; never internal/search/search_test.go)

## Why

Fix-forward for worker job 0017 (named in
`work/0017-fix-review-0016.worker/job.md`): its run is rejected on two
cases pinned by review 0018 (test commit e370c23); every other case is
green and not yours to touch.

## Do

Two failures to fix, and nothing else:

1. `TestResultsNullIsUnreachable` — a 200 body whose upstream `results`
   key is present but null (`{"query":"x","results":null}`) is an
   instance anomaly, not an empty search: `KindUnreachable`, exactly
   like a missing key or a wrong shape. The current key-presence check
   passes because a null value unmarshals cleanly; make usability
   require a present, non-null, correctly shaped `results`.
2. `TestUnterminatedCSISwallowsTail` — a CSI sequence (ESC or U+009B)
   with parameters but no final byte, at the end of the text, consumes
   to the end: `fl\u009b31` sanitises to `fl`. Terminal semantics: an
   unterminated escape sequence never leaks its parameters.

Then run the full suite: all of `internal/search/search_test.go` (24
cases) must pass in `go test ./... -count=1`, with build, vet and gofmt
clean.

## Do not

- Do not touch any test, `internal/testutil/`, `internal/egress/`, or
  any behaviour beyond the two cases; do not add dependencies.

## Read

- `internal/search/search_test.go` — the two failing cases and the 22
  green ones you must not regress
- `internal/search/search.go` — the usability check (`rawEnvelope`)
- `internal/search/sanitise.go` — the ANSI matching

## Write

- `internal/search/` implementation files
- your log at `work/0019-fix-review-0018.worker/log.md`

## Done when

- `go test ./internal/search/ -count=1` fully green (24 cases) and
  `go test ./... -count=1` too
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a pinned case seems wrong or unpassable for a reason this job does not
  cover → `Blocked:` with the case and the run output
- a fix would alter any green case's behaviour → stop and report which
- the same failure survives two fixes → stop, report the commands you ran
