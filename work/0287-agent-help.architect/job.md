---
agent: architect
milestone: M10
files:
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
---

# 0287 — the help surface: blip as its own documentation (M10)

## Why

blip's only direct consumers are agents, and the user observed them
misusing it: output piped through `head` instead of bounded with
`--limit`/`--max-chars`, multi-target `read` failures missed because
nobody said the envelope carries them. The patches so far live in
prose the user maintains per-machine (AGENTS.md sections) — the goal
of this milestone is to delete that dependency: blip's own help output
becomes the single source of truth for using blip, complete enough
that one line ("run `blip --help` before first use") is all an
agents.md ever needs to say again.

The current surface, measured at HEAD `8fcd7ee` (2026-12-02, every
command run):

1. `blip read --help` prints the **global** usage block
   (`readUsageText = usageText + a "Read flags" list`): no read usage
   line, no envelope semantics, no exit codes — while `search`,
   `doctor` and `instance up`/`down` have proper per-command texts.
   Bare `blip instance --help` likewise prints the global usage.
2. The rules agents actually miss — bound output with the tool's own
   flags, never `head`; `read`'s per-URL `error.code` entries with exit
   0 on partial success; the stdout-payload / stderr-hints split —
   appear **nowhere** in any of the six help texts. An agent that
   reads all of blip's own output still does not know them.
