---
status: done
---
## State
Base: d33e494886cb4182eb4a18ab5d4455afe22097a3
Integration: dev
Active: -
Done: Task 1 delivered by runner 0378; M17 closing acceptance verified on integration `5a8b424`.
Remaining: -
Blocked: -
## Work
- Approved job 0377.
- Froze the M17 contract.
- Dispatched task 1 to runner 0378.
- Squashed task 1 onto integration.
- Linked confirmed alias retention and logged help cleanup wording and rootless smoke isolation follow-ups in PLAN.
- Passed the project gate with no formatter hits.
- Reused the disposable M16 digest-created container at `sha256:a20a461d9fc6b6ac3715291d8aa2b180ba0ce479a0663cbe068a5ee95e77f7b9` with only `ps` and `inspect`, unchanged URL/state/settings and direct HTTP 200.
- Verified `down` left the cached tag and default `up` made exactly one live pull of `docker.io/searxng/searxng:latest`, created a new container by that ref, and passed direct readiness and the exact seven-engine `/config` check.
- Cleaned the disposable instance, state, images, volumes, namespace, CNI bridge and scratch.
## Decisions
- Task 1 delivered: clean scoped reverse, full runner gate and live M16 reuse/cached pull passed; no contract changes; follow-ups tracked without extending M17.
