---
status: done
---
## State
Base: 114ce259121973368531e1897c0e27edd8e49e58
Done: the shared payload budget and the explicit-false view fix are
      implemented in `internal/read/views.go` and `internal/cli/read.go`,
      with the one sanctioned delegating edit in `internal/read/extract.go`.
      24 of the 25 frozen cases pass, the whole rest of the suite is green,
      and `go build ./... && go vet ./... && gofmt -l .` is clean. The 25th,
      `TestExtractOutlineViewSmallCap`, cannot pass without contradicting two
      other frozen pins (below). `internal/read/slug.go` needed no change:
      both the entry weight and the allocation live in views.go.
Blocked: `internal/read/extract_test.go:828` (`TestExtractOutlineViewSmallCap`)
      requires the `--outline` view's dropped-entry marker to begin
      `… 6 sections omitted (`; `extract_test.go:5656`
      (`TestExtractOutlineViewSharedBudgetTrailingDrop`) and
      `extract_test.go:1012` (`TestExtractOutlineViewFirstItemExceeds`)
      require, from the same view through the same `outlinePayload` path and
      by exact string equality, `… 30 outline entries omitted (1076 chars)\n`
      and `… 3 outline entries omitted (27 chars)\n`. One marker per payload
      cannot be both. Measurement: `bigPage(8,300)` at cap 20 keeps 2 of its
      8 entries (16 of their 64 runes; each weighs 8 = id 2 + title 2 + level
      1 + 3 chars digits) and drops the trailing 6 weighing 48, producing
      `… 6 outline entries omitted (48 chars)\n` — which is exactly the new
      pin the drafter's own log records for this test ("cap 20, 2 kept, "… 6
      outline entries omitted (48 chars)""), so the assertion's noun reads as
      a transcription slip; the other two assertions in the same case (2 kept
      entries, a ` chars)\n` suffix) are satisfied by that content.
      Question for the runner/architect: correct line 828's noun to
      `outline entries` (my read — it disagrees with the drafter's recorded
      pin and with five other outline-entry pins), or, if the outline view's
      own marker noun is to stay `sections`, re-pin 5656 and 1012 as well. I
      edited no test file; the implementation on disk is the contract's, so
      either decision is a one-line change on the test side or a one-constant
      change (`outlineEntries`) on mine.

## Work
- read: `work/0224-shared-budget-impl.writer/job.md` and `log.md` — the task
  and the stamped base.
- read: `work/0223-shared-budget-cases.drafter/job.md` and `log.md` — the ten
  cases, every fixture measurement, and the pin-correction table with the
  forced numbers.
- read: `work/0221-m9-bounded-truths.architect/job.md` — task 1's contract
  and the phase-0 DESIGN §7 blocks.
- read: `work/0222-shared-budget.runner/log.md` — no decisions recorded there
  yet; the drafter job's pin list is the settled design it names.
- read: `internal/read/views.go` (the five payloads, `capItems`, `cutLink`,
  `omissionMarker`), `internal/read/slug.go` (assemble, capCascade,
  capCutOne, capBlocks, joinParts, joinedWidth, splitHeadingLine),
  `internal/read/extract.go` (Extract, extraction, buildExtraction,
  sectionModel, document), `internal/cli/read.go` (readUsageText, runRead,
  readView, readOne).
- read: `internal/read/extract_test.go` and `internal/cli/read_test.go` —
  every frozen cap/view pin by name, the new M9 cases, the `outlineWeight`/
  `outlineWeightSum` helpers, `asyncioPage`, `bigPage`, `checkCapBound`,
  `markerRegion`, `reItemsMarker`.
- read: `work/0015-search-client.worker/log.md` (beyond `## Read`) — the
  project's precedent for a blocked log's shape (status done, Blocked carrying
  the question) and for leaving the scoped implementation in place.
- changed: `internal/read/views.go` — added the `budget` type
  (`remaining`/`markers`/`truncated`, `drawEntries`, `compose`), `entryWeight`
  (`runeCount(id)+runeCount(title)+digits(level)+digits(chars)` via
  strconv.Itoa, the same formula the tests' local helper uses),
  `defaultPayload`, and the `outlineEntries`/`sectionEntries` nouns; every
  payload now allocates navigator-first — outline, then its sections metadata
  entries (`--section`'s matched candidates, `--for`'s ranked parents with the
  passage's own text length for chars), then the main field from the
  remainder through the unchanged cascade — reports each field's own marker
  after the cascade content (outline first, each on its own line, never
  charged), sets `truncated` on any drop or cut anywhere and `chars` to
  `runeCount(content)`; the `--outline` view draws the whole cap;
  `truncationMarker` removed as dead after the rewrite; file header notes the
  shared budget.
- changed: `internal/read/extract.go` — exactly the one sanctioned edit:
  `Extract`'s assemble/document tail replaced by
  `return defaultPayload(ex, rawURL, fr, maxChars), nil` (doc comment updated
  to say the outline draws first). No other change there.
- changed: `internal/cli/read.go` — `readView` now builds its exclusion set
  from the flag *values* for the two bools (`--outline=false`/`--links=false`
  select nothing) and from `fs.Changed` for `--section`/`--for`, so the
  Changed-based empty-value refusals and the "exclusion wins over an empty
  value" pins keep their order; `readUsageText` states that `--max-chars 0`
  is the 20000 default and that only truthy views are exclusive.
- changed: `internal/read/slug.go` — nothing, deliberately: the entry weight
  is a views.go concern and the cascade it feeds is unchanged, so the file
  stayed byte-identical.
- ran: `go test ./internal/read/ ./internal/cli/ -count=1` (baseline, before
  any edit) -> 22 read + 3 cli failures, the frozen 25, each for the
  shared-budget reason the drafter recorded.
- ran: `go build ./... && go vet ./... && gofmt -l .` (after the edits) ->
  clean, no output.
- ran: `go test ./internal/cli/ -run
  'TestReadLinksViewPayloadBounded|TestReadExplicitFalseViewFlag|TestReadOutlineMaxCharsZeroIsDefault'
  -v` -> all three PASS.
- ran: `go test ./internal/read/ -run 'TestExtractOutlineViewSharedBudget|TestExtractDefaultViewAsyncioOutlineCharged|TestExtractDefaultViewFarmCapOne|TestExtractDefaultViewHeadingFarmPressure|TestExtractLinksViewRemainderAfterOutline|TestExtractOutlineViewSmallCap'
  -v` -> all PASS except `TestExtractOutlineViewSmallCap`:
  `extract_test.go:829: content "… 6 outline entries omitted (48 chars)\n", want the whole-item marker`.
- ran: `go test ./... -count=1` (the gate's last leg) -> cli, config, egress,
  instance, runtime, search, state ok; `internal/read` fails on
  `TestExtractOutlineViewSmallCap` only — the 24 other frozen cases (including
  the 18 re-measured pins) are green and nothing else regressed.
- ran: the full gate as written, twice — the second time after the comment
  pass on views.go —
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  -> build/vet/gofmt clean (no `gofmt -l` hits), same single failure
  `internal/read TestExtractOutlineViewSmallCap`,
  `extract_test.go:829: content "… 6 outline entries omitted (48 chars)\n",
  want the whole-item marker`; every other package and case green.
- note: originals of the four scoped files were copied to
  `/tmp/0224-shared-budget-impl.writer/orig/` before the first edit (scratch,
  unused: nothing was reverted).
