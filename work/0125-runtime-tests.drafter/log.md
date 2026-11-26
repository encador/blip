---
status: done
---
## State
Base: 920c892229f4ed103ad1587a9133026a849e67db
Done: Both frozen files written — internal/runtime/runtime_test.go (detection
  cases 1-10, plus the runner-directed fall-through pin added in the follow-up:
  22 cases in all) and internal/runtime/docker_test.go (Engine API cases 11-21), 21
  cases in the repo's table/subtest idiom, referencing only the job's surface.
  Fixture lint: both files copied verbatim into the scratch module /tmp/0125
  beside a from-the-contract reference implementation of internal/runtime and
  run — all 21 cases PASS (package ok in 0.008 s). Mutation runs in /tmp/0125/mut
  show which cases catch which wrong behaviour (table below); one measured gap
  in case 2 is reported under Notes. Repo state: go build ./... rc 0, gofmt -l .
  empty, every package outside internal/runtime vet-clean and green; the new
  package is the one allowed red (`no non-test Go files` — no implementation
  exists, which is the intended frozen state). Nothing committed.
Blocked: -
## Work
- read: work/0125-runtime-tests.drafter/job.md
- read: work/0125-runtime-tests.drafter/log.md (the `Base:` stamp)
- read: work/0123-m6-instance.architect/job.md (the task 1 section: library
  surface, case list, §9 pins verbatim)
- read: DESIGN.md lines 421-560 (§9: detection table, dialable-candidate pin,
  PortBindings/Binds shapes, unversioned Engine API, error codes)
- read: go.mod (module path github.com/encador/blip, go 1.27.3)
- read: internal/state/state.go, internal/state/state_test.go (package idiom)
- read: internal/testutil/testutil.go (recording-fake idiom; no surface used)
- read: internal/cli/doctor_test.go (table idiom, t.Run subtests, measured
  fixture comments), internal/cli/config_test.go + search_test.go (isolate
  helpers, t.Setenv idiom), internal/egress/egress_test.go (recorder idiom)
- read: work/0109-doctor-probe-tests.drafter/log.md (log/measured-facts idiom)
- changed: internal/runtime/runtime_test.go — new; package runtime_test,
  detection helpers (isolateDetectEnv + env restore, listenUnix,
  plantStaleSocket, plantDeadSocket, plantNerdctl) and TestDetectChain
  (cases 1-6) + TestDetectExplicit (cases 7-10)
- changed: internal/runtime/docker_test.go — new; package runtime_test,
  engineFake (http.Server on a unix socket, records method/path/rawquery/body,
  per-test handler), respondJSON, and cases 11-21 as one task per group
  (TestDockerListByLabel, TestDockerInspectRunning/NotFound/ServerError,
  TestDockerCreate, TestDockerStart, TestDockerStop, TestDockerRemove,
  TestDockerPull)
- ran: scratch /tmp/0125 (repo go.mod + go.sum copied) `go run ./cmd/probe`
  -> unix-socket HTTP round trip and Engine JSON measurements below
- ran: `go run ./cmd/probe2` -> socket-file lifecycle, dead-path dials, path
  lengths below
- ran: reference impl /tmp/0125/internal/runtime/{runtime.go,docker.go} +
  the two repo test files copied verbatim; `go test ./internal/runtime/
  -count=1 -v` -> all 21 cases PASS, ok 0.008s (7 ms on a rerun)
- ran: 10 mutation variants under /tmp/0125/mut (`python3 mutate.py`) -> fail
  lists below
- ran: instrumented reference Detect (`/tmp/0125/mut/debug`) -> per-candidate
  DIAL/LOOKPATH lines for cases 1-10 (below)
- ran (repo): `go test ./internal/runtime/ -count=1` -> FAIL [build failed],
  `no non-test Go files in .../internal/runtime`, rc 1 — the frozen state
- ran (repo): `go build ./...` -> rc 0, no output; `gofmt -l .` -> empty
- ran (repo): `go vet ./...` -> rc 1, the same single `no non-test Go files`
  line for internal/runtime only; `go vet . ./internal/{build,cli,config,
  egress,read,search,state,testutil}` -> rc 0, clean
- ran (repo): `go test ./... -count=1` -> only internal/runtime FAIL [build
  failed]; cli, config, egress, read, search, state ok; root/build/testutil
  "no test files"

## Measured facts (scratch /tmp/0125)

### 1. HTTP over a unix socket (the harness every docker case hangs on)
`net.Listen("unix", path)` + `http.Serve`, client whose `Transport.DialContext`
returns `(&net.Dialer{}).DialContext(ctx, "unix", path)`:

