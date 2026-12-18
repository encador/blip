---
status: done
---
## State
Range: 52836e1223f311f35a81343034bfaaa766b357d6..f97b7ed858b1455cfacf79406525131a9426a2d0
Blocked: -
## Work
- read: work/0547-review-skill-text-pins.reviewer/job.md
- read: /tmp/pi-reviewer-0547-je2waboc/diff.patch
- read: internal/cli/skill.go (review head)
- read: internal/cli/cli_test.go (review head)
- read: work/0547-review-skill-text-pins.reviewer/log.md
- limitation: status words "conflict" and "filesystem error" used by wantSkillFailure/TestSkillConflictAndIO are not stated in the job's settled facts; I could not check them against the settled wording. Source at head still emits `skill_conflict`/`skill_io` codes and JSON, so these are not checked against source here.
- limitation: no tests were run (no-run rule); the seven-red count is taken from the runner. My read agrees that the seven top-level skill tests that use the new plain-text helpers or fixtures fail on legacy JSON output.
- limitation: `strconv.IsPrint` and `utf8` decoding behaviour were judged from knowledge of the Go standard library, not from opening the stdlib source.

## Findings
- internal/cli/cli_test.go:385 (requirePlainSkillOutput, hunk @@ -382) - `range text` yields U+FFFD for each invalid UTF-8 byte and `strconv.IsPrint(U+FFFD)` is true, so raw non-UTF-8 bytes (e.g. a lone 0x9B or 0x80-0xFF path byte printed unescaped) pass the "no raw nonprintable output" check; the helper does not enforce what its message claims.

## Uncovered
- material: a path with a lone raw byte 0x9B in HOME (Linux name valid), `skill install` with claude absent: expect exit 2, no stdout, stderr lines carry the Go-quoted `\x9b` for the shared wrapper; no fixture has invalid UTF-8, so a source that prints raw bytes escapes the check (see Findings).
- material: conflict-branch and Claude-side failure destination lines with escape-needing paths are never checked. Input: HOME containing `"`, `\`, newline, and an existing foreign wrapper at the shared path, plus `skill install`. Expected: stderr line starts `conflict: ` and contains `strconv.Quote(sharedWrapper)`; the only escaped-path failure fixture (TestSkillFailureEscapesDynamicFilesystemDiagnostic) covers the filesystem-error shared line alone.
- optional: heading check is `HasPrefix(lines[0], "skill <op> failed")`, so a heading line that carries trailing destination text still passes when the line count happens to match. Input: stderr with heading+destination text on line 1 and an extra plain line, expect failure on exact heading line.
- optional: the embedded lstat-path check (`checkDiagnostic`) runs only on the shared line. Input: HOME with escape characters and `.claude` as a regular file, `skill install`; expect the Claude-side reason to contain the Go-quoted `.claude/skills/blip` directory outside the wrapper field.
