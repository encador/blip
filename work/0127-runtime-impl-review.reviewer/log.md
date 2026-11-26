---
status: done
---
## State
Range: 27d0249d19c138d864422d0ca932c3ec494b18c9..39050691e6ab8c9166120fe7bcf9ab7fc138b52d
Blocked: -
## Work
- read: /tmp/0127/diff.patch (range 27d0249..3905069; patch matches the range)
- read: work/0127-runtime-impl-review.reviewer/job.md
- read: work/0123-m6-instance.architect/job.md (task-1 and task-3 contract sections; the job names it)
- read: internal/runtime/runtime_test.go, internal/runtime/docker_test.go (frozen cases)
- read: work/0127-runtime-impl-review.reviewer/log.md
- not opened: DESIGN.md. The job lists §9/§12 under Read, but the reviewer role forbids DESIGN.md; §9 points are judged from the job's own list and the task-1 contract. Flagging the conflict to the runner.
- checked clean: unversioned paths; ctx on every request; Proxy nil on the unix transport; stdlib-only imports (no client library); Container.Image read only from the com.blip.image label, never Config.Image; 404 wraps NotFound, 409 and 5xx do not; pull success body streamed by io.Copy, not buffered; nerdctl stub returns errors, no fake success; zero Fake usable (lazy init, nil-map reads safe); Fake records a call before its injected failure.
## Findings
- internal/runtime/docker.go:73 - ListByLabel sends no `all` flag, so the daemon returns only running containers; an exited labelled container is invisible to adoption and the down sweep, and a later cold start hits a 409 name clash (frozen case 11 pins only path and filters).
- internal/runtime/docker.go:216 - Stop uses ok() (2xx only), so the Engine's 304 "already stopped" becomes an error; likewise Start at 202 for 304 "already started". Stopping an exited container fails with "engine status 304" instead of succeeding (contract: stop -t 5 in down and recreate).
- internal/runtime/docker.go:257 - Pull returns nil after a 200 body that carries an in-stream `{"error":…}` object; the Engine reports pull failures mid-stream after headers, so pull_failed never fires and the failure surfaces later at create. Tension: the contract's verbatim forwarding; a fix can scan lines while still forwarding bytes verbatim.
- internal/runtime/runtime.go:88 and :109 - with a cancelled ctx every dialable() fails, so Detect returns ErrNoRuntime ("no runtime detected, pass --url") even when a live socket exists; cancellation is never reported as ctx.Err(). Contract: Detect honours its ctx.
- internal/runtime/fake.go:147 - Fake.Pull discards its progress writer (`_ io.Writer`), so the Backend's progress forwarding is not met; a task-3/4 test expecting pull progress on stderr through the Fake sees nothing.
- internal/runtime/fake.go:160 - Fake.Create accepts a name a live container already holds; docker and podman answer 409 (frozen case 17 pins 409 as an error). A create-before-rm ordering bug in the instance flow passes on the Fake and fails only on a live daemon.
## Uncovered
- Inspect 200 for a created-but-never-started container (NetworkSettings.Ports is `{}`): expect Container{HostPort: 0, Running: false}, nil error. Frozen cases pin only a bound port.
- Detect("docker") with DOCKER_HOST naming a dead socket, no /var/run/docker.sock, and a live $HOME/.docker/run/docker.sock: expect a docker backend (the named filter must fall through to the home candidate). Frozen cases cover explicit docker only with a live DOCKER_HOST.
- Pull(ctx, ref, nil) against a 200 progress stream: expect nil error and no panic. Every frozen pull passes a writer.
- Zero Fake (no Seed, no Fail): ListByLabel returns empty and nil; Start("x") and Remove("x") wrap NotFound; no panic. Task 3 may use the zero value.
- Fake with Fail("start", err) on a create-then-start container: Start returns err, a following Inspect shows Running false and HostPort 0 (daemon-pick), and Calls() records one "start" with ID set. Checks that injection leaves state untouched and the log truthful.
