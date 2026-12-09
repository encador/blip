---
status: done
---
## State
Range: c3e5ec259e136f40d8c11018740e4f58ab046d28..96ae4c3154aeb0fb88900cd9ad1b3a182ee94cfd
Blocked: -
## Work
- read: work/0409-review-managed-client-fix.reviewer/job.md
- read: work/0409-review-managed-client-fix.reviewer/log.md
- read: /tmp/pi-reviewer-0409-1u9qmj94/diff.patch
- read: internal/instance/instance.go
- read: internal/cli/doctor_test.go
- read: internal/cli/instance_test.go
- read: internal/cli/config_test.go (grep)
- read: internal/cli/search_test.go (grep)
- read: /home/pi.guest/go/pkg/mod/github.com/gofrs/flock@v0.13.2/flock.go
- read: /home/pi.guest/go/pkg/mod/github.com/gofrs/flock@v0.13.2/flock_unix.go
- limitation: -
## Findings
- none
## Uncovered
- material: account-home lookup fails and a healthy instance.json is seeded at a plausible alternate path such as XDG_STATE_HOME; run search/doctor/doctor --probe with no overrides; expect exit 4 no_url hint, empty stdout, zero runtime calls and zero HTTP requests (guards against guessing an alternate path).
- material: account-home lookup fails while a healthy --url or env URL is set; run search/doctor/doctor --probe; expect exit 0 using the explicit endpoint, no no_url or state.invalid finding, and no managed-runtime calls (guards explicit URL semantics on the new error branch).
- material: account-home lookup fails; run instance up and instance down; expect the unchanged exit-4 runtime_error naming the lookup failure, no managed files written and no runtime operations (guards the up/down invariant).
- optional: hold the managed directory lock with a healthy record and run doctor --probe; expect exactly one list then one inspect on the fake plus the pinned HTTP sequence (guards runtime call count and order, not just operation types).
