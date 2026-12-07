---
status: done
---
## State
Base: 09b6a34ec74014721cb7d2dacd109ab5423e621d
Done: All eight task-1 rows are pinned in `cmd/managed-smoke/main_linux_test.go` (setup failures, both interrupt variants during a blocked cleanup listing, SIGTERM with a running scenario child, cleanup failure with and without an interrupt, scenario exit 23, scenario timeout with a live child, and the shim). The fixture was validated independently against a disposable Go reference implementation outside the tree: `go test . -count=1 -v` in `/tmp/0386/ref` passes all eight rows (6.9 s; also green twice under `-race`). Five mutations of that reference (scratch left after a failed initial listing, exit on signal before cleanup, secret in the trace, scenario not stopped before cleanup, bridge not deleted) each fail the matching case for its stated reason. Red baseline in the repo, as the job allows: the helper source does not exist, so every case fails at `go build .` with "no non-test Go files"; `go build ./...`, `go vet ./...`, `gofmt -l .` stay clean and `go test ./...` fails only in the new package.
Blocked: -
## Work
- read: work/0387-managed-smoke-faults.writer/job.md
- read: work/0385-managed-smoke-cleanup.architect/job.md (task 1 contract: the eight rows, runtime argument order, preflight/teardown commands, exit codes)
- read: work/0385-managed-smoke-cleanup.architect/log.md (task still open, no extra decisions)
- read: work/0386-managed-smoke-cleanup.runner/{job.md,log.md} (dispatch context; no helper implementation exists yet)
- read: work/0343-smoke-managed-up.tester/{job.md,log.md} (prior tests-mode idiom and log shape)
- read: /tmp/0386/prototype (reference only; not executed, no Python used; source of the shim trace format, env names, announce line, scratch layout, cleanup order and failure report)
- read: go.mod (Go version); AGENTS.md was supplied as run context (gate, no new dependencies)
- read: cmd/managed-smoke/main_linux_test.go (delivered file, reviewed in full)
- changed: cmd/managed-smoke/main_linux_test.go - new executable-boundary suite: builds the helper and drives it with a controlled fixture (PATH fakes for nerdctl/nsenter/ip/rm, current-user XDG_RUNTIME_DIR with Unix socket and rootless child_pid, short /tmp/msfx-* fixture root), synchronized on markers, no daemon/registry/real netns
- changed: /tmp/0386/ref/{go.mod,main_linux.go} - disposable Go reference helper (scratch only, not delivered) used to measure the fixture
- ran: `gofmt -l cmd/managed-smoke/ && go vet ./cmd/managed-smoke` -> no output, exit 0
- ran: `go test ./cmd/managed-smoke -count=1 -v -run TestManagedSmoke` -> FAIL (expected red): every case stops at "helper is not buildable from this package: go build . failed: exit status 1 / no non-test Go files in .../cmd/managed-smoke"; cases observed: 3 setup-failure subtests, SIGTERM and SIGINT during cleanup listing, SIGTERM with scenario child, 2 cleanup-failure subtests, exit 23, timeout-with-child, shim
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> BUILD_OK, VET_OK, FMT_CLEAN; `go test ./...` FAIL only `github.com/encador/blip/cmd/managed-smoke 0.342s`, all pre-existing packages still ok (instance 46.8 s)
- ran: `cd /tmp/0386/ref && go test . -count=1 -v` -> ok 6.918 s: TestManagedSmokeSetupFailures, TestManagedSmokeInterrupts, TestManagedSmokeCleanupFailures, TestManagedSmokeScenarioOutcomes (5.3 s), TestManagedSmokeShim all PASS
- ran: `cd /tmp/0386/ref && go test . -count=2 -race` -> ok 14.6 s (no race in the fixture, stable over repeats)
- ran: five reference mutations in /tmp/0386/ref, restored with diff after each: scratch kept after failed initial listing -> "scratch ... still exists"; os.Exit(128+sig) on signal -> calls out of order (no namespace remove after the listing); trace includes create argv -> "shim trace contains the fixture secret"; scenario group not stopped -> "scenario child ... is still running" and the ps-saw-child check; bridge step skipped -> no `ip -j -d link show`/`ip link delete`

Fixture and contract facts pinned by the test (what the source task must satisfy):
- stderr announces `scratch=... namespace=... bridge=... subnet=...` before the initial namespace listing; postchecks are scoped to those values.
- Preflight order: `nsenter --target PID --user --net readlink /proc/self/ns/net`, `... ip -j -4 route show table all`, host `ip -j -4 route show table all`, `... ip -j link show`.
- Runtime global args in order `--address S --namespace N --data-root D --cni-netconfpath C` then the operation; every nerdctl call, including shim-forwarded ones, carries them.
- Scratch layout: `<cni>/*.conflist` names the bridge (fixture derives the bridge name from it), `<scratch>/nerdctl.calls` is the shim trace, exported to the scenario as `BLIP_SMOKE_TRACE`; trace lines are `op` or `op\t<ref>` plus `create-pull-flag`; the shim is `<scratch>/bin/nerdctl` first on the scenario PATH and dispatches on argv[0].
- Teardown of a created run: `ps -aq`, `rm -f ID`, `volume prune`, `image prune`, `namespace remove NS`, `ip -j -d link show` + `ip link delete dev BRIDGE`, then `nsenter ... rm -rf -- SCRATCH`; a non-created run still checks/removes a partially created namespace and then removes scratch locally.
- Signals are noted, never abort cleanup: exit 128+sig on clean cleanup (143/130), nonzero (not 130/143) when cleanup failed, stderr names the failed step and the retained scratch path with an "incomplete"/"cleanup failed" marker.
- Scenario runs in its own process group and is stopped (with its children) before cleanup; timeout -> 124, scenario exit -> same code.

Limitations / coupling:
- The green path is proven only against the disposable reference in /tmp/0386/ref (scratch, not delivered); the repo is red until `cmd/managed-smoke/main_linux.go` lands.
- The fixture fakes the runtime: it verifies command shape, ordering, exit statuses, signal handling, resource bookkeeping and the trace, not real CNI/bridge/IPAM work, rootless UID-mapped removal, or the helper's own time bounds.
- The emitted identifiers, trace location/format and the `rm -rf -- SCRATCH` teardown are inherited from the prototype and are part of the frozen contract; an implementation using other names must have the tests updated deliberately, not silently.
- The suite is rootless-only by contract: run with euid 0 the helper's preflight refuses and every case fails; it does not skip. This host (uid 501) exercises all cases.
- Fixture traps measured here: a Unix socket in a t.TempDir-derived path exceeds the 108-byte socket limit (hence the short /tmp/msfx-* root), and a fake `nsenter` must synthesize the network-namespace id itself, because a real `readlink` through it returns the fixture's own namespace.
- No Python in tests, no Python prototype run, no daemon, no Docker Hub, no real namespace/bridge operation, no source change, no commit.
