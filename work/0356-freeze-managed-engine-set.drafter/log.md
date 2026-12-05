---
status: done
---
## State
Base: 7041f1e97236f22f06bfd837602f12aa94284b94
Done: `testEmbeddedSettings` is DESIGN §10's exact seven-engine YAML; the keep-list assertion pins the seven; depth guards, no-stock-catch-all, settings mode, digest and recreation assertions preserved. Baseline measured: 12 top-level reds, all byte/digest-driven; 52 top-level greens; depth guards green in an isolated probe.
Blocked: -
## Work
- read: work/0356-freeze-managed-engine-set.drafter/job.md
- read: work/0356-freeze-managed-engine-set.drafter/log.md
- read: internal/instance/instance_test.go
- read: internal/instance/settings.yml
- read: DESIGN.md §10 (lines 745-800)
- grep: internal/instance/instance.go and internal/cli for the settings embed, digest and keep_only references
- changed: internal/instance/instance_test.go - replaced `testEmbeddedSettings` with DESIGN §10's exact YAML (seven-engine `keep_only` plus the top-level duckduckgo/brave `disabled: false` overrides), updated the fixture and keep-list comments and the assertion's `want` list to the seven engines, leaving the depth-guard, no-stock-catch-all, settings-mode, digest and recreate assertions untouched.
- ran: `gofmt -l internal/instance/instance_test.go` -> no output.
- ran: `go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... -run '^$' -count=1` -> exit 0; every package compiles.
- ran: python extract of DESIGN §10's yaml block vs the Go raw literal -> equal (`True`), so the fixture is byte-exact DESIGN §10.
- ran: `go test ./internal/instance/ -count=1 -v` -> 52 top-level PASS, 12 top-level FAIL; each red is the intended byte/digest difference:
  - TestEmbeddedSettingsKeepOnly -> `keep_only carries 12 engines [...], want the measured 7 [...]` (implementation still carries the old set).
  - TestUpColdStart -> settings label `bbe56c...` (implementation) vs `728be8...` (fixture digest).
  - TestUpIdempotent, TestUpIdempotentShortListedID, TestUpIdempotentShortRecordedID -> exit 4, `the settings digest "bbe56c..." is not the embedded "728be8..."`, then the recreate path's healthz timeout.
  - TestUpSettingsLabelMismatchRecreates, TestUpSettingsCompare (both rows), TestUpSettingsModeOnRewrite, TestUpSettingsEqualBytesMode (three rows) -> settings file/bind source is the old implementation bytes, want the fixture bytes.
  - TestUpIdempotentDirect204KeepsStateAndSettings -> the same digest mismatch, exit 4.
  - TestUpTransientRedirectThenDirect204/running -> the same digest mismatch forced a recreate, so the call log carries a pull where only list/inspect were wanted.
  - TestUpRunningPersistentRedirectPullFailsAtCallerDeadline -> the same digest mismatch forced the recreate path's pull before any healthz poll, so the server recorded none.
- green: all other internal/instance top-level tests (52 PASS).
- green (fixture lint probe): `go test -overlay=/tmp/0356-freeze-managed-engine-set/overlay-probe.json ./internal/instance/ -run TestProbeFixtureFacts -count=1 -v` -> fixture `keep_only` measured `["google cse" "google cse images" "github" "stackoverflow" "mdn" "duckduckgo" "brave"]`, both top-level `disabled: false` overrides present.
- green (depth-guard probe): `go test -overlay=/tmp/0356-freeze-managed-engine-set/overlay.json ./internal/instance/ -run TestEmbeddedSettingsKeepOnly -count=1 -v` with a /tmp copy whose `want` list is the old 12 -> all five depth-guard subtests PASS. The scoped run cannot reach them because the keep-list row fails first.
- note: no commit and no branch operation; only internal/instance/instance_test.go and this log changed.
