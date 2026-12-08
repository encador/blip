---
agent: architect
milestone: M18
files:
  - PLAN.md
  - AGENTS.md
  - scripts/managed-smoke
  - scripts/check
  - cmd/managed-smoke/main_linux.go
  - cmd/managed-smoke/main_linux_test.go
---

## Why

M18 only, one workflow-maintenance task. Keep a shared helper for jobs that need real managed-instance evidence; unrelated changes still need only the Go gate. M17 runner 0378 hit an overlapping subnet and then an existing bridge name despite using a fresh namespace. On nerdctl 2.4.2 the new helper ran a real Blip lifecycle with a loopback-only registry, and removed a running container, its port, bridge, namespace and scratch. Fault injection found two defects: an initial namespace-list error leaves scratch after exit 1; SIGTERM during cleanup's container listing exits 143 before namespace removal, without an incomplete-cleanup warning. Port the untracked Python prototype to a Go standard-library command so the workflow requires no Python runtime. Shell remains suitable for small scenario drivers. The helper must remain setup and cleanup for a trusted scenario, not a substitute for assertions or an egress sandbox. Live acceptance must exercise normal managed use by pulling the real default `docker.io/searxng/searxng:latest`, not by substituting a fixture image. Add an executable shell wrapper for the existing Go gate: a scratch test confirmed `gofmt -l` reports an unformatted file but returns 0, so the raw command chain does not itself enforce a clean formatter result.

## Do

On `/execute 0385`, preserve the two existing working-tree paths without committing them to integration. Verify `AGENTS.md` blob `82f2e81d7673a7835de301775fd6a662224678f8` and executable untracked `scripts/managed-smoke` blob `68b326be5322be3c4fafe4c1b9f5b761384ab57f` against the reviewed snapshot. Save them together in a path-limited, named stash including the untracked helper; have the runner apply that exact stash on the task branch after the dispatch records are committed. Keep the saved baseline until delivery is integrated and verified; the prototype is a reference, not a file to ship. Stop for reconciliation if the inputs have changed. Mark M18 open in `PLAN.md` before dispatch; it addresses the existing rootless networking setup issue. No change to the Blip CLI, its production source or its contract.

### Task 1 — Port the helper to Go, fix cleanup, and add `scripts/check`

Source and docs scope: `cmd/managed-smoke/main_linux.go`, `scripts/check`, `AGENTS.md`, and withdrawal of the untracked `scripts/managed-smoke` Python prototype from the task tree. Test scope: `cmd/managed-smoke/main_linux_test.go` and disposable Go or shell fixtures outside the repository. Do not add a Taskfile, a permanent managed lifecycle or SearXNG compatibility suite, or another suite for Blip lifecycle behavior already covered by `internal/instance/instance_test.go` and `internal/runtime/nerdctl_test.go`. The required real-image run is disposable acceptance evidence.

**Managed-runtime helper.** Ship a separate, Linux-only Go command with no new Go dependencies. Document how to build it once into job scratch and run that binary directly: phase denials, exit statuses, signal delivery, and shim dispatch must not depend on `go run` or a wrapper process.

- When setup fails before a namespace creation attempt, remove owned scratch; do not run resource deletion against a namespace or bridge this run did not create. If scratch removal fails, report the failure and the retained path. Preserve the check for a partially completed namespace creation and never remove a namespace reported as already present at preflight.
- Handle SIGINT and SIGTERM from the point a run owns resources. Stop a running trusted scenario and its process group before cleanup. Once teardown begins, these signals must not skip remaining bounded cleanup steps or turn a failure into success. If cleanup succeeds, return `128 + signal` for interruption (first signal if several); if cleanup fails, always report the failed step(s) and retained scratch and exit nonzero, including when interrupted. Do not promise recovery from SIGKILL or a system crash.
- Apart from the binary's path, preserve the `--timeout SECONDS -- COMMAND [ARG ...]` interface (240 seconds by default, 1–900 accepted), rootless-only preflight, scenario time and process-group limits, isolated CNI/bridge/IPAM and state, trace format and redaction, and phase denials. Keep setup and each cleanup runtime operation bounded. Per-scenario assertions and authorization of runtime services remain with the calling job. No changes to Blip, containerd, or CNI dependencies and no broadened shim access. Only the live acceptance below is authorized to pull the real image; the Go suite and gate wrapper do not use Docker Hub.

| Fixture and action | Expected outcome |
|---|---|
| Initial namespace listing fails after scratch setup | Exit 1; no scenario, namespace create/remove, or bridge delete; scratch is gone. |
| Initial listing reports the proposed namespace already present | Exit 1; no scenario or create/remove; only this run's scratch is removed. |
| Namespace creation reports failure after the fixture records that it created the proposed namespace | Exit 1; no scenario; the partially created namespace and scratch are gone. |
| During a blocked, bounded cleanup container listing, send SIGTERM or SIGINT to the helper (synchronize on the listing, not on sleeps) | Release the listing; remaining cleanup runs through namespace/bridge/scratch removal; exit 143 or 130, respectively. |
| While a scenario and its child are running, send SIGTERM to the helper | Exit 143; child no longer running by cleanup; owned resources and scratch are gone. |
| A cleanup operation fails, with and without an interrupt during cleanup | Nonzero; later independent cleanup steps are attempted; the failed step and retained scratch path are reported. |
| Scenario exits 23, or exceeds its scenario timeout with a non-detached child still running | Exit 23 or 124 respectively; child no longer running; owned resources and scratch are gone. |
| Invoke the shim from a scenario with a read-only mutation, a denied pull, a create carrying a fixture secret, and an explicit network/runtime override | Denied operations are traced without forwarding, create forwards with scoped args and logs only the ref and existing pull-flag marker when applicable, the secret is absent from the trace, and an override is refused. |