- one GET round-tripped, status 200, in **259.378 µs**
- recorded: method `GET`, path `/containers/json`,
  rawquery `filters=%7B%22label%22%3A%5B%22com.blip.searxng%3D1000%22%5D%7D`
- decoding that query gives back `{"label":["com.blip.searxng=1000"]}`
- the recorded raw query is what the list case asserts against (key
  `com.blip.searxng` and value `1000` present); the JSON encoding is recorded
  here, not byte-pinned in the test, per the job.

### 2. Dial liveness (the detection candidate test)
`net.DialTimeout("unix", path, 250ms)`:

- live listener, no `Accept` loop -> **ok, 13.9 µs** (10.8 µs on probe2):
  the kernel completes the connect from the backlog, so a bare `net.Listen`
  fixture is enough for a liveness dial.
- listener closed with `SetUnlinkOnClose(false)`, socket file left behind ->
  **fails, 34.9 µs, ECONNREFUSED** — this is the fixture shape
  `plantStaleSocket` uses.
- listener closed normally (Go unlinks the socket file) -> path gone,
  **fails, 8.8 µs, ENOENT** — the shape `plantDeadSocket` uses (case 2's
  "listener closed and the socket removed").
- podman dir created, no socket file -> **fails, 7.7 µs, ENOENT**.
- regular file at the socket path -> **fails, 7.2 µs, ECONNREFUSED**.
- six absent-path dials in a row total **27.4 µs**, so a whole dead chain is
  microseconds, far under the job's ~1 s budget. The 250 ms timeout was only
  a safety cap in the probe; **the tests set no timeout** (Detect owns it).
- a `t.TempDir()`-based home socket path measures 67 bytes, inside Linux's
  108-byte `sun_path` limit.

### 3. Socket-file trap worth knowing
Rebinding a listener on a path where a file already sits fails
`bind: address already in use` — so the dead fixtures never re-listener a
planted path, and `listenUnix` always gets a fresh path.

