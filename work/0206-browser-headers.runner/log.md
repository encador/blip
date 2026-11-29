---
status: done
---
## State
Base: b417af2153c0fbfed8c62d04899d9de9f7429b1d
Task: 0173 task 5
Done: delivered — read requests browser-shaped (pinned Chrome UA + accept/sec-fetch set, egress.NewBrowserRequest), read transport gets ForceAttemptHTTP2, instance-facing requests unchanged (blip/<version> via egress.NewRequest); full gate green, Chrome UA string exactly once in non-test source (internal/egress/egress.go)
Blocked: -
## Work
- read: 0173 task 5; DESIGN §7 UA paragraph, §11; DECISIONS 2026-11-27; internal/egress/egress.go, site.go, egress_test.go; internal/read/fetch.go, fetch_test.go; instance-facing call sites (search.go:133, search/instance.go:321, instance/instance.go:445 — all egress.NewRequest)
- dispatch: 0207 drafter -> cases 1-4 pinned in egress/fetch tests, readiness UA confirmed green in instance/search suites; frozen: exactly two intended reds in internal/read; commit 7a20a54
- freeze verified myself: gate green except the two intended read reds
- dispatch: 0208 writer -> NewBrowserRequest in egress (pinned UA once, in egress), ForceAttemptHTTP2 on the read transport only, fetch loop switched; commit 602aea9. Tree check passed (3 files + log); it left its scaffold job.md untracked — committed as 431d244
- acceptance verified myself: full gate green; Chrome UA in non-test source exactly once
- dispatch: 0209 reviewer (patch 7a20a54..602aea9) -> no findings; one substantive uncovered case (h2 negotiation) plus four compositions
- dispatch: 0210 drafter -> TestFetchNegotiatesHTTP2 pinned: h2 measured through the real seams (ProtoMajor 2, pinned set intact over h2), scratch-removal failure mode confirmed (ForceAttemptHTTP2 deleted → HTTP/1.1, exactly one red); drafter left the commit to me per its no-git role; commit 1a0d11c
- commit: 107332d scaffolds + runner log
## Decisions
- reviewer triage: the h2-negotiation case is the contract's one unexercised clause (ForceAttemptHTTP2) — pinned as 0210. The other four uncovered cases (private guard over h2, three same-origin hops, same-origin-then-cross-origin Referer reset, stdlib gzip decode) are pure compositions of already-pinned, patch-untouched rules — discarded.
- NewBrowserRequest is GET-only: reads are the only consumer; a browser-shaped non-GET is invented surface. Writer's decision, kept.
- The writer's job.md was left untracked by the writer (protocol deviation, harmless — its content is mine); committed by me as 431d244 rather than re-dispatching.
- The reviewer could not run the acceptance (no shell); I ran it myself — gate green, UA grep exactly once.
