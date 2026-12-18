---
status: done
---
## State
Base: 52836e1223f311f35a81343034bfaaa766b357d6
Done: Tightened only internal/cli/cli_test.go: failure helper requires the heading first, escaped diagnostic path is checked only after the reason marker, plain guard rejects non-LF nonprintables, and existing escaped-home fixtures include quote/backslash/U+2028. Focused uncached skill tests show the same intended text-vs-JSON reds and help/guide/usage greens; gofmt is clean; no commit.
Blocked: -
## Work
- read: work/0546-refine-skill-text-pins.writer/job.md - job instructions and scope
- read: internal/cli/cli_test.go - freeze and current helpers
- read: internal/cli/skill.go - baseline existing failure reasons
- read: internal/cli/cli.go - beyond Read, needed to confirm `fail` JSON error shape for the baseline reds
- changed: internal/cli/cli_test.go - require the `skill <op> failed` heading on the first line of wantSkillFailure before two ordered destination lines
- changed: internal/cli/cli_test.go - restrict the escaped dynamic diagnostic path assertion to the reason after `cannot inspect skill directory`, excluding the wrapper path field
- changed: internal/cli/cli_test.go - strengthen requirePlainSkillOutput to reject every nonprintable except LF using strconv.IsPrint
- changed: internal/cli/cli_test.go - include double quote, backslash, and U+2028 in both existing escaped-home fixtures
- ran: go test ./internal/cli -run '^TestSkill' -count=1 (baseline) -> 7 intended text-vs-JSON reds; help/guide/invalid-invocation greens passed
- ran: Go snippet checking strconv.IsPrint -> false for newline, CR, ESC, tab, U+0085, U+2028; true for ASCII and accented text
- ran: go test ./internal/cli -run '^TestSkill' -count=1 (first edit with U+0085 fixture) -> guard rejected raw U+0085 emitted by current JSON; switched the fixture separator to U+2028 so the current red remains the intended text-vs-JSON mismatch
- ran: gofmt -l internal/cli/cli_test.go -> no output
- ran: go test ./internal/cli -run '^TestSkill' -count=1 (final) -> only the intended text-vs-JSON reds (TestSkillMissingHome, TestSkillRelativeHome, TestSkillInstallAndRemoveLifecycle, TestSkillInstallSkipsWithoutInspectingClaude, TestSkillInstallAndRemoveWithEscapedHome, TestSkillFailureEscapesDynamicFilesystemDiagnostic, TestSkillConflictAndIO); help/guide/invalid-invocation greens passed
