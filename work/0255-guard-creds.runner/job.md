---
agent: runner
architect: 0221
task: 5
files:
  - work/
---

## Why

Three measured leaks in the same trust boundary (`~/plans/blip/stress-test.md`
R6/R10 plus verification-run F7, all reproduced live 2026-11-28):

- the SSRF guard's refused set was loopback/RFC1918/link-local only, so
  it dials CGNAT — 100.64.0.1 and the Alibaba metadata endpoint
  100.100.100.200 — benchmarking 198.18.0.1, 192.0.0.1, 240/4 and
  multicast (exit 4, dial attempted). A named URL can come from a
  search result, so "the caller named it" is not a trust boundary;
- a credentialed URL redirected same-origin sent
  `Referer: http://user:sekret@…` to the target — measured on the
  target's request log — while `final_url` and every error target
  already stripped userinfo, and the payload's `url` echoes it into
  the agent transcript;
- DEL/NUL in a redirect `Location` was classified `unreachable` (exit 4,
  "the request failed") while a tab was `redirect_blocked` (5) — the
  transport rejects the malformed header before blip's own Location
  parsing, and the classifier misses the transport's error shape.

Phase 0 pinned the contract: §11.3's refused set is exactly
everything not global unicast plus the IANA special-purpose blocks
(CGNAT 100.64/10, 198.18/15, 192.0.0.0/24, 192.88.99.0/24, 240/4 with
broadcast, all multicast; IPv4-mapped unmapped first; `--allow-private`
permits exactly that set); `Referer` is built from the
userinfo-stripped URL; the payload's `url` strips userinfo; a
`Location` the transport rejects for control bytes is
`redirect_blocked` naming the target. This task makes the code match
the contract.

## Do

Run task 5 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 5: the contract


## Done when

- task 5's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
