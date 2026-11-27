---
agent: writer
files:
  - internal/read/slug.go
---

## Why

The second review round of the absolute cap (runner
`work/0174-abs-cap.runner`, reviewer 0180) found one more defect,
measured and frozen as the failing pin
`TestExtractTwoSectionsExactlyAtCap` in `internal/read/extract_test.go`
(drafter 0181): `capCascade`'s item-fit measure `whole()` counts the
content's trailing terminator newline (it measures through
`joinParts`), while the cut path's `fits` does not (`joinedWidth`).
A body whose joined content lands exactly on the cap by the fit
measure — the terminator makes the whole-content check one rune
over — drops its last whole section and reports `truncated:true`.
The same gap was fixed one level down in the last round
(`TestExtractExactAtJoinedWidthCap`); this pin extends it to the
item-fit loop.

## Do

Make `capCascade`'s fit measures consistent: the whole-item fit
(`whole`, the kept loop) must measure by `joinedWidth` — no
terminator newline charged — exactly like `capCutOne`'s `fits`
already does. An exactly-at-cap joined content then fits whole:
nothing drops, no marker, `truncated:false` (the one-newline
terminator is the accepted overshoot, the pin's `chars` reflects
it). Keep every green test green, including
`TestExtractExactlyAtCap` (early return),
`TestExtractExactAtJoinedWidthCap`,
`TestExtractPreambleFenceDefaultView`,
`TestExtractLinesCutAndFenceDropped`, and the whole job-0175/0178
pin set; the unchanged markers' byte-exact texts are pinned.

## Read

- `internal/read/extract_test.go` - the pin; read-only
- `internal/read/slug.go` - `capCascade` (the `whole` closure),
  `joinedWidth`, `capCutOne`
- `DESIGN.md` §7 cap block - the accepted one-newline overshoot

## Done when

- the project gate is green: `go build ./... && go vet ./... &&
  gofmt -l . && go test ./... -count=1`
- `TestExtractTwoSectionsExactlyAtCap` passes and every other test
  stays green
- your log is `status: done` with the gate output recorded

## Stop if

- the pin cannot be made green without changing it or without a
  file outside `files:`
