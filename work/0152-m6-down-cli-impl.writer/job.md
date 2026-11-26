---
agent: writer
files:
  - internal/instance/down.go
  - internal/cli/instance.go
  - internal/cli/cli.go
---

## Why

M6 task 4 (job 0123, task 4, runner 0150): `blip instance down` and
the real `instance up|down` CLI branch. The frozen cases (drafter
0151, commit 5043861) are red only on the missing surface — your
job is that surface and nothing else. `instance.Up` (task 3, 43
green pins) already renders the §9 registry, holds the blocking
flock and runs the decision table; you add `Down` beside it and wire
the CLI branch to both.

## Do

**`internal/instance/down.go`** (new):

- `DownOptions{Runtime string, Backend runtime.Backend}` and
  `Down(ctx, DownOptions, stdout, stderr) int` in Up's exact idiom:
  validate the runtime (empty/auto/docker/podman/nerdctl, anything
  else exit 2 `invalid_flag`), acquire the blocking instance lock
  (same `acquireLock`, exit 4 `runtime_error` if it cannot), Backend
  nil → `runtime.Detect` (exit 4 `no_runtime` naming the runtime),
  state path via `state.DefaultPath` (exit 4 `runtime_error`).
- Flow, in §9's order: read the state record **ignoring every
  readability/parse error** (down is the universal cleaner); if it
  records a container id, stop it (`-t 5`) and remove it, tolerating
  `runtime.NotFound` at every step; delete the state file regardless
  of what the read found (absent is fine, any other remove failure
  is exit 4 `runtime_error` naming the path); then always sweep:
  `ListByLabel(ownerLabel, uid)`, stop and remove every id found,
  NotFound tolerated. Any non-NotFound backend failure mid-flow is
  exit 4 `runtime_error`, single-line JSON object. stdout: nothing
  ever; stderr: one plain-text line per mutation action, in Up's
  wording. Exit 0.
- Reuse what instance.go already exports internally (`ownerLabel`,
  `stopTimeout`, `acquireLock`, `failAs`, the error/exit constants);
  do not duplicate them. `go:embed`, settings, secrets and the
  decision table stay in instance.go.

**`internal/cli/instance.go`** (new): the real CLI branch, in
`internal/cli/search.go`'s own-flagset idiom.

- The injection seam, exactly as the frozen tests use it:
  `InstanceBackend runtime.Backend`, an exported package var, nil in
  production — `up`/`down` pass it through
  `UpOptions.Backend`/`DownOptions.Backend` (nil means Detect, which
  the library already handles). One doc comment naming DESIGN §2:
  no live daemons in tests.
- `runInstanceUp(ctx, args, globalURL, globalURLSet, stdout,
  stderr) int`: flagset with `--runtime` (default `auto`), `--image`
  (default empty), `--url`, `--help`, `--version`; parse error →
  `invalid_flag` 2; `--help` → up's usage text (listing `--runtime`
  and `--image`), exit 0; `--version`; last-wins `--url` plus
  `checkURLFlag` (bad → 2); `--image` passed empty → `invalid_flag`
  2; any positional remaining after the parse (pflag's `--`
  terminator included — what follows it is a positional) →
  `invalid_flag` 2; then return
  `instance.Up(ctx, UpOptions{Runtime, Image, Backend: InstanceBackend}, stdout, stderr)`.
- `runInstanceDown` symmetric: `--runtime` and `--url` only (an
  `--image` is an unknown flag → 2), then
  `instance.Down(ctx, DownOptions{Runtime, Backend: InstanceBackend}, stdout, stderr)`.
- `instance down --help` prints down's usage text listing
  `--runtime` and not `--image` (TestInstanceDownHelp pins that
  absence).

**`internal/cli/cli.go`**: the instance branch leaves the stub.
After the existing globals-only ifs and the `--url` last-wins
check, dispatch `words[0]=="up"` → `runInstanceUp`,
`"down"` → `runInstanceDown`; anything else keeps the
`unknown_command` path as is (bare `instance`, `instance foo`).
Remove `runStubCommand`, `notImplemented` and `codeNotImplemented`
— nothing calls them after this change. Keep the top-level
`usageText` with its Commands section; keep the `--help`/`--url`
precedence exactly as the re-frozen and untouched M1 cases pin
them (`instance --help up` → usage, `instance --url=garbage up` →
`invalid_flag` 2, a global before the word still reaches the
subcommand).

Run the whole-tree gate after:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
fully green — the 0151 suite and every M1–M5 pin. Do not commit;
report per Done when.

## Read

- `work/0151-m6-down-cli-tests.drafter/job.md` and `log.md` — the
  frozen cases, case by case
- `internal/cli/instance_test.go`, the down cases in
  `internal/instance/instance_test.go`, the re-frozen case in
  `internal/cli/search_test.go` — the exact assertions
- `internal/instance/instance.go` — Up's idiom, every shared symbol
- `internal/cli/search.go` — the own-flagset idiom
- `internal/cli/cli.go` — the instance stub branch
- DESIGN §9 (as folded at 9451d3b), §3–§5; DECISIONS 2026-11-26
  (the registry and the `--` resolution)

## Done when

- the whole-tree gate is fully green, your log records the run
- every 0151 case green, no M1–M5 pin touched

## Stop if

- a frozen case cannot be made green without breaking another —
  report the contradiction, do not improvise a contract change
