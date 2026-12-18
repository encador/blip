---
agent: architect
milestone: M28
files:
  - internal/cli/cli.go
  - internal/cli/help.go
  - internal/cli/skill.go
  - internal/cli/terminal_linux.go
  - internal/cli/terminal_other.go
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/cli/read_test.go
---

## Why

Let an agent discover Blip through a portable skill and learn the workflow
from the binary it actually runs. Use Rex's split: a compact root index,
useful command references, and a separate agent guide. Give interactive help
the same blue/cyan command labels without escape codes in captured output.
Rex 1.0.1 was measured on a pseudo-terminal: command labels use SGR 36;
redirected help and `NO_COLOR=1` omit color. Current Blip composes the two
command sections into root help; that contract is intentionally replaced,
not the underlying search or read behavior.

## Do

One milestone, one task. On explicit execution, reconcile this draft with
HEAD, open M28 in `PLAN.md`, freeze the command, stream, and exit-code rules
in `DESIGN.md` (§§2–3 and 5 as applicable), and append the rationale to
`DECISIONS.md` before runner dispatch. This draft does not change the shipped
contract. The existing external `web` skill is entirely out of scope.

### Task 1 — Ship the agent skill and split the help surfaces

**Help and guide.** Bare `blip` and `blip --help` are the same compact root
index under the same output conditions. List `search`, `read`, and `skill`,
only the existing global flags, and pointers to command help and
`blip skill show`. Do not append command help or the guide. Keep `search`
and `read` help self-contained and useful for exact command behavior:
syntax, flags, output, exit and partial-failure semantics where applicable,
proxy and target rules, and the existing search quoting and read bounding
rules. Move shared agent workflow guidance to the guide rather than
removing it. Keep existing search/read dispatch, version, flag and error
behavior, including the unknown-command hint and the root index formerly
shown as full help on `blip unknown --help`. Do not touch either command's
requests, payloads or exit behavior.

`blip skill` and `blip skill --help` print the same overview with `show`,
`install`, and `remove`. Each leaf supports `--help` without doing the
operation. No other new flags or positional arguments. Unknown skill
subcommands and malformed flags/arguments fail with exit 2 and the normal
JSON `unknown_command` or `invalid_flag` error, respectively. Help and
guide invocations return 0, use stdout text with empty stderr, and do not
need `HOME`, a detected harness, proxy settings, or the network.

`blip skill show` prints one complete, plain Markdown workflow guide with
no ANSI escapes or frontmatter. Teach the search → choose a result →
bounded `read` workflow using valid CLI examples. Include the `site:` and
literal-quote rules, when to use `--outline` then `--section` or to request
`--links` separately, `--max-chars` as a per-URL content budget rather than
a JSON-size limit, `truncated`, and checking `final_url`. Explain stdout vs
stderr, preserving the process exit status, and checking each error entry
in a multi-URL result even on exit 0. Refer to command help for exact flag
and proxy reference details; don't copy the reference into the guide.
Include no instructions requiring an optional shell filter.

**Wrapper and ownership.** `blip skill install` manages one portable
`blip/SKILL.md`: valid Agent Skills frontmatter with `name: blip` and a
description that triggers on web search and reading named web resources,
then a short pointer containing this instruction:

> Run `blip skill show` and read its output in full before using Blip for a
> task. Do not pipe it into `head`, `tail`, or any other filter or reducer.
> If your tool truncates the output, capture it and read the complete
> output before continuing.

Always target `~/.agents/skills/blip/SKILL.md`; also target
`~/.claude/skills/blip/SKILL.md` if an executable named `claude` is on `PATH`.
Detection must not run Claude. `~` is the invoking user's home (on Linux,
resolved from `HOME`); do not search other homes, project directories,
custom harness config paths, or settings files. Create missing parent
directories only as needed for install. Write the same wrapper bytes at
both destinations. An identical regular wrapper is already installed;
do not rewrite it. A different file, nonregular entry, or symlink at
`SKILL.md`, or a symlink at the `blip` skill directory itself, is a conflict;
never overwrite it or follow that symlink to install or remove a file.
No force option, marker-only ownership, separate install database, locks,
or crash recovery. A partial file left by an interrupted install is a
conflict, not a wrapper eligible for automatic removal.

`blip skill remove` checks both destinations irrespective of `PATH`. It
removes only an exact matching regular wrapper. A missing file is already
absent. A foreign, edited, symlinked, or nonregular entry is a conflict
and remains untouched. Leave directories and all other files alone. Both
operations check each selected destination independently even when the
other conflicts; there is no rollback. On success, stdout is one JSON
object with a `paths` array in shared-then-Claude order. Both operations
report both resolved wrapper file paths (not just their parent directories)
with a `path` and `status` per entry. Install reports `installed` or
`unchanged` for each selected path. When no `claude` executable is found on
`PATH`, do not inspect or create the Claude destination; report its path
with `status: "skipped"` and `reason: "claude not found on PATH"`. Include
`reason` only for a skip. Remove reports `removed` or `absent` for each path
and never skips based on executable detection.

