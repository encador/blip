---
status: done
---
## State
Range: 2d82f4883ac2cf4584f6a1ea90327d05c454ddd5..c5c6562bde9209c6ce9b57de99ea73a7525e3699
Blocked: -
## Work
- read: work/0143-instance-up-fix-review.reviewer/job.md
- read: /tmp/0143/diff.patch
- read: internal/instance/instance.go
- read: internal/instance/instance_test.go
## Findings
- internal/instance/instance.go:314 - coldStart's Inspect-failure path calls removeQuietly on a container Start already started, with no Stop first; the patch orders stop before remove only on the readiness path, so if runtime Remove does not force, the running container survives unrecorded and the next up returns adopt_refused (Remove's force semantics are not in the given files).
- internal/instance/instance.go:318 - the HostPort<=0 path has the same shape: a started, running container goes to removeQuietly with no Stop.
- internal/instance/instance.go:~364 - cleanup drops both stop and remove failures with no stderr line; if both fail, the only output is start_failed, which does not say a labelled container was left behind.
- internal/instance/instance.go:~ (waitReady) - with a 2 s per-attempt budget, a healthz whose answer takes over 2 s never yields 2xx in any attempt; under a deadline-less ctx the poll ends at 30 s with start_failed, where the pre-patch 30 s client total accepted it.
- internal/instance/instance.go:~ (waitReady) - the deadline is checked only after an attempt, so an attempt begun near 29.9 s can run 2 s more: the 30 s ceiling can end near 32 s, against the comment's claim that the ceiling bounds the poll.
- internal/instance/instance.go:~354 (cleanupCtx) - WithoutCancel carries no deadline and Remove has no daemon-side timeout (only Stop has one); a hung engine call during cleanup blocks Up indefinitely after the caller gave up, so the start_failed return never happens.
## Uncovered
- Cold start, no state record, fake.Fail("inspect") injected: Start succeeds, the post-start Inspect fails. Expect exit 4 runtime_error, one stop then one remove of the started container, no labelled container left. No test injects an Inspect failure after Start, and the stop-before-remove order on this path is unpinned.
- Stopped labelled container, state url empty or "not a url", labels matching, no published port: expect exit 0 with a recreate, not state_mismatch. Only the valid-url stopped case (Pin 4) is pinned; the !ok branch behind the Running gate is not.
- Running labelled container, state url unparseable, HostPort matching the container: expect exit 5 state_mismatch with no mutation. The gating keeps the !ok check for running containers; no test exercises it.
- Readiness failure with fake.Fail("stop") and fake.Fail("remove") both set: expect exit 4 start_failed as the only JSON error object, and a stderr line naming the leftover container. Current tests inject only the stop failure, so the silent double failure is unpinned.
- Healthz that answers 200 after 2.5 s on every request, Up run under context.Background(): expect exit 0 within the 30 s ceiling. The suite's healthz servers only answer instantly or with 500, so the 2 s attempt budget against a slow answer is unpinned.
