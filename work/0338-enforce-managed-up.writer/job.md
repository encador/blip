---
agent: writer
files:
  - internal/instance/instance.go
---

## Why

Old source independently measured: five matching-port noncanonical records exit 0 printing their own URL, three readiness rows follow 302 to /landing 200, two equal 0600 settings rows reach create still 0600. Freeze at bb4b970 pins all this and green lifecycle controls.

## Do

Only `internal/instance/instance.go`. In flow.decide use exact generated `http://127.0.0.1:<published-port>` with valid 1–65535 port for a running record; pin agreement before probing, pulling or changing anything. Mismatch is exit 5 state_mismatch with message identifying both recorded and expected URL where valid; preserve owner/backend/label gates and stopped/gone cases. Use the same canonical endpoint for waitReady and returned/saved success URL (cold path too); preserve failure codes. In waitReady refuse redirects on this egress client only; 3xx counts as a failed attempt and retries normally; retain all existing timeouts, caller cancellation and cleanup/lifecycle ordering. In flow.writeSettings repair equal bytes to exactly mode 0644 without rewriting/replacing or moving mtime, skipping chmod when already correct; preserve differing-byte behavior and existing settings_write mapping before create. Keep settings changes out of running-idempotent and before create but after stop/remove on recreate. No unrelated refactors, other source/test edits or commits.

## Read

`internal/instance/instance.go`, `internal/egress/egress.go`, `work/0334-managed-instance-correctness.architect/job.md` Task 1. Frozen tests in `internal/instance/instance_test.go`: TestUpIdempotentDirect204KeepsStateAndSettings, TestUpRecordedURLDisagreement, TestUpStoppedNoncanonicalURLRecreates, TestUpTransientRedirectThenDirect204, TestUpPersistentRedirectColdFailsAtCallerDeadline, TestUpSettingsEqualBytesMode.

## Done when

Run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` without formatter hits; log evidence. Runner handles committed built-CLI acceptance.

## Stop if

The frozen cases require changes outside the sole scoped file or contradict the settled contract.
