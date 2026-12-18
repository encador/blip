---
agent: tester
runner: 0501
files: []
---

## Why

Delivery candidate runtime smoke for the compact help and first-party agent skill. Public contract: bare/--help/unknown --help are the same compact root index with command names search/read/skill, existing --help and --version, command help plus skill show pointers only. `skill` and `skill --help` are the same show/install/remove menu. Search/read help are self-contained references; each leaf's --help performs no operation. Guide is one plain Markdown workflow, not wrapper frontmatter: search, choose result, bounded read and view choice, disallow site: and literal double quotes (allow shell quoting), per-URL content budget not JSON size, truncated/final_url, stdout vs stderr and process exit status, check each error even when multi-URL read exits 0, reference pointers. Menus/help/guide exit 0 clean and offline; unknown skill commands are exit 2 JSON unknown_command; invalid flags/extra args exit 2 JSON invalid_flag. No color except cyan SGR 36 and reset around precisely the three command labels in each of the two interactive indexes; any nonempty NO_COLOR suppresses color, no ANSI in a pipe/file, guide, or JSON.

Install manages identical `SKILL.md` wrappers in shared-then-Claude order at `HOME/.agents/skills/blip/SKILL.md` and `HOME/.claude/skills/blip/SKILL.md`. Only install to Claude if an executable `claude` is found in PATH; detection never runs it. Otherwise skip unconditionally (including non-directory .claude) and reason is exactly `claude not found on PATH`. Exact regular wrapper on repeat is unchanged without rewriting. Frontmatter `name: blip`, web search and named web resource reading trigger. Body instruction: Run `blip skill show` and read its output in full before using Blip for a task. Do not pipe it into `head`, `tail`, or any other filter or reducer. If your tool truncates the output, capture it and read the complete output before continuing. Remove both destinations irrespective of PATH, only exact regular wrapper; preserve other entries and dirs. Success JSON has paths in order with exact wrapper `path` (not directory) and status, reason only for skip. Foreign/nonregular/symlinked wrapper or symlinked `blip` dir conflicts without following or clobbering; parent regular file is IO. Both destinations independently attempted; on partial failure stdout empty, exit 2 and normal JSON error on stderr (`skill_conflict` or `skill_io`, IO wins if mixed) names both paths and each outcome, including any skip reason. Help warns about partial effects and safe retry.

## Do

Use only the exact artifact below; verify sha256. No source, no diff, no rebuild. Run inside `unshare -Urn` (available), no network services, real user skill files, settings, hooks, or credentials. Scratch fresh separate disposable homes/working dirs/controlled PATH and readiness for each fixture group, with missing selected `BLIP_PROXIES` for offline help; use no HOME on offline menu/guide. Use a fresh sentinel fake executable `claude` recording any invocation in scratch, and verify no sentinel was invoked. Use `timeout --foreground 5s` on every candidate launch, including PTY; full smoke `timeout --foreground 90s` with at most 65 candidate launches. Compare stdout, stderr and process exit status as captured, with PTY line endings normalized only for comparisons. Python 3 stdlib pty allowed. Preserve evidence of failures in scratch and summarize exact checks/status/results in your log.

- Offline root equality (bare/--help/unknown --help), command/skill/leaf help, guide and one unknown/malformed skill per error class; read guide for all workflow facts. Check the guide's example commands are shell-safe (`/bin/sh -n` syntax only); optionally confirm real parser reaches the absent selected pool without issuing any request. Do not run example searches/reads with a valid proxy configuration.
- Lifecycle: first and repeat install without Claude, then first/repeat with executable (verify unchanged timestamps and matching read-back metadata/instruction). Separate home with blocked `.claude` still skips untouched. Remove with Claude now off PATH, repeat; exact paths/statuses always, unrelated files and dirs survive. If cheap include a relative-only PATH discovery with sentinel never run.
- Foreign or edited wrapper, wrapper symlink, symlinked `blip` directory, and regular file used as a parent; exercise install/remove with opposite destination independently mutating. Do one shared conflict without Claude for skip reason on failure, and one Claude-side failure after shared succeeds. Record preservation and paths/outcome in errors; a representative suffices for nonregular or mixed IO+conflict if budget permits.
- Run both indexes captured as nonterminal and with real stdout PTY, with NO_COLOR unset and nonempty (empty also useful); stripping just specified markers/normalizing CRLF must reproduce plain output. Run guide, a success JSON and an error JSON with their respective stdout/stderr terminals (keep streams separate when comparing); none ever contains escapes. Bound all launches.


## Read

- Artifact at `ad9fd2150b1b5d5cbcd6b282d512182e9dfe3534`: /home/pi.guest/dev/blip/bin/blip (sha256 69b38686912553e5549c94ee06e5831c0a0f2586153e53e20edfba54772e8982)
- Scratch: `/tmp/0501/tester-0510-yya9c6qk`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
