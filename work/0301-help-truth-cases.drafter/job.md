---
agent: drafter
files:
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/cli/read_test.go
  - internal/cli/instance_test.go
---

## Why

Job 0299's audit found five false or missing statements in the help texts
(internal/cli/help.go). This job freezes the cases as failing/red tests before
any fix: every numbered case of 0299 task 1, plus the correction in place of
the frozen pins the new cases contradict.

## Do

Write behavioural, table-driven tests at the CLI boundary in the four named
test files, joining the existing idioms (`runHelp`, `wantSectionUsage`, etc.).
No source changes. Every case must run through the real CLI (`runHelp` /
`runCLI`). Cases from 0299 task 1:

1. `blip search --help`: the exit-5 line names the three DESIGN §6 causes —
   a 403 html-only instance (format_refused), an unusable 2xx body
   (invalid_response), the 8 MiB body cap (too_large) — in prose or codes —
   and contains neither "paywall" nor any redirect cause word
   (redirect/302/cross-site).
2. `blip search --help`: the `!!` sentence states the truth — the request
   is made, SearXNG answers with a 302 to a third-party engine, and blip
   refuses to follow it (exit 2 external_bang naming the target) — and the
   text does not contain "before the request".
3. `blip read --help`: the exit-5 line names a refused cross-site redirect,
   an unsupported media type (leading with PDFs), and a body over the
   internal cap. `blip --help`: the 5-row of the exit-code table contains
   "unsupported media type".
4. `blip instance --help` (the merged section): up's exit codes are stated
   per subcommand — up 0/4/5 with 5 named adopt/state/settings causes
   (adopt_refused, state_mismatch, settings_write), down 0/4 best-effort
   and never 5; the `--image` line is scoped to up (says down rejects it).
5. Every bang named in `blip search --help`'s query-syntax examples is in
   the embedded `keep_only` set of internal/instance/settings.yml — read the
   list from settings.yml at test time or pin it from it, your choice; either
   way the `:fr !wp` example must fail today. Suggested replacement in the
   architect's contract: `:de !so string formatting` (stackoverflow kept).
6. Frozen-fact pins contradicted by cases 1–5 are corrected in place, never
   deleted — notably the regex in internal/cli/search_test.go around line
   1423 that requires "(upstream|policy|403|paywall)" after the 5 in search's
   exit-code line, and any pin asserting "before the request",
   "state mismatch" for the merged section, or the `!wp` example. Every
   other 0288/0294 pin must stay green.

Also pin the byte-for-byte "nothing else changes" case: a test that the rest
of each help section outside the named lines is unchanged — pin the current
text of lines that are NOT the exit-code lines, the `!!` sentence, the 5-row
examples, the `--image` line, or the example line, so the writer cannot
change more than the six lines. A practical form: snapshot assertions
(golden substrings) on untouched regions of each help output, measured
before the fix and expected byte-for-byte after.

Run the suite: the new cases must fail today for their intended reason
(the current texts violate them), and everything else stays green. Commit
the tests with subject `0301 help-truth-cases: <what>` and body
`Log: work/0301-help-truth-cases.drafter/log.md`.

## Read

- work/0299-help-truths.architect/job.md — task 1, the contract
- internal/cli/help.go — current texts, the offending lines
- internal/instance/settings.yml — the keep_only set
- internal/cli/search_test.go, cli_test.go, read_test.go, instance_test.go
  — existing pins and idioms

## Done when

- every numbered case is a failing red test with the reason stated in the
  test comment, the suite otherwise green
- the corrections in place of contradicted pins are made
- tests committed on task/0300-help-truths

## Stop if

- a frozen pin proves a case cannot hold without weakening another
  0288/0294 pin — report it in the log; never silently weaken one
- a case cannot be produced through the real CLI
