---
agent: architect
milestone: M19
files:
  - Taskfile.yml
  - .gitignore
  - AGENTS.md
  - cmd/managed-smoke/main_linux.go
  - cmd/managed-smoke/main_linux_test.go
  - scripts/check
---

## Why

M19 replaces the M18 developer tooling with a small go-task file and uses this
Blip-dedicated dev VM's normal nerdctl setup for opt-in live verification. The
user permits stopping an existing managed Blip instance on this VM. No Blip
CLI, managed lifecycle, image policy, Go dependency, or toolchain changes.
M18 remains a historical record of the old setup and what it verified.

## Do

On explicit execution of job 0392, open M19 in `PLAN.md` and dispatch one task.
The task owns `Taskfile.yml`, `.gitignore`, `AGENTS.md`, deletion of `scripts/check`
and all of `cmd/managed-smoke/` (both tracked files), and disposable fixtures in
job scratch. Keep existing Blip tests and historical `work/` records unchanged.

### Task 1 — Replace M18 tooling with the Taskfile and direct live checks

Use a root Task v3 `Taskfile.yml` with only three public workflows, each listed
by `task --list`:

| Task | Outcome |
| --- | --- |
| `task build` | Compile the CLI to `./bin/blip` with `go build -o bin/blip .`; ignore the entire root `/bin/` directory in Git. The build works when `bin/` does not exist. |
| `task test` | Run `go test ./... -count=1`. |
| `task check` | In order, run `go build ./...`, `go vet ./...`, `gofmt -l .`, and the same uncached tests. Stop at failure. Treat any vet or formatter output on either stream as failure even at exit 0; keep diagnostics visible and never rewrite files. |

Reuse the existing gate semantics directly in the Taskfile, not via a new
script or helper. No formatting, release, install, instance start/stop, or
live smoke tasks. The three tasks do not start nerdctl or require a daemon.
Replace the obsolete instructions in `AGENTS.md` with Task v3 usage and the
rules for approved live runs directly through `./bin/blip instance up` and
`./bin/blip instance down` after `task build`. Keep the literal project gate and
the vulnerability-scan guidance. Warn that a live run uses normal Blip state
and nerdctl configuration and may take down the existing managed instance. No
shim, fresh namespace, separate data/state root, CNI setup, or rootful fallback.
Scenario assertions, authorization, and time limits remain job-specific.

**Taskfile cases** (controlled Go tools on `PATH` in disposable scratch; run
through real Task v3):

| Fixture and action | Expected |
| --- | --- |
| Succeed silently; run `task check`. | Exit 0; exact four commands run once in order with the arguments above. |
| Fail each stage in turn; run `task check`. | Nonzero; no later stage runs; emitted diagnostics remain visible. Include silent nonzero vet and formatter runs. |
| Exit-zero vet or formatter emits output; run `task check`. | Nonzero; output is visible; no later stage runs. Cover both stdout and stderr and include newline-only output. |
| With no `bin/` directory in a clean verification tree, run `task --list`, `task build`, `./bin/blip --version`, `task test`, and `task check` with the real Go tools. | Only the three named workflows are listed; `./bin/blip` is created and runnable; Git ignores the entire root `bin/` directory; uncached tests and the non-mutating check pass. |

**Direct live acceptance** (once on the runner's delivered candidate and once
at milestone close). Build the candidate with `task build` and use `./bin/blip`,
the current user's normal rootless nerdctl/containerd setup and normal
Blip state on this dedicated VM. Do not reset or prune nerdctl resources.
Authorize the default image `docker.io/searxng/searxng:latest` from Docker Hub
(including its auth and layer endpoints) and loopback readiness/config checks,
not public engine queries. Run serially. Bound each direct CLI `up` to 180 s,
each `down` to 30 s, and each HTTP or read-only nerdctl assertion to 15 s, using
`timeout --foreground` for CLI/runtime commands and an equivalent request
bound for HTTP. Use scratch only for evidence and transient verification.

1. Run `./bin/blip instance down`, then `./bin/blip instance up` without `--image`. Require
   success, a single canonical `http://127.0.0.1:<port>` URL on stdout, one
   running current-user Blip-labelled container, and a direct `/healthz` 2xx
   without a proxy or redirect. Confirm the seven enabled engines from `/config`
   over loopback (M15); do not run a public search.
2. Repeat `./bin/blip instance up`. Require success with the same URL and container
   ID. Existing Go tests remain the authority for the no-pull reuse and pull
   failure behavior; do not replace the removed live shim with a new one.
3. Run `./bin/blip instance down` as teardown, attempting it even if a preceding
   command or assertion fails. Require success, no current-user Blip-labelled
   container in `nerdctl ps -a`, and no active `instance.json` in the normal
   Blip state directory. Do not expect settings, images or caches to be purged.
   Any setup, scenario, or teardown failure fails acceptance; report leftovers
   and preserve evidence rather than broadening cleanup.

## Read

- `AGENTS.md`, `scripts/check`, and `cmd/managed-smoke/` for what is being replaced.
- `internal/cli/cli.go`, `internal/cli/instance.go`, `internal/instance/{instance,down}.go`,
  `internal/runtime/nerdctl.go`, and `internal/state/state.go` for direct lifecycle,
  labels, and state scope; `DESIGN.md` §§9–10 for the unchanged runtime contract.
- `PLAN.md` M15 and M18, and `work/0385-managed-smoke-cleanup.architect/log.md`
  for prior readiness, engine-config and cleanup evidence.

## Done when

At the task boundary and milestone close run the literal project gate
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` with
no vet or format output. Run the Taskfile cases and direct live acceptance in
addition. The runner preserves reproducible verification commands in architect
job scratch for the closing run; no new fixtures or harness are shipped.
Verify the helper and wrapper are absent from the current tree and active
instructions, and no product Go source or tests changed. At close mark M19
done, remove job scratch and created verification artifacts, and leave
integration clean.

## Stop if

No dispatch or live mutation before the user explicitly executes 0392. On
execution, block if Task v3 or the normal rootless nerdctl prerequisites are
unavailable, or if the scenario requires services or modifications outside its
approved scope. Do not fall back to isolated or rootful setup; do not silently
skip failed verification.
