---
agent: drafter
files:
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/cli/read_test.go
  - internal/cli/doctor_test.go
  - internal/cli/instance_test.go
---

## Why

Task 1 of work/0287-agent-help.architect/job.md: blip's help becomes one
composed document — a header plus five section constants in one new file
`internal/cli/help.go`, `blip --help` assembling the whole document at
print time, `<command> --help` printing its own section, `--version`
top-level only. You write the behavioural cases that freeze this surface,
in the five existing test files, table-driven, joining their idioms
(`runCLI`, `decodeErr`, `isolate`/`testCLIIsolate` helpers).

The cases are contract numbers 1–11 of the task section (below). The
pipeline does not implement the surface yet, so most new cases fail at
freeze: run each fixture through the real pipeline (`runCLI`), record the
measured current behaviour in your log, and assert the **intended**
behaviour. Every case must fail for its intended reason at freeze and
nothing else may regress.

## Do

Target state the cases assert (the contract, everything pinned):

- One new file `internal/cli/help.go` holds every help text: a header
  constant (top-level `Usage:` line, a `Commands:` index naming
  search/read/doctor/instance up/instance down, a global-flags block
  `--url`, `--help` on every command and `--version` marked
  top-level-only, and a one-line pointer stub for the cross-cutting
  rules — task 2 fills those), and five section constants — search,
  read, doctor, instance (one merged section covering up and down) —
  each beginning with its own `Usage: blip <command>` line. Sections
  move the current texts as they stand, minus the per-section
  `--version` flag lines, minus doctor's Commands block.
- `blip --help` → exit 0, plain text, the complete document: header,
  then the five sections in command-list order.
- `blip search|read|doctor --help` → that command's section;
  `blip instance --help`, `blip instance up --help`,
  `blip instance down --help` → the instance section.
- Each section's exact bytes appear within the complete document.
- `--version` removed from every subcommand flagset: `<command>
  --version` → exit 2 `invalid_flag`.
- `blip help`, `blip frobnicate` → exit 2 `unknown_command`, the
  message naming the word and suggesting `blip --help` (uniform shape
  for every unknown word).
- `blip` alone → exit 2, stderr a single-line JSON error object whose
  message names `blip --help`, stdout empty.
- No help surface emits ANSI escapes or control bytes beyond `\n`
  (and `\t` if a text uses it — measure).

Cases to write (assert intended behaviour):

1. `blip --help` → exit 0, text (not JSON), the complete document:
   header markers (`Usage:`, the `Commands:` index, `--version` marked
   top-level) and, in order, each section's `Usage: blip search`,
   `Usage: blip read`, `Usage: blip doctor`, `Usage: blip instance`
   line appearing in that order; stderr empty.
2. Per-command routing: search/read/doctor `--help` each print their
   own section (search: `--limit` and `!gh`, no `Usage: blip read`;
   read: `Read flags` and `Usage: blip read`, no `Commands:` index;
   doctor: `--probe`, no `Commands:` block); `instance`, `instance up`,
   `instance down` `--help` all print the instance section
   (`Usage: blip instance up`, `--image`, the down sentence), and none
   of them prints another command's section. All exit 0, stderr empty.
3. Composition: run `blip --help`, take each section's full exact text
   as measured from its own `--help` spelling, and assert the document
   contains those exact bytes. (In-test, you can hardcode the markers
   or re-run both spellings and compare — measure first, then choose.)
4. Every section begins with `Usage: blip <command>` — the read and
   bare-instance regressions (today read --help prints the global
   block).
5. `blip --help` with nothing configured (isolate helpers, no env, no
   state file) → exit 0.
6. `blip --url garbage --help` and `blip read --url garbage --help`
   → exit 0, the document/section printed, stderr empty.
7. `blip` alone → exit 2; stderr single-line JSON error object
   (`code` as the existing bare-blip code, message naming `blip
   --help`); stdout empty.
8. `blip help` and `blip frobnicate` → exit 2 `unknown_command`,
   message naming the word ("help" / "frobnicate") and containing
   `blip --help`; stdout empty.
9. For all seven `--help` spellings plus `blip --help`: output
   contains no `\x1b` and no control bytes beyond `\n` (measure what
   the current texts use before choosing the exact predicate).
10. `blip search --version`, `blip read --version`,
    `blip doctor --version`, `blip instance up --version`,
    `blip instance down --version` → exit 2 `invalid_flag`, stdout
    empty; `blip --version` unchanged (exit 0, the three text lines —
    existing pin, keep it green); `blip --url garbage --version`
    → exit 0.
11. Regression sweep: every existing always-text and
    wins-over-bad-`--url` pin holds against the sections, and the
    top-level `--version`/`--help` pins are untouched.

Frozen pins the composed design cannot satisfy — correct them **in
place** (the architect's stop-if orders this; never relax silently,
rewrite them to assert the new intended behaviour with a comment
naming the change):

- search_test.go `TestGlobalsAfterCommandWord`/"read --help":
  asserts `Commands` in read's help (the old global fallback) →
  assert read's own usage line instead.
- search_test.go `TestGlobalsAfterCommandWord`/"doctor --version":
  asserts exit 0 → assert exit 2 `invalid_flag`, stdout empty.
- search_test.go `TestStubCommandURLPrecedence`/"post-word bad url
  does not hide version" (`read --url=garbage --version` exit 0) →
  assert exit 2 `invalid_flag`; a parallel case keeping the
  wins-over-bad-url property for help (`read --url=garbage --help`
  → exit 0, read section) may replace it.
- search_test.go `TestStubCommandURLPrecedence`/"post-word bad url
  does not hide help" (doctor --url=garbage --help asserts
  `Commands`) → assert doctor's own section marker (`--probe`).
- search_test.go `TestUnknownWordStillHonoursGlobals`/"instance
  --help" (asserts `Commands`) → assert the instance section.
- instance_test.go `TestInstanceDownHelp`: asserts down's help
  carries no `--image` → the merged instance section carries it;
  keep the `--runtime` prohibition and the `--url` requirement, drop
  the `--image` prohibition (comment the merge).

Keep every other existing pin green unchanged, including
`TestHelpIsAlwaysTextWhenPiped` (the document still mentions every
command), `TestHelpWinsOverURLValidation` (the header's `Commands:`
index keeps it green — verify), `TestDoctorHelp`, `TestSearchHelp`,
`TestInstanceUpHelp`, `TestReadHelpStaysText`,
`TestReadHelpWinsOverExclusion` (`Read flags` stays in read's
section), `TestInstanceUnknownCommands`,
`TestGlobalFlagBeforeCommandAndBareInstance`, and the top-level
`--version` pins.

Run `go test ./internal/cli/ -count=1` after: every new or corrected
case fails for its intended reason; nothing else regresses. Report in
your log, per case: measured current behaviour, the assertion you
wrote, and the intended failure at freeze.

## Read

- work/0287-agent-help.architect/job.md — task 1, the contract
- internal/cli/cli.go, search.go, read.go, doctor.go, instance.go —
  the current texts and flagsets
- the five test files' existing help/version cases, listed above

## Done when

- the five test files carry cases 1–11 plus the corrected pins
- `go test ./internal/cli/ -count=1`: every intended case red, every
  other pin green
- your log records the measurements and the freeze run

## Stop if

- a case cannot be expressed against the measured pipeline, or a
  frozen pin you are not licensed to correct contradicts the contract
  (report which pin and which case)
