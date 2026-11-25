---
status: done
---
## State
Done: `TestReadSectionEmptyValueRefused` green, full suite green, build/vet/gofmt clean — `## Done when` met.
Blocked: -
## Work
- read: work/0087-fix-review-0086.worker/job.md - the task.
- read: internal/cli/read.go - `readView`, `runRead`.
- read: internal/cli/read_test.go:575-807 - the frozen `TestReadSectionEmptyValueRefused` (line 795) and its green siblings (`TestReadForEmptyQueryRefused` 716, `TestReadSectionView`, `TestReadSectionRepeatable`, `TestReadSectionNoSectionExit`, `TestReadExclusionBeforeFetch`, `TestReadViewDoesNotBypassGuard`).
- ran: `ls -la work/0087-fix-review-0086.worker/` -> job.md only, no log yet.
- ran: `grep -rn "invalid --section|non-empty|--section ""|trim" internal/cli/*_test.go` -> the only `--section ""` case is line 799; no pin asserts the refusal message text.
- ran: `go test ./internal/cli/ -run TestReadSectionEmptyValueRefused -count=1` -> FAIL before the fix: `exit code 3, want 2` (empty value reached ExtractView and produced no_section).
- changed: internal/cli/read.go - added a trim check in `readView` over every `sections` entry: an empty-after-trim value returns `invalid --section: want a non-empty section id or heading`, which `runRead` turns into exit 2 `invalid_flag`; placed after the mutual-exclusion check and before the `--for` check, matching the fixed flag reporting order (outline, section, for, links) and leaving the exclusion-first behaviour of `TestReadExclusionBeforeFetch` untouched. Only the original (untrimmed) values are passed through, so no other behaviour changes.
- changed: internal/cli/read.go - updated the `readView` doc comment and the `runRead` comment above the call to name the empty `--section` refusal alongside `--for`.
- ran: `go test ./internal/cli/ -run TestReadSectionEmptyValueRefused -count=1 -v` -> PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build and vet silent, `gofmt -l` empty, all packages ok (blip, internal/cli, config, egress, read, search, state; build/testutil have no test files).
