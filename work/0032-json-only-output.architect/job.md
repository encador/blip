# 0032 — JSON always: drop TTY mode detection

agent: architect
milestone: contract change (DESIGN §3), one task
files:
  - DESIGN.md
  - DECISIONS.md
  - internal/cli/cli_test.go
  - internal/cli/config_test.go
  - internal/cli/search_test.go
  - work/ (task job, review job, all logs)

## Why

Commissioned by the user in this session: blip's primary consumers are AI
agents, and agents always exec blip through a pipe — stdout is never a
character device for them, so the human/TTY rendering path is dead code
for every machine consumer. Its only user is the human owner, who can
pipe through `jq`. The user decided (2026-11-24): payloads are JSON
always; the per-command human renderers, the mode detection and the pty
test harness go. Doing this before M3 is planned avoids growing a
renderer, a stderr branch and a pty-pinned case group for every
remaining command (DESIGN §7–§10 would otherwise add them).

## Do

First the contract edit, then one task.

**DESIGN §3 edit** (carries a DECISIONS.md entry, never a rewrite of an
existing entry): stdout carries the payload as single-line JSON always
— `search`, and later `read`/`doctor`, whatever the stdout type. The
always-text exceptions stay and are unchanged: `--help`/`--version`
(text), `--urls` (one URL per line), `instance up`'s URL line. stderr:
errors are the single-line `{"error":{"code","message"}}` object
always; warnings (unknown bangs, unresponsive engines, later instance
progress) are plain text lines always. The "encoding decided by
stdout" paragraph and its TTY language go; no other section is touched
(§6's "JSON when piped, human when TTY" case lives in PLAN's M2 row as
history and stays). DECISIONS.md gains the dated entry with evidence.

Then the task, per the run protocol — rewrite the frozen tests to the
new contract, commit them, verify each surviving case fails for the
intended reason (or is a deliberate deletion), dispatch one writer,
tree/history check, run the acceptance myself, commit, review job on
the diff, triage, in-scope uncovered cases green. Scratch in
`/tmp/0032/`.

### Task 1 — remove mode detection, JSON always

Writes (worker): `internal/cli/cli.go`, `internal/cli/search.go`.
Cases (the surviving behaviour, from the new contract):

1. Piped search: single-line JSON envelope, exact five envelope keys,
   `results:[]` never null — unchanged from today's pins.
2. Char-device stdout no longer selects anything: the same JSON is
   emitted (pinned indirectly — the pty harness is deleted with the
   feature; a devnull-stdout case asserts exit 0 and the warning lines
   on stderr; the reviewer verifies `detectMode`'s removal in the diff).
3. Errors are the JSON object on stderr always: unknown command,
   invalid flag, external bang, format refused, unreachable —
   including the case that was human-text (M1's char-device test flips
   to expect JSON).
4. `--help`/`--version` remain always text (M1 pins unchanged);
   `--urls` remains one URL per line, either stdout type.
5. Warnings remain plain text lines on stderr (unknown bang, and
   unresponsive engines — which today are human-only and become
   always).
6. Zero results: exit 3, envelope still emitted (JSON), `--urls`
   prints nothing — unchanged.

Deleted with the feature: `TestSearchHumanRendering`,
`TestSearchHumanOneResultAndZeroResults`, the char-device `--urls`
subtest, the human subtest of `TestSearchExternalBang`, the pty
harness, and `TestHumanModeForCharDevice` (replaced by its JSON
counterpart). Surviving cases must not change their piped expectations
by a single byte — the contract for pipes is untouched.

## Do not

- Do not touch `internal/search/` (the client is mode-agnostic), the
  envelope schema, `--help`/`--version` text, the warnings-as-text
  decision, or `instance up`'s URL-line contract; do not rewrite the
  completed PLAN.md rows.

## Read

- `DESIGN.md` §3 (the paragraph being replaced), §6 (unchanged)
- `internal/cli/cli.go` (`detectMode`, `fail`/`failAs`, the dispatch),
  `internal/cli/search.go` (`writeHumanSearch`, the warnings branch)
- `internal/cli/search_test.go`, `internal/cli/cli_test.go`,
  `internal/cli/config_test.go` — the pins being kept, flipped and
  deleted
- `DECISIONS.md` — the entry pattern

## Write

- the DESIGN §3 edit and its DECISIONS.md entry (mine, before the test
  commit)
- the new test commit: flipped/deleted cases as above
- task and review jobs under `work/` (ids 0033 up), and every log

## Done when

- `go build ./...`, `go vet ./...`, `gofmt -l .` and
  `go test ./... -count=1` green with no pty harness in the tree
- `grep -r ModeCharDevice internal/` returns nothing but the egress
  tests' own, and `detectMode` is gone
- a live check on a real terminal (the /tmp pty probe at close): the
  same single-line JSON as piped
- closing commit: log `status: done`, tree clean

## Stop if

- the task fails acceptance twice from clean dispatches → re-split the
  remaining tail once; a third attempt at the same task → `Blocked:`
- a decision this job does not cover arises → `Blocked:` with one
  question and a proposed default
