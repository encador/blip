---
agent: architect
milestone: M6 — instance up|down
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
---

# 0123 — instance up|down (M6)

## Why

M6 is the last open milestone (PLAN row): runtime backends, settings
provisioning, state and lock per DESIGN §9–10. The ground is already
laid: `state.Instance` is the five-key record with `Load`'s error
taxonomy, config resolves it for search, doctor echoes it as read, the
CLI routes `instance up|down` through the M1 stub with the global-flag
idioms, and `internal/egress`/`internal/testutil` give the readiness
poll and its recording. The M5 smoke already measured live what §10
rests on: the image requires `SEARXNG_SECRET` at create, and a rootless
nerdctl container ran the exact pinned shape — file bind
`settings.yml → /etc/searxng/settings.yml:ro`, no `--rm`, port
published on 127.0.0.1.

Facts measured for this plan, not assumed (2026-11-26):

- **Docker Hub dated tags carry commit suffixes** — the newest is
  `2026.11.23-a7163d091` (registry API). §9's `<dated tag>` means
  that shape; the default image is pinned to it, `--image` overrides.
- **nerdctl `inspect --format '{{json .}}'` is docker-shape JSON**,
  but its `.Image` is the image *sha*, not the ref — so the image ref
  lives in the `com.blip.image` label, as §9 already says. Labels,
  state, ports all decode from inspect exactly as the Docker API
  does. `nerdctl ps -a --filter label=<k=v> -q`, `nerdctl stop -t <n>`,
  `create -l/-e/-p/-v` all exist (docker-CLI compatible).
- **No podman socket is active on this machine** (`$XDG_RUNTIME_DIR/
  podman/` absent) and no docker — the live smoke rides nerdctl; the
  docker/podman Engine API paths are fake-tested.

## Do

Phase 0 — contract edits, my own commit, before any task:

- DESIGN §9, **error codes and outputs**: instance commands speak the
  §3 stderr object with a closed registry: `no_runtime` (4 — detection
  found nothing, or a named `--runtime` is not detected; message
  suggests `--url`), `pull_failed` (4), `start_failed` (4 — create or
  start error, or the readiness ceiling), `runtime_error` (4 — a
  backend operation failing mid-flow: list/inspect/stop/remove),
  `adopt_refused` (5), `state_mismatch` (5 — every state/container
  disagreement, plus an unreadable/malformed/incomplete state file on
  `up`), `settings_write` (5). Exit map per §5: up 0/2/4/5, down 0/2/4.
  stdout: `up` prints **only the URL line** on success, `down` prints
  nothing; stderr: pull progress forwarded verbatim plus one plain
  text line per mutation action (e.g. the recreate notice); errors are
  the single-line JSON object as ever.
- DESIGN §9, pins: the lock is a **blocking** `flock` (no timeout —
  flock releases on process death, no stale case exists) held by both
  `up` and `down` for the whole flow; a detection candidate counts
  when its socket **dials**, an undialable `DOCKER_HOST` falls through
  to the next candidate; an explicit `--runtime docker|podman|nerdctl`
  filters detection (missing → 4 `no_runtime` naming it), `auto` is
  the default, any other value is `invalid_flag` 2; `--image` takes
  any non-empty ref, default pinned
  `docker.io/searxng/searxng:2026.11.23-a7163d091`; the state record's
  `version` is the image ref the container was created from, and the
  `com.blip.image` label carries the same ref; the stop timeout is
  5 s everywhere (recreate and `down`); the readiness poll goes
  through the egress client with the rule `{127.0.0.1}` (§11.3 applies
  — it is a blip call), dial 1 s per attempt, 200 ms interval, 30 s
  ceiling, ctx always honoured, 2xx = ready. Doctor is unchanged:
  container-vs-state checks are `up`'s decision table, doctor's
  `state.invalid` keeps v1's definition (DECISIONS 2026-11-25).
- DESIGN §3.1: `version` = image ref, one clause.
- DECISIONS entries dated 2026-11-26: the instance error-code registry
  with the output split; the `--` resolution (2026-11-24's deferred
  entry — `instance up` gets its real flagset, `--` ends flags, a
  positional after it is `invalid_flag` 2, so `instance up -- --help`
  is 2); version=image-ref + blocking flock + the dated-tag pin.
