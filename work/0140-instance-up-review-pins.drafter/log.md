---
status: done
---
## State
Base: 2d82f4883ac2cf4584f6a1ea90327d05c454ddd5
Done: all five pins in internal/instance/instance_test.go; measured 4 red (pins 1-4) for exactly their finding, pin 5 green; whole-tree gate otherwise clean
Blocked: -
## Work
- read: work/0140-instance-up-review-pins.drafter/job.md
- read: work/0140-instance-up-review-pins.drafter/log.md (stamped skeleton)
- read: work/0139-instance-up-review.reviewer/log.md
- read: internal/instance/instance_test.go (1242 lines, in full)
- read: internal/instance/instance.go (482 lines, in full)
- read: internal/runtime/fake.go (349 lines, in full)
- read: internal/runtime/runtime.go (228 lines, in full)
- changed: internal/instance/instance_test.go - added `io` import; appended pins 1-5 as TestUpCleanupBestEffort, testCtxGuardBackend + TestUpCleanupSurvivesCancelledContext, TestUpSettingsModeOnRewrite, TestUpStoppedVanishedPortRecreates, TestUpSettingsWriteFails
- ran: go build ./... && gofmt -l . && go test ./internal/instance/ -count=1 (baseline, before editing) -> clean, ok 4.755s
- ran: go vet ./internal/instance/ ; gofmt -l . -> no output
- ran: go test ./internal/instance/ -count=1 -run '<the five>' -v -> 4 FAIL, 1 PASS (below)
- ran: go build ./... -> BUILD OK
- ran: go vet ./... -> VET OK
- ran: gofmt -l . -> empty
- ran: go test ./... -count=1 -> cli config egress read runtime search state all ok; internal/instance FAIL with exactly the four pin failures and no other case red
## Pins (measured against 2d82f48)

Naming: the frozen file numbers its cases "Case N" for job 0137's list; the
five here carry "Pin N (job 0140)" so the two numbering schemes never collide.

1. TestUpCleanupBestEffort — RED, for the finding.
   `labelled containers [fake-1], want none` (instance_test.go:1271).
   Measured: exit 4 `start_failed` and the single stop call the injection
   failed both hold; the created container survives because
   `stopAndRemove` (instance.go:251-254) returns on the Stop error before
   Remove, and coldStart (:316) discards the result. Fixture facts as the
   case assumes them: one created container, id `fake-1`; healthz 500 for the
   2 s ctx; the Failed stop is the flow's only stop.

2. TestUpCleanupSurvivesCancelledContext — RED, for the finding.
   `labelled containers [fake-1], want none` (instance_test.go:1346).
   Measured: exit 4 `start_failed`; the caller's ctx is expired when the
   failed up returns (asserted before the label check, and it held), so the
   guard fired and the Fake never saw the remove. The wrapper is
   `testCtxGuardBackend`, a minimal `runtime.Backend`: every op forwards,
   only Stop/Remove answer `ctx.Err()` first (Fake ignores ctx, so the guard
   is the one thing it cannot express). Cleanup on `f.ctx` cannot reach them.

3. TestUpSettingsModeOnRewrite — RED, for the finding.
   `settings file mode 600, want 0644` (instance_test.go:1377).
   Measured: exit 0, and the rewrite did happen (the embedded-bytes assertion
   before the mode check passed), so the mode is the only defect:
   `os.WriteFile(..., 0o644)` (instance.go:357) applies only at create.

4. TestUpStoppedVanishedPortRecreates — RED, for the finding.
   `exit 5, want 0; stderr {... "code":"state_mismatch", "message":"state url
   \"http://127.0.0.1:<port>\" does not match the published port 0 of
   container seeded-1" ...}` (instance_test.go:1403).
   Measured: the seeded stopped container reads HostPort 0 exactly as the case
   assumes, and instance.go:211-212 compares the state url port before the
   Running check, so the docker-observed shape exits 5 instead of recreating.

5. TestUpSettingsWriteFails — GREEN (as the case allows), coverage pin only.
   Measured: exit 5, code `settings_write`, 0 pulls, 0 creates. Reason:
   `os.ReadFile` of the settings path (a directory) returns EISDIR, which is
   not `fs.ErrNotExist`, so `writeSettings` returns it before the pull
   (instance.go:349-357 + coldStart :322-324). Fixture fact confirmed: the
   directory seed makes the read fail rather than the write.
