---
agent: drafter
files:
  - internal/runtime/nerdctl_test.go
---

## Why

Architect job 0123 task 2 replaces the `nerdctlBackend` stub in
`internal/runtime` (runtime.go) with the exec-based CLI backend
(nerdctl.go, the writer's job). These are the behavioural pins for
that backend: argv shape, docker-shape inspect decoding, the
Go-allocated port, the NotFound sentinel, the port-collision retry.
The contract's measured facts (against real nerdctl 2.4.2, read-only
inspections): `inspect --format '{{json .}}'` is docker-shape JSON
whose `.Image` is a sha (so the ref comes from the `com.blip.image`
label), `ps -a --filter label=<k=v> -q` exists, `stop -t <n>` exists,
`create` takes `-p/-e/-l/-v` docker-CLI style.

## Do

Write `internal/runtime/nerdctl_test.go` — a fake `nerdctl` shell
script on an injected PATH (temp dir prepended to PATH, or
`exec.LookPath`-visible override), recording every invocation's argv
into a log file the test reads, and scripting stdout/exit-code per
invocation from a plan the test controls. Drive the
`nerdctlBackend` via the exported `Backend` interface (construct
through `Detect(ctx, "nerdctl")` with the injected PATH — that also
pins detection = exec.LookPath — or however the surface allows;
detect how task 1's runtime_test.go reaches internals and follow its
idioms). Every case must run the real pipeline: run each fixture
through the code under test and pin only what the measured output
shows. Table-driven, package boundary idioms, matching
runtime_test.go / docker_test.go.

Cases to pin:

1. **pull** — argv is exactly `nerdctl pull <ref>`; the ref passed
   through; progress/stderr of the fake forwarded to the writer
   verbatim (assert the writer received the fake's stdout bytes);
   exit 1 → error carrying the fake's stderr text.
2. **create argv** — `nerdctl create --name <n> -p 127.0.0.1:<port>:8080
   -e SEARXNG_SECRET=<v> -l <k>=<v> (every label, each as `-l k=v`)
   -v <source>:<target>:ro <image>`; port is nonzero and the recorded
   port must be bindable (test dials `net.Listen("tcp", "127.0.0.1:<port>")`
   after closing nothing — i.e. assert the recorded port is in the
   legal range and bindable once free); **no `--rm` and no restart
   flag anywhere in argv**; the returned id is the fake's scripted
   stdout (first line / full).
3. **create port retry** — fake create exits 1 with an
   allocation-shaped stderr (e.g. "bind: address already in use");
   exactly two create invocations recorded, the two `-p` ports
   differ; a second failure → error.
4. **start/stop/rm argv** — `nerdctl start <id>`; `nerdctl stop -t 5
   <id>` (seconds arg from the method call, pin 5 and the passing of
   `seconds`); `nerdctl rm <id>`. Fake stderr forwarded into errors.
5. **inspect** — fake stdout is docker-shape JSON (model it on the
   real nerdctl output: `Id`, `Name`, `State.Running`, `Config.Labels`
   including `com.blip.image: <ref>`, `NetworkSettings.Ports` with
   `"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":"<port>"}]`, and an
   `.Image` that is a `sha256:...` string, NOT the ref) → Container
   decoded: Running from State.Running, HostPort from
   NetworkSettings.Ports, Labels, Name, ID — and **Image == the
   com.blip.image label value, never the sha `.Image`**. Inspect
   exit 1 with a no-such-object-shaped stderr (e.g. "No such object")
   → error wrapping the `NotFound` sentinel.
6. **list** — argv `nerdctl ps -a --filter label=<k=v> -q`; ids are
   the stdout lines, order preserved; empty stdout → empty slice.
7. **detection** — `Detect(ctx, "nerdctl")` with the fake on PATH →
   backend whose Name() == "nerdctl"; with nerdctl absent from PATH →
   the `ErrNoRuntime`-shaped error naming nerdctl.

Freeze: run `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`. The new nerdctl cases must each fail for their
intended reason (the stub returns "not implemented yet" errors — the
assertions must fail against that, not panic/skip); every pre-existing
package stays green. Commit on the current branch (task/0129-m6-nerdctl),
subject `0129 m6-nerdctl: <what>`, body `Log: work/0130-m6-nerdctl-tests.drafter/log.md`.

## Read

- `work/0123-m6-instance.architect/job.md` — task 2 section (the case
  list, verbatim) and `## Why` (the measured nerdctl facts).
- `internal/runtime/runtime.go` — the Backend interface, `Container`,
  `Spec`, `NotFound`, `ErrNoRuntime`, the `nerdctlBackend` stub.
- `internal/runtime/runtime_test.go`, `internal/runtime/docker_test.go`
  — the package's test idioms (detection injection, table-driven
  shape, error assertions).
- `internal/runtime/fake.go` — the Fake's shape, for contrast only.

## Done when

- `nerdctl_test.go` exists with all 7 case groups, every case failing
  against the stub for its intended reason, everything else green,
  tree clean, committed.

## Stop if

- a case proves unsatisfiable against the frozen Backend surface —
  report it, do not invent a workaround.
- the stub's shape makes "fail for its intended reason" impossible
  (e.g. a case that already passes vacuously) — report which and why.
