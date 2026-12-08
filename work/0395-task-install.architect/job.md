---
agent: architect
milestone: M20
files:
  - Taskfile.yml
  - AGENTS.md
---

## Why

`task install` is a manually run convenience for updating Blip from this
dev checkout so agents can use the current CLI. It builds first, attempts
managed-instance teardown, and installs the binary into the same directory
as a native `go install` on this VM. It warns but still installs if teardown
fails. It never starts an instance. This is not an official Blip
installation or distribution path, and does not change the product, runtime,
Go dependencies, or toolchain.

## Do

On explicit execution of job 0395, open M20 in `PLAN.md` and dispatch one task.

### Task 1 — Add the opt-in install workflow

Edit only `Taskfile.yml` and its workflow list in `AGENTS.md`. Add a described
`install` task with these steps in order:

1. Invoke `task build` to compile the candidate to `./bin/blip`. Resolve the
   effective install directory with `go env GOBIN`. The project's Go 1.27.3
   reports the native install directory even when `GOBIN` is not explicitly
   set; that is currently `/home/pi.guest/go/bin` and follows `GOPATH` when
   changed. Reject a failed or empty query before teardown; do not guess a
   destination or add cross-install rules.
2. Run `instance down` directly with the existing executable `blip` at that
   destination, if present; otherwise use `./bin/blip`. The installed version
   knows its own state and label conventions. Not having an installed CLI
   is not proof there is no managed container. Use Blip's down semantics
   rather than a separate state or container check. Do not choose a CLI
   from PATH. On teardown failure, leave diagnostics visible and print a
   warning to stderr that the old managed instance may still be running,
   then continue to the install.
3. Install that exact `./bin/blip` artifact at the selected destination as
   `blip`, creating parent directories as needed. Use the VM's `install`
   tool with an explicit file destination and executable permissions.
   After a successful copy, print `Installed blip to <full destination path>`
   to stdout, including when teardown warned. Build, destination resolution,
   and file install failures are errors and must not print an install-success
   message. Do not change PATH, build twice, add rollback, or run `instance up`.

Document this manual dev-only workflow, the destination and PATH caveat,
normal-nerdctl teardown, and best-effort warning behavior. A successful
teardown leaves the instance stopped; a warning is not proof it stopped.
Keep existing Taskfile workflows unchanged; `task build` alone does not run
teardown.

| Fixture and action | Expected |
| --- | --- |
| From the committed candidate, run `task --list`. | `install` is listed with `build`, `test`, and `check`. |
| No explicit `GOBIN`, scratch HOME with no `go/bin`, and an inert `nerdctl` fixture reporting a current-user labelled container but no Blip record. Run `task install` using Go's default `GOPATH`, then exercise an explicit scratch `GOPATH` in a separate case. Put Go's reported directory on PATH in each. | `./bin/blip` builds and runs `down` (the labelled container is stopped and removed). No start or pull. The executable in Go's reported directory matches the candidate, and `blip --version` on that PATH runs it. With a custom `GOPATH`, no binary is installed under the scratch HOME's `go/bin`. |
| Set a custom scratch `GOBIN` via Go's saved settings, then exercise an exported override in a second case. At the selected path put a recorder for the older CLI; run `task install`. | The recorder sees the candidate built before it receives exactly one `instance down`; it is replaced by the candidate at the selected path. Neither the default directory nor a shadowed Go setting is used. No restart. |
| Any successful install, including when the installed CLI's `down` fails. | stdout reports the full path to the installed binary. If teardown fails, its diagnostic and a clear warning remain visible; the task still succeeds if it installs the candidate. No restart. |
| The build fails, or the install directory query fails or is empty. | The task fails without invoking teardown, replacing the old binary, or starting an instance. No install-success message. |
| The build and `down` succeed but the destination cannot be written. | The task reports failure without an install-success message and never runs `instance up`. |

Use real Task and Go tools and existing caches for the successful builds; use
disposable fixtures for the failure paths and controlled runtime boundary.
All fixtures and arguments belong in scratch, with temporary HOME, Blip
state/lock paths and fake runtime commands, never the VM's real daemon.
Do not alter the VM's Go settings, overwrite its installed `blip`, stop or
start a real instance, or run a live smoke while verifying this job.

## Read

- `Taskfile.yml` and `AGENTS.md` for current workflows.
- `main.go` and `go.mod` for the root command and install name.
- `internal/instance/{down,instance}.go` and `internal/runtime/nerdctl.go`
  for teardown, lock and runtime boundaries; `DESIGN.md` §9 is unchanged.

## Done when

Run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
at the task boundary and milestone close, with no vet or formatter output.
Run the install cases above in addition. Confirm only the approved tooling/docs
changed, remove scratch, and close M20 on a clean integration branch. Preserve
reproducible verification commands for the closing run until it passes.

## Stop if

Do not dispatch before the user explicitly executes 0395. Block if the cases
cannot be verified without touching the real installed binary or broadening
scope.
