---
status: done
---
## State
Base: ad9fd2150b1b5d5cbcd6b282d512182e9dfe3534
Done: Verified exact artifact sha256 and exercised offline help/menu/guide (no HOME, missing selected BLIP_PROXIES), error classes, skill lifecycle without/with executable sentinel claude (including blocked .claude, non-executable claude, relative-only PATH), conflict/IO matrix for install and remove, and both interactive indexes plus guide/JSON under pipe and real stdout/stderr PTY with NO_COLOR unset/nonempty/empty. All 64 candidate launches bounded by `timeout --foreground 5s` inside `unshare -Urn`; outer smoke runs bounded by `timeout --foreground 90s`; sentinel logs never created and no leftover candidate processes.
Blocked: -
## Work
- Artifact: /home/pi.guest/dev/blip/bin/blip, sha256 69b38686912553e5549c94ee06e5831c0a0f2586153e53e20edfba54772e8982 verified.
- Scratch: /tmp/0501/tester-0510-yya9c6qk (evidence under formal/evidence, formal_pty/evidence; scripts smoke.py, pty_rerun.py).
- Offline: bare, `--help`, and `nosuch --help` stdout identical, rc 0, stderr empty; `skill` and `skill --help` identical menu; `search --help`, `read --help`, `skill show/install/remove --help` rc 0 clean and no files created; install/remove help warn about partial effects and safe retry. Guide is plain Markdown without frontmatter, contains all required workflow facts and reference pointers; all 9 extracted example commands pass `/bin/sh -n`. `--version` rc 0. `skill bogus` -> rc 2 stdout empty stderr JSON `unknown_command`; `skill show extra` and `skill install --bogus` -> rc 2 stdout empty stderr JSON `invalid_flag`. Missing selected pool on `search` -> local JSON `invalid_flag` without timeout/request.
- Wrappers: regular 0644 files, identical content at both destinations, frontmatter `name: blip` and description "Search the web and read named web resources with Blip.", and exact three body instructions. Install events: first `installed`/`skipped` (reason exactly `claude not found on PATH`) or `installed`/`installed`; repeats `unchanged` with unchanged mtime_ns/ctime_ns/inode/sha256; removes `removed`/`removed` or `removed`/`absent`, repeats `absent`/`absent`. Paths always exact wrapper paths in shared-then-Claude order, reason only on no-claude skip. Relative-only PATH discovered sentinel claude and installed both without running it; non-executable claude skipped with exact reason; blocked regular `.claude` left untouched.
- Remove preserved extra files inside blip dirs, other skill entries, `.claude/settings.json`, and directories; removing with claude off PATH still removed both.
- Conflicts: foreign shared no-claude and Claude-side foreign -> rc 2 stdout empty stderr JSON `skill_conflict` naming both paths/outcomes with skip reason where applicable; symlink wrapper and symlinked blip dir -> `skill_conflict` with links/targets untouched; parent regular file -> `skill_io`; mixed IO+conflict -> `skill_io` (IO wins) with both outcomes; install with Claude conflict still installed shared, remove with Claude conflict still removed shared; remove on symlink wrapper/dir/parent also preserved targets and named both paths. Sentinel never invoked.
- Color/PTY: both indexes on PTY with NO_COLOR unset and empty use only `\x1b[36m` + `\x1b[0m` wrapping exactly search/read/skill and show/install/remove; stripping markers + CRLF normalization equals pipe output. NO_COLOR=1 and NO_COLOR=0 suppress all escapes. Pipe help/menu/guide/JSON and PTY guide/success JSON stdout/error JSON stderr contain no escapes; PTY guide equals pipe after CRLF normalization.
## Findings
- none
## Not tested
- Live network search/read requests and multi-URL live-read error behavior (prohibited: no valid proxy/network; only offline and absent-pool parser path exercised).
- PTY coverage used one root index form (`--help`) and one skill menu form (`skill`); equality of bare/unknown `--help`/menu variants was checked via pipe only.
- Root-level malformed flags/extra args outside `skill` error classes, and NO_COLOR values other than 1, 0, and empty.
