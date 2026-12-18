---
status: done
---
## State
Base: a82bbc602c28b9dbc9e9c735eb59bfdb1cc9f197
Done: Adapted operational skill assertions in internal/cli/cli_test.go to the plain status-first text contract; focused uncached skill run shows intended text-vs-JSON reds and green help/guide/JSON-dispatch controls; gofmt clean.
Blocked: -
## Work
- read: work/0544-freeze-skill-text.writer/job.md (task); work/0544-freeze-skill-text.writer/log.md (log); internal/cli/cli_test.go (Read); internal/cli/skill.go (Read); go.mod and Taskfile.yml (module/toolchain version and task definitions); internal/cli/cli.go (grep only, to confirm the baseline JSON error path used by retained syntax/dispatch controls).
- changed: internal/cli/cli_test.go - replaced JSON skill outcome assertions with status-first Go-quoted plain-line helpers; preserved existing lifecycle, skip, conflict/IO fixtures and filesystem/ownership/mtime/sentinel checks; added escaped absolute HOME lifecycle, escaped dynamic .agents regular-file diagnostic for install/remove, relative HOME failure, and one-line text missing/empty HOME checks; retained JSON syntax/dispatch and help/guide controls.
- ran: gofmt -l internal/cli/cli_test.go -> no output (clean).
- ran: go test ./internal/cli -run 'TestSkill' -count=1 -v -> exit 1 as intended: PASS TestSkillHelpOffline, TestSkillShowGuide, TestSkillInvalidInvocations; FAIL text-vs-JSON reds TestSkillMissingHome (4 subtests), TestSkillRelativeHome (2), TestSkillInstallAndRemoveLifecycle, TestSkillInstallSkipsWithoutInspectingClaude, TestSkillInstallAndRemoveWithEscapedHome, TestSkillFailureEscapesDynamicFilesystemDiagnostic, TestSkillConflictAndIO (all 19 subtests), each reporting baseline JSON where two/three plain status-first lines or one text diagnostic were required.
- ran: go test ./internal/cli -run 'TestSkill(HelpOffline|ShowGuide|InvalidInvocations)$' -count=1 -v -> exit 0, all three green controls PASS.
- ran: go build -o /tmp/0544-freeze-skill-text.writer/blip . and exercised a .agents regular-file HOME -> baseline install/remove both exited 2 with JSON skill_io diagnostics containing cannot inspect skill directory and lstat .../skills/blip: not a directory, confirming the dynamic reason/embedded-path fixture.