- PLAN M6 row stays as written.

Then four tasks, one runner dispatch each (`agentScope: "both"`); the
task section is the runner's whole input, the runner owns the
drafter → writer → reviewer cycle with fixture verification through
the real pipeline before anything freezes (the 0063 lesson; ids 0124+
for its jobs). Contract decisions any task needs are made before its
dispatch. The one new dependency is `github.com/gofrs/flock` (DESIGN
§12 pre-approves it; added in task 3).

**The library surface all tasks share** (so no writer invents it):

- `internal/runtime`:
  `Backend` interface — `Name() string`,
  `ListByLabel(ctx, key, value) ([]string, error)`,
  `Inspect(ctx, id) (Container, error)`, `Pull(ctx, image, progress
  io.Writer) error`, `Create(ctx, Spec) (id string, err error)`,
  `Start(ctx, id)`, `Stop(ctx, id, seconds int)`,
  `Remove(ctx, id)`; `Container{ID, Name, Image, Labels
  map[string]string, Running bool, HostPort int}`;
  `Spec{Name, Image, HostPort int, Env map[string]string, Labels
  map[string]string, BindSource, BindTarget string}` — HostPort 0
  means the daemon picks (returned via inspect after start, per §9);
  a nonzero HostPort is the nerdctl mode (Go-allocated, passed in).
  `NotFound` is a sentinel error. `Detect(ctx, name string) (Backend,
  error)` runs §9's order — DOCKER_HOST, `/var/run/docker.sock`,
  `~/.docker/run/docker.sock` (all docker), `$XDG_RUNTIME_DIR/podman/
  podman.sock` (podman), `nerdctl` in PATH — `name` empty or `auto`,
  an explicit name filters, the Engine API client is unversioned-path
  `net/http` over `net.Dial("unix", …)`. The `Fake` is exported from
  the package (DESIGN §2): seeded containers, in-memory transitions,
  both port modes, per-operation failure injection, and a call log in
  the testutil recording idiom; it never starts HTTP — the instance
  tests wire `testutil`'s healthz server to the port the Fake will
  publish (test listens on 127.0.0.1:0, hands the port to the Fake).
- `internal/instance`: `Up(ctx, UpOptions, stdout, stderr) int` and
  `Down(ctx, DownOptions, stdout, stderr) int` in the cli error/exit
  idiom — `UpOptions{Runtime, Image string, Backend runtime.Backend}`
  (nil Backend → `Detect`), `DownOptions{Runtime string, Backend
  runtime.Backend}`; paths always via the XDG helpers so tests isolate
  with env vars, container name `blip-searxng-<uid>` and label
  `com.blip.searxng=<uid>` from `os.Getuid()`.
- `internal/state`: `Save(path, Instance) error` — atomic
  (temp in the same dir + rename), 0600, the five keys.
- `internal/egress` and `internal/search` are frozen as-is; the
  readiness poll uses `egress.NewWithTimeout` + `egress.NewRequest`
  with the 127.0.0.1 rule so the UA pin is automatic.

**Task 1 — `internal/runtime`: interface, detection, Docker Engine
API (docker + podman compat), fake** (writer files:
`internal/runtime/runtime.go`, `internal/runtime/docker.go`,
`internal/runtime/fake.go` — all new; drafter files:
`internal/runtime/runtime_test.go`, `internal/runtime/docker_test.go`):

Cases (`internal/runtime/runtime_test.go`): detection chain —
DOCKER_HOST naming a live unix socket → docker; DOCKER_HOST dead →
falls through to the next candidate; no DOCKER_HOST, live
`~/.docker/run/docker.sock` (home overridden) → docker; that dead,
live `$XDG_RUNTIME_DIR/podman/podman.sock` (overridden) → podman;
that dead, `nerdctl` in an injected PATH → nerdctl; everything absent
→ `no_runtime`-shaped error suggesting `--url`; explicit `docker`
with a live docker socket → docker backend; explicit `podman` with no
socket → error naming podman; explicit `nerdctl` with nerdctl in
PATH → nerdctl; unknown name → error.

