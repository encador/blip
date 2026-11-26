---
agent: drafter
files:
  - internal/runtime/runtime_test.go
  - internal/runtime/docker_test.go
---

# 0125 — freeze the internal/runtime tests (job 0123, task 1)

## Why

Architect job 0123 (`work/0123-m6-instance.architect/job.md`), task 1
of 4: `internal/runtime` — the `Backend` abstraction, runtime
detection (§9's order, dialable-socket semantics), and the Docker
Engine API client (docker and podman compat, one code path). The
implementation does not exist yet; these tests are the frozen
acceptance a writer must make green. You write only the two test
files named in `files:`; the package `internal/runtime` is new, so
the tests reference symbols that do not exist yet and the suite is
expected to fail to compile or fail for the intended reasons until
the writer runs.

## The library surface the tests pin (exact, from the contract)

Package `internal/runtime`, package name `runtime` (tests are
external: `package runtime_test`, import
`blip/internal/runtime` — confirm the module path from `go.mod`):

- `type Backend interface` with methods
  `Name() string`,
  `ListByLabel(ctx context.Context, key, value string) ([]string, error)`,
  `Inspect(ctx context.Context, id string) (Container, error)`,
  `Pull(ctx context.Context, image string, progress io.Writer) error`,
  `Create(ctx context.Context, spec Spec) (id string, err error)`,
  `Start(ctx context.Context, id string) error`,
  `Stop(ctx context.Context, id string, seconds int) error`,
  `Remove(ctx context.Context, id string) error`.
- `type Container struct` — fields `ID, Name, Image string; Labels
  map[string]string; Running bool; HostPort int`.
- `type Spec struct` — fields `Name, Image string; HostPort int; Env,
  Labels map[string]string; BindSource, BindTarget string`.
- `var NotFound` — a sentinel error value; `errors.Is(err,
  runtime.NotFound)` for 404/missing.
- `var ErrNoRuntime` — sentinel for detection finding nothing; its
  message suggests `--url`.
- `func Detect(ctx context.Context, name string) (Backend, error)`
  — §9's order: `DOCKER_HOST` (unix socket), `/var/run/docker.sock`,
  `~/.docker/run/docker.sock` (all docker), then
  `$XDG_RUNTIME_DIR/podman/podman.sock` (podman), then `nerdctl` in
  PATH. `name` empty or `"auto"` runs the whole chain; an explicit
  `docker`/`podman`/`nerdctl` filters to that candidate only.

Detection detail pins (from the contract): a candidate socket counts
only when it **dials** — an undialable `DOCKER_HOST` falls through to
the next candidate, never errors on its own. `DOCKER_HOST` forms: a
`unix://<path>` value (and a bare path) name a socket; anything else
or empty is not a candidate. The home candidate is
`<home>/.docker/run/docker.sock` under the overridden `HOME`
(`os.UserHomeDir`); the podman candidate lives under the overridden
`XDG_RUNTIME_DIR`. nerdctl detection is `exec.LookPath` under the
injected `PATH`.

## Do

**Measure first, in scratch `/tmp/0125/`** (a scratch Go module with
the repo's `go.mod` copied), and report:

- **HTTP over a unix socket.** `net.Listen("unix", path)` +
  `http.Serve` on one side; a client whose `http.Transport` dials
  `net.Dial("unix", path)` on the other: one request/response
  round-trips. This is the harness every docker case hangs on;
  confirm it and record the working transport idiom (DialContext +
  `http.Client`).
- **A dial-liveness check.** `net.DialTimeout("unix", livePath,
  …)` succeeds; against a path that exists in the socket directory
  but has no listener, and against a nonexistent path, it fails.
  Record the timeout that keeps the whole chain fast.
- **The Engine API shapes.** No docker daemon exists on this
  machine, so the docker-shape JSON is pinned from the contract's
  task-1 section: create body keys (`Image`, `Labels`, `Env`,
  `ExposedPorts` `{"8080/tcp":{}}`, `HostConfig.PortBindings`,
  `HostConfig.Binds`), inspect 200 shape (`State.Running`,
  `Config.Labels`, `Name` with leading `/`, `NetworkSettings.Ports`
  `"8080/tcp": [{"HostIp":"127.0.0.1","HostPort":"9377"}]`), list
  shape (`[{"Id":"abc…","Names":["/blip-searxng-1000"]}]`). Marshal
  each fixture in scratch and confirm the test fixtures decode the
  way the case lines assume. Nothing repo-side is written by the
  probe.

**Then write the frozen cases.** Two files, package
`runtime_test`, idioms per the repo's existing table-driven tests;
helpers local to each file at its top (a unix-socket `httptest`
server helper in `docker_test.go`, an env-isolation helper in
`runtime_test.go` — set env vars with `t.Setenv` where possible,
`os.Environ` scrubbing elsewhere, restoring in `t.Cleanup`).

### `internal/runtime/runtime_test.go` — detection chain

Cases, by name:

1. **DOCKER_HOST live → docker.** A unix listener (plain
   `net.Listen`, no HTTP needed unless you prefer it) at a scratch
   path; `DOCKER_HOST=unix://<path>`; nothing else present →
   `Detect(ctx, "")` returns a docker backend (`Name() == "docker"`),
   no error.
2. **DOCKER_HOST dead → falls through.** Same env but the listener
   closed and the socket removed; the next candidates also absent
   (no HOME socket, no podman dir, no nerdctl PATH) → `ErrNoRuntime`
   via `errors.Is`, message contains `--url`.
3. **HOME socket live → docker.** No `DOCKER_HOST` (unset);
   `/var/run/docker.sock` is absent on this machine (record it);
   `HOME` overridden to a temp dir with `.docker/run/docker.sock`
   as a live listener → docker.
4. **HOME dead, podman live.** HOME socket path dead (no listener);
   `XDG_RUNTIME_DIR` overridden to a temp dir with
   `podman/podman.sock` live → podman backend (`Name() ==
   "podman"`).
5. **podman dead, nerdctl present.** Podman dir without a live
   socket; a `PATH` containing a temp bin dir with an executable
   file named `nerdctl` (content irrelevant, must be executable) →
   nerdctl backend (`Name() == "nerdctl"`). Cleanup restores PATH.
6. **everything absent → ErrNoRuntime.** Unset `DOCKER_HOST`,
   `XDG_RUNTIME_DIR` pointing at an empty temp dir, empty HOME
   sockets, PATH without nerdctl → `errors.Is(err,
   ErrNoRuntime)`, message contains `--url`.
7. **explicit `docker`, live DOCKER_HOST socket → docker** (podman
   and nerdctl absent — the filter must not run them).
8. **explicit `podman`, no socket → error naming podman.**
   `errors.Is(err, ErrNoRuntime)` is acceptable only if the message
   names `podman`; assert the message contains `podman`. The case
   line pins the naming, so assert it.
9. **explicit `nerdctl`, nerdctl in PATH → nerdctl** even with a
   live docker socket present (the filter skips earlier candidates).
10. **unknown name → error.** `Detect(ctx, "kubernetes")` → error
    (any non-nil error naming or not — assert non-nil and that the
    message names the given value).

Every detection case that manipulates env must scrub/restore
`DOCKER_HOST`, `HOME`, `XDG_RUNTIME_DIR`, `PATH` via `t.Cleanup`.
`Detect` must be fast against dead candidates — the whole chain
under roughly a second (assert nothing here; just keep fixtures
cheap, record the measured dial timeout in the log).

### `internal/runtime/docker_test.go` — Engine API client over a unix socket

Harness: a helper that starts an `http.Server` on a unix socket in a
temp dir, records every request (method, path incl. query, body) in
a slice, and serves scripted responses from a per-test function or
queue; `DOCKER_HOST=unix://<path>` + `Detect(ctx, "")` yields the
docker `Backend` under test (that is the only sanctioned route to
the client — the Engine API client has no exported constructor, so
`Detect` is the surface). Cases:

11. **list.** `GET /containers/json?filters=<json encoding a
    label k=v filter>` (assert the query contains the label key and
    value; the exact filters JSON encoding is recorded in your log,
    not byte-pinned); response `[{"Id":"id1","Names":["/a"]},
    {"Id":"id2","Names":["/b"]}]` → `["id1","id2"]` order preserved.
    500 → error.
12. **inspect 200, docker shape.** `GET /containers/<id>/json`;
    response carries `State.Running:true`,
    `Config.Labels{"com.blip.image":"ref"}`, `Name:"/blip-x"`,
    `NetworkSettings.Ports{"8080/tcp":[{"HostIp":"127.0.0.1",
    "HostPort":"9377"}]}` → `Container{ID:id, Running:true, Image:
    "ref", Labels:…, Name:"blip-x", HostPort:9377}` — pin: Name
    loses its leading `/`, HostPort is the int 9377, Image comes
    from the ref the create carried (this field, per the interface).
13. **inspect 404 → NotFound sentinel.** 404 body (docker's own
    message shape) → `errors.Is(err, runtime.NotFound)`.
14. **inspect 500 → error naming the status.** Error string
    contains `500`.
15. **create, daemon-picked port (HostPort 0).** `POST
    /containers/create?name=<n>`; assert body keys: `Image`,
    `Labels` (map, exact), `Env` (exact `KEY=value` strings),
    `ExposedPorts` `{"8080/tcp":{}}`, `HostConfig.PortBindings`
    `{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":""}]}`,
    `HostConfig.Binds` `["<source>:<target>:ro"]` — decode the body
    in the test and assert these fields, not raw bytes. Response
    `{"Id":"newid"}` → returns `newid`. The path is **unversioned**
    (`/containers/create`, no `/v1.xx` prefix) — assert it.
16. **create, fixed port (HostPort nonzero).** Same but Spec
    HostPort 9377 → PortBindings HostPort `"9377"`.
17. **create 409 → error** (non-nil, and not `NotFound`).
18. **start.** `POST /containers/<id>/start`, 204 → nil. 500 →
    error.
19. **stop.** `POST /containers/<id>/stop?t=5` — assert the `t`
    query equals the `seconds` argument passed (test with 5 and one
    other value so the parameterization is pinned). 204 → nil.
20. **remove.** `DELETE /containers/<id>`, 204 → nil. 404 →
    `NotFound` tolerated as sentinel (`errors.Is`) — the caller
    decides.
21. **pull.** `POST /images/create?fromImage=<ref>`; scripted
    chunked body of two progress lines; a `bytes.Buffer` progress
    writer receives the lines **verbatim, byte-identical** (assert
    bytes equal). 500 mid-stream or as status → error. 404 →
    `errors.Is(err, runtime.NotFound)`.

Cases 12–14, 15–17, 18–20 may be table-driven within their group
where the shape repeats. Context: at least one case (pick start)
passes an already-cancelled `context.Context` and asserts the client
errors (ctx honoured).

**Freeze honesty — mandatory report.** After writing, run

    go test ./internal/runtime/ -count=1; go build ./...; go vet ./...; gofmt -l .

The package will fail to compile (symbols absent) — that is the
intended frozen state; report it as such and confirm the rest of the
tree stays green: `go build ./...`, `go vet ./...`, `gofmt -l .`
empty, `go test ./... -count=1` green outside the new package (the
new package's compile failure is the one allowed red). Report which
cases would pass against a trivial/wrong implementation, if any.

## Read

- `work/0123-m6-instance.architect/job.md` — task 1 section: the
  library surface verbatim and this same case list.
- `DESIGN.md` §9 — detection order, the dialable-candidate pin, the
  `PortBindings`/`Binds` shapes, the unversioned Engine API.
- `go.mod` — the module path for the import.
- `internal/state/state.go` and existing `*_test.go` — the repo's
  table-driven idioms to imitate.
- `internal/testutil/testutil.go` — only for idiom reference; no
  testutil surface is needed here.

## Done when

- The scratch probe has measured the unix-socket HTTP round-trip and
  the dial-liveness facts, reported with numbers in your log.
- Both test files carry all cases in the repo's idioms, referencing
  only the surface above, compiling as source (the package fails to
  compile only because `internal/runtime` is absent).
- The rest of the tree stays green (`go build`, `go vet`,
  `gofmt -l .`, `go test ./...` outside the new package).
- Your log lists the measured facts, the filters JSON encoding you
  chose for list, and the freeze-honesty report.

## Stop if

- The unix-socket HTTP harness cannot be made to work in scratch →
  stop with the measured error.
- A case line contradicts a measured fact (e.g. `Detect` cannot be
  routed to the Engine client without an exported constructor the
  contract forbids) → stop, name the contradiction, write nothing.
- The case list needs a decision this job does not cover → report it
  in your log under Blocked; never invent contract.
