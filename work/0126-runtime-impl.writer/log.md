---
status: done
---
## State
Base: 27d0249d19c138d864422d0ca932c3ec494b18c9
Done: all three files written; the 22 frozen cases (29 subtests) in
internal/runtime/runtime_test.go and docker_test.go green, and the whole-tree
gate green. No test file, no other package, no work/ file touched.
Blocked: -
## Work

- read: work/0126-runtime-impl.writer/job.md - the task itself.
- read: work/0126-runtime-impl.writer/log.md - the stamped Base, to leave it
  as written.
- read: internal/runtime/runtime_test.go - the frozen detection contract:
  §9's order, the dialable-candidate pin (live listener planted with no Accept
  loop, stale socket ECONNREFUSED, absent socket ENOENT), DOCKER_HOST
  unix://<path>, HOME/XDG/PATH isolation, the ErrNoRuntime message carrying
  `--url`, the named-filter cases, the unknown name.
- read: internal/runtime/docker_test.go - the frozen Engine API contract: the
  unversioned paths, the `Id` list key, inspect's wire shape (Name keeps its
  leading `/`, State.Running, Config.Labels, NetworkSettings.Ports
  ["8080/tcp"][0].HostPort as a string, Image from the `com.blip.image`
  label), the verbatim pull stream, the 204/204/409/404 shapes, and that the
  docker backend is reachable only through Detect (no exported constructor).
- read: work/0123-m6-instance.architect/job.md - the shared library surface
  (Backend/Container/Spec signatures, the two sentinels, detection order, the
  Fake's required knobs and the `com.blip.image`/uid container facts), so the
  three files match what tasks 2-4 wire.
- read: internal/testutil/testutil.go - the recording idiom the Fake's call
  log imitates (mutex-guarded slice behind an accessor returning a copy).
- read: DESIGN.md §9 (detection table, PortBindings/Binds shapes, the
  unversioned Engine API, PortBindings {"HostIp":"127.0.0.1","HostPort":""},
  `--url` = none), §2 (the exported Fake and the per-package layout), §12 (no
  Docker client library, gofrs/flock not mine to add).
- read: internal/state/state.go - package comment and error-wrapping idiom
  (`state: read %s: %w`) matched for this package's errors.
- read: go.mod - module path and that no new dependency is needed.

- changed: internal/runtime/runtime.go - new; package doc, the Backend
  interface and Container/Spec exactly as 0123 pins them, NotFound and
  ErrNoRuntime sentinels (the latter's message carries `--url`), Detect with
  §9's candidate list (DOCKER_HOST when it names a unix socket, bare absolute
  path or unix://<path>; /var/run/docker.sock; ~/.docker/run/docker.sock;
  $XDG_RUNTIME_DIR/podman/podman.sock; nerdctl via exec.LookPath), a 250 ms
  per-candidate dial (the job pins "sub-second", the fixture measures ~35 µs
  for a dead socket) that falls through on any error, docker/podman/nerdctl
  filtering, a named-but-missing backend as `%w: <name> not detected`, an
  unknown name as a plain error naming the value, and the nerdctl backend
  type. The nerdctl type is deliberate: detection must return a Backend with
  Name() "nerdctl", while its exec implementation is job 0123 task 2's
  nerdctl.go, so every non-Name method returns one honest
  "not implemented yet" error rather than a guessed argv. That seam is the
  only shape I had to choose; task 2 will replace those method bodies and
  should therefore list runtime.go in its files.
- changed: internal/runtime/docker.go - new; one engineClient shared by
  docker and podman (differing only in Name), net/http with a Transport whose
  DialContext dials the socket and Proxy nil (a proxy variable must not
  redirect a unix-socket call), every request via http.NewRequestWithContext
  so a cancelled ctx errors before dialing; ListByLabel GET
  /containers/json?filters=<url-encoded {"label":["k=v"]}> keeping the `Id`
  order; Inspect GET /containers/<id>/json decoding Running/Labels/Name
  (leading `/` stripped)/HostPort (string→int, 0 on a malformed binding) with
  Image from the com.blip.image label and ID falling back to the requested
  id; Create POST /containers/create?name= with Image, Labels, sorted Env
  KEY=value, ExposedPorts {"8080/tcp":{}}, PortBindings
  {"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":""|"<n>"}]} and Binds
  ["<source>:<target>:ro"]; Start/Stop(?t=<seconds>)/Remove; Pull
  POST /images/create?fromImage= that checks the status first and only then
  io.Copy's the body verbatim (nil writer → io.Discard). A shared status
  classifier wraps NotFound on 404 and otherwise names the numeric status.
- changed: internal/runtime/fake.go - new; the exported in-memory Fake
  (zero value usable): Seed(Container) for the full shape, Fail(op, err) as a
  per-operation injection that Fail(op, nil) clears and FailNext(err) as a
  one-shot for the next call, a Call log (Op/ID/Image/Key/Value/Seconds/Spec)
  behind Calls() in the testutil idiom, Pulled() for the refs, Env(id) for the
  created environment; deterministic generated ids and daemon-mode ports
  (32768+n) with ListByLabel in seed/create order; Create adds a stopped
  container (labels/env from the Spec, HostPort 0 pending), Start sets Running
  and publishes the pending port, Stop clears Running, Remove deletes, and
  unknown ids on Inspect/Start/Stop/Remove wrap NotFound. Name() is "fake".

- ran: gofmt -l . -> no output (clean), after every write.
- ran: go build ./... && go vet ./... -> clean.
- ran: go test ./internal/runtime/ -count=1 -v -> ok, 0.007s; PASS on all 22
  frozen cases / 29 subtests (TestDetectChain 7, TestDetectExplicit 4,
  TestDockerListByLabel 2, TestDockerInspectRunning, TestDockerInspectNotFound,
  TestDockerInspectServerError, TestDockerCreate 3, TestDockerStart 3,
  TestDockerStop 2, TestDockerRemove 2, TestDockerPull 3).
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
  -> GATE-GREEN; cli, config, egress, read, runtime, search, state all ok, the
  M1-M5 packages untouched and green. Re-run at the end: same result.
- ran: go test -overlay /tmp/0126-runtime-impl.writer/overlay.json
  ./internal/runtime/ -run TestFakeSmoke -count=1 -> PASS. The Fake has no
  frozen test (task 3 pins it), so I exercised it in /tmp through a go build
  overlay: seed, label list, Inspect NotFound, create (stopped, port 0),
  env, start (port published), fixed-port mode, stop, remove, re-remove →
  NotFound, pull record, Fail/FailNext injection and clearing, and the exact
  recorded call order. No file entered the tree (overlay only).
- no git run, no commit.
