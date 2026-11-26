---
agent: writer
files:
  - internal/runtime/runtime.go
  - internal/runtime/docker.go
  - internal/runtime/fake.go
---

# 0126 — implement internal/runtime (job 0123, task 1)

## Why

Architect job 0123 (`work/0123-m6-instance.architect/job.md`), task 1
of 4. The frozen acceptance is already committed: the 22 cases in
`internal/runtime/runtime_test.go` (detection chain) and
`internal/runtime/docker_test.go` (Engine API client) — they are the
contract, and they are red right now because the package has no
implementation. You write exactly the three files in `files:`; you
may not touch the test files, any other package, or `work/`.

## Do

Implement package `runtime` (module
`github.com/encador/blip/internal/runtime`), three files:

### `runtime.go` — the shared surface

- `type Backend interface` — `Name() string`, `ListByLabel(ctx
  context.Context, key, value string) ([]string, error)`,
  `Inspect(ctx context.Context, id string) (Container, error)`,
  `Pull(ctx context.Context, image string, progress io.Writer)
  error`, `Create(ctx context.Context, spec Spec) (id string, err
  error)`, `Start(ctx context.Context, id string) error`,
  `Stop(ctx context.Context, id string, seconds int) error`,
  `Remove(ctx context.Context, id string) error`.
- `type Container struct` — `ID, Name, Image string`, `Labels
  map[string]string`, `Running bool`, `HostPort int`.
- `type Spec struct` — `Name, Image string`, `HostPort int`, `Env,
  Labels map[string]string`, `BindSource, BindTarget string`.
  HostPort 0 means the daemon picks (read back via inspect after
  start); a nonzero HostPort is the nerdctl mode (Go-allocated).
- `var NotFound = errors.New(...)` — the sentinel; 404s and
  no-such-object stderrs wrap it (`fmt.Errorf("%w", …)` or
  equivalent).
- `var ErrNoRuntime = errors.New(...)` — sentinel whose message
  suggests `--url` (the frozen cases assert `errors.Is` and the
  message contains `--url`).
- `func Detect(ctx context.Context, name string) (Backend, error)`
  — §9's order: candidates are `DOCKER_HOST` (a `unix://<path>` or
  bare-path value naming a unix socket; anything else or empty is
  not a candidate), `/var/run/docker.sock`,
  `<os.UserHomeDir()>/.docker/run/docker.sock` (all docker), then
  `$XDG_RUNTIME_DIR/podman/podman.sock` (podman), then `nerdctl` in
  PATH (`exec.LookPath`). A candidate counts when its socket
  **dials** — dial with a short timeout (sub-second; the frozen
  fixtures measure ~35 µs for a dead one), an undialable candidate
  just falls through. `name` empty or `"auto"` runs the whole
  chain; `docker`/`podman`/`nerdctl` filter to that candidate only
  (docker = the three docker sockets, podman = the podman socket);
  a named-but-missing candidate returns an error wrapping
  `ErrNoRuntime` and naming the name; any other name is an error
  naming it. Finding nothing returns `ErrNoRuntime`.
- The docker and podman candidates both yield the **same Engine API
  client** (one code path, `docker.go`), differing only in `Name()`.

### `docker.go` — the Docker Engine API client

`net/http` over `net.Dial("unix", …)` — no Docker client library
(DESIGN §9). **Unversioned paths** (`/containers/json`, never
`/v1.xx/...`) — the frozen cases assert exactly that.

- One `http.Client` with a `Transport` whose `DialContext` dials
  the socket path; requests carry `context.Context` (use
  `http.NewRequestWithContext`), so a cancelled ctx errors.
- `ListByLabel`: `GET /containers/json?filters=<url-encoded
  {"label":["<key>=<value>"]}>`; decode `[{"Id":…}]`, ids in order.
- `Inspect`: `GET /containers/<id>/json`; decode `State.Running`,
  `Config.Labels`, `Name` (strip the leading `/`), `NetworkSettings.
  Ports["8080/tcp"][0].HostPort` (string on the wire → int), and
  `Image` **from the `com.blip.image` label** (the frozen fixture
  provides no `Config.Image`; the label is the §9 pin both
  backends share — nerdctl's `.Image` is a sha, so the label is the
  only consistent source). 404 → `NotFound`; other non-2xx → error
  naming the status code.
