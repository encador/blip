---
agent: worker
milestone: M4 — read views (job 0063, task 3)
files:
  - internal/cli/read.go
  - internal/cli/cli.go
---

# 0085 — the read view flags at the CLI

## Why

Task 3 of M4 (architect job 0063): the four view flags on the `read`
command. The frozen cases in `internal/cli/read_test.go` (12, eleven
failing on the stub's unknown-flag rejection) are the contract; the
library (`internal/read`) already implements every view and error
they ride on.

## Do

- Add the flags to `runRead` (`internal/cli/read.go`): `--outline`
  (bool), `--section <value>` (repeatable, `pflag.StringArray`),
  `--for <query>` (string), `--links` (bool). `--url`, `--help`,
  `--version`, `--max-chars`, `--allow-private` and the positional/
  stdin URL rules are unchanged — every existing pin stays green.
- **Mutual exclusion**: any two of the four set → exit 2
  `invalid_flag` with a message naming both flags (the `the view
  flags --x and --y cannot be combined` idiom; with three, name any
  two or the first conflicting pair — the frozen case pins the code
  and that the pairwise message carries both flag names).
- `--for ""` → exit 2 `invalid_flag` (the empty-value rule, already
  pinned).
- Build the `read.View` and call `read.ExtractView` instead of
  `read.Extract`; nothing else in the call shape changes — views ride
  M3's array-always, single-failure, multi-URL and exit-code rules:
  `no_section` and `no_match` map to exit 3 (single-URL: the stderr
  object, empty stdout) and to the per-URL error entry (multi-URL),
  exit 7 when none produced content.
- Update `read`'s usage text in `--help` to list the four flags and
  their mutual exclusion, keeping the always-text rule; the existing
  help pin pins textness, not the old flag list.
- The dispatch in `internal/cli/cli.go` needs no change (runRead is
  already wired); touch it only if the flag plumbing forces it.

## Read

- `internal/cli/read_test.go` — the 12 frozen cases (the contract)
  and the M3 pins around them (they are the boundary that stays
  green).
- `internal/cli/read.go` — `runRead`, `readNamedURLs`, `readOne`,
  `readExitCode`, `readFailure`; `internal/cli/cli.go` — dispatch,
  `fail`, `failAs`, the usage text.
- `internal/read/views.go` — `View`, `ViewKind`, `ExtractView`;
  `internal/read/model.go` — `CodeNoSection`, `CodeNoMatch`.
- `DESIGN.md` §7 — the flag table (mutual exclusion,
  `--max-chars` composition) and the view-payload block.

## Write

- `internal/cli/read.go`, `internal/cli/cli.go` only if forced, and
  the own log at `work/0085-read-views-cli.worker/log.md`. Nothing
  else: no test edits, no other files, no commits.

## Done when

- The 12 frozen cases are green, the full suite is green, and
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- A frozen case contradicts the library's contract — stop with the
  measured evidence; do not patch either side.

## Do not

- Library changes (`internal/read` is done and pinned). Behaviour
  beyond the four flags. Test edits of any kind.
