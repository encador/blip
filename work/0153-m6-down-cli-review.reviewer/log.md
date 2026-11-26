---
status: done
---
## State
Range: 5043861ea52f0aeebeceabbd72ff71811f61a8db..a532e6bf23eabb1da1cf1d1dbae742b466771823
Blocked: -
## Work
- read: /tmp/0153/diff.patch
- read: work/0153-m6-down-cli-review.reviewer/job.md
- read: work/0153-m6-down-cli-review.reviewer/log.md
- read: internal/instance/down.go
- read: internal/cli/instance.go
- read: internal/cli/cli.go
- read: internal/cli/instance_test.go
- read: internal/cli/search_test.go
- read: internal/instance/instance_test.go
## Findings
- internal/instance/down.go:98 - the sweep returns at the first labelled container whose stopAndRemove reports a failure, so later labelled containers are never attempted and survive for the next up to refuse as adopt_refused; the recorded-container branch does the same at down.go:80-81, skipping the whole sweep. up's cleanup is pinned best-effort (TestUpCleanupBestEffort, the stop failure must not skip the remove). The helper's body (internal/instance/up.go, not in my read set) is not consulted: the loop alone decides this.
- internal/instance/down.go:47 - a Detect failure returns no_runtime before the state record is read or removed, so with no runtime `instance down` leaves the record in place. Whether DESIGN §9 requires the record to go regardless is not in my read set, so this is unverified against the contract.
## Uncovered
- Two labelled containers (testSeedBlip ×2, no state record), fake.Fail("stop") set, `instance down`: expected both containers attempted (stop, then remove, best-effort); actual: one stop call, exit 4 runtime_error, the second container untouched.
- Recorded container (testDownSeeded) plus a labelled leftover, fake.Fail("stop") set, `instance down`: expected the leftover still swept; actual: return at the recorded branch, no list call, leftover survives, state record kept.
- Recorded container and state present, down run under a cancelled caller context with testCtxGuardBackend wrapping the Fake: expected cleanup completes on a context the cancellation does not reach (the job 0140 pin 2 analogue, which the suite pins only for up); actual: stop fails with a context error, runtime_error, container and record left.
- Seeded container plus state record, `instance down extra` (and `--url http://ok.example instance down extra` in either order): expected exit 2 invalid_flag, empty stdout, container and record untouched; no frozen case pins down's positional rejection (only up's).
- Seeded container plus state record, injected backend, `instance down --runtime bogus`: expected exit 2 invalid_flag with no mutation, since Down rejects the runtime before taking the lock; only up's unknown runtime value is pinned.
