# 0001 — M1: skeleton & configuration

agent: architect
milestone: M1 — skeleton & configuration
files:
  - internal/cli/
  - internal/build/
  - internal/config/
  - internal/state/
  - internal/egress/
  - work/ (task jobs, review jobs, all logs)
  - PLAN.md
  - DECISIONS.md

## Why

Commissioned by the user in this session: open M1, the first milestone of
`PLAN.md`. blip today is a hello-world `main.go`; M1 lays the CLI skeleton,
configuration resolution and the egress client that every later milestone sits
on (DESIGN.md §2–§5, §11).

## Do

Run M1 to delivered or blocked: three tasks in the order below, per the run
protocol — write the task's tests from its cases, commit them frozen (+ compile-time
stubs only, no behaviour), verify each case fails for the intended reason and
none passes trivially, write the worker job, dispatch one writer, tree/history
check on return, run the acceptance myself, commit, review job on the diff,
triage, in-scope uncovered cases green. One writer at a time. Scratch in
`/tmp/0001/`.

Per-task acceptance: `go build ./...` clean and the task's frozen cases green
in `go test ./...`.

### Task 1 — cli skeleton & build info

Writes: `main.go`, `internal/cli`, `internal/build`. New dependency:
`spf13/pflag`. Cases:

- `--version` prints version, commit and date (one per line), exit 0;
  ldflags-injected, `dev` defaults when unset.
- `--help` exit 0, always text even when piped, listing the command surface:
  search, read, doctor, instance up, instance down.
- unknown command or unknown flag → exit 2, message on stderr.
- encoding selection: char device → human, everything else (pipe, file,
  socket) → JSON; unit-tested on both sides of the line via the selection
  helper.
- error rendering: single-line JSON on stderr in JSON mode, plain text in
  human mode; unit-tested on the render function.
- dispatch for the five commands exists. Commands not implemented in this
  milestone are transitional stubs: resolve what M1 already resolves, then
  stderr `not implemented in this build`, exit 2. This stub behaviour is
  transitional and is deliberately **not** pinned by tests — only the
  M1-durable behaviour in Task 2's last case is frozen.

### Task 2 — configuration precedence

Writes: `internal/config`, `internal/state` (read path only), cli wiring.
Cases:

- precedence flag > env > state > error.
- `BLIP_SEARXNG_URL` and alias `SEARXNG_URL`; when both are set,
  `BLIP_SEARXNG_URL` wins.
- `instance.json`'s `url` used when no flag/env; `$XDG_STATE_HOME` respected
  (tests use `t.Setenv`).
- a malformed or unreadable `instance.json` is ignored for resolution (falls
  through to the no-source exit); surfacing it is `doctor`'s job in M5.
- no source → exit 4, stderr carries the hint naming both fixes (set
  `BLIP_SEARXNG_URL`, or run `blip instance up`).
- CLI-level, durable: `blip search x` unconfigured, stdout piped → exit 4,
  stderr single-line JSON carrying the hint.

### Task 3 — egress client

Writes: `internal/egress`. New dependency: `golang.org/x/net` (`idna`).
Cases:

- a client scoped to a rule: `DialContext` rejects any host outside the
  call's rule, before connecting.
- an in-rule host connects and the request succeeds.
- rule and dial host are IDNA-normalised: rule `bücher.example` matches a
  punycode dial host.
- the transport ignores `HTTP(S)_PROXY` (`Proxy: nil`): a bogus proxy env
  var neither diverts nor breaks a request.
- every request sends `User-Agent: blip/<version>`.

## Do not

- Do not pin transitional stub behaviour in tests, and do not wire `read`
  to the instance URL — read is direct egress and needs no configured
  instance.

## Read

- `DESIGN.md` §2 (layout, names), §3 (command surface, encoding), §4
  (precedence), §5 (exit codes), §11 (egress invariants), §12 (dependencies)
- `PLAN.md` — the M1 row and its case sketch
- `main.go`, `go.mod`

## Write

- frozen test commits: `internal/cli/cli_test.go`,
  `internal/build/build_test.go`, `internal/config/config_test.go`,
  `internal/state/state_test.go` (read path), `internal/egress/egress_test.go`
  — plus compile-time stubs where a test needs the interface to exist
- task and review jobs under `work/` (ids 0002 up), and every log
- `PLAN.md` M1 row at close; a `DECISIONS.md` entry for any `DESIGN.md`
  change (none planned)

## Done when

- every case above is green in `go test ./...`
- `go build ./...` and `go vet ./...` clean
- CLI acceptance: `blip --version` three lines; `blip --help | cat` is text;
  `blip search x` with no URL configured exits 4 with the hint
- M1 row in `PLAN.md` is `done`, the closing commit is made, tree clean

## Stop if

- a task fails acceptance twice from clean dispatches → re-split the
  remaining tail once, same cases; a third attempt at the same task →
  `Blocked:`
- the closing run fails → `Blocked:` with the failing case classified
  `defect` or `gap`
- a decision this job does not cover arises → `Blocked:` with one question
  and a proposed default
