# 0034 — job 0032 task 1 retry: remove mode detection (replaces 0033)

agent: worker
files:
  - internal/cli/cli.go
  - internal/cli/search.go

## Why

Replaces worker job 0033 (named in `work/0033-json-always.worker/`):
that run ended blocked on three stale stderr pins the architect's test
commit had missed — corrected in test commit 5a416a9 (the shared
fixture's unresponsive entry now warns on piped stderr in all three).
The attempt was otherwise correct (its baseline run proved the mode
removal broke nothing and the two target cases turned green) and was
reverted to the dispatch base. This job is 0033's instructions
unchanged; implement them against the corrected cases.

## Do

Remove the output-mode machinery from the CLI; the piped byte contract
must not change by a single byte.

1. Delete `mode`, `modeHuman`, `modeJSON` and `detectMode` from
   `internal/cli/cli.go`. Nothing calls them afterwards.
2. Errors always render as the single-line
   `{"error":{"code":"…","message":"…"}}` object on stderr: fold
   `fail`/`failAs` into one path (keep both names if that is the
   smallest diff, but one behaviour) and delete the human text branch
   (`blip: <message>` is gone from the error path only — warnings keep
   their `blip: …` text lines).
3. Delete `writeHumanSearch` from `internal/cli/search.go` and the
   mode branch in the warnings: unknown bangs and unresponsive engines
   are plain text lines on stderr always (`blip: unknown bang "…"
   searched as text`, `blip: unresponsive engine <name>: <parts joined
   with ": ">`), the envelope always single-line JSON + `\n` on stdout.
   The frozen failures (`TestUnresponsiveEnginesAlwaysWarn`,
   `TestCharDeviceErrorIsJSON`, and the three corrected pins in
   `TestSearchPipedJSON`, `TestSearchURLsMode/piped`,
   `TestSearchUnknownBangsWarnOnStderr`) turn green exactly by this
   removal.
4. Every command path keeps its exit codes and messages: the stub
   commands, the unknown-command branches, the search flagset and its
   validation order are untouched. `--help`/`--version` stay always
   text; `--urls` stays one URL per line.

Run `go test ./internal/cli/ -count=1` (the five failures must turn
green, everything else stays green) and `go test ./... -count=1`;
build, vet and gofmt must stay clean.

## Do not

- Do not touch any test, `internal/search/`, `internal/config/`,
  `internal/state/`, `internal/testutil/`, or any exit code, error
  code or message text; do not touch the `--help`/`--version` output;
  do not add dependencies.

## Read

- `work/0032-json-only-output.architect/job.md` — the contract change
  and its decisions
- `DESIGN.md` §3 — the new encoding paragraph (edited, binding)
- `internal/cli/search_test.go`, `internal/cli/cli_test.go` — the
  frozen acceptance; the five failing cases and the modeless pins
- `internal/cli/cli.go` — `mode`, `detectMode`, `fail`, `failAs`, the
  dispatch
- `internal/cli/search.go` — `writeHumanSearch`, the warnings branch

## Write

- `internal/cli/cli.go`, `internal/cli/search.go`
- your log at `work/0034-json-always-retry.worker/log.md`

## Done when

- all frozen cases pass in `go test ./... -count=1`, the five former
  failures included
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean
- `grep -n "detectMode\|modeHuman" internal/cli/*.go` returns nothing

## Stop if

- a frozen case seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- the removal would change any piped output byte beyond the warning
  lines the corrected pins name → stop and report which
- the same failure survives two fixes → stop, report the commands you ran
