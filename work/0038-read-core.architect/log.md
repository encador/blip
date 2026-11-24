---
status: working
---
## State
Base: 2431b671a2ac468494cc5a9cebad2defca319f48
Dispatch: -
Milestones: M1 done, M2 done, contract change done; M3 active, M4–M6 remaining
Done: phase 0 contract edits; task 1 tests frozen (f407a22, corrected 58529a7); task 1 implemented (4fba7a5, worker 0040)
Remaining: task 1 review + triage; tasks 2–3; closing
Tree: dirty (review job, uncommitted)
Blocked: -
## Work
- read: DESIGN.md §3/§5/§7/§11/§12, PLAN.md rows, DECISIONS.md, internal/cli/cli.go, internal/cli/search.go, internal/search/search.go, internal/egress/egress.go, internal/cli/search_test.go, internal/testutil/testutil.go - grounded the M3 draft in code, not just the plan documents
- read: internal/cli test greps - confirmed `read` is the notImplemented stub and no frozen test pins its payload shape, so the array-always contract change breaks nothing current
- changed: work/0038-read-core.architect/job.md - the job this log runs (drafted with the user; paywall heuristic removed per their decision 2026-11-24, code reserved)
- changed: DESIGN.md §7 - array always; human-mode `=== <url> ===` line deleted; paywall taxonomy row marked reserved. First edit call was rejected wholesale on a bad block match and two follow-up edits clipped neighbouring lines; verified the full diff against Base before committing (diff holds exactly the three §7 changes, the PLAN row, two DECISIONS rows, nothing else)
- changed: DECISIONS.md - two 2026-11-24 entries (array always, paywall reserved); one splice error on append was caught in the tail check and the original JSON-always row restored byte-for-byte
- changed: PLAN.md M3 row - array-always restatement, human-mode separators dropped; done rows untouched
- commit: 05433c2 phase 0 contract edits (DESIGN §7 array-always + paywall reserved, DECISIONS ×2, PLAN M3 row)
- commit: f407a22 task 1 tests frozen — 18 cases against stubs (internal/egress/site.go, internal/read/fetch.go): egress 6 fail on the intended allow/sentinel assertions, read 12 fail on not_implemented; run verified exactly the new cases fail, cli/config/search/state green
- changed: internal/egress/egress_test.go + 6 cases, internal/read/fetch_test.go (new, 12 cases), stub files internal/egress/site.go + internal/read/fetch.go - the compile-time interface the frozen tests pin; stubs deliberately fail every new case (empty site rule, always-error dialer, not_implemented fetch) so none passes trivially
- changed: work/0039-fetch-redirect.worker/job.md - task 1 worker job; API decided there (SiteRule derivation incl. PSL fallback, Control-hook guard wrapping ErrPrivate, TLS-root test seams, manual hop policy incl. relative Location resolution, same-origin-only Referer, per-URL 30 s chain budget with client Timeout 0)
- dispatch: 0039 fetch-redirect from 1b504aa - the tree was clean; blocked on return (correctly): the job's ## Do required extending egress.Rule/Allows, declared in internal/egress/egress.go, which files: omitted while ## Do not read as freezing the file itself. No source was written; log kept at 39d4d2e
- changed: work/0040-fetch-redirect.worker/job.md - replacement for 0039, same contract with egress.go added to the write scope and the reading-1 decision recorded; nothing else differs
- dispatch: 0040 fetch-redirect from e209a98 - the tree was clean; checks clean on return (exactly the three job files plus its log, rev-count 0); 16/17 cases green, blocked on TestFetchSendsRefererOnSameOriginHop
- ran: verification of the worker's block claim - read fetch_test.go's probe myself: correct, the frozen case was unsatisfiable (probe redirected /to to itself forever); my test bug, same class as 0033/0023 (a frozen pin that no implementation can satisfy)
- changed: internal/read/fetch_test.go (58529a7) - new test commit: the probe redirect is single-use; the count bookkeeping error in my commit message ("18 cases" — the list names 17) is corrected in the log
- ran: acceptance for task 1 after the correction - go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 - fully green
- commit: 4fba7a5 task 1 - worker 0040's implementation plus its log; the worker's development loop and its overlay evidence were not the decision, my own acceptance run was
- changed: work/0041-review-t0040.review/job.md + /tmp/0040/diff.patch (436 lines) - review job for the task diff
- dispatch: 0041 review-t0040 from ba0de76 - the tree was clean; on return the tree held only its log; findings triaged in D5
- commit: 8597d50 review log + triage; c7dc7ac the six uncovered cases (three fail against 0040: unspecified guard gap, status/body order, Target redaction; three pin already-correct behaviour)
- changed: work/0042-fix-review-0041.worker/job.md - fix-forward for the three failing cases plus the doc-comment ride-along; task 1 is not accepted until they are green
- dispatch: 0042 fix-review-0041 from 0238a5d - the tree was clean; checks clean on return (exactly the two job files plus its log, rev-count 0)
- ran: acceptance - go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 - fully green, the three named cases included
- commit: 1a44a1f task 1 fix-forward (worker 0042's changes + log); diff for review at /tmp/0042/diff.patch (100 lines)
- changed: work/0043-review-t0042.review/job.md - review of the fix
- dispatch: 0043 review-t0042 from d67e994 - the tree was clean; on return the tree held only its log; both findings accepted (holes in my own redaction rule: Redacted() keeps usernames, and the unparseable-Location branch echoes raw text), all four uncovered cases pinned
- commit: a61259f review 0043 log; e30e390 the six pins - two fail against 0042 (userinfo survives, raw unparseable Location), four pin already-correct behaviour
- changed: work/0044-fix-review-0043.worker/job.md - second fix-forward; the decision sharpened: Target/Message never carry userinfo at all (Redacted() was my under-specification - the host is the name the agent needs), and an unparseable Location is refused without echoing raw text
- dispatch: 0044 fix-review-0043 from ba06e98 - the tree was clean; checks clean on return (exactly the job file plus its log, rev-count 0); the worker found net/http parses Location before CheckRedirect, so the malformed-Location routing had to catch the client-level parse failure too
- ran: acceptance - go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 - fully green, both named cases included
- commit: 790e13b second fix-forward (worker 0044's changes + log); diff at /tmp/0044/diff.patch (85 lines)
- changed: work/0045-review-t0044.review/job.md - review of the second fix
## Decisions
- D1: read's stdout payload is an array always, one object per URL, whatever the count; single-URL failure is the stderr error object with empty stdout. User decision 2026-11-24 - same family as 0032's JSON-always: one shape per command, no consumer-side branching. Alternative discarded: bare object for single (human-eyeball convenience, and that reader was established not to exist in 0032).
- D2: `paywall` is reserved, never emitted in v1; paywalled pages surface as whatever a plain fetch yields. User decision 2026-11-24, overriding my draft's prose-marker heuristic - their counterargument was better: markers false-positive on CTA-only pages and miss teaser-bearing paywalls; the isAccessibleForFree declaration alternative covers too few pages to be worth code. Phase 0 edits DESIGN to mark the reservation.
- D3: DESIGN was silent on these; fixed in the job so no worker invents them: read timeouts dial 5 s / 30 s per-URL chain; 6th redirect hop is redirect_blocked with the hop count in the message; needs_js = body < 500 chars with a script src present, else empty; tokenizer pre-scan bails at 50,000 start tags → too_large; `sections`/`links` payload keys always emitted, empty until M4 populates them; read's egress rule is exact IP-literal hosts plus eTLD+1 of named name-hosts, private-address guard post-resolution in the dialer.
- D4: task 1 retry - 0039 blocked on my job flaw (files: omitted internal/egress/egress.go, which ## Do's Rule extension requires; the parent job 0038 named it correctly), 0040 replaces it with the write scope fixed and the reading decided: extend Rule/Allows in egress.go with an empty-default domain field, so every keyed Rule literal keeps today's behaviour. The worker's block was correct, not a scope violation: it stopped before writing and named the exact assertion it could not pass (egress_test.go:253). Alternative discarded: a second rule type in site.go (would pass the tests but is a different contract than the one written). Evidence: 0039 log, 39d4d2e.
- D5: 0040 worker + 0041 review - blocking findings after the commit, fixed forward (0042): the guard must refuse unspecified addresses (0.0.0.0 dials loopback services on Linux - the guard's SSRF purpose covers it even though the job's class list did not name it); non-2xx wins over too_large (the job's "final non-2xx → http_error" read as a total rule - the status decides before the body is buffered); Target is redacted like Message (the same error already redacts one and leaks credentials in the other). Discarded: total-dropped in NewSiteWithTimeout (decided behaviour - client Timeout 0, chain budget is Fetch's context; the misleading doc comment rides along in 0042; the signature stays - my own pins froze it) and unnamed-initial-URL mapping (dead path: NewFetcher derives the rule from the same list the CLI passes; no spec code names it). Uncovered cases: five in scope and pinned (unspecified, non-2xx-oversize, exact-cap boundary, protocol-relative Location, locationless redirect), the unnamed-URL one discarded with finding 4.
