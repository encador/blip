---
status: done
---
## State
Range: c5c6562bde9209c6ce9b57de99ea73a7525e3699..8a6ccd733e6bda77b3f8e80a58b01a9195a2646d
Blocked: -
## Work
- read: /tmp/0146/diff.patch
- read: internal/instance/instance.go
- read: internal/instance/instance_test.go (lines 238-347, 1006-1050, 1249-1353, 1435-end via the patch)
## Findings
- internal/instance/instance.go:373,378 - `leftover` is set on any non-NotFound Stop error and on a non-NotFound Remove error, and nothing clears it when the later Remove succeeds or returns NotFound; so a container the remove did remove is reported "may have been left behind". TestUpCleanupBestEffort (stop fails, remove succeeds, testNoLabelled passes) now prints that line, and no test asserts its absence, so it stays green.
- internal/instance/instance.go:317 - the Start-failure path calls removeQuietly with no stop and no leftover record. A remove refused because Start left the container running (the 409 the cleanup comment describes) fails silently: a labelled container remains, no naming line is printed, and the next up returns adopt_refused with no hint. Nothing in the path checks that the container never ran.
## Uncovered
- Create succeeds, Start fails, Remove fails (Fake.Fail "start" and "remove"): expect one start_failed object and a plain-text line after it naming the labelled container; current code prints no naming line and no test covers this path.
- Readiness poll fails (healthz 500), Stop fails with a plain error, Remove succeeds: expect no "may have been left behind" line on stderr; current code prints one, and no test asserts absence.
- Readiness poll fails, Stop returns NotFound and Remove returns NotFound: expect start_failed only, no "stopped"/"removed" lines and no naming line.
- Post-start Inspect fails, Stop and Remove both succeed: expect stderr to hold the stopped and removed lines and no "may have been left behind" line on a clean cleanup.
- Caller ctx with a 1 s deadline, healthz accepts the connection and never responds: expect Up to return start_failed within about 1 s (not after the 2 s attempt budget) and the container to be stopped and removed on the detached cleanup context.