Cases (`internal/runtime/docker_test.go`, an httptest server on a
unix socket): list → `GET /containers/json?filters=<label k=v>`,
ids parsed from the array, order preserved; inspect 200 docker-shape
→ Running from State.Running, Labels, Name, HostPort from
NetworkSettings.Ports["8080/tcp"][0].HostPort; inspect 404 → the
NotFound sentinel; inspect 500 → error naming the status; create →
`POST /containers/create?name=<n>` with body carrying Image, Labels,
Env, ExposedPorts `{"8080/tcp":{}}`, HostConfig.PortBindings
`{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":""}]}` and Binds
`["<source>:<target>:ro"]`; HostPort nonzero → that literal port in
PortBindings; create 409 → error; start → `POST /containers/<id>/start`;
stop → `POST /containers/<id>/stop?t=5` (seconds recorded); remove →
`DELETE /containers/<id>`; pull → `POST /images/create?fromImage=<ref>`,
body lines forwarded to the writer verbatim, 500 → error; 404 →
NotFound.

**Task 2 — nerdctl CLI backend** (writer files:
`internal/runtime/nerdctl.go` (new), `internal/runtime/runtime.go`
(the `nerdctlBackend` stub task 1 left as the seam comes out, the real
methods live in nerdctl.go); drafter files:
`internal/runtime/nerdctl_test.go`):

- exec-based, docker-CLI-compatible argv; progress/pull stderr
  forwarded; every op failure → error carrying stderr.

Cases (fake `nerdctl` shell script on an injected PATH, recording argv,
scripted stdout/exit per invocation): pull → `nerdctl pull <ref>`,
exit 1 → error; create argv → `nerdctl create --name <n>
-p 127.0.0.1:<port>:8080 -e SEARXNG_SECRET=<v> -l <k>=<v> … -v
<source>:<target>:ro <image>` — port always nonzero (Go-allocated
`net.Listen("127.0.0.1:0")`, close, use — the test asserts the
recorded port is bindable), **no `--rm`, no restart flag**; create
exit 1 with a port/allocation-shaped stderr → one retry with a fresh
port (two creates recorded, ports differ); start/stop/rm argv;
stop carries `-t 5`; inspect → `nerdctl inspect --format {{json .}}`
decoding the docker shape (measured) — Running from State.Running,
HostPort from NetworkSettings.Ports, Labels, Name; **Image from the
`com.blip.image` label, never inspect's sha `.Image`**; inspect exit 1
with no-such-object stderr → NotFound sentinel; list → `nerdctl ps -a
--filter label=<k=v> -q` (measured flag), ids from stdout lines;
detection = `exec.LookPath`.

**Task 3 — `internal/instance`: up** (writer files:
`internal/instance/instance.go` (new), `internal/instance/settings.yml`
(new, embedded verbatim from DESIGN §10), `internal/state/state.go`
(`Save`), `go.mod`, `go.sum` — the gofrs/flock dependency lands here;
drafter files: `internal/instance/instance_test.go`,
`internal/state/state_test.go`):

- Lock path `$XDG_RUNTIME_DIR/blip/instance.lock`, fallback
  `$TMPDIR/blip-$UID/` then `/tmp/blip-$UID/`; blocking acquire.
- Settings: `go:embed` the §10 bytes verbatim; path
  `$XDG_STATE_HOME/blip/settings.yml`; read-and-compare, write only on
  byte difference (dirs created 0700), 0644, only on the cold-start
  path and only after any stop/remove — never under a running
  container; sha256 of the embedded bytes → label
  `com.blip.settings-sha256`.
- `SEARXNG_SECRET`: crypto/rand, fresh at every create, env-only,
  never in state or any file.
- Decision table per §9 step 2 with the phase-0 exit pins; readiness
  poll per the pins; on readiness failure the container is stopped and
  removed (a failed `up` leaves no container); on cold-start success
  state is saved then the URL printed — `http://127.0.0.1:<port>`.

