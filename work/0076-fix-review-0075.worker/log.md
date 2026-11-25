---
status: done
---
## State
Done: all five accepted findings fixed; the five frozen pins are green, the full suite is green, `go build ./... && go vet ./... && gofmt -l .` is clean (no gofmt hits).
Blocked: -
## Work
- read: `work/0076-fix-review-0075.worker/job.md` - the task.
- read: `internal/read/rank.go`, `internal/read/views.go`, `internal/read/extract.go`, `internal/read/slug.go` - the job's Read list (patterns: splitSections fence tracking, assemble joined measurement, stripLinkTargets).
- read: `internal/read/extract_test.go` (failing pins at 1638-1811, sibling pins at 1293-1606, fixtures `sectionPage`/`forRankPage`/`forTiesPage`, helpers `forView`/`sectionView`) - the frozen contract.
- changed: `internal/read/rank.go` - added `packParagraphs`, the greedy packer shared by sections and the preamble; `passageChunks` now packs preamble paragraphs at blank lines (heading-less, empty parent) instead of emitting the whole preamble; `sectionPassages` delegates to `packParagraphs`, and a body-less chunk now yields its heading line as a passage (heading-only section); `splitParagraphs` toggles `inFence` on ``` / ~~~ lines like `splitSections`, so a blank line inside a fence stays content and the block is one atomic paragraph; `rankPassages` tokenizes `stripLinkTargets(p.text)` so link labels score and destinations never do while emitted content stays markdown.
- changed: `internal/read/views.go` - added `capJoined`, which measures the blank-line-joined prefix with `joinParts` (M3 `assemble` rule); `sectionPayload` and `forPayload` now cap with it instead of weight-summing `capItems`, so joins are charged and the join over the cap drops the trailing item. Outline/links still use `capItems` unchanged. Corrected the `capItems` doc comment's truncated first line.
- changed: `internal/read/extract.go` - not needed: `stripLinkTargets` already exists there and is reused from `rank.go`, so no seam was added and the file is untouched.
- ran: `go test ./internal/read/ -run 'TestExtractForFenceNeverSplit|TestExtractForPreamblePacks|TestExtractSectionCapChargesJoins|TestExtractForHeadingOnlySectionRankable|TestExtractForLinkTargetsNeverScore' -count=1` -> FAIL before the change (all five), PASS after; all five report `--- PASS`.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> no output (clean).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> all packages ok (`internal/cli`, `internal/config`, `internal/egress`, `internal/read`, `internal/search`, `internal/state`; build/config/testutil have no test files), no failures.
