---
agent: writer
files:
  - internal/runtime/nerdctl.go
  - internal/runtime/runtime.go
---

## Why

Architect job 0123 task 2: implement the nerdctl CLI backend that the
frozen tests in `internal/runtime/nerdctl_test.go` (commit 945d5e3)
pin. nerdctl is docker-CLI compatible; every argv fact below was
measured against real nerdctl 2.4.2 on this machine (read-only
inspections of the pre-existing `sq` container — never mutate it,
never create containers). This is the backend the M6 closing live
smoke rides, so the argv must be exactly docker-CLI shape.

## Do

Implement the exec-based CLI backend:

- **`internal/runtime/nerdctl.go`** (new): the real method bodies on
  `nerdctlBackend`. Every operation runs `nerdctl <args>` via
  `exec.CommandContext`; stderr of a failing command is carried in the
  returned error; pull's progress goes to the passed writer verbatim.
  - `Pull`: `nerdctl pull <image>`; stdout+stderr → progress writer.
  - `Create`: port allocation **in Go** — `net.Listen("tcp",
    "127.0.0.1:0")`, close, use the port (rootless auto-allocation is
    not implemented upstream, so blip picks the port; the retry needs
    it). If `Spec.HostPort` is nonzero, honour it as the passed-in
    port; if zero, allocate. Argv: `create --name <name> -p
    127.0.0.1:<port>:8080 -e <k>=<v> per env pair -l <k>=<v> per label
    -v <BindSource>:<BindTarget>:ro <image>` — **no `--rm`, no
    restart flag** (single-run containers). Returned id = first line
    of stdout, trimmed. On create failure whose stderr looks
    port/allocation-shaped (e.g. "address already in use"): exactly
    one retry with a fresh allocated port; second failure → error
    carrying that stderr.
  - `Start`: `start <id>`; `Stop`: `stop -t <seconds> <id>`;
    `Remove`: `rm <id>`.
  - `Inspect`: `inspect --format {{json .}} <id>`; decode the
    docker-shape JSON (measured): Running from `State.Running`,
    HostPort from `NetworkSettings.Ports["8080/tcp"][0].HostPort`,
    Labels from `Config.Labels`, Name (nerdctl's has no leading slash —
    strip a leading `/` for docker-shape robustness), ID from `Id` —
    and **Image = Labels["com.blip.image"]**, never the sha `.Image`.
    Exit 1 with a no-such-object-shaped stderr ("no such object") →
    error wrapping the `NotFound` sentinel.
  - `ListByLabel`: `ps -a --filter label=<k=v> -q`; ids = stdout
    lines, order preserved, empty → empty slice.
- **`internal/runtime/runtime.go`**: remove the `nerdctlBackend`
  stub's method bodies and `errNerdctlUnwired` — the struct decl
  moves to (or its methods live in) nerdctl.go; keep `Detect`'s
  `&nerdctlBackend{}` construction working. Detection stays as-is
  (exec.LookPath, already implemented and pinned).

Only the two named files change. No test edits, no other packages.
The frozen suite `internal/runtime/nerdctl_test.go` must go green
unmodified; the full gate must pass:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.

## Read

- `internal/runtime/nerdctl_test.go` — the frozen pins, the contract.
- `internal/runtime/runtime.go` — the interface, sentinels, the stub
  to remove, `Detect`.
- `internal/runtime/docker.go` — the Engine API client's decoding
  shapes and error idioms, for consistency.
- `work/0123-m6-instance.architect/job.md` — task 2 section and the
  measured facts in `## Why`.

## Done when

- The frozen nerdctl suite is green unmodified, the full gate passes,
  the tree is clean (only your two files plus your log changed).

## Stop if

- a frozen case cannot be satisfied without touching a file outside
  your scope or editing the tests — report it; do not edit the tests.