Cases (`internal/instance/instance_test.go`): cold start end-to-end —
fake runtime + testutil healthz → URL returned == state url, state
file five keys (`version` = image ref), 0600, no temp residue;
settings file written 0644 with the embedded bytes; secret present at
create, two cold starts → different secrets; idempotent — seeded
healthy container, labels match, state agrees, healthz live → URL
returned, zero mutation calls (no stop/rm/create) and settings file
never touched; adoption — labelled container, no state → 5
`adopt_refused`, message names `blip instance down`; disagreements → 5
`state_mismatch`: recorded backend cannot inspect the recorded id; the
id resolves to an unlabelled container; state url port ≠ inspected
port; a labelled container that is not the recorded id; a malformed
state file; a state record without container_id/backend; state
present, container gone, no labelled → cold start; settings-sha256
label mismatch → stop, rm, cold (recorded order, settings written
after rm); image label mismatch with a different `--image` → recreate;
labels match but stopped → stop/rm/recreate, **no `start` call ever
recorded** (single-run); settings bytes already on disk equal → not
rewritten (mtime unchanged); differ → written; healthz 500 twice then
200 → still 0; healthz never under a short ctx → 4 `start_failed`,
container stopped and removed; pull failure → 4 `pull_failed`, nothing
created; create failure → 4; lock — a second `Up` started while a
first holds the lock (fake blocked) serialises after it and finds the
container healthy → 0; `state.Save` — atomic rename, 0600, round-trip
of all five keys (`internal/state/state_test.go`).

**Task 4 — `down` + CLI wiring** (writer files:
`internal/instance/down.go` (new), `internal/cli/instance.go` (new),
`internal/cli/cli.go` (the instance branch leaves the stub); drafter
files: `internal/cli/instance_test.go`,
`internal/cli/cli_test.go` (the stub-era cases re-frozen to the new
contract, usage text keeps a Commands section),
`internal/instance/instance_test.go` (down cases)):

- `down`: lock, stop `-t 5`, rm, state delete, and always sweep every
  labelled container; NotFound tolerated at every step; a malformed
  state file does not stop the sweep (down is the universal cleaner —
  it deletes the file regardless); already-gone everywhere → 0.

Cases (`internal/instance/instance_test.go`): seeded container +
state → stop, rm, state file gone, exit 0, nothing on stdout; a
second labelled leftover swept too (crashed-run case); inspect
NotFound at every step → 0; no state, no containers → 0; malformed
state → file deleted, label sweep still runs, 0; pull… n/a — a
backend op failing mid-sweep → 4 `runtime_error`; lock held →
serialises.

Cases (`internal/cli/instance_test.go`): `up` flag surface —
`--runtime auto|docker|podman|nerdctl` accepted, unknown value → 2;
`--image ""` → 2; positional → 2; `instance up -- --help` → 2 (the
DECISIONS `--` resolution); `instance up --help` → usage text
listing `--runtime`/`--image`, exit 0; `down` accepts `--runtime`,
not `--image`; a passed `--url` on up/down still validated (bad → 2)
and otherwise unused; bare `instance` / `instance foo` →
`unknown_command` 2, unchanged; exit-code mapping with the fake
backend injected through the options — each instance error code
renders the single-line JSON object and exits 4/5 (`no_runtime` 4,
`pull_failed` 4, `start_failed` 4, `runtime_error` 4, `adopt_refused`
5, `state_mismatch` 5, `settings_write` 5); up success → the URL line
alone on stdout, progress lines on stderr as plain text; down
success → empty stdout; up end-to-end through the cli with the fake
runtime + testutil healthz → exit 0, URL line.

Out of scope: doctor (unchanged — its state.invalid keeps v1's
definition); Windows; podman socket-activation behaviour beyond the
dialable check; installing any runtime on this machine; nothing
beyond the role file.

**Task 5 — the closing smoke's idempotence defect: short listed ids
vs the recorded full id** (writer files:
`internal/instance/instance.go` (the labelled-id comparison),
`internal/runtime/fake.go` (a short-id mode so the wire is modelled);
drafter files: `internal/instance/instance_test.go`):