- `Create`: `POST /containers/create?name=<name>`; body fields
  `Image`, `Labels`, `Env` (`KEY=value` strings), `ExposedPorts`
  `{"8080/tcp":{}}`, `HostConfig.PortBindings` `{"8080/tcp":
  [{"HostIp":"127.0.0.1","HostPort":""}]}` — HostPort the literal
  string when `Spec.HostPort` is nonzero, empty when 0 (daemon
  picks) — and `HostConfig.Binds`
  `["<BindSource>:<BindTarget>:ro"]`. 2xx → `{"Id":…}`; 409 → error
  (not `NotFound`); 404 → `NotFound`.
- `Start`: `POST /containers/<id>/start`; 204/2xx → nil.
- `Stop`: `POST /containers/<id>/stop?t=<seconds>`.
- `Remove`: `DELETE /containers/<id>`; 404 → `NotFound`.
- `Pull`: `POST /images/create?fromImage=<ref>`; stream the
  response body to `progress` **verbatim** (io.Copy, no
  transformation); 404 → `NotFound`; other non-2xx → error. The
  status check must not consume the body on success — check the
  status, then stream.

### `fake.go` — the exported Fake

DESIGN §2: tests (tasks 3–4) wire the Fake instead of a real
runtime. Exported surface, in-memory, never dials:

- `type Fake struct` implementing `Backend`, plus the knobs task 3
  will need: a way to seed a container (by id, with the full
  `Container` shape), a per-operation failure injection (set an
  error for a named operation or for the next call), both port
  modes (HostPort 0 → the Fake assigns one, HostPort nonzero →
  used as given), a **call log** in the testutil recording idiom (a
  mutex-guarded slice of recorded operations with args, e.g.
  `"pull", "create", "start"`, with the create recording its Spec
  — task 3 asserts recorded order and that `start` is never called),
  and stateful transitions: Pull records the ref; Create adds the
  container (Running false, labels/env from the Spec, HostPort per
  the mode); Start sets Running true (and publishes HostPort if the
  daemon-picks mode assigned one); Stop sets Running false;
  Remove deletes; Inspect returns `NotFound` for an unknown id;
  ListByLabel returns the ids of seeded containers whose labels
  carry `key=value`.
- `Name()` returns something no real backend uses (e.g.
  `"fake"`).
- The Fake is in-scope but has no frozen test yet — task 3 pins it.
  Keep it small, deterministic and single-threaded-safe (mutex);
  do not gold-plate.

**Do not** invent CLI-level error objects, exit codes, or JSON
shapes — this package is a library; error strings are enough except
for the two sentinels.

Run the gate as you go (`go build ./... && go vet ./... &&
gofmt -l .`), and the frozen acceptance:

    go test ./internal/runtime/ -count=1

The writer's green claim is its own development loop; the runner
re-runs everything.

## Read

- `work/0123-m6-instance.architect/job.md` — task 1 section: the
  exact library surface, the measured Engine API shapes, the
  detection order.
- `internal/runtime/runtime_test.go` and
  `internal/runtime/docker_test.go` — the frozen acceptance; every
  assertion is the contract.
- `DESIGN.md` §9 — detection order, dialable candidates, the
  unversioned Engine API, PortBindings/Binds shapes; §2 (the
  exported Fake), §12 (no Docker client library).
- `internal/testutil/testutil.go` — the recording idiom the Fake's
  call log imitates.

## Done when

- The three files exist, `gofmt` clean, `go vet` clean.
- `go test ./internal/runtime/ -count=1` is green, all 22 frozen
  cases.
- The whole tree gate is green: `go build ./... && go vet ./...
  && gofmt -l . && go test ./... -count=1`.
- Exactly the three files in `files:` changed, no commits, no
  other package touched.

## Stop if

- A frozen case cannot be satisfied without touching the test
  files or another package → stop, name the case, do not force it.
- The frozen suite demands a surface the contract forbids (e.g. an
  exported Engine-client constructor) → stop with the case name.
