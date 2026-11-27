---
status: done
---
## State
Base: 026413b765b9cb7c7c94b1faa705f2092bf861b5
Done: the M7 single-runtime contract is frozen in the three test files. The
  runtime package is red at build on the intended missing parameterless
  `Detect()` signature; the CLI is red on `--runtime` being accepted (case 3)
  and on the two help texts still carrying `--runtime` (case 8); the instance
  package is red only on case 5, the Fake's default listing still being the
  old full-id shape. Every other instance and CLI pin is green, including the
  re-measured short-recorded-id, state-mismatch and stopped-recreate fixtures.
  `go build ./...` and `gofmt -l .` are clean.
Blocked: -
## Work
- read: work/0165-m7-nerdctl-only-cases.drafter/job.md — the case list and Done/Stop contract
- read: work/0163-m7-single-runtime.architect/job.md — task 1, the source contract
- read: work/0159-short-id-tests.drafter/log.md — the M6 short-id fixture decisions
- read: work/0162-short-id-recreate-pin.drafter/log.md — the stopped-recreate pin's measured facts
- read: work/0164-m7-nerdctl-only.runner/log.md — dispatch state (Base unchanged)
- read: internal/runtime/runtime_test.go — the old chain/explicit/cancelled-ctx pins replaced
- read: internal/runtime/nerdctl_test.go — `TestNerdctlDetect` semantics (call sites left for the writer)
- read: internal/runtime/runtime.go — current `Detect(ctx, name)`, candidate/socket/dial machinery
- read: internal/runtime/fake.go — `ShortIDs`, `listedID`, `resolvePrefix`, default full-id listing
- read: internal/instance/instance.go — `UpOptions.Runtime`, `validRuntime`, `decide`, `sameContainer`, `coldStart`
- read: internal/instance/down.go — `DownOptions.Runtime`, `validRuntime`, down sweep
- read: internal/instance/instance_test.go — all instance fixtures and helpers
- read: internal/cli/instance_test.go — the CLI surface, help, positional and no_runtime cases
- read: internal/cli/instance.go — current up/down flagsets and usage texts
- read: internal/cli/cli_test.go, internal/cli/search_test.go — `runCLI` and `isolate` seams
- changed: internal/runtime/runtime_test.go — removed the candidate-order, socket-dialing, DOCKER_HOST fall-through, explicit-name and cancelled-ctx pins; wrote the two M7 cases: `TestDetectNoRuntime` (PATH stripped -> ErrNoRuntime naming nerdctl/suggesting --url, not naming docker/podman) and `TestDetectIgnoresDockerHost` (nerdctl on PATH + live DOCKER_HOST -> nerdctl and the listener's Accept proves no dial). Both pin the target `runtime.Detect()` signature.
- changed: internal/runtime/docker.go and internal/runtime/docker_test.go — none; the writer's patch deletes them, and case 10's deletion pin is left to that patch. No implementation file was edited by this job.
- changed: internal/instance/instance_test.go — deleted all three `fake.ShortIDs(...)` calls; case 5 is now the default-mode short listing; case 6 pins a recorded 12-char prefix resolving to the stored 64-char id; the state-mismatch row is the default-mode non-prefix leftover; the stopped-recreate file now resolves the listed id through Inspect and asserts the full id on stop/remove. All other fixtures untouched.
- changed: internal/cli/instance_test.go — replaced the accepted-values/unknown-value runtime table with case 3's up/down `--runtime docker|podman` refusals (exit 2 invalid_flag, zero mutations / record untouched); moved the positional-rejection carrier to `up --image x extra`; help cases now require no `--runtime` and require `--image`/`--url`; `no_runtime` now injects no backend and strips PATH (plus socket-era env) instead of naming podman.
- ran: `go test ./internal/runtime ./internal/instance ./internal/cli -count=1` -> baseline green (runtime 0.046s, instance 14.099s, cli 0.053s)
- ran: `gofmt -w` on the three touched test files -> ok; `gofmt -l .` -> no hits
- ran: `go build ./...` -> ok
- ran: `go vet ./internal/instance ./internal/cli` -> exit 0
- ran: `go test ./internal/runtime -count=1` -> build failed only on the intended contract shape: `runtime_test.go:112` and `:143` call `runtime.Detect()` (have `()`, want `(context.Context, string)`); this is the missing-signature red the job explicitly allows
- ran: `go test ./internal/instance ./internal/cli -count=1` -> instance: only `TestUpIdempotentShortListedID` red at the fixture measurement (`listed id "<64-char full id>", want the 12-char prefix "3b8f0d2a4c6e"`), the Fake's default is still full-id; cli: only case 3 and case 8 reds — `up --runtime docker|podman` exits 0 with the URL line, `down --runtime docker|podman` exits 0 after stop/remove of `seeded-1`, both help texts contain the `--runtime` line. All other instance and CLI cases pass.
- ran: `go test ./... -count=1` -> only the intended reds/compile: runtime build (missing parameterless Detect), instance case 5, cli case 3/8; config, egress, read, search, state all ok
- ran: fixture lint, instance overlay probe `/tmp/0165/probe_instance_test.go` + `go test -overlay=/tmp/0165/overlay_instance.json ./internal/instance -run TestProbe0165 -v` -> current default listing of a 64-char stored id is the full 64-char id; recorded full id resolves to itself. Short-mode probe (the post-M7 default shape): list `["3b8f0d2a4c6e"]` (12 chars), recorded full id resolves to the stored full id. No fixture id is ambiguous.
- ran: case 5 end-to-end in the post-M7 shape via the same overlay probe (`TestProbe0165Case5ShortMode`, current `ShortIDs(true)` standing in for the writer's unconditional default) -> listed `["3b8f0d2a4c6e"]` len 12, exit 0, stdout exactly the URL line, stderr empty, settings untouched, mutations `[]`.
- ran: case 6 fixture lint -> stored `3b8f…f` (64), recorded `3b8f0d2a4c6e` (12), `Inspect(recorded)` -> the stored 64-char id; current default list full, short-mode list 12; the actual case is green today and its `Inspect` direction is measured.
- ran: case 7 fixture lint -> stored full id plus `9a1c…468`; current default list both full, short-mode list `["3b8f0d2a4c6e" "9a1c5e7b3d0f"]`; the mismatch row exits 5 `state_mismatch` with the message carrying `is not the recorded`, zero mutations (green today and after the default flip).
- ran: stopped-recreate fixture lint -> stored full id, stopped, port present; current list full, short-mode list 12; `Inspect(listed)` resolves to the full stored id; the recreate order and both full-id mutation calls pass today and in short mode.
- ran: fixture lint, CLI overlay probe `/tmp/0165/probe_cli_test.go` + `go test -overlay=/tmp/0165/overlay_cli.json ./internal/cli -run TestProbe0165CLI -v` -> `no_runtime`: exit 4, stdout empty, stderr exactly one JSON object `{"error":{"code":"no_runtime","message":"runtime: no container runtime detected (start docker, podman or nerdctl, or pass --url to use an existing instance)"}}`; code and `--url` are right, the current message still carries docker/podman and the writer narrows it.
- ran: fixture lint, runtime overlay probe (`runtime_test.go` temporarily mapped to a helper-only file in /tmp, tree untouched) -> current `Detect(ctx, "")` with PATH stripped is `ErrNoRuntime`, message contains nerdctl and `--url` but also docker and podman; with nerdctl on PATH and live DOCKER_HOST it answers `docker`. So the new message assertion and the ignore-DOCKER_HOST assertion are the contract's changes, and the current red is the missing parameterless signature.
- ran: `git status --short && git log --oneline -5` -> read-only branch/head check early in the run (branch `task/0164-m7-nerdctl-only`, head `026413b`); no add/commit/checkout/diff/stash or any tree operation was run at any point.
- scratch: `/tmp/0165/` only (probe tests, overlay JSONs, captured outputs); no scratch file in the tree.
