---
status: done
---
## State
Base: b8337375ebff3ae13cf1215746d043c98b081d89
Done: one case appended to internal/read/extract_test.go (TestExtractForFourBacktickFenceAtomic), fixture + both assertion pins measured through the real pipeline (pre-fix red, post-fix green in a scratch copy with the job's fix). Suite: build/vet/gofmt clean, internal/read has 5 reds = the 0201 freeze's 4 table cases unchanged + the new one, every other package green. Not committed.
Blocked: -
## Work
- read: work/0202-fence-atomic.drafter/job.md, work/0202-fence-atomic.drafter/log.md,
  internal/read/rank.go (splitParagraphs toggle, fenceStart/fenceEnds, packParagraphs,
  rankingText), internal/read/extract_test.go (0201 block, forView/shortContent idiom,
  TestExtractForPreambleFenceAtomic, TestExtractForLongFenceWithBlankLineAtomic),
  internal/read/{model,views,extract}.go (View/ExtractView, forPayload, defaultMaxChars),
  work/0201-gfm-tables.drafter/job.md, work/0200-gfm-tables.runner/log.md, AGENTS.md traps
- scratch: /tmp/0202-fence-atomic.drafter/{probe,repo,pristine} - probe programs and two
  repo copies (pristine = pre-edit snapshot for the touched-files check; repo = the
  job's fix applied to splitParagraphs via fenceStart/fenceEnds, to measure the post-fix
  output before pinning). No file outside the test path and this log was written in the repo.
- changed: internal/read/extract_test.go - appended the 0202 block and
  TestExtractForFourBacktickFenceAtomic at the end of the 0201 block area (nothing else,
  verified by diff against the pre-edit snapshot: only this file differs)
- ran: probe on the pristine pipeline (fixture lint, pre-fix)
  default Extract: 1548 runes, outline [] (heading-less chunk), render clean:
    "````\nFIRSTHALF aaa... (729)\n```\n\nsentinelword SECONDHALF bbb... (745)\n````\n\nThe trailing prose mentions sentinelword once, briefly.\n"
  --for "sentinelword": 1 passage, sections=[{ID:"" Level:0 Title:"" Chars:806}],
    chars=807, content:
    "sentinelword SECONDHALF bbb ... bbb\n````\n\nThe trailing prose mentions sentinelword once, briefly.\n"
    -> first line IS the fence-body inner tail; count("````")=1, count("```")=1,
    no FIRSTHALF, no opening delimiter, trailing paragraph packed into the same passage
- ran: probe on the scratch copy with the job's fix (splitParagraphs tracks the fence
  run via fenceStart/fenceEnds)
  --for "sentinelword": sections=[{Chars:55} {Chars:1490}], chars=1548, content:
    "The trailing prose mentions sentinelword once, briefly.\n\n````\nFIRSTHALF aaa...\n```\n\nsentinelword SECONDHALF bbb...\n````\n"
    -> count("````")=2, count("```")=3, opener adjacent to FIRSTHALF, inner ``` inert,
    fence one 1490-rune passage (> 900), trailing paragraph separate at 55
- ran: go test ./internal/read/ -run TestExtractForFourBacktickFenceAtomic -> FAIL, first
  assertion: "the result opens on the fence-body line \"sentinelword SECONDHALF bbb ...\"",
  the measured today-output
- ran: same case against the fixed scratch copy -> PASS
- ran: go build ./... && go vet ./... && gofmt -l . -> clean
- ran: go test ./... -count=1 -> internal/read 5 reds (TestExtractTableMultiline,
  TestExtractTableForRowsChunked, TestExtractTableGFM, TestExtractTableEscapedPipeRow -
  the 0201 freeze, unchanged - plus TestExtractForFourBacktickFenceAtomic); cli, config,
  egress, instance, runtime, search, state green
- ran: full internal/read suite in the fixed scratch copy -> only the 4 frozen table reds,
  the new case green
## Decision (deviation, stated for the runner)
The fixture's content block is heading-less, while the job's fixture line says "a page
whose single section carries" the fence. Measured reason: every passage of a section
starts with its heading line (sectionPassages/packParagraphs), so with a kept heading the
returned passage's first line is the heading, never a fence-body line - the job's first
bullet ("no returned passage's first line is a fence-body line", the leak today) could not
be pinned as written. The heading-less chunk is what makes the measured leak - a result
that opens on the fence's inner tail - the passage's first line, exactly as the job's
## Why describes it. If the runner wants the heading kept instead, the fixture gains one
<h2> line and bullet 1 becomes vacuous today (bullets 2 and 3 still red).
