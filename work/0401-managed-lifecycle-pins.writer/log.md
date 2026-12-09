---
status: done
---
## State
Base: f439691ca8e37a26fd934b0860413fb38c8baaab
Done: Allowed test files pin Task 1's managed lifecycle rows. Baseline measured with a /tmp-only state seam overlay because f439691 has no `state.LookupAccountHome` yet; unaffected coverage is green and every new-behaviour pin is red for its stated reason. No source, plan, or branch operation.
Blocked: -
## Work
- read: work/0401-managed-lifecycle-pins.writer/job.md, log.md; work/0399-managed-instance-output.architect/job.md; work/0400-managed-lifecycle.runner/job.md, log.md; work/0383-pin-review-compositions.drafter/job.md, log.md (writer/fixture idiom).
- read: DESIGN.md §9–§11 and composition/help sections; PLAN.md M21; AGENTS.md gate instructions via project context; DECISIONS M21 entry.
- read: internal/state/state.go, state_test.go; internal/config/config.go, config_test.go; internal/instance/instance.go, down.go, instance_test.go; internal/runtime/nerdctl.go, fake.go, runtime.go, nerdctl_test.go; internal/cli/cli.go, instance.go, help.go, instance_test.go, cli_test.go, config_test.go, search_test.go, doctor_test.go; gofrs/flock v0.13.2 source (directory-lock/read-only semantics).
- read beyond `## Read`: the other allowed test files and the executor sources above were needed to migrate every fixed-path fixture and preserve existing settings/readiness/cleanup/CLI coverage; work/0400 log fixed the seam name and overlay-only baseline. No plan documents were written.
- changed: internal/state/state_test.go - added `DefaultPath` account-home and lookup-failure pins; existing Load/Save contracts untouched.
- changed: internal/config/config_test.go - moved state fixtures from XDG to the account-home seam; replaced the old HOME fallback pin with environment-independence.
- changed: internal/runtime/nerdctl_test.go - pinned `rm --volumes` on Remove, clean success, and an anonymous-volume warning returned as an error even on nerdctl exit 0.
- changed: internal/instance/instance_test.go - rewrote the lifecycle contract around the seam: cold default/digest create, healthy reuse (default/explicit/short IDs), invalid-state refusal table (stopped/settings/settings-bytes/image/ref/URL/owner/backend/stale/malformed/directory/short/extra label), invalid running readiness, readiness/redirect/cleanup/state-save/settings provisioning, down mixed/ownership/file-scope/best-effort/anonymous-warning, fail-fast directory lock with contention and hold probes, environment fallback refusal, directory mode/no lockfile, and real-nerdctl argv cold/reuse rows. Kept the M15 embedded-settings and M17 no-registry/no-image-op protections.
- changed: internal/cli/instance_test.go - migrated isolation to the seam, pinned cold/started and down output, cold-failure starting-line shape, stale-record refusal retained, and M21 help facts/merged section; flag/routing/exit-code pins preserved.
- changed: internal/cli/cli_test.go - replaced the old bare-URL/M17 instance-help facts and golden remainder with explicit refresh, plain-text lifecycle status, fixed managed path, directory lock, scoped cleanup, and no managed env example.
- changed: internal/cli/search_test.go - `isolate` now installs a disposable account home and keeps XDG_STATE_HOME as a decoy; all shared CLI fixtures use the fixed path.
- changed: internal/cli/config_test.go, internal/cli/doctor_test.go - state fixtures write/read the managed directory returned by the seam, not `<XDG_STATE_HOME>/blip`.
- fixture decisions: output pins are `Starting managed SearXNG (image <ref>)`, `Managed SearXNG is running: url=… backend=… container=… image=…`, `Managed SearXNG is already running: …`, and `Managed SearXNG is down; image cache retained`.
- fixture decisions: all lifecycle cases are nonparallel; `testNewInstanceEnv` sets HOME/XDG_STATE_HOME/XDG_RUNTIME_DIR/TMPDIR to decoy dirs and restores `state.LookupAccountHome` via t.Cleanup. The lock holder uses a read-only flock on the managed directory, matching the contract; no lockfile path exists anywhere.
- gaps: `state.LookupAccountHome` is forthcoming source, so tests compile only under the /tmp seam overlay at this base. The state-save-failure fixture needs a non-root process to make 0555 effective and skips otherwise. Anonymous volumes are not modelled by runtime.Fake; the scoped `rm --volumes` and zero-exit warning are pinned in nerdctl_test, and a down wrapper pins warning reporting. No live runtime/live VM run was made.
- ran: `go build ./...` -> pass (tests not compiled without the forthcoming seam).
- ran: `gofmt -l <all nine allowed files>` -> no output; `gofmt -l .` -> no output.
- ran: `go vet -overlay=/tmp/0400/pins/overlay.json ./...` -> pass, no output.
- ran: `go test -overlay=/tmp/0400/pins/overlay.json ./internal/state/ ./internal/config/ -count=1` -> pass.
- ran: `go test -overlay=/tmp/0400/pins/overlay.json ./internal/runtime/ -count=1` -> intended red only: `TestNerdctlStartStopRemove/rm_--volumes` (argv still `rm cid`, wants `rm --volumes cid`), its stderr subtest, `TestNerdctlRemoveVolumesSuccess` (same argv), `TestNerdctlRemoveAnonymousVolumeWarning` (warning currently returns nil).
- ran: `go test -overlay=/tmp/0400/pins/overlay.json ./internal/instance/ -count=1` -> 67.0s, 36 top-level cases red (78 including subtests), all new-behaviour pins for their stated reasons; unaffected green includes `TestUpColdSettingsProvisioning`, `TestUpSettingsClearsSpecialBits`, `TestEmbeddedSettingsKeepOnly`, `TestUpReuseIgnoresRegistry`.
- ran: `go test -overlay=/tmp/0400/pins/overlay.json ./internal/... -run '^$' -count=1` -> compile pass for every package.
- ran: `go test -overlay=/tmp/0400/pins/overlay.json ./internal/cli/ -count=1` -> intended red only: help golden/facts (old URL-only and M17 text), URL-flag success summary, three cold-failure starting-line rows, up/down CLI success, stale-record refusal, M21 help facts. All other CLI tests (search/read/doctor/config/routing) pass.
- ran: `go test -overlay=/tmp/0400/pins/overlay.json ./internal/read/ ./internal/egress/ ./internal/search/ -count=1` -> pass.
- scratch: /tmp/0400/pins/state_with_seam.go and overlay.json add only `state.LookupAccountHome` plus the fixed `.local/state/blip/instance.json` path; /tmp/0400/pins/*.orig hold pre-edit copies and *.out the baseline logs. No source file was edited.
