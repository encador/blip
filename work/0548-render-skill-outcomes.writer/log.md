---
status: done
---
## State
Base: 064115a6e7c6a56cee673d603fc402789781c151
Done: Implemented plain-text skill outcomes in internal/cli/skill.go per all source requirements; all focused skill behavior passes except one frozen assertion detailed under Blocked; task check reaches the same failure.
Blocked: Frozen `TestSkillFailureEscapesDynamicFilesystemDiagnostic` fails at internal/cli/cli_test.go:978 (`requireAbsent` on the shared path) because the fixture makes `home/.agents` a regular file, so `os.Lstat(home/.agents/skills/blip/SKILL.md)` returns ENOTDIR ("not a directory") and `os.IsNotExist(ENOTDIR)` is false on Linux (measured with go1.27.5). The test also requires `.agents` to remain an unchanged regular file and the shared path absent; no in-scope skill.go change can make that Lstat report ENOENT without mutating `.agents` or the shared path, which would violate approved file operations, ownership/no-rollback, and the test's own preserve assertion.
## Work
- read: work/0548-render-skill-outcomes.writer/job.md - frozen task instructions.
- read: internal/cli/skill.go - operation and output boundary.
- read: internal/cli/cli_test.go - frozen public TestSkill assertions and helpers.
- read: internal/cli/cli.go - needed beyond Read to confirm `exitError` and that `fail` remains the JSON boundary for other commands.
- read: work/0548-render-skill-outcomes.writer/log.md - existing log via cat before updating.
- changed: internal/cli/skill.go - replaced JSON success/failure payloads with plain two-line outcomes through formatSkillResults, Go-quoted paths, escaped dynamic diagnostics with single-pass escaping, and a plain unresolved-HOME diagnostic; removed encoding/json, JSON tags/payload, and aggregate semicolon reporting.
- ran: `gofmt -l internal/cli/skill.go` -> no output (clean).
- ran: `go test -count=1 ./internal/cli -run 'TestSkill'` -> FAIL `TestSkillFailureEscapesDynamicFilesystemDiagnostic` at cli_test.go:978: shared path `.../.agents/skills/blip/SKILL.md is not absent (error lstat ...: not a directory)`.
- ran: `go test -count=1 ./internal/cli -run 'TestSkill' -skip 'TestSkillFailureEscapesDynamicFilesystemDiagnostic'` -> ok (all other focused skill tests pass).
- ran: standalone Go ENOTDIR check (temporary file under /tmp, removed) -> go1.27.5-X:nodwarf5 linux/arm64 reports `os.Lstat` through a regular-file parent as `not a directory` with `os.IsNotExist(err)=false`.
- ran: `go vet ./internal/cli` -> passed (no output).
- ran: `go test -count=1 ./internal/cli -run 'TestSkillFailureEscapesDynamicFilesystemDiagnostic'` -> FAIL at cli_test.go:978 with the same ENOTDIR error; the diagnostic assertion itself passed before that line.
- ran: `task check` -> build passed; tests FAIL only on `TestSkillFailureEscapesDynamicFilesystemDiagnostic` at cli_test.go:978; internal/egress, internal/read, internal/search passed. Gate stopped on that failure.
