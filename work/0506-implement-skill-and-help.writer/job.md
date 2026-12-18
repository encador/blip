---
agent: writer
mode: source
files:
  - internal/cli/cli.go
  - internal/cli/help.go
  - internal/cli/skill.go
  - internal/cli/terminal_linux.go
  - internal/cli/terminal_other.go
---

## Why

Implement M28's first-party agent skill and compact menu/help split. Frozen gate is red only for the compact root and unimplemented skill; existing search/read tests pass. Do not touch their requests, payloads, or exits. Scope is the five source paths above; no test edits, dependency, build, network, settings/config or actual user files.

## Do

- In `Run` and `runUnknownCommand`, render the same compact root menu on bare, --help, and unknown command with --help. Render usage, search/read/skill only, existing --help/--version globals, and `blip <command> --help`, `blip skill show` pointers. Preserve root global/version/error semantics including unknown-command hint. Add `skill` dispatch. Keep search/read help references self-contained: syntax, flags, output, exit/partial, proxy/target, exact existing search quote guidance and read's per-URL bound (not a JSON size limit). Move general preserve-status/no-filter workflow advice to the guide. Preserve clear stream reference (payload stdout / error stderr) where useful.
- `skill` and `skill --help` same menu with show/install/remove. Each leaf supports --help text without doing the operation. Use common flag idioms with only --help (standard Bool semantics); unknown subcommand is exit 2 JSON unknown_command with skill-help hint, malformed flags/arguments exit 2 JSON invalid_flag, including malformed/extras alongside help. Parent flags stop at subcommand; parent help with additional positional content is invalid_flag. Do not introduce other flags or positional arguments. Help and guide never consult HOME, harness, proxy, or network. All text help/guide/menus exit 0 with stdout and empty stderr.
- `skill show` emits one plain Markdown guide, no frontmatter or ANSI. Teach by valid examples search (site: not allowed; shell quoting fine but literal double quotes rejected), choosing a result, bounded `blip read`; `--outline` then `--section`, `--links` separately, `--max-chars` per-URL content not JSON size, `truncated`, inspecting `final_url`, stdout payload / stderr JSON errors, preserve process exit status without downstream reducer, check each multi-URL result's error even at exit 0. Refer to search/read help for flags and exact proxy rules, don't duplicate references. Do not require an optional shell filter.
- One wrapper constant in valid Agent Skills format `name: blip` and a single description scalar that triggers web search and reading named web resources. Identical bytes at both paths. Instruction (wrap lines as needed): Run `blip skill show` and read its output in full before using Blip for a task. Do not pipe it into `head`, `tail`, or any other filter or reducer. If your tool truncates the output, capture it and read the complete output before continuing.
- `os.UserHomeDir`, require absolute path; join `~/.agents/skills/blip/SKILL.md` then `~/.claude/skills/blip/SKILL.md`. Install always shared, Claude only for executable on PATH without running it (`exec.LookPath`; count ErrDot as found, since no execution). Skip before examining its destination, report exact reason `claude not found on PATH`. Remove checks both regardless of PATH. No other home/project/harness paths. Check the `blip` directory with Lstat and treat its symlink as conflict before looking at wrapper; regular file as parent is IO. Check wrapper with Lstat, regular/size and bounded exact-byte comparison. Existing symlink, nonregular, or different/partial file is conflict and cannot be touched; identical regular wrapper is unchanged or eligible for remove. Install makes missing parent dirs as needed and creates exclusively, never truncates/replaces; no locks or interruption recovery. Remove missing is absent; never remove dirs/other files. Reuse one per-path handler. Preserve each destination's outcome without rollback, even on error.
- Single JSON object with ordered `paths` array, exact wrapper path and status (installed/unchanged/skipped for install, removed/absent for remove); only skip has reason. On failure stdout empty, stderr normal single JSON error, exit 2, `skill_conflict` or `skill_io` (IO wins if mixed). Name each resolved path with failure detail or actual other status and reason for skip. Leaf install/remove help explains other destinations may already have succeeded and retrying is safe (not destructive). No force, locks or database.
- Cyan SGR 36/reset on just the three menu labels per index, no other bytes changed. Linux use actual termios check on stdout `*os.File` (standard library, no deps). Plain for other platforms and nonterminal stdout or any nonempty NO_COLOR. No color in leaves, guide, version, JSON success/errors.

## Read

- `internal/cli/cli.go`, `internal/cli/help.go`, `main.go` (dispatch and streams); `internal/cli/search.go`, `internal/cli/read.go` (existing help call sites, read only).
- Frozen `internal/cli/{cli,search,read}_test.go` (CLI skill/root/help case functions, existing search/read help assertions; read only).
- `AGENTS.md` and `go.mod` (checks and dependency constraints).

## Done when

- `task check` is entirely green; no changes outside allowlist except your log. Log file attribution, commands, results, and any limitations. Artifact PTY and full offline smoke are runner/tester duties; do not use real skills or services.

## Stop if

- An accepted behavior or the frozen tests cannot pass within source scope. Report evidence rather than altering tests or acceptance.
