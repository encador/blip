---
status: done
---
## State
Base: bb4b970789d16f58b97e04050785a812d0834941
Done: internal/instance/instance.go now pins the exact managed endpoint for a running record before any probe/pull/mutation, probes and returns that same base URL on both paths, refuses redirects in the readiness client only, and repairs an equal-bytes settings file to 0644 in place. Project gate green; all six frozen M13 cases pass.
Blocked: -
## Work
- read: work/0338-enforce-managed-up.writer/job.md - the task.
- read: work/0338-enforce-managed-up.writer/log.md - stamped base.
- read: internal/instance/instance.go - decision table, cold start, waitReady, writeSettings.
- read: internal/egress/egress.go - NewWithTimeout returns a plain *http.Client, so the redirect policy can be set per readiness client without touching egress.
- read: work/0334-managed-instance-correctness.architect/job.md - Task 1's case table (named by ## Read).
- read: internal/instance/instance_test.go - beyond the six named frozen cases, read the surrounding fixtures (testTrace/testRespondDirect/testRespondTransientHealthz/testObserveBackend/testWantSameFile at 3470-4118) because the cases' assertions are defined there, plus the pre-existing controls TestUpStateMismatch (824-929), TestUpStoppedContainerRecreates/TestUpStoppedShortListedID (1074-1192), TestUpStoppedVanishedPortRecreates/TestUpSettingsWriteFails/TestUpUnparseableStateURL (1834-1990) whose URLs and orderings the new gates must keep green.
- changed: internal/instance/instance.go - added managedURL(port) and validPort(port); decide now compares a running record's url to the exact generated endpoint (1-65535 port) before the labelled-list and label gates, and returns exit 5 state_mismatch naming the recorded url and, when the published port is valid, the expected endpoint; a 3xx there is impossible because the check precedes the probe.
- changed: internal/instance/instance.go - running idempotent probe and the cold path both pass managedURL(HostPort) to waitReady, and the cold path records/prints that same baseURL; the "never answered" message now formats that base URL instead of a hardcoded 127.0.0.1:port string.
- changed: internal/instance/instance.go - waitReady takes the base URL, builds baseURL+"/healthz", and sets CheckRedirect=http.ErrUseLastResponse on its own egress client only; a 3xx returns as a failed attempt and the existing poll schedule retries it, with timeouts, caller cancellation and cleanup ordering untouched.
- changed: internal/instance/instance.go - writeSettings, when disk bytes already equal the embedded bytes, now calls enforceSettingsMode: stat first and skip chmod at 0644, otherwise os.Chmod in place (no rewrite/replace, mtime unchanged). Differing-byte rewrite path and the settings_write mapping are unchanged, and the call sites still write only in coldStart (before create) and coldStartAfterPull (after pull->stop->remove), never on the running idempotent path.
- changed: internal/instance/instance.go - removed portOfURL and the now-unused net/url import, superseded by the exact-endpoint comparison.
- ran: go test ./internal/instance/ -count=1 -> ok (17.5s)
- ran: go test ./internal/instance/ -count=1 -run 'TestUpIdempotentDirect204KeepsStateAndSettings|TestUpRecordedURLDisagreement|TestUpStoppedNoncanonicalURLRecreates|TestUpTransientRedirectThenDirect204|TestUpPersistentRedirectColdFailsAtCallerDeadline|TestUpSettingsEqualBytesMode' -v -> PASS, all six (and every subtest) green
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> no build/vet/gofmt output; every package ok
