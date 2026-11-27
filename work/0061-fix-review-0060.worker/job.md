---
agent: worker
files:
  - internal/cli/read.go
---

# 0061 — fix review 0060 finding (task 3 fix-forward)

## Why

Review 0060 of task 0059 found no defects, and four of its five
uncovered cases pin already-correct behaviour. The fifth is a real
asymmetry, pinned in 55d9fdc where it fails against the current
implementation: stdin URL lines are trimmed but positional URLs are
not, so a shell-padded positional fails the whole call. This job
closes that one case; nothing else changes.

## Do

**`internal/cli/read.go`**: positional URLs are trimmed exactly like
stdin lines before they reach `read.NewFetcher`. Pinned by
`TestReadPositionalURLTrimmed` (a padded positional resolves and
fetches; the entry's url is the trimmed form).

The frozen case you must turn green (the only one currently failing):

`internal/cli/read_test.go`: `TestReadPositionalURLTrimmed`.

`TestReadBadNamedURLRefused` ("not a url" → 2 `invalid_flag`) and
`TestReadMalformedInMultiFailsWholeCall` must stay green: trimming
whitespace never rescues a malformed URL.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other behaviour; nothing beyond your role file.

## Read

- `internal/cli/read.go` — the positional/stdin URL assembly
  (`readNamedURLs`).
- `internal/cli/read_test.go` — `TestReadPositionalURLTrimmed` and the
  two green neighbours named above.

## Write

- `internal/cli/read.go`. Scratch in `/tmp/0061/`. Your own log beside
  this job.

## Done when

- The named case is green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make the failing one pass — report it,
  do not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
