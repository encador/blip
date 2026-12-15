---
status: done
---
## State
Range: 6fb50946a9671aa62644f7ac1c727b9aab864cf3..c3e5ec259e136f40d8c11018740e4f58ab046d28
Blocked: -
## Work
- read: work/0408-review-managed-client-boundary.reviewer/job.md
- read: /tmp/pi-reviewer-0408-ciso555a/diff.patch
- read: work/0408-review-managed-client-boundary.reviewer/log.md
- read: internal/cli/cli.go
- read: internal/cli/doctor.go
- read: internal/cli/help.go
- read: internal/cli/search.go
- read: internal/config/config.go
- read: internal/instance/instance.go
- read: internal/cli/cli_test.go
- read: internal/cli/config_test.go
- read: internal/cli/doctor_test.go
- read: internal/cli/instance_test.go
- read: internal/cli/search_test.go
- read: internal/instance/instance_test.go
- read: internal/config/config_test.go
## Findings
- internal/instance/instance.go:226 - a failed state-path/account-home lookup with no record is classified as runtime_error, so search loses the no_url hint and doctor emits a runtime.unavailable envelope instead of the exit-4 no_url path.
## Uncovered
- material: Hold the managed-directory lock while a valid record, container and settings fixture exists, then run search and doctor --probe with no override; both should still verify read-only, send the exact HTTP sequence, and report no lock contention. Named client tests never hold the lock.
- material: Make state.DefaultPath fail via an account-lookup error with no flag, env or record, then run search and doctor; expect exit 4 no_url with the configured-instance hint, no runtime/HTTP work, and doctor's no-payload error path.
- material: Point --url or env at a healthy fake while instance.json is malformed or a directory and a fake backend is injected, then run search and doctor; expect the explicit URL to be used with zero runtime operations, and doctor's state.invalid finding not to gate the dial.
- optional: Give a readable record a ListByLabel failure named "fixture failure" and run doctor; expect one runtime.unavailable problem whose message names that reason while URL, source and record are retained. The named tests pin only the problem code for exit 4.
- optional: Refuse doctor --probe on a stopped container; expect no HTTP and a refusal payload that also omits version, limiter, public_instance and engines. The named boundary test pins no HTTP and one problem but not probe-key absence.
