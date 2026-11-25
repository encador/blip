---
status: done
---
## State
Base: 3e44df24f9368016dfdf29cc9453355b1bace46f
Milestones: M1 done, M2 done, M3 done; M4 in flight (this job); M5-M6 remaining
Done: phase 0 contract edits; task 1 (0064 via probe 0065; fixes 0067, 0069, 0071; reviews 0066, 0068, 0070, 0072); task 2 (0073 via probe 0074 with the positive-only correction; fixes 0076, 0078, re-split 0080 + 0081, close-out 0083; reviews 0075, 0077, 0079, 0082, 0084); task 3 (0085; fixes 0087, 0089; reviews 0086, 0088, 0090)
Remaining: -
Tree: clean
Blocked: -
## Work
- commit: d283f92 job and log opened (Base 3e44df2)
- commit: 8f542c7 phase 0 — DESIGN §7 taxonomy rows no_section/no_match + the view-payload block, three DECISIONS entries, PLAN M4 row restated
- changed: internal/read/views.go (stub: View/ViewKind/ExtractView, not_implemented for every non-default view) + internal/read/extract_test.go (8 cases) - task 1 test freeze; run verified: 7 fail on not_implemented, the default-equivalence pin passes on the stub as designed, everything else green
- changed: internal/read/extract_test.go (2d5de3e) - pin correction before any dispatch: the four link fixtures carried h1s identical to their titles, and readability strips title-duplicate headings (M3 D15, hit three times there) - TestExtractLinksView's outline pin could never be satisfied; fixture titles renamed, assertions unchanged
- commit: 8b7883f task 1 tests frozen; 96f68e1 worker job 0064 + probe job 0065
- dispatch: 0065 verify-views-probe from 28b35ad - the tree was clean; read-only, log only on return. All 8 cases satisfiable; measured: sections 306 runes (not ~307), link entries 41 (not 42), readability leaves `#fragment` hrefs unresolved so fragment detection must see the raw href
- changed: test comments corrected to the measured sizes (28b35ad), job 0064 carries the fragment-detection note
- dispatch: 0064 views-outline-links from 28b35ad - the tree was clean; checks clean on return (exactly the job's files + log, rev-count 0); worker caught and fixed its own first-item-exceeds marker-sum defect before claiming green
- ran: acceptance - go build/vet/gofmt clean, go test ./... -count=1 fully green, 8/8 frozen cases on my own run
- commit: abf5cc0 task 1 (worker 0064's implementation + log); diff at /tmp/0064/diff.patch (266 lines)
- dispatch: 0066 review-t0064 from 4207ae6 - the tree was clean; on return only its log
- triage 0066: finding 1 accepted (articleLink drops an anchor whose href fails url.Parse - `/deal%2` class of data lost); finding 2 accepted as comment correction ("navigation and footer never reach this node" overclaims - readability removes footer/aside, not in-article nav); five uncovered cases all in scope - frozen green against 0064 (first-item-exceeds ×2, cap boundary 205/204, credentialed base stripped, multiline anchor collapse)
- commit: 7285402 review pins + 0066 log
- changed: DESIGN §7 links bullet + DECISIONS entry - the verbatim-href rule (an unparseable href is data, not a drop); scratch measurement first (/tmp/0063/malformed): readability keeps both malformed-href anchors with raw hrefs intact, so the pin is satisfiable
- changed: internal/read/extract_test.go - TestExtractLinksMalformedHrefKept frozen failing (links [] against 0064)
- commit: acaa5fa malformed-href pin + contract line; ff85d14 fix job 0067
- dispatch: 0067 fix-review-0066 from ff85d14 - checks clean; acceptance green on my own run
- commit: 64fcb7a fix-forward (worker 0067 + log); diff at /tmp/0067/diff.patch (87 lines); 1cb232f review job 0068
- dispatch: 0068 review-t0067 from 1cb232f - the tree was clean; on return only its log
- triage 0068: finding 1 accepted - rawScheme stops at the first control byte, so `java&#9;script:alert(1)` (a tab browsers strip inside URLs, WHATWG) loses its scheme and is kept, regressing the non-http(s) skip list; finding 2 (comment parenthetical too narrow) ride-along; five uncovered cases in scope - frozen: four green against 0067 (ftp drop, in-article nav kept, aside dropped, uppercase kept), one red (the control-byte javascript anchor)
- changed: DESIGN §7 links bullet + DECISIONS entry - the classification: strip tab/LF/CR, keep http(s) as written, skip non-http(s), skip any other control byte before the scheme terminator
- commit: 5fba5ea pins + contract line; 78147c8 fix job 0069
- dispatch: 0069 fix-review-0068 from 78147c8 - checks clean; acceptance green on my own run
- commit: a0a3662 second fix-forward (worker 0069 + log); diff at /tmp/0069/diff.patch (91 lines); 48e7bf6 review job 0070
- dispatch: 0070 review-t0069 from 48e7bf6 - the tree was clean; on return only its log; verdict: the four frozen fix cases satisfied, no extra behaviour change
- triage 0070: finding 1 accepted as comment-only (the comment claims control bytes are never emitted; the code and the DECISIONS rule keep an http href with a byte after the terminator - behaviour pinned correct, comment the defect); finding 2 discarded - the control-byte rule is a verbatim-path rule, the parseable path emits valid escaped URLs, and the closed skip list never named fragments (the boundary is pinned instead); five uncovered cases in scope - frozen all green against 0069
- commit: 8d472f3 pins + 0070 log; 5beb482 comment fix job 0071
- dispatch: 0071 fix-comment-0070 from 5beb482 - checks clean; diff verified comment-only on my own read; acceptance green
- commit: daf4648 comment fix (worker 0071 + log); 275bab1 review job 0072
- dispatch: 0072 review-t0071 from 275bab1 - the tree was clean; findings: none; four rule-composition uncovered cases in scope - frozen all green against 0071
- commit: fe0f9a1 pins + 0072 log - task 1 triage clean, task 1 ACCEPTED (23 view pins green: 8 frozen + 5 review + 1 malformed + 5 classification + 4 composition)
- commit: fe0f9a1 review 0072 pins + 0072 log - task 1 triage clean, task 1 ACCEPTED (23 view pins green: 8 frozen + 5 review + 1 malformed + 5 classification + 4 composition)
- commit: 329d389 task 1 accepted (log)
- changed: internal/read/model.go (CodeNoSection, CodeNoMatch) + internal/read/extract_test.go (17 cases) - task 2 test freeze; all 17 fail on not_implemented, everything else green
- commit: de01726 task 2 tests frozen; 44bcf38 worker job 0073 + probe job 0074
- dispatch: 0074 verify-views2-probe from 44bcf38 - read-only; two blocking contradictions measured: (1) no zero-score fill policy satisfies the frozen cases - and any fill is the mislead no_match exists to prevent (no score field in the model), (2) term-count BM25 lengths break the frozen exact tie, rune lengths tie exactly (0.464248483 both)
- changed: pins corrected in place before the writer ran - ForRanking 1 passage, ForTies 2, ForSmallCap reworked onto the ties fixture; job 0073 rules rewritten (positive-only, rune-count length); DESIGN §7 + DECISIONS carry the two decisions; commit 3240a54
- dispatch: 0073 section-for from 3240a54 - checks clean on return (views.go, rank.go new, log; rev-count 0); 17/17 verified on my own run
- commit: 5eef62f task 2 (worker 0073 + log); diff at /tmp/0073/diff.patch (399 lines)
- dispatch: 0075 review-t0073 from b339ce5 - five findings (fences split mid-block, preamble unchunked, cap weighs parts not joins, heading-only sections unrankable, link destinations scoring) + five uncovered; all accepted; the weak fence pin caught on my own run (greedy packing papered over the split) and strengthened before the freeze - 5 red / 5 green frozen (f366b6b)
- dispatch: 0076 fix-review-0075 from dd17345 - checks clean; acceptance green; commit 2c1759d; diff at /tmp/0076/diff.patch (227 lines)
- dispatch: 0077 review-t0076 from aec34d1 - three follow-ons of the targets-never-score fix (BM25 length over markdown, the first-) destination rule leaking tails, the strip inside fences) + five uncovered; all accepted; the tilde case discarded unconstructible (measured: html2md answers embedded fences with longer backtick runs, never tildes); pins frozen 398edd8
- dispatch: 0078 fix-review-0077 from ea983e3 - BLOCKED, correctly, on my fixtures: both new pins carried title-duplicate headings (readability's rule, M3 D15) and my code-text fixture used the wrong call shape (no ](- pair); the worker implemented rankingText (fence-aware, balanced, plain-length) anyway and measured everything
- changed: new test commit 26c27ea (fixtures corrected per the block) - the third self-inflicted title collision of the run; the worker's rank.go kept (c75e0f4 with its block log)
- dispatch: 0079 review-t0078 over the combined range - two findings (inline code spans stripped; splitParagraphs length-naive) + four uncovered; one case discarded unconstructible (raw parens in destinations - html2md percent-encodes every paren)
- ran: my own constructibility probes (/tmp/0063/fixtures) before freezing - the multiline-label pin exposed a fourth title collision (readability's rule is title-similarity at 0.75, containment not exact match) and html2md collapses label breaks
- re-split: the ranking-text tail (three review rounds on one property, the M3 D11/D12 pattern) - 5 pins frozen (inline spans red; fence-with-blank, linked images, heading labels, collapsed labels green), ee1cc8e
- dispatch: 0080 ranking-grammar from b69082d - checks clean; the span exemption in, gate green on my own run; commit 8dcbe3b; the worker also reported (not changed) the escaped-backtick pairing corner
- changed: TestExtractForEscapedBackticksNotSpans frozen red (4b70588) - the worker-reported corner, pinned before the follow-on
- dispatch: 0081 escaped-backticks from 2d64757 - checks clean; acceptance green; commit a9a3de3; one combined review for both re-split commits
- dispatch: 0082 review-t0080 over the combined span diff - two findings (escape-skip inside span bodies, fenceStart's prefix rule) + five uncovered; my own run showed the escape-skip finding traced wrong (the pin passes) and four of my five new fixtures had IDENTICAL title/h2 pairs - the fifth through eighth collisions of the run, all mine
- ran: the line-start-span pin confirmed red (the one real finding); six of seven final grammar pins green after fixing my four fixture titles
- dispatch: 0083 line-start-span from fd3ed3b - BLOCKED, correctly, on my fixture again: title Markup Tutorial is 0.75-similar to h2 Markup (parser.go:2419); the worker implemented the fenceStart fix anyway and measured the corrected title
- changed: new test commit 0bc1e9b (title Syntax Notes per the worker's measurement); kept work committed c3f1307 - the ninth and tenth title collisions of the run, all mine
- dispatch: 0084 review-t0083 over the close-out - findings: the paragraph splitter's pre-existing prefix-toggle shape (cosmetic at the cap, contrived), the tilde rule (unreachable), five uncovered
- triage 0084: findings 1-2 recorded as the grammar boundary (M3 D12 precedent - stripping and ranking stay correct; the corner needs an oversize four-tick block with an inner fence and a blank line at the cap); finding 3 discarded unreachable (measured twice); four constructible uncovered shapes frozen green (stripping across paragraphs after a span line, language fences, escaped tick lines, encoded-paren destinations - the form html2md actually emits) - two more of my title collisions caught before the freeze; DECISIONS carries the closure
- commit: f11497d grammar boundary pins + boundary recorded - task 2 triage clean, task 2 ACCEPTED (44 pins green across the two views: 17 frozen + 10 review + 5 grammar + 12 final)
- commit: b057fe0 task 3 tests frozen (12 cases, 11 red on the stub's unknown-flag rejection, the empty-query pin riding it as designed); c8bcf46 worker job 0085
- dispatch: 0085 read-views-cli from c8bcf46 - checks clean; acceptance green; 12/12 on my own run; commit c38949c; diff at /tmp/0085/diff.patch (141 lines)
- dispatch: 0086 review-t0085 from 448aa50 - one finding (--section '' unchecked, unlike --for '') + five uncovered plumbing cases, all accepted/frozen: one red, five green (7b34aae)
- dispatch: 0087 fix-review-0086 from d9a341c - checks clean; acceptance green; commit 362163c
- dispatch: 0088 review-t0087 from 3fb8985 - one finding (values not trimmed: --section ' service ' untrimmed into selection, --for never trims) + five uncovered; triage by the M3 URL-trim precedent (D13: padding is not part of the value): trim both, refuse blank-after-trim for both; pins frozen three green two red (54e849d)
- dispatch: 0089 trim-view-values from c125d82 - checks clean; acceptance green; commit 90d921b
- dispatch: 0090 review-t0089 from 9386396 - findings: none; five symmetric --for plumbing pins frozen, all green (8ca3d57)
- task 3 triage clean, task 3 ACCEPTED (23 CLI view pins green: 12 frozen + 6 review-0086 + 5 review-0090)
- ran: closing run go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> fully green
- ran: live smoke - read --outline on the Go article (exit 0, empty content, populated outline; the 20000 default caps it to one entry with the whole-item marker, the full map at --max-chars 200000); read --for 'concurrency goroutines channels' -> exit 0, 3 passages all under the concurrency section's heading; read --section concurrency-goroutines-and-channels (an id from that outline) -> exit 0, the section; read --for 'zebra-quartz-unheard' -> exit 3 no_match naming the query, live
- T2-D1: probe 0074 earned its cycle twice over - no zero-score fill policy could satisfy the frozen cases, and any fill is the mislead no_match exists to prevent (no score field in the model), so --for is positive-only; term-count BM25 lengths broke the frozen tie, rune lengths tie exactly and runes are the project's unit. Both corrected before the writer ran - zero worker cycles on unsatisfiable pins this task
- T2-D2: three review rounds on the ranking-text mechanism (0075/0077/0079) triggered the re-split remedy (the M3 D11/D12 pattern): the complete grammar decided up front in job 0080/0081 rather than another corner patch. Reviews 0082/0084 then closed it: one real corner left (line-start span), one traced wrong (span-body backslash), the rest unreachable (tilde fences - html2md never emits them, measured) or cosmetic on contrived input - recorded as the grammar boundary in DECISIONS, not chased
- T2-D3: my fixtures were the run's weakest link - ten title-similarity collisions with readability's 0.75 rule (three batches of carelessness: identical titles, then containment, then four more identical), each caught by my own runs, a worker block (0078, 0083), or a probe before a worker cycle was wasted after freeze; the M3 D15 rule (title-similar headings are stripped) is now measured precisely: containment, not exact match
- T3-D1: the CLI reviews converged in two rounds on flag hygiene (empty and blank values refused, values trimmed once - the M3 URL rule applied to flag values; exclusion and refusal both before fetch and guard) with every uncovered case pinned green; the worker needed no re-split and no block
- D16: M4 closed. Every defect again traces to my pins or job texts: ten fixture title collisions, one contradictory fill policy, one wrong call-shape fixture, two trace-wrong review findings. The workers: two correct blocks (0078, 0083) both proven right by measurement, zero scope violations. The re-split remedy worked once (the ranking grammar) where corner-patching had three rounds. Evidence: this log, green suite, live smoke (outline -> for -> section -> no_match on a real page)
## Decisions

- T1-D1: pin corrections before dispatch were mine and free (fixture title-duplicates, comment arithmetic 306/41); the probe (0065) proved every other case satisfiable before the writer ran, so no worker cycle was spent on an unsatisfiable pin this task - the M3 lesson applied
- T1-D2: review 0066-1 (parse-failure link drop) changed the contract, not just the code: an unparseable href is data, not a drop - DESIGN §7 links bullet + DECISIONS entry; the alternative (widen the skip list to "unparseable") would have lost the `/deal%2` class of real marketing URLs. Review 0068-1 then showed the verbatim rule needs its own guard: classification strips tab/LF/CR (WHATWG) and skips non-http schemes and control bytes before the terminator - the skip list stays closed by reading the scheme the way a consumer's URL parser does
- T1-D3: findings that were comments overclaiming (0066-2, 0068-2, 0070-1) were fixed as comment-only jobs with their own reviews - cheap, but each carried a pin so the claimed behaviour is now frozen in all three cases
- T1-D4: 0070-2 discarded with the boundary pinned instead: the parseable path emitting `http://example.org/one#%01` is a valid escaped URL, not a smuggle vector; the DECISIONS rule scopes the control-byte skip to the verbatim path
