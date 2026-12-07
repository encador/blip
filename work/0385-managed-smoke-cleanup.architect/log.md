---
status: done
---
## State
Base: 8ac82b269f9a5c938fd9f9cd3c6b7d5d1c3ebe32
Integration: dev
Active: -
Done: Task 1 delivered by runner 0386; M18 closing verification passed on integration `e93c684`.
Remaining: -
Blocked: -
## Work
- Approved job 0385 through Pi's `/execute` template.
- Preserved the approved starting files in stash `2b51813f7a06ba30880237004656b64f0d62099b`.
- Opened M18 in PLAN and assigned the rootless smoke isolation issue to it.
- Dispatched task 1 to runner 0386.
- Audited the clean task branch and squashed task 1 onto integration.
- Passed the literal Go gate with no vet diagnostics or formatter hits.
- Passed all seven wrapper rows, including output from exit-zero vet and formatter invocations.
- Verified two default Docker Hub `:latest` pulls and creates, one each at cold start and after down, under rootless nerdctl 2.4.2.
- Verified read-only reuse and denied-pull preservation without public engine queries.
- Verified direct readiness and all seven enabled engines via loopback.
- Verified teardown of namespace `blip-smoke-a5c37ed201`, bridge `bsa5c37ed201`, scratch `/tmp/blip-smoke-1496156154`, and both loopback listeners.
- Removed M18 job scratch and closed the network-isolation issue.
## Decisions
- Task 1 delivered: scoped Go helper, tests, wrapper, and usage docs; runner gate, seven wrapper rows, and live default-image teardown passed; no follow-up routed.
