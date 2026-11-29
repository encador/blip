---
status: done
---
## State
Base: 2b73549892277b439c74f96ffea7ff20affbfd9e
Task: 0221 task 3
Done: delivered - the splitter is CommonMark-shaped (fence open/close by mark, run length and the ≤3-space indent bound, info string free of backticks), headings need ≤3 leading spaces, blank-line-only trim keeps code and preamble indentation, id assignment is linear (20k duplicates 19.4 s -> 0.02 s), plus the review-found CRLF closer fix; the project gate is fully green and every frozen pin holds
Blocked: -
## Work
- read: work/0238-splitter-truths.runner/job.md, work/0221-m9-bounded-truths.architect/job.md (task 3), internal/read/slug.go, extract.go (call sites, decodeBody), rank.go (fenceStart precedent), DESIGN §7 notes, DECISIONS 2026-11-28 splitter row
- measured: html2md emits bare ``` fences with no info string (probe, /tmp/0238)
- dispatch: 0239 splitter-truths-cases drafter -> delivered; six fixtures measured through the real pipeline, five red for their intended reasons, case 6 green on ids (19.38 s wall, the before-number), case 7 no pin corrections; escalated the info-string conflict (resolved in Decisions)
- commit: d76214c tests frozen - five red for their intended reasons, everything else green at the gate
- dispatch: 0240 splitter-truths-impl writer -> delivered; slug.go carries the whole change (splitFenceStart/splitFenceEnds, headingCandidate, trimBlankLines, per-base id counter), blocked on one stale Chars literal (109 vs 162, measured)
- commit: bccaf0c the splitter implementation
- dispatch: 0241 fence-chars-pin drafter -> delivered; the stale literal corrected 109 -> 162 with the boundary recorded (the 4-backtick block joins the before chunk; total content 257 unchanged)
- commit: 7a35459 the pin correction
- dispatch: 0242 splitter-truths-review reviewer -> one finding (CRLF closer) plus five uncovered cases; the runner measured all six live: the CRLF defect confirmed red, the five compositions already correct
- commit: b0ae326 review pins - CRLF red, five green guards
- dispatch: 0244 crlf-closer-fix writer -> delivered; splitFenceEnds admits a trailing CR, splitFenceStart/headingCandidate measured and untouched
- commit: 1c149b9 the CRLF fix
- dispatch: 0245 crlf-fix-review reviewer -> clean on the predicate; two comment-only defects, four more composed corners
- dispatch: 0246 crlf-seam-pins drafter -> delivered; three discriminating seam guards pinned green (mixed line endings, spaces-then-CR, mid-tail text)
- commit: 33699e2 the seam guards
- ran: the project gate at every close and now: build, vet, gofmt clean, 8 packages ok
## Decisions
- Opener remainder rule, decided against the drafter's blocked case: the contract's "nothing but whitespace after the run" read literally breaks the frozen task-2 githubRawMarkdownBody pin (measured, /tmp/0239: its ```sh fence would unprotect a `# this comment…` line - fake outline entry `this-comment-line-sits-inside-the-fence…` - and the inner ``` closer would then hide `## Publishing the notes`, the exact defect this task removes). The contract's operative clause is "a line-start ``` code span is never a fence", which is CommonMark's no-backtick-in-info rule; the package's three existing classifiers (rank.go fenceStart, capFenceStart, extract.go fenceEnds) all accept info strings. Settled opener: ≤3 leading spaces (tab disqualifies), run of 3+ backticks or tildes, remainder free of backticks (both marks - the fenceStart precedent); close: same char, run ≥ opener, only spaces/tabs (and, after the review fix, CR) after. All frozen pins hold under it.
- Fence classifier local to splitSections; rank.go/capBlocks/capFence* untouched (writer scope is slug.go). html2md emits bare ``` fences, so the HTML path is unaffected by the info-string question.
- Trim: blank-line-only trim for preamble and chunks (leading/trailing whitespace-only lines drop; content-line indentation verbatim), for the headingless body too.
- id sink: per-base counter + used set, cross-base collisions advance the counter; assigned ids identical to the rescan loop's (same, same-2, …) - pinned for the a/a-2/a-2-2/a-3 collision shape.
- Heading indent: ≤3 leading spaces, tab disqualifies, then atxHeading unchanged.
- Case 6 pins ids/count only (green today on ids); the 19.4 s wall time is the measured before-number (0.02 s after), no wall-clock assert in the suite.
- Pin correction 109 -> 162: forced, not silent - with the fake entry gone a chunk runs to the next heading, so the 4-backtick block joins `before` (109 + 2 + 51); total content 257 and `after` 92 unchanged, recorded in 0241's log and the test comments.
- 0245 review, comment-only defects (splitSections' closer doc still says "spaces or tabs"; the CRLF pin's comment still says "red today"): behaviour correct and pinned, recorded and closed per the cycle - no dispatch.
- 0245 review, composed case "lone CR ending a body with no LF": does not discriminate (pre-fix outline identical, the fence is open at EOF either way) - skipped as a pure composition, not pinned.
- 0245 review, the capBlocks interplay (a 4-space-indented closer inside a fence makes the cap cascade split the block where the splitter does not, under a cutting cap): pre-existing M4 cascade behaviour, untouched by this patch, outside task 3's case list and file scope - reopening it would move M4-frozen cascade pins outside this task's authority; recorded for the architect's closing run, not dispatched.
- Scratch removed: /tmp/0238, /tmp/0239, /tmp/0242, /tmp/0245, /tmp/0246.
