---
status: done
---
## State
Base: 3052158101988afe19ca4ccd13fcce4bd9fc933a
Task: 0123 task 1
Done: delivered — internal/runtime (Backend, Detect chain, docker/podman
Engine API client, exported Fake) implemented, all 28 frozen cases green,
tree gate green, M1–M5 pins untouched
Blocked: -
## Work
- read: work/0124-m6-runtime.runner/job.md, work/0123-m6-instance.architect/job.md
  (task 1 section, §9/§10), DESIGN.md §9–§12, internal/runtime/* (tests and
  implementation as they landed), work/0125..0128 logs
- dispatch: 0125 drafter -> froze runtime_test.go (detection chain) and
  docker_test.go (Engine API) — 22 cases, measured unix-socket HTTP and
  dial-liveness facts in /tmp/0125 first; reported one gap: case 2 could not
  distinguish DOCKER_HOST fall-through from error-on-the-spot
- dispatch: 0125 drafter (follow-up) -> added the fall-through pin
  (dead DOCKER_HOST + live nerdctl -> nerdctl); suite frozen red on the
  absent package only
- commit: 27d0249 0124 m6-runtime: freeze internal/runtime detection and
  Engine API tests (job 0125, 22 cases)
- dispatch: 0126 writer -> runtime.go, docker.go, fake.go; tree check clean
  (exactly files: + log, zero commits), runner re-ran the gate: all green
- commit: 3905069 0124 m6-runtime: implement internal/runtime — Backend,
  Detect chain, Engine API client, Fake (job 0126)
- dispatch: 0127 reviewer (from clean commit, /tmp/0127/diff.patch) ->
  6 findings (list all=1 missing; 304 not idempotent for start/stop;
  in-stream pull error object ignored on 200; Detect with cancelled ctx
  reports ErrNoRuntime; Fake.Pull discards progress writer; Fake.Create
  accepts duplicate name) + 2 real uncovered cases (inspect never-started
  -> HostPort 0; explicit docker with dead DOCKER_HOST falls to live HOME
  socket)
- triage: findings 1-4 pinned via 0127 pins (drafter follow-up, 6 pins
  added: all=1, stop 304, start 304, in-stream pull error, Detect
  cancelled-ctx, plus the two uncovered regression pins); findings 5-6
  fixed unfrozen (Fake has no test file in task 1's scope, task 3 pins it);
  zero-Fake and nil-writer probes discarded (defensive paths no real
  caller reaches)
- commit: 8715958 0124 m6-runtime: pin review findings — list all=1, 304
  idempotence, in-stream pull error, Detect ctx (job 0127)
- dispatch: 0128 writer (fix job) -> all five failing pins green plus the
  two Fake fixes; tree check clean; runner re-ran the gate: all green
- commit: 61b334c 0124 m6-runtime: fix review findings — list all=1, 304
  idempotence, in-stream pull errors, Detect ctx, Fake progress/conflict
  (job 0128)
- final gate: go build ./... && go vet ./... && gofmt -l . (empty) &&
  go test ./... -count=1 all ok; tree clean
## Decisions
- The drafter's case-2 gap (fall-through indistinguishable from
  error-on-the-spot) was resolved as a runner-directed pin, not a contract
  change: the architect's §9 already pins fall-through, the frozen list
  just lacked the discriminating fixture.
- Container.Image derives from the com.blip.image label on both backends
  (the frozen inspect fixture provides no Config.Image); this is the
  §9 pin the nerdctl task restates, so both backends agree.
- The nerdctlBackend stub in runtime.go (ops return "not implemented
  yet") is the contract's own seam: detection must yield a nerdctl
  backend in task 1, the exec implementation is task 2's nerdctl.go —
  task 2's writer files must include runtime.go (writer 0126 recorded
  the same).
- Fake-only findings (Pull progress writer, Create name conflict) were
  fixed without pins: task 1's drafter file list names only runtime_test.go
  and docker_test.go, so a fake_test.go would be a task-3-scope change;
  task 3's cases pin both behaviours.
- Discarded reviewer cases: zero-Fake probes and Pull(nil writer) —
  defensive paths a real caller cannot reach (Up always passes stderr).
- Reviewer could not open DESIGN.md (role restriction); judged from the
  job's contract excerpts — accepted, the job carried the §9/§12 pins.