On failure, stdout is empty, exit is 2, and stderr is one normal JSON
error: `skill_conflict` for a conflict, `skill_io` for home or filesystem
errors (use `skill_io` if both occurred). Once paths are resolved, the
message names the failing destinations and reports each other destination's
outcome by path, including any skip and its reason or any change already
made. Help explains that other destinations may have succeeded and that a
retry is safe. No hooks, settings changes,
install on upgrade, auto-detection other than the Claude executable,
project mode, or status command.

**Color.** In the root and skill command indexes only, on a terminal stdout
wrap just the listed command names with ANSI cyan (SGR 36) and reset
(SGR 0). Leave all other text plain. A pipe, regular file or other
non-terminal, or nonempty `NO_COLOR`, gets exactly the plain rendering;
no new flag or dependency. Use real terminal detection on the tested Linux
platform. Keep unsupported platforms plain rather than expanding platform
scope. Never color the Markdown guide, version, successful JSON, or JSON
errors, including when written to a terminal.

| Fixture and action | Expected outcome |
|---|---|
| Capture bare Blip, top-level `--help`, unknown command with `--help`, and the search/read help sections with an invalid proxy configuration and no available home. | The first three outputs match for the same mode; the root lists its three commands and pointers, with neither full command section nor guide present. Search/read help retains useful details and existing contract checks. All are exit 0 with empty stderr and no effects. |
| With no home and a missing selected pool, capture bare `skill`, `skill --help`, leaf help, and `skill show`. Try `skill bogus`, a leaf with an extra argument, and a leaf with an unknown flag. | The two menus match; all help is clean and offline. The guide is complete, plain Markdown covering the named workflows and safety rules. Invalid invocations return the specified JSON error with no effects. |
| Disposable home and a `PATH` without Claude; install twice. Repeat in a separate home with a nondirectory at `~/.claude`. Then put a fake executable `claude` on `PATH` and install twice in the initial home. | Every success names both exact wrapper paths in order. Without Claude, shared reports `installed` then `unchanged` without rewriting, and Claude reports `skipped` with the specified reason; a nondirectory at `~/.claude` does not affect the skip and is untouched. With Claude, shared stays unchanged and Claude reports `installed` with the identical wrapper, then `unchanged`. Fake executable is not run. Read back the wrapper to verify the trigger and exact full-output/no-filter instruction. |
| Remove with the fake Claude off `PATH`; remove again. Include unrelated files beside and within wrapper directories. | First removal reports `removed` at each exact path, second reports `absent` at both. Neither reports a skip. Unrelated files and directories survive byte-for-byte. |
| Put foreign or edited content at a destination; separately try a symlink at the wrapper file, a symlink at the `blip` directory, a nonregular entry, and a parent that is a regular file. Exercise install and remove, including one install with a shared conflict and Claude off `PATH`. | Conflict/IO JSON names the affected path and reports the actual outcome for the other path, including any skip reason. Foreign bytes, symlink targets and unrelated files survive, and the other selected destination is still processed. |
| Run the two menus as redirected output and via a Linux pseudo-terminal with `NO_COLOR` unset and then nonempty. Also run `skill show` and one JSON success and one JSON error via the pseudo-terminal. | Only interactive menus enable cyan, only on the listed names. Stripping just those escapes (and normalizing PTY line endings) matches redirected help. The guide and both JSON streams stay uncolored. |

**Edit scope.** Source: `internal/cli/{cli,help,skill,terminal_linux,terminal_other}.go`
(new files only as needed). Tests: `internal/cli/{cli,search,read}_test.go`.
Follow the existing table-driven CLI boundary tests. Replace assertions of
verbatim inclusion at root with the compact-index cases, retaining actual
search/read command-detail checks. Do not change dependencies, the build,
or network code.

**Acceptance.** `task check` plus independent evidence from the exact
built `./bin/blip` for both install paths, read-back, repeat runs, explicit
path and skip reporting (including a partial failure), conflict and symlink
preservation, removal after Claude leaves `PATH`, and the
redirected/PTY/`NO_COLOR` comparisons including plain guide and JSON. The
architect repeats this bounded smoke on integration at milestone close.
Use a disposable home, a controlled `PATH` with a fake Claude that records
any invocation, no real user skill files, and no network services or live
probes. Python 3's standard `pty` can supply the terminal; capture output
and exit status before inspecting it. Bound each CLI invocation with
`timeout --foreground 5s` (also when launched in the PTY), the full smoke
with `timeout --foreground 90s`, and preserve evidence of failures.

## Read

- `AGENTS.md`, `DESIGN.md` §§2–5.
- `main.go`, `internal/cli/{cli,help,cli_test}.go` for stdout/dispatch and
  current help assembly; `internal/cli/{search,read,search_test,read_test}.go`
  for command-specific help and its current behavioral checks.

## Done when

Task 1 is audited and integrated, `task check` and the bounded CLI acceptance
pass on integration, and the M28 closing commit records delivery.

## Stop if

The task cannot meet the approved behavior, independent CLI acceptance, or
project gate within scope. Record the blocker; do not use live traffic,
real agent settings, or real user skill files to make the checks pass.
