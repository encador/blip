---
status: done
---
## State
Base: 5f0641d303a73d33734c6f49a62d6fb127e0868b
Integration: dev
Active: -
Done: task 1 (0335); M13 closing verification
Remaining: -
Blocked: -

## Work
- approved: execute 0334 (M13 only)
- scoped: assigned the three managed-instance issues to M13 and froze DESIGN §9–10
- dispatched: 0335 for task 1
- integrated: 0335 after auditing the clean task branch, scoped commits and delivery log
- verified: project gate clean on `4f44df2` (build, vet, no format hits, uncached suite)
- verified: fresh non-race CLI passed all seven isolated shim/loopback scenarios, including foreign-URL refusal without probing and exact transient retry traces
- verified: persistent cold redirect made 147 health probes and no landing request, then failed at 30.21 s with stop/remove, no saved state and empty stdout
- verified: matching settings stayed 0600 when healthy and reached 0644 before cold/replacement create without changing bytes, mtime or inode, with stop/rm preceding mode repair
- closed: M13; loopback servers stopped and closing scratch removed

## Decisions
- Task 1 delivered within scope: frozen regressions, independent review, project gate and seven isolated CLI checks passed; no out-of-scope findings handed off.
