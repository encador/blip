---
status: done
---
## State
Base: 0d06a5ae31db9ee1cdbe45f820f8bf1d2e6d4664
Done: Replaced both shared-descendant requireAbsent postconditions in TestSkillFailureEscapesDynamicFilesystemDiagnostic with Lstat regular-file and original-bytes checks on .agents; focused test and task check pass, formatter clean, patch uncommitted.
Blocked: -
## Work
- read: work/0550-correct-skill-enotdir-pin.writer/job.md
- read: work/0550-correct-skill-enotdir-pin.writer/log.md
- read: internal/cli/cli_test.go - test under change and existing file helpers
- read: Taskfile.yml - beyond Read: confirm task check runs vet and gofmt checks silently
- changed: internal/cli/cli_test.go - replaced the install/remove shared requireAbsent checks with a checkAgents closure using os.Lstat regular-file check and original .agents bytes
- ran: go test ./internal/cli -run '^TestSkillFailureEscapesDynamicFilesystemDiagnostic$' -count=1 -v -> baseline FAIL at cli_test.go:978 install shared requireAbsent (lstat ... .agents/skills/blip/SKILL.md: not a directory)
- ran: go test ./internal/cli -run '^TestSkillFailureEscapesDynamicFilesystemDiagnostic$' -count=1 -v -> PASS
- ran: task check -> PASS (build, vet, gofmt, all uncached tests)
- ran: gofmt -l internal/cli/cli_test.go && go vet ./internal/cli -> clean/no output
