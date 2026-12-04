---
status: done
---
## State
Base: 5d018249ac7a2f39e11316f25fd6e2805105309d
Done: pinned all review cases in internal/instance/instance_test.go; current candidate passes all except the intended sticky red; no commit made.
Blocked: -
## Work
- read: work/0340-pin-managed-up-review.drafter/job.md, work/0340-pin-managed-up-review.drafter/log.md, internal/instance/instance_test.go, internal/instance/instance.go, internal/runtime/fake.go, work/0335-managed-instance-correctness.runner/job.md, work/0335-managed-instance-correctness.runner/log.md.
- changed: internal/instance/instance_test.go - added the localhost URL-disagreement row; added running invalid-port 0/70000, cold published-70000, running persistent-redirect canceled-Pull, and unreadable-0000 cases; added the 01644 sticky fixture with exact-mode assertions; made the cold transient stat capture nonblocking; added the cold persistent ctx.Err() check; added testWantExactMode and the Pull context wrapper.
- ran: `go run /tmp/0335/modecheck.go` -> `os.Chmod(os.ModeSticky|0644)` then stat gives Mode() 04000644, Perm 0644, sticky true, equality to 0644 false (the fixture fact the sticky case relies on).
- ran: `gofmt -w internal/instance/instance_test.go` -> wrote formatted file.
- ran: `go test ./internal/instance -run 'TestUpRecordedURLDisagreement|TestUpRunningInvalidPublishedPortDisagrees|TestUpColdInvalidPublishedPortFailsStart|TestUpRunningPersistentRedirectPullFailsAtCallerDeadline|TestUpSettingsUnreadableEqualBytesFails|TestUpSettingsEqualBytesMode|TestUpTransientRedirectThenDirect204|TestUpPersistentRedirectColdFailsAtCallerDeadline' -count=1 -v` -> green: TestUpRecordedURLDisagreement/localhost_instead_of_127.0.0.1, TestUpRunningInvalidPublishedPortDisagrees/{zero,above_range}, TestUpColdInvalidPublishedPortFailsStart, TestUpRunningPersistentRedirectPullFailsAtCallerDeadline, TestUpSettingsUnreadableEqualBytesFails; red: TestUpSettingsEqualBytesMode/sticky_special_bit_cleared at create with mode `trw-r--r--` (04000644), want exactly `-rw-r--r--` (0644), the special bit only; old controls green, including transient redirect, cold persistent deadline, and the existing equal-bytes rows.
- ran: `go test ./internal/instance -count=1` -> only TestUpSettingsEqualBytesMode/sticky_special_bit_cleared fails, same measured mode 04000644 at create; all other instance tests pass.
- ran: `gofmt -l internal/instance/instance_test.go && go vet ./internal/instance` -> no formatter output, vet clean.
## Baseline
- TestUpRecordedURLDisagreement/localhost_instead_of_127.0.0.1: green (state_mismatch, no probe, files untouched).
- TestUpRunningInvalidPublishedPortDisagrees/zero: green (state_mismatch, no probe/pull/mutation, files untouched).
- TestUpRunningInvalidPublishedPortDisagrees/above_range: green (same).
- TestUpColdInvalidPublishedPortFailsStart: green (exit 4 start_failed, stop then remove, no URL/record).
- TestUpRunningPersistentRedirectPullFailsAtCallerDeadline: green (repeated GET /healthz only, exit 4 pull_failed, canceled context observed, no mutation/file change).
- TestUpSettingsUnreadableEqualBytesFails: green, not skipped (euid 501; 0000 unreadable), exit 5 settings_write, no pull/mutation/record.
- TestUpSettingsEqualBytesMode/sticky_special_bit_cleared: red as intended (exact mode 04000644 at create, want 0644 including special bits).
- TestUpSettingsEqualBytesMode/{cold,stale_settings_label_recreate,already_0644_stays_unchanged}: green, unchanged behavior.
- TestUpTransientRedirectThenDirect204/{running,cold}: green; TestUpPersistentRedirectColdFailsAtCallerDeadline: green with the added ctx.Err() deadline check.
