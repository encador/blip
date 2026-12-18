---
agent: writer
mode: tests
files:
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/cli/read_test.go
---

## Why

Freeze M28 at the existing public `cli.Run` boundary before any source edit. The current baseline `task check` passes. Compact root and all skill work are missing; same-output help routing and command-level detail already work. Terminal color will be pinned by bounded independent PTY acceptance against the executable, not a Go PTY dependency.

## Do

Use table-driven cases in the allowlisted existing tests only; separate baseline-green assertions from expected reds where useful. Use invalid selected pool and HOME empty for offline help; do not use helpers that clear that proxy environment after setting it. No live requests and no real home. Use these cases:

- Bare, `--help`, and unknown command with `--help` match as plain/stdout only/exit 0 (equality green). Compact index (red): a single usage block, only the three menu labels `search`, `read`, `skill`, `--help` and `--version` as the only listed global flags, pointers to `blip <command> --help` and `blip skill show`, no command sections/guide. Keep the previous help-over-version and unknown-with-help behavior. Drop only obsolete composed-root requirements, keeping the command-local usage, exit, proxy flag and precedence, target, bounding, quoting, nonretired and other detail checks green. The old read `head` workflow requirement moves to the guide/wrapper: pin the actual per-URL content bound and not JSON size instead, already green.
- With empty HOME and invalid selected pool, check `skill` and `skill --help` identical menus (show/install/remove); every leaf `--help` stays offline and prints the leaf reference without executing; install/remove help warns other paths may succeed and retry is safe. Bare `skill show` is plain Markdown without frontmatter and includes search then choose then bounded read, `site:` and literal-double-quote rules, `--outline` then `--section`, use `--links` separately, `--max-chars` per-URL content not JSON size, `truncated`, checking `final_url`, stdout/stderr, preserving status without reducer and checking each URL's error even at exit 0, pointers to `blip search --help` and `blip read --help`. Pin facts, not arbitrary prose. Red: skill is not dispatched. Unknown subcommand is exit 2 JSON `unknown_command`; extra positional/unknown flag or malformed help value is exit 2 JSON `invalid_flag` with no effects; include invalid args alongside help. The unknown case can assert its `blip skill --help` hint to exercise the skill dispatch. Missing HOME for install/remove is `skill_io`.
- With a disposable home and controlled PATH, install twice without Claude (both exact file paths shared-then-Claude; installed then unchanged, unchanged is not rewritten; skipped with exact reason, only skip has reason). Separately make `.claude` a regular file without Claude on PATH and ensure skip doesn't inspect it. Put an executable sentinel `claude` on PATH (never invoked) to install then repeat: shared unchanged, Claude installed then unchanged with byte-identical wrapper. Check first agent-skills frontmatter delimiters, `name: blip`, triggering description for identifying web/search/read use, and full required pointer (line wrapping allowed): `Run \`blip skill show\` and read its output in full before using Blip for a task. Do not pipe it into \`head\`, \`tail\`, or any other filter or reducer. If your tool truncates the output, capture it and read the complete output before continuing.` Remove twice after taking Claude off PATH: removed then absent at both paths; exact path/status order and no reason; unrelated entries beside and inside the skill dirs and the dirs survive. New lifecycle red at first missing skill operation.
- Table both operations across foreign/edited or partial regular wrapper, symlink at the wrapper, symlink at the `blip` skill dir, nonregular wrapper (directory is enough), and regular file at parent. Each fixture sets shared as failing and selects Claude, which must still be installed or removed; error stdout empty, exit 2 JSON stderr `skill_conflict` or `skill_io`; message has full failing path and full other path plus actual status. Keep failing entry/targets/other files unchanged. Add shared conflict without Claude to verify path + skipped + reason even on failure, and a mixed conflict and IO case to pin IO precedence. Each new case is red at first missing skill operation. Filesystem fixtures are native TempDir with symlinks on Linux; no special device, user config, or tool dependency.

## Read

- `internal/cli/cli_test.go`, `internal/cli/search_test.go` and `internal/cli/read_test.go` — existing CLI helpers and help cases; search within large files.
- `internal/cli/cli.go`, `internal/cli/help.go` — baseline dispatch/rendering, read only.
- `AGENTS.md` — boundary-test idioms and project gate.

## Done when

- The frozen tests are formatted and compile, expected new tests fail for the stated missing behavior, and command-local/preexisting tests that should be green pass. Measure via `task check` and a targeted run separating intended reds from greens. Record exact red methods/cases and green controls and fixture evidence.
- No source changes and no PTY harness in the Go tests.

## Stop if

- A fixture cannot produce its required state within scope or an approved test expectation would require a source change to compile. Do not edit source.
