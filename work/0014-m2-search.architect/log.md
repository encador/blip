---
status: working
---
## State
Base: 32f4b3da63846e845bfdd75ffbf36e0990656cfa
Dispatch: -
Milestones: M1 done; M2 active; M3–M6 remaining
Done: task 1 (0015, review 0016 next) - client implemented, 11/11 green after a fixture fix
Remaining: task 1 review; task 2 (CLI wiring); closing suite + podman smoke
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
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> all green, 11/11 search cases; acceptance run by architect
## Decisions
- D1: M2 split into two tasks — client (wire contract, typed errors) then CLI (validation order, exit codes, rendering). Why: one decision boundary each; exit-code mapping is the CLI's, the client's is the wire. Alternative: one task, rejected — the review patch would cross both the client and the dispatch and a failure would have two unrelated causes.
- D2: smoke per user decision 2026-11-24 — ad-hoc podman container at close, fallback defer to M6.
- D3: job case 11 (IDNA base host into the egress rule) reinterpreted at the test freeze. Why: a loopback fake cannot carry a domain name, so the case is untestable behaviourally; the IDNA equivalence itself is already pinned by M1 (internal/egress/egress_test.go) and search's job is only to pass the base host into the rule, which the reviewer verifies in the diff. The observable neighbour (a 3xx target is never dialled) is pinned by the request-count assertion in TestExternalBangIsNeverFollowed.
- D4: upstream published key is "publishedDate" mapped to the envelope's "published" (DESIGN §6 names the emitted key only); the smoke run validates the upstream spelling against a real instance.
- D5: 0015 blocked on a fixture bug, not a code bug - testutil.SearchBody's %q escapes are invalid JSON, so the sanitising case reached the client as 'not the expected JSON' → unreachable (correct client behaviour). Fixture fixed in a new test commit (57e915c), case untouched; worker's transient out-of-scope probe files were removed before return and the tree check confirmed only files: + log. The worker was right to stop rather than invent leniency.