### 4. Engine API shapes (decoded, not byte-compared — no daemon here)
Create body sent by the reference client (printed by the probe/test dump):

    {"Env":["SEARXNG_SECRET=s3cr3t"],"ExposedPorts":{"8080/tcp":{}},
     "HostConfig":{"Binds":["/tmp/blip/settings.yml:/etc/searxng/settings.yml:ro"],
       "PortBindings":{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":""}]}},
     "Image":"docker.io/searxng/searxng:2026.11.23-a7163d091",
     "Labels":{"com.blip.image":"…","com.blip.searxng":"1000"}}
    POST /containers/create?name=blip-searxng-1000   (unversioned)
    HostPort 9377 -> "HostPort":"9377"

Inspect fixture `{"Id":"abc123","Name":"/blip-x","State":{"Running":true},
"Config":{"Labels":{"com.blip.image":"ref"}},"NetworkSettings":{"Ports":
{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":"9377"}]}}}` decodes to
id `abc123`, name `/blip-x` (leading slash on the wire; the case pins
`blip-x`), running true, labels `{com.blip.image:ref}`, port **9377** from the
HostPort *string*; a missing/empty binding decodes to port 0 with "no
binding". List fixture decodes `Id` to `id1`,`id2` in order with
`Names:["/a"]`,`["/b"]`.

### 5. Pull progress
Chunked 200 with two flushes: the client received **76 bytes byte-identical**
to the scripted body (`{"status":…}\r\n{"status":…}\r\n`, comparison true).
`POST /images/create?fromImage=docker.io%2Fsearxng%2Fsearxng%3A2026.11.23-a7163d091`.

## Fixture lint: the frozen files through the scratch pipeline

`internal/runtime` does not exist, so the lint runs the two repo files
**verbatim** in /tmp/0125 beside a reference implementation written in scratch
from the job's surface (scratch code, not repo code, never committed).

- `go test ./internal/runtime/ -count=1 -v` -> **21/21 cases PASS**, ok 0.008s.
- Dump of what each docker fixture recorded (the facts the case asserts):
  - list: `GET /containers/json` filters
    `{"label":["com.blip.searxng=1000"]}` (id order id1,id2)
  - inspect: `GET /containers/abc123/json`
  - create: `POST /containers/create` `name=blip-searxng-1000`, body above,
    `HostPort` `""` then `"9377"`
  - start: `POST /containers/cid/start`; stop: `POST /containers/cid/stop`
    `t=5` and `t=2`; remove: `DELETE /containers/cid`
  - pull: `POST /images/create` `fromImage=docker.io%2F…`
- Instrumented Detect, per detection case (candidate path, dial result):
  - DOCKER_HOST live: one dial, `…/004/docker.sock ok=true` — docker
  - DOCKER_HOST dead: DOCKER_HOST `ok=false ENOENT`, `/var/run/docker.sock`
    `ok=false ENOENT`, `$HOME/.docker/run/docker.sock` `ok=false ENOENT`,
    `$XDG_RUNTIME_DIR/podman/podman.sock` `ok=false ENOENT`, LookPath nerdctl
    not found -> ErrNoRuntime with `--url`
  - HOME live: `/var/run/docker.sock ENOENT`, home socket `ok=true` — docker
  - HOME dead, podman live: home socket `ok=false ECONNREFUSED` (stale file),
    podman socket `ok=true` — podman
  - podman dead, nerdctl present: podman socket `ok=false ECONNREFUSED`,
    LookPath finds `…/003/nerdctl` — nerdctl
  - everything absent: all four dials ENOENT, LookPath not found — ErrNoRuntime
  - explicit docker: only the DOCKER_HOST dial runs
  - explicit podman: only the podman dial runs (`ok=false ENOENT`), error names
    podman and wraps ErrNoRuntime
  - explicit nerdctl: LookPath only (live docker socket present, not dialed)
  - unknown name: no dial, LookPath none, error names `kubernetes`
- `/var/run/docker.sock` is absent on this machine (measured:
  `ls /var/run/docker.sock` -> No such file or directory); the comment in
  `isolateDetectEnv` records that this is the host fact the fall-through cases
  assume, and the instrumented run confirms it dials ENOENT.

## Honesty: what a wrong implementation would pass (measured mutations)

Each variant is the reference impl with one wrong behaviour, same frozen
files; listed are the cases that failed (everything unlisted passed):

| wrong behaviour | failing cases |
|---|---|
| inspect Name keeps `/` | TestDockerInspectRunning (12) |
| create ignores HostPort | TestDockerCreate/fixed_port (16) |
| stop hardcodes `t=5` | TestDockerStop/timeout_2 (19); timeout_5 (19) still passes |
| list reverses order | TestDockerListByLabel/ids (11) |
| pull discards the body | TestDockerPull/progress (21) |
| 404 returns an untyped error | inspect 404 (13), remove 404 (20), pull 404 (21) |
| versioned `/v1.47/containers/create` | both create cases (15, 16) |
| explicit name filter ignored | explicit nerdctl in PATH (9) |
| undialable DOCKER_HOST errors immediately | **none** (see Notes) |
| trivial stub (all methods no-op success) | all 20 docker cases (11-21); all 10 detection cases pass, since they never touch the Engine API |

So: no docker case is satisfiable by a no-op stub (each asserts the request it
must send), detection cases 1-10 are jointly discriminating (a never-dialing
"always docker" implementation passes 1/3/7 but fails 2/4/5/6 and vice versa;
a hardcoded `t=5`, a never-`NotFound` client, an ignoring-PortBindings create
each fail their group). Case 2 is the one measured weak spot.

## Notes (no decision invented)
- **Case 2 cannot distinguish fall-through from error-on-the-spot.** Its
  fixture has every later candidate absent, so an implementation that returns
  ErrNoRuntime (with `--url`) as soon as `DOCKER_HOST` fails to dial passes it —
  measured: the `host_dead_errors` mutation produced zero failures. The case
  line pins only `errors.Is(err, ErrNoRuntime)` + message contains `--url`, and
  the list has no "dead DOCKER_HOST, live later candidate" case, so no case was
  invented. The writer's implementation must still fall through per DESIGN §9;
  only this frozen list does not force it.
- Case 8: the line says `errors.Is(err, ErrNoRuntime)` "is acceptable only if
  the message names podman". Both are asserted (message contains `podman`, and
  the error wraps ErrNoRuntime), plus non-nil. Case 10's line says non-nil and
  naming, so it does not assert ErrNoRuntime.
- `runtime_test.go` restores DOCKER_HOST/HOME/XDG_RUNTIME_DIR/PATH through its
  own t.Cleanup (t.Setenv cannot unset DOCKER_HOST); `docker_test.go` needs only
  `t.Setenv("DOCKER_HOST", …)` because the fake socket is the first candidate.
- Both files are `package runtime_test`, so helper names are prefixed per file
  (`detect*` / `engine*`) and do not collide.
- The frozen suite is expected red in the repo only because the package has no
  implementation: the toolchain reports `no non-test Go files` before naming
  undefined symbols. `go vet ./...` inherits the same single failure (vet
  type-checks tests); every other package is vet-clean and green, as measured.
- **Runner-directed pin (follow-up): one case added to `TestDetectChain`,
  "dead DOCKER_HOST falls through to nerdctl"** — dead `DOCKER_HOST` socket
  (`plantDeadSocket` + `t.Setenv`), nerdctl planted in `env.bin`, want
  `nerdctl`. This closes the case-2 gap above: it pins fall-through rather
  than error-on-the-spot. Lint through the real pipeline in /tmp/0125: fixture
  measured `DIAL <DOCKER_HOST> ok=false ENOENT`, then `/var/run/docker.sock`,
  `$HOME/.docker/run/docker.sock`, `$XDG_RUNTIME_DIR/podman/podman.sock` all
  ENOENT, `LOOKPATH nerdctl` found in `env.bin` -> passes on the reference impl
  (22/22 cases PASS, ok 0.008 s) and **fails on the `host_dead_errors`
  mutation** (that mutation previously produced zero failures). No other case,
  file, or assertion touched; repo state re-checked: `go build ./...` rc 0,
  `gofmt -l .` empty, `go vet ./...` and `go test ./internal/runtime/` each the
  single intended `no non-test Go files` failure.

## Notes (runner follow-up: 0127 pins)

Runner-directed pins added, only in the two frozen files, in their existing
idioms; no other case or assertion touched:

- `internal/runtime/docker_test.go` — (1) `TestDockerListByLabel`'s first
  subtest now also parses the recorded query and requires `all=1`; (2) new
  `TestDockerStopAlreadyStopped` and `TestDockerStartAlreadyStarted` (304 with
  empty body -> nil); (3) new `TestDockerPull/in-stream error object` (200 +
  `application/json`, scripted `{"status":"Pulling"}\r\n` +
  `{"errorDetail":{"message":"manifest unknown"}}\r\n`; non-nil error AND the
  writer received every byte verbatim); (4) new sibling
  `TestDockerInspectNotStarted` (`NetworkSettings.Ports` `{}` -> Running false,
  HostPort 0, Image from the label, Name without `/`).
- `internal/runtime/runtime_test.go` — (5) new `TestDetectContextCancelled`
  (live `DOCKER_HOST` listener, already-cancelled ctx -> error wraps
  `context.Canceled`, not `ErrNoRuntime`); (6) new `TestDetectExplicit` case
  "explicit docker falls through a dead DOCKER_HOST to the live HOME socket"
  (`plantDeadSocket` + live `dockerSocketPath(env.home)` -> `docker`).

### Lint: `go test ./internal/runtime/ -count=1` (case by case)

- **Case 1 (list all=1): FAIL.** Measured query
  `filters=%7B%22label%22%3A%5B%22com.blip.searxng%3D1000%22%5D%7D`, `all=""`.
  The task predicted this would pass already; the measured implementation does
  not send `all` (reviewer finding at `docker.go` `ListByLabel`), so the new
  assertion is red for its intended reason. Nothing was smoothed over: the
  case line is unambiguous (`query.Get("all") == "1"`) and the fixture
  reproduces the omission; the fix job makes it green.
- **Case 2 (stop/start 304): FAIL, both ops.** Measured
  `runtime: stop cid: engine status 304` and
  `runtime: start cid: engine status 304`; current `ok()` accepts 2xx only.
- **Case 3 (pull in-stream error): FAIL.** Measured `Pull` returned nil error;
  the progress buffer already held the full scripted body verbatim
  (`{"status":"Pulling"}\r\n{"errorDetail":{"message":"manifest unknown"}}\r\n`).
  The assertion requires an error while keeping those bytes identical.
- **Case 4 (inspect created-but-never-started): PASS.** Fixture measured
  `GET /containers/abc123/json`; decoded `Container{ID:abc123,
  Name:blip-created, Image:ref, Running:false, HostPort:0}` exactly, nil error.
- **Case 5 (cancelled ctx): FAIL.** Measured error
  `runtime: no container runtime detected (...)` — it wraps `ErrNoRuntime`,
  not `context.Canceled`; the live socket is discarded because `dialable`
  inherits the cancelled ctx.
- **Case 6 (explicit docker, dead DOCKER_HOST, live HOME): PASS.** The named
  filter walked the dead `DOCKER_HOST`, then `/var/run/docker.sock` (measured
  still absent on this machine), then the live `$HOME/.docker/run/docker.sock`
  -> backend `docker`.

Counts: 5 failing (sub)tests covering cases 1, 2 (stop + start), 3 and 5; all
existing runtime tests still pass, plus new cases 4 and 6. Repo gate:
`go build ./...` rc 0, `go vet ./...` clean, `gofmt -l .` empty;
`go test ./... -count=1` fails only `internal/runtime` on the five intended reds
above, every other package green.
