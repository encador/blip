---
status: done
---
## State
Base: 30b984b03c1fd4a3eb1728082adbf8cdfa0715f7
Done: Task 1 source implemented in the five allowlisted files; instance, runtime, state, config, egress, read and search packages and the instance help pins pass. The full gate is green for build, vet and gofmt, but `go test ./...` remains red only on three frozen CLI cases whose fixtures/assertions contradict Task 1 and cannot both be satisfied; see Blocked.
Blocked: - `internal/cli/instance_test.go:553,569` (`TestInstanceURLFlag/up_ignores_a_good_{pre,post}-word_url`): `testCLIHealthyBackend` (defined at :157, via `testCLISeedBlip`/`testCLIWriteState` at :119/:143) seeds a running labelled container and `instance.json` but never writes `settings.yml`, then expects exit 0 and the already-running summary. Task 1 and frozen `internal/instance/instance_test.go` (`settings file missing` row) require missing on-disk settings bytes to be exit 5 `state_mismatch`; measured production result is exactly that, so the fixture needs the embedded settings file. - `internal/cli/search_test.go:975-983` (`TestInstanceSubcommandWithGlobalsBeforeWord/valid_url_before_up`): same missing-settings fixture, and at :981 it still asserts the pre-M21 bare URL line `testCLIURL(port)+"\n"` instead of the frozen M21 already-running summary used by `instance_test.go`. Even with settings added this assertion remains stale. - No test was modified; no source-only change can satisfy both the Task 1 missing-settings refusal and these two exit-0 expectations.
## Work
- read: work/0402-managed-lifecycle-source.writer/job.md - the task and scope.
- read: work/0402-managed-lifecycle-source.writer/log.md - stamped base and blank log.
- read: work/0399-managed-instance-output.architect/job.md - Task 1 rules and acceptance table.
- read: internal/instance/instance.go, internal/instance/down.go, internal/runtime/nerdctl.go, internal/cli/help.go, internal/state/state.go - allowlisted sources.
- read: internal/instance/instance_test.go, internal/runtime/nerdctl_test.go, internal/state/state_test.go, internal/cli/instance_test.go, internal/cli/cli_test.go, internal/cli/search_test.go, internal/config/config_test.go - frozen contracts, fixture seams and help goldens.
- read: internal/runtime/fake.go, internal/runtime/runtime.go, internal/cli/instance.go, internal/config/config.go - beyond `## Read`, to match the frozen fake/list/inspect wire, CLI seams and config path consumer.
- read: go module flock v0.13.2 source - beyond `## Read`, to verify `SetFlag(os.O_RDONLY)` removes the default create flag and `TryLock` is nonblocking.
- changed: internal/state/state.go - added `LookupAccountHome func(uid string) (string, error)` with `os/user` default and made `DefaultPath` use the fixed account-home path with no environment fallback.
- changed: internal/runtime/nerdctl.go - Remove now runs `rm --volumes <id>` and returns typed `VolumeWarningError` for zero-exit anonymous-volume warnings.
- changed: internal/instance/instance.go - directory-only fail-fast lock, fixed account path, strict no-repair state decision table with canonical-ID comparisons/settings bytes, verified-reuse status, cold-start status lifecycle, warning-safe cleanup.
- changed: internal/instance/down.go - fixed-path directory lock, label-authority sweep with canonical inspect, `rm --volumes`, scoped generated-file cleanup, one success summary and first-failure JSON.
- changed: internal/cli/help.go - instance section now states explicit refresh, plain-text streams, fixed managed path/directory lock and scoped cleanup; removed bare-URL example.
- ran: git log --oneline -5 -> read-only ancestry check only (HEAD 30b984b); no ref, index or worktree operation.
- ran: gofmt -w on the five changed files -> clean formatting.
- ran: go test ./internal/state ./internal/runtime ./internal/instance ./internal/config -count=1 -> all pass.
- ran: go test ./internal/cli -run 'TestInstanceHelp|TestHelpInstance|TestHelpUntouchedRegionsStayByteForByte' -count=1 -> pass.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet/gofmt clean; every package passes except internal/cli's three frozen cases above (reproduced twice with the same missing-settings reason).