The 2026-11-26 closing smoke measured it live: the second `up` on a
healthy recorded container exited 5 `state_mismatch` — nerdctl's
`ps -a --filter label=… -q` lists **short ids** (12 hex chars) while
the state record carries the full 64-char id, and the comparison in
`decide`'s labelled loop is exact. Docker's Engine API lists full ids
and the Fake modelled docker, so no unit pin could see the wire
difference. Two ids are the same container when either is a prefix of
the other (docker CLI short-id semantics); the comparison must be
prefix-equal, and a genuinely different container — short or long —
still mismatches.

Cases (`internal/instance/instance_test.go`, the Fake in short-id
mode): healthy recorded container, list answers the 12-char prefix
of the recorded id → exit 0, URL on stdout, zero mutation calls; the
list answers a short id that is not a prefix of the recorded one →
5 `state_mismatch` stands; the recorded id is itself the short form
and the list answers the full one → still the same container → 0;
every existing pin stays green with the Fake's default full-id mode
(no existing case's fixture changes).

Acceptance: the project gate, plus my re-run of the closing smoke
against the live fixture the failed run left behind (state + healthy
labelled container): `up` must exit 0 without recreating.

## Read

- DESIGN §9–§10 (as edited in phase 0), §3–§5 (output, flags, exits),
  §11 (egress invariants — the readiness poll is a blip call),
  §12 (gofrs/flock is pre-approved); PLAN M6 row; the new DECISIONS
  entries and 2026-11-24's deferred `--` entry.
- `internal/cli/cli.go` — the instance branch (the stub it replaces),
  `checkURLFlag`, `fail`/`failAs`, the globals-only flagset idiom;
  `internal/cli/search.go` — the own-flagset idiom up/down inherit.
- `internal/state/state.go` — `Instance`, `Load`, `DefaultPath`;
  `internal/config/config.go` — resolution reads state, untouched.
- `internal/egress/egress.go` — `NewWithTimeout`, `NewRequest` (the
  UA pin is automatic), the rule API for the 127.0.0.1 poll rule.
- `internal/testutil/testutil.go` — `Start`, `Respond`, the request
  recording; the M5 log's smoke facts (the sq container's measured
  bind-mount/port/secret shape, this IP's blocked engines).
- The measured facts in `## Why` — nerdctl's docker-shape inspect
  with sha `.Image`, `ps --filter label=`, `stop -t`, and the Hub's
  dated-tag shape.

## Done when

- Every case above is green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` green, tree clean.
- The M1–M5 pins stay green untouched (search.Do, read, doctor).
- A live smoke on this machine via nerdctl (mine, at the close):
  `blip instance up` → pull progress on stderr, URL line on stdout;
  `blip search <query> --url <that>` → a well-formed envelope (exit 0
  with results, or exit 3 with a zero-results envelope — this IP's
  upstream engines are blocked per the M5 smoke, and the envelope
  over the instance is the end-to-end proof); `blip doctor` offline →
  exit 0, reachable, `instance` echoing the new five-key record;
  `blip instance down` → container gone, state gone, labelled sweep
  clean; `blip instance up` again → 0 with no recreate (idempotent).
  The pre-existing non-blip container (`sq`) untouched; the poll's
  only dials are 127.0.0.1.
- Closing commit: PLAN M6 row → done, log `status: done`, scratch
  removed.

## Stop if

- The live smoke contradicts a pin — nerdctl create rejects the
  pinned argv shape (file bind, `-p` form, no `--rm`), the image
  refuses to start under the embedded §10 settings, or the dated-tag
  pull fails from this machine — stop, name the measured difference
  in `Blocked:`, re-pin before any retry; `--image latest` (already
  local) is the escape hatch but it is a pin change, never a worker
  improvisation.
- A fake-runtime case proves unsatisfiable — the runner reports it,
  the pin is corrected in place before the writer runs (the
  0063/0074 lesson: no writer cycle on an unsatisfiable pin).
- Rootless nerdctl refuses the very bind-file/port shape the M5
  smoke already ran — that is environment drift, `Blocked:` with
  the measured error, not a design change.
- A task fails a third time at the same point — `Blocked:`, no
  further replacement job.
- A worker needs a docker or podman daemon this machine does not
  have — the Engine API paths stay fake-tested and the smoke stays
  nerdctl-only; anything beyond that is out of scope, stop.