Fault cases run at the built helper's executable boundary using Go tests and a controlled runtime fixture; they require neither the host daemon nor external services. Observe operations and outcomes rather than calling the helper's internal functions. No Python in the helper, tests, or required live fixtures.

**Gate wrapper.** Make `scripts/check` executable with POSIX `sh`. From the repository root, run `go build ./...`, `go vet ./...`, `gofmt -l .`, and `go test ./... -count=1` in that order. Stop on the first failed stage and leave diagnostics visible. Vet diagnostics or paths printed by `gofmt -l` are failures even with exit 0; check the formatter's exit status too. Never rewrite files. Do not add smoke tests, vulnerability scans, new dependencies, or workflow orchestration to the wrapper. Document it in `AGENTS.md` as a convenience for the same four checks; retain the required acceptance command as written.

| Gate fixture and action | Expected outcome |
|---|---|
| Run `scripts/check` from the root with controlled tools that succeed and emit no vet or format output | Exit 0; observe exactly the four commands in order, with the documented arguments. |
| Build, vet, formatter, or tests returns nonzero; also try vet diagnostics with exit 0 | Nonzero; the failing stage's diagnostics stay visible and no later stage runs. |
| Formatter exits 0 but prints an unformatted `.go` path | Exit nonzero, print the path, do not run tests or rewrite files. |

## Read

`scripts/managed-smoke` and `AGENTS.md` in the preserved draft baseline; `PLAN.md` rootless network-isolation issue; `work/0378-simplify-managed-image.runner/log.md` live setup evidence; `internal/runtime/nerdctl.go` and `internal/instance/instance.go` for the concrete Blip command and readiness boundary; `DESIGN.md` §9–10 for the default image lifecycle and managed settings. Exploratory evidence, if still available, is outside the tree at `/tmp/blip-smoke-audit.pyahNDS5/`.

## Done when

At task and milestone close, run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` with no formatter hits and all approved helper cases exercised by the Go suite (no skips on this non-root Linux host). Separately run `sh -n scripts/check` and exercise the wrapper cases above with a disposable `PATH` fixture; preserve the fixture in job scratch for closing verification. The wrapper does not replace the required literal project gate.

At task and milestone close, build the candidate Blip binary at `/tmp/<job-id>/blip`, build the helper with `go build -o /tmp/<job-id>/managed-smoke ./cmd/managed-smoke`, and run one bounded check via `/tmp/<job-id>/managed-smoke --timeout 240 -- /tmp/<job-id>/scenario.sh /tmp/<job-id>/blip`. Prerequisites: the installed rootless nerdctl/containerd and CNI plugins, and Docker Hub access for pulls of `docker.io/searxng/searxng:latest` (including its auth and blob delivery). Scenario HTTP probes target only the disposable SearXNG instance on loopback. No engine queries, `doctor --probe`, other registries, existing managed state, shim bypass, or rootful fallback; the helper is not an egress sandbox. Use `timeout --foreground` per command: at most 90s per cold or recreate `up`, 15s for read-only reuse or injected failure, 25s for `down`, and 5s per endpoint probe.

1. On empty state, run `blip instance up` **without** `--image`. Require one explicit pull and one successful create by `docker.io/searxng/searxng:latest` (the existing port retry is allowed and must not pull again). Check URL-only stdout and direct loopback `/healthz` success.
2. Run default `up` read-only and require the same container, URL and state/settings bytes, with only `ps` and `inspect` logged for Blip. Inject a denied pull of a different tag of the same repository: expect exit 4 `pull_failed`, empty stdout, one attempted pull, no mutation and the old instance intact. No request for the denied tag may reach Docker Hub.
3. Verify `down` removes the instance. Run default `up` again: one explicit pull of the same ref, a different container, and direct readiness. Check `/config` advertises exactly the seven enabled engines from `DESIGN.md` (`google cse`, `google cse images`, `github`, `stackoverflow`, `mdn`, `duckduckgo`, `brave`), without querying them. Leave the last container running for the helper to remove.
4. Observe that the helper removes the namespace, bridge, scratch and listener. Postchecks must be read-only and scoped to the emitted run identifiers. Preserve the scenario and evidence in job scratch for the architect's closing run; the close removes the job scratch. No dependency on the prior exploratory scratch. A registry or upstream image failure is a reported acceptance blocker, not grounds to substitute a fixture or relax the check.

At close, mark M18 done and resolve the existing rootless network-isolation issue against the shipped helper. Do not remove unrelated issues.

## Stop if

The baseline no longer matches, cleanup would require widening deletion beyond owned resources, or the real rootless check cannot run within the authorized services and bounds. Record the blocker; do not relax the acceptance or switch runtimes.
