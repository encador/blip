---
status: done
---
## State
Range: cf8a96ff1352b75ef250c8ee46a9eb406ccb4ed3..8b94fbf315b19f9688646465e5037131c81fccb7
Blocked: -
## Work
- read: /tmp/pi-reviewer-0507-ezf2w_n_/diff.patch (full five-file patch)
- read: work/0507-review-skill-help-source.reviewer/job.md
- read: work/0507-review-skill-help-source.reviewer/log.md (stamped template only)
- read: internal/cli/cli.go (review head, full)
- read: internal/cli/cli_test.go (lines 314-614: skill/help helpers and TestSkillHelpOffline, TestSkillShowGuide start; lines 650-960 covered by grep only, not read in full)
- grep: internal/cli/ (skill, NO_COLOR, colorEnabled, helpDocument, helpSearch/helpRead, 36m/ErrDot, symlink/absent/regular patterns) and internal/cli/search_test.go and search.go matches for query-rule text
- grep: internal/cli/read.go, internal/read/views.go (rune/maxChars matches only; read.go and views.go bodies not read)
- limitation: help.go, skill.go, terminal_linux.go, terminal_other.go judged from the patch hunks (the patch is the full text of those files' changes); the checkout copies were not opened.
- limitation: guide claims about read exit 0 semantics, `--section <id|heading>`, and the search quote rule were checked only against help constants and test names, not against read/search runtime (out of the review list).
- limitation: positive cyan path (terminal stdout on Linux) cannot be exercised by non-tty tests; judged from code only (colorEnabled: NO_COLOR non-empty -> off; *os.File + TCGETS ioctl -> on).
- limitation: exit code for skill_io/skill_conflict is 2 (via fail); no settled rule given for skill exit codes, so not judged.
## Findings
- none
## Uncovered
- material: claude on PATH only as a relative PATH entry (exec.ErrDot from LookPath) is not exercised; a regression that treats ErrDot as not-found would skip Claude install, violating the settled "ErrDot counts for lookup" rule. Input: PATH containing a relative directory holding an executable claude; action: `blip skill install`; expected: Claude wrapper installed (not skipped), claude never executed.
- material: positive color path is untested; tests run with non-tty stdout, so no case asserts `\x1b[36m`…`\x1b[0m` around menu labels or confirms padding. A regression inverting colorEnabled or the padding escapes. Input: pty-backed Linux stdout with NO_COLOR unset, action: `blip` / `blip skill`; expected: only label bytes wrapped in SGR 36/0, description columns unchanged; with NO_COLOR="" same; with NO_COLOR=1 plain.
- optional: `blip skill --help extra` (parent help with positional) expects invalid_flag even with help; no case seen for it in the grep results.
- optional: `blip skill bogus --help` expects unknown_command (not help); no case seen in grep results.
