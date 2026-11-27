---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The runner's round-2 pin `TestExtractTwoSectionsExactlyAtCap`
(drafter 0181) pinned an expected outcome the runner mis-derived:
it demanded the item-fit loop NOT charge the content's terminator
newline. The writer's fix attempt (job 0182, blocked) measured the
contradiction: the pre-existing M3 pin
`TestExtractForJoinChargeBoundary` freezes the OPPOSITE convention
for the same loop — the cap charges the joins and the terminator
(two 68-rune passages: cap 139 keeps both, 138 drops the second) —
and the architect's case 9 says every non-keep-it-whole fixture
stays unchanged. The 0175 pins froze the terminator-free convention
only for the CUT path (the rune cut lands exactly at the cap). The
item-fit loop's charged convention is the contract's own boundary
rule; the 0181 pin is corrected to it.

## Do

Rewrite `TestExtractTwoSectionsExactlyAtCap` in
`internal/read/extract_test.go` to pin the charged convention at
the same fixture (keep the fixture, keep the measured chunk sizes
in the comment), mirroring `TestExtractForJoinChargeBoundary`'s
boundary pair:

- cap = the joined width INCLUDING the terminator (the current
  fixture: chunks 101 and 109, joined 212, content with terminator
  213): both sections kept, `truncated:false`, no marker, `chars`
  the measured whole content.
- cap = one less (212): the last section drops whole with the
  marker `… 1 sections omitted (109 chars)`, `truncated:true`,
  the first section's text present, the second's absent, `chars`
  respecting cap + marker.

Rename nothing else; the test keeps its name and position. Measure
both outcomes through the real pipeline first and pin the measured
values (the writer's blocked log records the same measurements:
cap 213 keeps both unmarked, cap 212 drops the second). Every other
test stays untouched.

## Read

- `internal/read/extract_test.go` - the pin to correct, and
  `TestExtractForJoinChargeBoundary` (the convention's frozen
  boundary pair)
- `work/0182-abs-cap-fix2.writer/log.md` - the blocked fix's
  measured contradiction
- `internal/read/slug.go` - `capCascade`'s `whole` measure
  (`joinParts`, terminator charged) and `capCutOne`'s `fits`
  (`joinedWidth`, terminator free)

## Done when

- the corrected pin is green along with the whole suite:
  `go build ./... && go vet ./... && gofmt -l . &&
  go test ./... -count=1`
- your log is `status: done` with the measurements recorded

## Stop if

- the measured outcomes contradict the two expectations above
