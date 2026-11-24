---
status: working
---
## State
Base: 32f4b3da63846e845bfdd75ffbf36e0990656cfa
Dispatch: -
Milestones: M1 done; M2 active; M3–M6 remaining
Done: task 1 (0015+0017 rejected on review cases, 0019 rejected on 2, fix-forward 0021 in flight) - all other cases green
Remaining: 0021 fix-forward; task 2 (CLI wiring); closing suite + podman smoke
Tree: clean
Blocked: -
## Work
- read: DESIGN.md §3/§5/§6/§11/§12, PLAN.md M2, internal/cli (cli.go, cli_test.go, config_test.go), internal/config, internal/egress, internal/build, worker/reviewer role files
- commit: 0014 job + log opened
- read: internal/egress/egress_test.go - confirmed egress.New(hosts...) is pinned by frozen M1 tests, so the dial-1s budget needs an additive constructor in the worker's scope
- changed: internal/testutil/testutil.go (fake SearXNG: recorder + canned SearchBody with UI-only keys), internal/search/search.go (compile stub, no behaviour), internal/search/search_test.go - task 1 cases frozen; all 11 fail against the stub for the intended reason (no envelope/no error/no request), none passes trivially
- ran: go build ./... && go vet ./... && gofmt -l . -> clean; go test ./internal/search/ -> 11 intended failures; go test ./... -> rest of suite green
- commit: 058ec15 task 1 tests frozen
- commit: 707818b task 1 worker job 0015
- dispatch: 0015 search-client from 707818b - the tree was clean; checks clean on return (tree = files: + log, rev-list 0); worker blocked at TestSanitising with a fixture diagnosis
- ran: go test -run TestSanitising -> 'unexpected error: unreachable' - confirmed the worker's diagnosis: my fixture, not its code
- changed: internal/testutil/testutil.go - SearchBody rendered control characters with Go %q (invalid JSON escapes), so the sanitising case could never reach the sanitiser; now renders via encoding/json. Case intent unchanged
- commit: 57e915c fixture fix (new test commit, the case was not edited)
- commit: 25261f9 task 1 implementation (accepted except the three review cases)
- dispatch: 0016 review-t0015 from 61fa29b - patch at /tmp/0015/diff.patch (315 lines); tree held only its log on return
- commit: 8b686ed review log (findings and uncovered cases)
- read: internal/search/search.go, sanitise.go - triage probes: searchURL handles path prefixes correctly (uncovered a is a green pin)
- changed: internal/search/search_test.go - 7 review cases pinned; TestNonSearchJSON200IsUnreachable, TestTagWithQuotedGTStrips, TestC1CSIIsStripped fail for the intended reason; 4 green pins pass
- commit: cebf470 pinned cases (new test commit, frozen cases untouched)
## Decisions
- D1: M2 split into two tasks — client (wire contract, typed errors) then CLI (validation order, exit codes, rendering). Why: one decision boundary each; exit-code mapping is the CLI's, the client's is the wire. Alternative: one task, rejected — the review patch would cross both the client and the dispatch and a failure would have two unrelated causes.
- D2: smoke per user decision 2026-11-24 — ad-hoc podman container at close, fallback defer to M6.
- D3: job case 11 (IDNA base host into the egress rule) reinterpreted at the test freeze. Why: a loopback fake cannot carry a domain name, so the case is untestable behaviourally; the IDNA equivalence itself is already pinned by M1 (internal/egress/egress_test.go) and search's job is only to pass the base host into the rule, which the reviewer verifies in the diff. The observable neighbour (a 3xx target is never dialled) is pinned by the request-count assertion in TestExternalBangIsNeverFollowed.
- D4: upstream published key is "publishedDate" mapped to the envelope's "published" (DESIGN §6 names the emitted key only); the smoke run validates the upstream spelling against a real instance.
- D5: 0015 blocked on a fixture bug, not a code bug - testutil.SearchBody's %q escapes are invalid JSON, so the sanitising case reached the client as 'not the expected JSON' → unreachable (correct client behaviour). Fixture fixed in a new test commit (57e915c), case untouched; worker's transient out-of-scope probe files were removed before return and the tree check confirmed only files: + log. The worker was right to stop rather than invent leniency.
- D6: review 0016 triage. In scope, pinned as new cases (test commit below): finding 1 (200 `{}`/`null`/no-results-key is not a usable format=json response → unreachable, job rule 3); finding 3 (tags with `>` inside a quoted attribute must strip - job rule 5 'strip HTML tags'; fix should use the x/net/html tokenizer per DESIGN §12 attacker-controlled rule); finding 4 (C1 CSI U+009B is an ANSI escape sequence, same rule); uncovered a (base path prefix → <base>/search - verified already correct in searchURL, green pin), b (html-only 200 → unreachable, green pin), c (engines/unresponsive/unknown_bangs never null - job rule 8), d (strip-before-decode and cap-after-sanitise order, job rule 5). Out of scope, discarded: finding 2 (missing/relative Location - job pinned Target as the verbatim Location header, real instances send absolute per DESIGN's empirical note; task 2 will render an empty target via the status fallback), finding 5 (\n/\t removal glues words - DESIGN §6 says 'strip', removal is the literal contract; taste, not a defect), finding 6 (bad base reports unreachable without the parse reason - the kind and exit 4 match the contract, message detail unpinned), finding 7 (negative limit clamped - the Params doc makes it the caller's validation, task 2 pins --limit ≥ 1 at the CLI), uncovered e (1 s/30 s budgets - not worth 30 s test runs; code-verified in the diff and exercised by the podman smoke).
- D7: review 0018 triage. Accepted: finding 1 (results:null) - a null results value is an instance anomaly; DESIGN §5 keeps exit 3 for genuine no-results, so null → unreachable is pinned as a fix. Out of scope, discarded: finding 2 (bogus-comment swallowing after `</`/`<!`) - x/net/html follows the HTML5 spec exactly (browsers swallow the same text), DESIGN §12 mandates the mature library, and re-injecting that text would be the regex fragility the fix replaced; the requirement's real subject, a bare `<` before text, is pinned instead. Uncovered pins: results wrong shape (green), bare `<` visible (green), comment with inner `>` (green), single-pass entity decode (green), unterminated CSI swallows its tail (terminal semantics; fails, fix). Two behavioural fixes → fix-forward 0019.
- D8: review 0020 triage. Accepted, both against my own frozen job text: finding 1 - 0019's requirement says an unterminated CSI 'consumes to the end of the text' but the regex stops at the first non-class rune, leaking `fl\u009b31é` → `flé` (and the entity-decoded variant); pinned. Finding 2 - 0017's requirement says 'the upstream results key' but encoding/json matches case-insensitively, so `{"Results":[]}` passes as an empty search; pinned. Uncovered: ESC-unterminated-at-end pinned green; whitespace-padded null verified correct in usableResults (TrimSpace) and pinned green as a lock. Discarded: results:[null] (degenerate, real instances never emit null entries, spec silent), unresponsive wrong shape → whole call unreachable (conservative, spec silent, safe). Two fixes → fix-forward 0021.
