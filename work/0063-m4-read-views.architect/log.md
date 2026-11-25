---
status: working
---
## State
Base: 3e44df24f9368016dfdf29cc9453355b1bace46f
Milestones: M1 done, M2 done, M3 done; M4 in flight (this job); M5-M6 remaining
Done: phase 0 contract edits; task 1 (0064 via probe 0065; fixes 0067, 0069, 0071; reviews 0066, 0068, 0070, 0072)
Remaining: task 2 (section + for ranking); task 3 (CLI dispatch); closing run + live smoke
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
## Decisions
- T1-D1: pin corrections before dispatch were mine and free (fixture title-duplicates, comment arithmetic 306/41); the probe (0065) proved every other case satisfiable before the writer ran, so no worker cycle was spent on an unsatisfiable pin this task - the M3 lesson applied
- T1-D2: review 0066-1 (parse-failure link drop) changed the contract, not just the code: an unparseable href is data, not a drop - DESIGN §7 links bullet + DECISIONS entry; the alternative (widen the skip list to "unparseable") would have lost the `/deal%2` class of real marketing URLs. Review 0068-1 then showed the verbatim rule needs its own guard: classification strips tab/LF/CR (WHATWG) and skips non-http schemes and control bytes before the terminator - the skip list stays closed by reading the scheme the way a consumer's URL parser does
- T1-D3: findings that were comments overclaiming (0066-2, 0068-2, 0070-1) were fixed as comment-only jobs with their own reviews - cheap, but each carried a pin so the claimed behaviour is now frozen in all three cases
- T1-D4: 0070-2 discarded with the boundary pinned instead: the parseable path emitting `http://example.org/one#%01` is a valid escaped URL, not a smuggle vector; the DECISIONS rule scopes the control-byte skip to the verbatim path
