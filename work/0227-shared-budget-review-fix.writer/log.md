---
status: done
---
## State
Base: eb33d8379237940380e6f67caf25e354a2aa615b
Done: `linksPayload`'s non-positive-remainder path fixed in views.go: no
      link emitted, the whole-links marker counting every link, the
      outline marker unchanged, `truncated: true`. The red pin
      TestExtractLinksViewZeroRemainderNoPhantomEntry now passes, every
      existing --links pin is unchanged and green, and the project gate
      is green (build, vet, gofmt clean; all packages ok).
Blocked: -
## Work
- read: work/0227-shared-budget-review-fix.writer/job.md (whole)
- read: work/0227-shared-budget-review-fix.writer/log.md (the stamped Base)
- read: internal/read/views.go (whole: linksPayload, cutLink, budget,
  drawEntries, compose - the code the fix lands in)
- read: internal/read/extract_test.go (5740-5870: the red pin, its
  zeroRemainderPage fixture and the green remainder pin above it;
  849-1089 and 2768-2838: the other links pins - view, small cap, first
  item exceeds, cap boundary, single link over cap - to see which shape
  each pins before changing the cut branch)
- read: work/0226-shared-budget-review-pins.drafter/log.md (whole: the
  measured today-shape, the pinned honest shape, the fixture weights)
- read: /tmp/0226-shared-budget-review-pins.drafter/probe-c.txt (the
  probe measurement of the pin's fixture: outline 1/15 + link 33, today
  links [{ }], content "… 33 chars omitted" + outline marker)
- changed: internal/read/views.go - linksPayload's cut branch made a
  three-way switch: `maxChars <= 0` emits no link and the
  `… N links omitted (C chars)` marker over all N links and all dropped
  chars; `len(links) > 0` keeps today's kept-some marker; the default
  keeps today's cut-within-the-first-link path (text first, URL whole,
  URL-alone rune-cut) unchanged. Local `cutChars`/`droppedChars` moved
  into the branch (`droppedChars` now scoped there, `cut` folded into
  the tail marker), and the linksPayload doc comment gained one clause
  naming the non-positive-remainder shape.
- ran: gofmt -l . && go build ./... && go vet ./... && go test
  ./internal/read/ -run 'TestExtractLinksView' -count=1 -v -> build ok,
  vet no output, gofmt no hits; all seven --links tests PASS, the red
  pin among them (TestExtractLinksViewZeroRemainderNoPhantomEntry,
  TestExtractLinksViewRemainderAfterOutline, ...SmallCap,
  ...FirstItemExceeds, ...CapBoundary, ...SingleLinkOverCap,
  TestExtractLinksView)
- ran: project gate `go build ./... && go vet ./... && gofmt -l . && go
  test ./... -count=1` -> build ok, vet no output, gofmt no hits; every
  package ok (cli 0.138s, config, egress, instance 14.093s, read 0.278s,
  runtime, search 1.547s, state).
- note: no test file touched, no git run. Only internal/read/views.go and
  this log were written; scratch was not needed beyond reading the
  drafter's probe output in /tmp.

## Why the fix is the honest shape (measured against the pin's fixture)

zeroRemainderPage: outline entries cutoff(15) + trailing(19) = 34, cap 15,
one link 33 = 7-rune text over the 26-rune resolved url. The outline
draws 15, the trailing entry drops with its marker, the links remainder
is 0. Before: the fall-through cut branch called cutLink(link, 0), whose
"URL alone over the remainder" case returns "","" with a 0-rune URL slice
- a phantom entry - plus a `… 33 chars omitted` cut marker. After: the
`maxChars <= 0` branch emits nothing and records
`… 1 links omitted (33 chars)`, so doc.Links is the non-nil empty array
the pin demands, the outline marker still follows the payload via
budget.compose, and truncated is true. A positive remainder keeps the
cut-within path untouched: cap 100 on longTextLinkPage still cuts one
rune of text and reports `… 1 chars omitted`, and cap 30 on linksCapPage
still cuts the first link to 9 text runes with its URL whole - both pinned
green above.
