---
status: done
---
## State
Base: 4eebf4676e2314d20c4b0e7365a4f8cdd6695c18
Task: 0299 task 1
Done: delivered - the six help lines corrected and pinned, gate green, tree clean
Blocked: -
## Work
- read: work/0299-help-truths.architect/job.md (task 1), internal/cli/help.go,
  DESIGN.md §5-§7, internal/instance/settings.yml (keep_only),
  internal/read/fetch.go + extract.go + read.go (http_error, redirect and
  too_large triggers), the four cli test files,
  upstream searxng/settings.yml (measured, /tmp/0303/searxng-settings.yml)
- dispatch: 0301 drafter -> six cases filed red for their intended reasons,
  freeze goldens on untouched regions, two contradicted pins corrected in
  place (paywall alternative dropped, the :fr !wp example row made structural)
- commit: 4da0b97/f9de63a 0301 help-truth-cases (drafter)
- commit: c844969, f9f7722 0300 job scaffolds
- dispatch: 0302 writer -> six help lines corrected; verified green myself
- commit: bf8391e 0300 help-truths: the six help lines tell the truth
- dispatch: 0303 reviewer -> 5 findings, 5 uncovered cases
- triage: finding 1 real (read's exit-5 omits http_error, DESIGN §7 pins it);
  finding 4 real (measured: stock stackoverflow shortcut is st, not so - the
  contract's `!so` suggestion is false); findings 2/3 closed (the codes are
  named, extra triggers live under the named codes, and the section's
  redirect paragraph already states the 5-hop rule); finding 5 closed
  (instance's exit 2 for bad flags is the header's global bad-arguments row;
  the contract pins the per-subcommand lines as 0/4 and 0/4/5)
- dispatch: 0304 drafter -> both pins corrected; both red for intended reasons
- commit: 214a6aa 0304 review-triage
- dispatch: 0305 writer -> !st example, http_error cause added, redirect and
  too_large wording generalized across their real triggers; green myself
- commit: 3727fda 0300 help-truths: !st resolvable bang and read's http_error cause
- dispatch: 0306 reviewer (slice) -> both changed lines hold; header 5-row
  http_error finding closed (examples row; DESIGN's own §5 sketch omits it;
  per-command lines carry the exhaustive causes); 5 uncovered read cases: 4
  discarded as package-boundary-pinned compositions, 1 representative pinned
- dispatch: 0307 drafter -> TestReadHTTPErrorExitFive green at the CLI boundary
- commit: ca5424f 0307 rep-pin
- gate: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
  -> clean, all packages ok, at bf8391e, 3727fda and ca5424f

## Decisions
- The contract's suggested `:de !so` example is measured false: stock
  SearXNG's stackoverflow shortcut is `st` (upstream searx/settings.yml at
  master, fetched and grepped). The contract says "e.g.", so the spelling is
  mine: `:de !st string formatting`. The drafter's hand map said `so` ->
  stackoverflow; corrected to the measured spellings (gh/st/su/ubuntu/mdn/
  br/pe/wci/goc; mankier has no shortcut). The architect should fold the
  measured shortcut map into the contract so the next job does not re-invent
  it.
- read's exit-5 line gains http_error: the contract enumerated three causes,
  but DESIGN §7 pins http_error (non-2xx final status) as a read exit-5 cause
  and cli/read.go maps it to 5; the contract's own acceptance bar ("no help
  text omits a cause its command can emit") requires it. Adding it extends
  the contract's list, contradicts nothing.
- "a refused or unreadable redirect" and "size or start-tag caps" wordings
  (writer's, in the 0305 fix): accepted - redirect_blocked also fires on the
  6th hop and a bad Location, too_large also on the 50000-start-tag guard;
  the codes stay spelled, the section's redirect paragraph carries the
  hop rule.
- The header's 5-row stays an examples row (no http_error added): it already
  omits search's invalid_response and instance's adopt_refused, and DESIGN
  §5's own sketch omits http_error; the per-command lines are the exhaustive
  ones. The 0306 reviewer's finding closed on this reasoning.
- Instance's exit 2 for bad flags is not named in the instance section: the
  header's global 2-row ("bad arguments: bad flag or value") covers it, and
  the contract pins the per-subcommand lines as up 0/4/5, down 0/4.
- 0303's uncovered cases 1-4 (hop limit, bad Location, 5 MiB body,
  start-tag guard at CLI level) discarded as pure compositions of behaviors
  already pinned in internal/read; one representative (http_error's CLI
  exit) pinned as 0307.
- The 0301 freeze test proved its worth: the writer reflowed the !! sentence
  inside its paragraph and the freeze still passed, so the guard bites only
  on out-of-region change.
