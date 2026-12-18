---
status: done
---
## State
Base: 35558e57f465658947075306087d5b99f1a5dba2
Done: Verified artifact SHA-256 cf92a2484931282ce71341f60baf1a94518c30c331dd0a413b3789d08a6596b4; ran offline black-box smoke of `blip skill install|remove|show`, help, and unknown-flag errors in private scratch `.agents`-only fixtures, including lifecycle, conflicts/partial work/FS errors, weird HOMEs, controls escaping, fake-claude never-invoked sentinel, and captured-vs-PTY parity. All 205 harness checks and 6 extra boundary checks passed; no discrepancies observed.
Blocked: -
## Work
- Verified `/home/pi.guest/dev/blip/bin/blip` hash matched before launch. Harness: `/tmp/0543/pi-tester-0552-_7fbbzuu/smoke.py` with fresh fixture homes/PATHs under `/tmp/0543/pi-tester-0552-_7fbbzuu/run/`; every CLI launch used `/usr/bin/timeout --foreground 5s`; whole harness ran under `/usr/bin/timeout --foreground 90s` (exit 0). Captured exit/stdout/stderr separately; fake `claude` wrote only a scratch marker if executed and the marker stayed absent in every fixture.
- Lifecycle (F1): install twice without Claude -> `installed`/`skipped (claude not found on PATH)`, then `unchanged`/`skipped`; wrapper bytes/hash unchanged (330 bytes, sha256 85e18e08...3dbc21), no `.claude` created. Added fake Claude -> `unchanged`/`installed`, exact retry -> `unchanged`/`unchanged`; wrappers identical, unrelated keep files and home sentinel intact. Removed Claude from PATH -> remove twice -> both `removed`, then both `absent`; wrappers gone, keep files/sentinel preserved. All exit 0, stderr empty.
- Conflicts/errors (F2): shared/Claude foreign wrappers produced exit 2, empty stdout, `skill <op> failed` heading plus shared-then-Claude outcomes with `conflict:` and permitted other-side `installed`/`removed`; foreign bytes unchanged. Conflict with missing Claude reported `conflict:` then `skipped: ... (claude not found on PATH)` with no `.claude` inspection/creation. Separate-path conflict + filesystem error reported distinct `conflict:` and `filesystem error:` reasons; remove filesystem error reported shared `removed:` then Claude `filesystem error:`. Keep files/parents unchanged.
- HOME handling (F3): missing HOME and relative HOMEs (`relhome`, `relative/home`, `./relhome`) for install and remove all exited 2 with empty stdout and one readable stderr line, no controls, no cwd writes. Absolute HOME containing newline and ESC succeeded with two Go-quoted stdout lines (`\n`, `\x1b` escapes, no raw controls) and created/removed the real wrapper at that path. Dynamic FS error at that weird HOME exited 2 with empty stdout, operation heading, Go-quoted paths, and escaped controls in both outcome and embedded diagnostic; Claude side still installed.
- Syntax/help/show (F4): `skill install --bogus` exited 2, empty stdout, single JSON stderr line with `error.code=invalid_flag`; no files created. `skill --help`, `install/remove/show --help`, and `skill show` all exited 0 with clean stderr and offline text output.
- Captured vs PTY (F5): idempotent repeat and unresolved-HOME diagnostic matched byte-for-byte after CRLF->LF normalization only, with `NO_COLOR` absent and no ANSI bytes; exit codes matched (0 and 2).
- Extra checks: relative HOME containing newline/ESC produced a single escaped Go-quoted diagnostic with no raw controls; `skill --help`, `skill install --help`, and `skill show` still exited 0 with clean stderr when HOME was unset.
- Evidence retained in `/tmp/0543/pi-tester-0552-_7fbbzuu/smoke-run.log`, `/tmp/0543/pi-tester-0552-_7fbbzuu/run/`, and `/tmp/0543/pi-tester-0552-_7fbbzuu/extra/`; no failed checks to preserve.
## Findings
- none
## Not tested
- none
