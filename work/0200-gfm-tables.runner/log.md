---
status: done
---
## State
Base: 024ba2f221af4fffc7e1e741ab6d85e7343f985f
Task: 0173 task 4
Done: delivered - writer fix (6590d45) and review pins (ef3f15b), full
gate clean at HEAD
Blocked: -
## Work
- read: work/0201-gfm-tables.drafter/job.md, work/0201-gfm-tables.drafter/log.md,
  architect job task 4, DESIGN §7 extraction notes, DECISIONS row 41,
  internal/read/{extract,rank}.go, extract_test.go block 0201
- dispatch: 0201 drafter -> 5 cases added to extract_test.go, measured pre/post
  outputs reported (layout 547 runes, long-rows 2 passages 884/817, data 6
  GFM lines, prose 249 byte-identical, pipes escaped \|), freeze verified
  by me: build/vet/gofmt clean, 4 red intended, rest green
- commit: b833737 freeze D6 cases
## Decisions
- read: writer diff (extract.go markdownConverter, rank.go splitParagraphs)
- dispatch: 0203 writer -> both files changed as scoped, tree checked
  (exactly job files + log, zero new commits), gate re-run by me: green
- commit: 6590d45 D6 fixed
- decision: closed the splitParagraphs four-backtick gap rather than
  recording it as pre-existing - measured reachable (scratch probe:
  --for splits an oversize ```` block at its inner ``` and returns a
  passage opening on the fence tail), rank.go was already a writer file
  and fenceStart/fenceEnds (length-matched) already existed in it;
  pinned as 0202's case before the writer ran
- decision: writer reported a stale sentence in slug.go (~686) still
  describing splitParagraphs' fence tracking as the toggle -
  comment-only defect, behaviour correct and pinned, recorded here and
  closed without a dispatch (slug.go outside this task's writer files)
- dispatch: 0204 reviewer -> frozen cases judged covered; two findings,
  five uncovered cases
- triage:
  - finding rank.go:165 (a prose line starting with a raw pipe becomes
    a row unit): discarded - the frozen contract defines a table block
    by line shape itself ("consecutive lines whose first non-space
    char is |"), the writer implements exactly that, and the effect on
    the rare reachable input is a --for passage-boundary shift, content
    unchanged
  - finding extract.go plugin NewlineBehaviorSkip (multi-line cells,
    nested tables, role=presentation fall to the tr fallback, no GFM
    lines): accepted - the contract pins the stock plugin as stock;
    the fallback is the library's measured behaviour the contract
    adopts; the extract.go comment describes the normal case
  - uncovered 1 (single row over cap): composition of unit-never-cut
    (pinned 0202) and rows-as-units (pinned case 2) - no separate pin
  - uncovered 3 (headless table page): composition of case 2 with
    preamble packing already pinned - no separate pin
  - uncovered 4/5 (role=presentation default view, caption shape):
    stock-plugin behaviour the contract adopts wholesale, no contract
    statement of expected shape - recorded, no pin
  - uncovered 2 (pipe lines inside a fence): genuine interaction of
    the two new rules' ordering - pinned (0205) as
    TestExtractForPipeRowsInsideFence, measured green
- dispatch: 0205 drafter -> pin measured green, gate clean
- commit: ef3f15b review pins
- read: reviewer/drafter logs, the new test, plugin table.go/3_render.go
- commit: <this> final log
- decision: slug.go ~686 stale sentence (fence tracking described as
  the toggle) - comment-only, behaviour correct and pinned, closed
  without dispatch; noted for the architect's fold-in