3. `blip help` → exit 2 `unknown_command`, as DESIGN §3 pins ("Version
   and help are flags, not subcommands"). That pin **holds** — no help
   subcommand is added: it would duplicate `--help` on every input,
   the same dead surface the `--runtime` deletion rejected
   (2026-11-27); discoverability is answered by the composed document
   at `--help` plus the pinned `unknown_command` hint (phase 0), not by
   a second spelling.

Owner decisions (this session, 2026-12-02): help becomes **one
composed document**, reached only through the existing `--help` flag —
top level for the whole document, each command's own flagset for its
section. Each command owns exactly one help text — its *section* — and
the sections are the only sources: the global text is assembled from
them at print time, never copied, so nothing can drift. All help texts
live in one file, `internal/cli/help.go`; no new package. The user
rewrites their AGENTS.md sections afterwards — explicitly out of this
milestone's scope.

## Do

Phase 0 — contract edits, my own commit, before task 1's dispatch:

- DESIGN §3: the command list is unchanged; the "flags, not
  subcommands" sentence stands. A **help-surface block** is added
  stating: the composition contract (section constants are the only
  sources; the complete document is header + sections, assembled at
  print time); the routing (`blip --help` → the complete document;
  `blip <command> --help` → that command's section, `instance` one
  section covering up and down); help is always text, exit 0, dials
  nothing, needs no configured URL, and wins over a bad `--url` at
  every level; no ANSI escapes; the single-source-of-truth sentence —
  the header carries the cross-cutting rules, every section carries
  every rule that applies to its command. And the CLI-level error
  registry row: the `unknown_command` message names the word and
  suggests `blip --help` (uniform for every unknown word; a help
  subcommand is rejected as duplicate surface, the `--runtime`
  precedent).
- DESIGN §3 global-flags sentence: `--version` becomes top-level-only
  — a per-command version has no command-specific content, the same
  duplicate-surface rule as the refused help subcommand; `blip
  <command> --version` is `invalid_flag` (exit 2) as ever. The
  global-flags sentence becomes `--url`, `--help` on every command.
  Subcommand `--url` stays: a uniform global flag, the
  2026-11-26/28 validated-not-used pins hold (removing it would split
  `blip --url x read …` from `blip read --url x …` — a worse surface
  than an honest unused flag).
- DECISIONS, dated 2026-12-02: the composed help surface (user
  decision, the conversation's measurements as evidence), the
  help-subcommand rejection, the `unknown_command` hint, and the
  top-level-only `--version`.
- PLAN: M10 row added (open).

Task 1 — the help surface: routing and composition. One runner task.
Drafter files: `internal/cli/cli_test.go`, `internal/cli/search_test.go`,
`internal/cli/read_test.go`, `internal/cli/doctor_test.go`,
`internal/cli/instance_test.go`. Writer files: `internal/cli/help.go`
(new — the one place every help text lives), `internal/cli/cli.go`,
`internal/cli/search.go`, `internal/cli/read.go`, `internal/cli/doctor.go`,
`internal/cli/instance.go` (the four command files lose their usage
constants entirely).

Placement pinned (owner decision 2026-12-02): all help texts live in
one file, `internal/cli/help.go` — header, the five sections, the
compose function — not one constant per command file and not a new
package; the texts are internal/cli's rendering concern (DESIGN §2) and
the file reads as the document. No new package: nothing but cli
imports the texts, so a package boundary would export strings for no
behaviour.

Contract decisions (everything a writer would otherwise invent):

- Five section constants, one per command — search, read, doctor,
  instance (one section merging the current up/down texts) — each
  beginning with its own `Usage: blip <command>` line. Task 1 moves
  the existing texts in as they stand (doctor's loses its Commands
  block; read's becomes a real section: usage line, the current flags
  and view-exclusion prose); content completion is task 2's and
  changes no case here.
- One header constant: the top-level `Usage:` line, the command
  index, and the golden-rules block — task 1 may carry a one-line
  pointer stub; task 2 pins its content.
- The complete document is header + sections in command-list order,
  assembled from the constants at print time. The old `usageText`
  constant is deleted — the header is the only top-level text; no
  text is maintained twice anywhere.
- `--version` is removed from every subcommand flagset (nine
  registrations today): `blip <command> --version` → exit 2
  `invalid_flag`; `blip --version` at top level is unchanged.
- Routing as pinned in phase 0: no new subcommand, no new flag.

Cases:

1. `blip --help` → exit 0, plain text, the complete document (the
   header, then the five sections in command-list order).
2. `blip search --help`, `blip read --help`, `blip doctor --help` →
   each command's own section; `blip instance --help`,
   `blip instance up --help`, `blip instance down --help` → the
   instance section.
3. Composition: each section's exact bytes appear within the complete
   document — no section text is maintained twice.
4. Every section begins with its own `Usage: blip <command>` line —
   the read and bare-instance regressions (today: the global usage
   block).
5. `blip --help` with nothing configured (no env, no state file) →
   exit 0.
6. `blip --url garbage --help`, `blip read --url garbage --help` →
   exit 0 (help wins before validation at every level).
7. `blip` alone → exit 2; stderr is the error object, its message
   naming `blip --help`; stdout empty; no document on any error path.
8. `blip help`, `blip frobnicate` → exit 2 `unknown_command`, the
   message naming the word and suggesting `blip --help` (uniform
   shape; today the message has no suggestion).
9. No help surface emits ANSI escapes or control bytes beyond
   newline.
10. `blip search --version`, `blip read --version`, `blip doctor
    --version`, `blip instance up --version` → exit 2
    `invalid_flag`; `blip --version` and `blip --url garbage
    --version` unchanged (exit 0, the three text lines).
11. Regression: every existing always-text and wins-over-bad-`--url`
    pin holds against the sections; `--version` top-level pins
    unchanged; no command gains a new flag.

Acceptance: the project gate; a sweep over all seven spellings
(`blip --help`, four command `--help`, `instance up`/`down --help`)
green on the composition matrix and the error paths.

Task 2 — the help content: the single source of truth. One runner
task. Drafter files: the five `internal/cli/*_test.go` files; writer
files: `internal/cli/help.go` (every text lives there; no other file
changes unless a routing case demands it).

One surface pin folds in first (runner 0288's flagged decision,
mine to make): `blip instance --help up` prints the instance
section — the interim complete-document shape is corrected in place;
the routing rule is uniform, no exceptions: `--help` anywhere within
a command's parse prints that command's section, at top level the
complete document.

The wording is the writer's; each pinned fact is a case. Header:

- What blip is: agent-facing search (a SearXNG instance, configured
  or `blip instance up`) and web-page reads to markdown; one
  short-lived process per call; stdout carries JSON payloads.
- The bounding rule: bound output with the tool's own flags —
  `search --limit`/`--urls`, `read --max-chars` — never pipe through
  `head`/`wc`: one envelope is the whole output, and a pipeline
  reports the last stage's exit code, not blip's.
- The stream rule: stdout carries only payloads; stderr carries
  warnings as text lines and errors as single-line
  `{"error":{"code":"…","message":"…"}}`.
- The exit-code table, one line per code 0/2/3/4/5/7 (§5's
  semantics).
- Configuration: `--url` > `$BLIP_SEARXNG_URL` (alias `SEARXNG_URL`) >
  `instance.json`; nothing configured → exit 4, the hint naming both
  fixes.
- The pointer: per-command details at `blip <command> --help`.

search section: usage forms including `--query -`; flags (`-n,
--limit` default 10, client-side; `--time-range day|week|month|year`;
`--urls`); query syntax (`!gh`, `!images`, `:fr !wp`; a matched bang
stripped from the echoed query; an unconsumed `!`/`:` token → stderr
warning and `unknown_bangs`; `!!` refused, exit 2 `external_bang`);
the bounding line; exit codes 0/2/3/4/5, each named.

read section (fresh — today's text carries none of this): usage —
URLs positional, repeatable, `-` reads the URL list from stdin;
output one JSON array, one object per URL in order; flags
(`--max-chars` default 20000, the whole-payload budget, 0 → default;
`--outline`/`--section`/`--for`/`--links` mutually exclusive,
composing with the cap; `--allow-private`); multi-URL semantics — a
failed URL is an entry `{"url", "error":{code,message}}`, exit 0 if
at least one URL produced content, 7 if none, a single URL keeps its
own 3/4/5; check `error.code` per entry; the bounding line;
redirects followed only within the named site's registrable domain,
≤ 5 hops, no silent destination change; exit codes 0/2/3/4/5/7, each
named.

doctor section: the existing text, folded; the findings-are-the-
payload line (stdout JSON on failing diagnoses too); exit codes
0/4/5.

instance section: the merged up/down text; `up` prints only the URL
line to stdout (`SEARXNG_URL=$(blip instance up)` works), progress
and warnings on stderr; `down` is best-effort and prints nothing on
stdout; `--image`; exit codes.

One place per fact inside the document, the composition rule at text
level: global flags appear once, in the header — `--url` and
`--help` on every command, `--version` top-level only; sections list
only their own flags, and no section carries another command's
content (doctor's Commands-block removal generalized).

Cases: one per fact — run the spelling, assert the fact's markers
(flag names, code numbers, the stdin form, the error-object shape,
`$BLIP_SEARXNG_URL`); every exit-code number appears where its
command's section or the table says; the header names the `head`
trap, and each of search/read names its own bounding flag; no help
text answers a usage question by pointing at a document outside
blip.

Acceptance: the project gate; the fact sweep green across the five
sections and the header.

## Read

- DESIGN §3 (as edited in phase 0), §5 exit table, §6–§10 — the
  command sections are the facts the help texts must carry; the new
  DECISIONS entries; the PLAN M10 row.
- `internal/cli/cli.go` (dispatch, `usageText`, the bare-`blip` usage
  error path, the `unknown_command` fail), `search.go`
  (`searchUsage`), `read.go` (`readUsageText` — the broken
  global+flags text), `doctor.go` (`doctorUsage` and its Commands
  block), `instance.go` (`instanceUpUsage`/`instanceDownUsage`), and
  the five test files' existing `--help` cases.
- The `## Why` measurements are reproducible at HEAD `8fcd7ee`.

## Done when

- Both tasks' cases green; the project gate green at every task
  close and at the milestone close.
- My closing run: the seven-spelling composition sweep, the
  nothing-configured and bad-`--url` cases, the error paths (`blip`
  alone, `blip help` and an unknown word carrying the `--help`
  suggestion, `blip read --version` → exit 2), `blip --version`; then
  the composed document read end to end — every fact an agent needs
  for search, read, doctor and instance present in blip's own
  output, nothing left that only an AGENTS.md section teaches.
- Closing commit: PLAN M10 row done, the log `status: done`.

## Stop if

- A frozen existing test pins a help byte sequence the composed
  design cannot satisfy without weakening a pin (e.g. a case
  asserting read's old global-usage fallback) — the runner reports
  it; the pin is corrected in place before any writer cycle, never
  relaxed silently.
- A writer wants to edit files outside `internal/cli` or to touch the
  user's AGENTS.md sections — refused: the AGENTS.md rewrite is the
  user's own edit, after this milestone; nothing in blip's tree
  carries it.
- The composition contract in phase 0 proves wrong on a case (a
  byte-embedding case that cannot hold) — `Blocked:` with the case;
  the surface is the owner's decision this milestone executes.
