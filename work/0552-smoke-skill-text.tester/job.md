---
agent: tester
runner: 0543
files: []
---

## Why

Independent delivery smoke for `blip skill install`/`remove` on Linux. Exit 0: two plain-text stdout outcome lines, shared (`.agents/skills/blip/SKILL.md`) then Claude (`.claude/skills/blip/SKILL.md`), exact resolved paths and status; no stderr. Use Go-quoted paths; controls in any displayed path or diagnostic must be escaped. Missing Claude on install means `skipped` with `claude not found on PATH`, no inspection or execution. Installs are unchanged on exact retry; removal checks both locations regardless of PATH, affects only matching wrapper bytes, and an already missing wrapper is `absent`. On a resolved failure exit 2 with empty stdout; stderr operation heading followed by both path outcomes/reasons in the same order, including already-made changes or skip. Distinguish conflicts and filesystem errors. Unresolved HOME: one readable text reason and exit 2, no stdout. Captured and interactive reporting are the same. Syntax errors remain one JSON stderr line, and help/guide remain offline text.

## Do

Only the exact artifact in Read; verify its hash before launching. Create your own harness/setup in the named private scratch, allocating fresh disposable fixture homes and controlled PATHs; no actual user skill paths, network, config, installation, or external compatibility checks. Fake `claude` is executable but writes only a scratch sentinel if invoked; require that marker absent. Use `/usr/bin/timeout --foreground 5s` for each CLI launch, including a PTY if used, and `timeout --foreground 90s` around the whole smoke. Capture and check exit against both streams. Required independently: (1) lifecycle — install twice with no Claude (`installed`/`unchanged` and `skipped`), then add fake Claude and install twice (`installed` then `unchanged` on Claude), then take it off PATH and remove twice (`removed` then `absent` for both); inspect wrapper bytes, files and unaffected sentinel. (2) Foreign wrapper conflict plus permitted work on other side; check partial install and remove, bytes and reasons; include a conflict with skip, and a conflict/filesystem failure on separate paths. (3) Missing/relative HOME error; unusual absolute HOME with newline and ESC, and if practical a dynamic filesystem error at that home. Check literal controls cannot appear and operations use real paths. (4) Unknown install flag remains `invalid_flag` JSON with exit 2; skill help and `skill show` remain text with clean stderr. (5) As a targeted control, compare captured vs PTY reporting for an idempotent repeat or the unresolved HOME diagnostic, with no `NO_COLOR` override and only terminal newline translation normalized. No source, diffs, other job logs or runner harness. Log procedure, measured results and any omitted checks; preserve failed evidence in private scratch or log. Do not commit or modify anything in the repository except your log.


## Read

- Artifact at `35558e57f465658947075306087d5b99f1a5dba2`: /home/pi.guest/dev/blip/bin/blip (SHA-256 cf92a2484931282ce71341f60baf1a94518c30c331dd0a413b3789d08a6596b4)
- Scratch: `/tmp/0543/pi-tester-0552-_7fbbzuu`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
