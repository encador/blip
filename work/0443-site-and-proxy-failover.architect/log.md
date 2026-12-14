---
status: working
---
## State
Base: `96747f0` on `redesign`
Integration: `redesign`
Active: -
Done: contract freeze (DESIGN §§4, 6, 7, 11; DECISIONS M24 approval entry; PLAN M24 opened); task 1 delivered and squashed (runner 0444); task 2 delivered and squashed (runner 0446)
Remaining: milestone closing run (independent task check + controlled lab checks), closing commit
Blocked: -
## Work
- 2026-12-14: owner steered the draft before approval — rotation now also covers terminal HTTP error statuses (including the 202 challenge), explicit SOCKS CONNECT rejection, and TLS verification failure; route-independent local refusals stay terminal by the owner's choice of the proxy-attributable option.
- 2026-12-14: owner challenged the status-only rotation limit; the check showed the shipped parser already pins DDG's challenge-page forms, so a recognized 200 challenge now rotates; generic unrecognized pages stay terminal as plausibly route-independent (markup change).
- 2026-12-14: owner extended rotation to any detected external error for both commands — search's whole invalid_response class and unexpected redirects rotate, with the markup-change retry accepted as a bounded cost; too_large stays terminal as a disproportionate re-download; read already rotates on every external error class it detects.
- 2026-12-14: owner asked for debug routing visibility — search's envelope gains `proxy_url` (mirroring read's entries) and both commands add an always-present `proxy_rotations` count on stdout payloads; stderr error bodies stay unchanged.
- 2026-12-14: owner instructed execution of job 0443; froze DESIGN §§4, 6, 7, 11 with the M24 approval DECISIONS entry, opened PLAN M24, committed job+log at `cbf3c6f`.
- 2026-12-14: scaffolded runner 0444 for task 1 on integration, filled its Why, committed records on the task branch, dispatching.
- 2026-12-14: task 1 delivered by runner 0444 — audited (scope exact, tests frozen red, reviewer 0445 no defects, gate green); squashed to integration. The runner disclosed one operator-error incident (stale bin, misplaced flag, one accidental live query during a smoke); all acceptance runs used the fresh binary with no network — recorded, no code effect, nothing to route.
- 2026-12-14: scaffolded runner 0446 for task 2 on integration at `1ac1cb2`, filled its Why, committing records on the task branch, dispatching.
- 2026-12-14: task 2 dispatch to runner 0446 was cut off by a network error before any work started (tree clean, log pristine, no commits, no processes); re-dispatching the same job on the same branch.
- 2026-12-14: task 2 delivered by runner 0446 — audited (scope exact, measured classifiers, reviewer 0447's one defect fixed, tester 0448 clean, lab 40/40 on the built candidate, harness-only DNS workaround recorded); squashing to integration. No confirmed out-of-task follow-ups to route.
## Decisions
