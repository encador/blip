---
status: done
---
## State
Base: ee0a0fab2cd0c73f06858b58357a1177961b5ab8
Done: internal/instance/instance_test.go - testKeepOnlyEntries is now depth-exact; TestEmbeddedSettingsKeepOnly is green on the frozen bytes and rejects every wrong-depth variant; full gate green.
Blocked: -
## Work
- read: work/0220-0216-keeponly-depth-pin.drafter/job.md
- read: work/0220-0216-keeponly-depth-pin.drafter/log.md
- read: internal/instance/instance_test.go (testKeepOnlyEntries + TestEmbeddedSettingsKeepOnly, ~1225-1310)
- read: internal/instance/settings.yml (frozen bytes, 20 lines through `outgoing`)
- read: work/0219-0216-pruning-review.reviewer/log.md (finding 1)
- grep (hits only, not opened): internal/instance/instance.go for settingsBytes / go:embed
- changed: internal/instance/instance_test.go - replaced the indentation-blind testKeepOnlyEntries with a depth-exact parser (use_default_settings: at column 0, engines: at 2, keep_only: at 4, entries at 6) returning ([]string, error); added testLeadingSpaces and testMutateSettings; TestEmbeddedSettingsKeepOnly now fails on any depth error and table-tests five wrong-depth variants (keep_only top level, no engines level, engines top level, keep_only at 2 under engines, entries at 4).
- ran: `gofmt -l internal/instance/instance_test.go` -> no output (clean)
- ran: `go test ./internal/instance/ -run TestEmbeddedSettingsKeepOnly -count=1 -v` -> PASS, exact-depth parse of the frozen bytes accepted; all 5 wrong-depth subtests PASS (rejected with a depth error)
- ran: throwaway copy /tmp/0220-keeponly-depth-pin/repo with real settings.yml mutated (never in the tree):
  - keep_only at top level, no engines -> FAIL: "the embedded settings put keep_only at the wrong depth: no `engines:` line two spaces under `use_default_settings:`"
  - keep_only at 2 spaces under engines -> FAIL: "`keep_only:` is indented 2 spaces (line 7), want exactly 4 under `engines:`"
  - entries at 4 spaces -> FAIL: "keep_only entry \"- google cse\" is indented 4 spaces (line 8), want exactly 6"
- ran: `grep -c '^      - ' internal/instance/settings.yml` -> 12 entries at six spaces (the measured working set)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> GATE_EXIT=0; all packages ok (instance 14.101s), no gofmt hits
## Lint facts
- The real fixture satisfies the exact nesting: `use_default_settings:` col 0, `engines:` col 2, `keep_only:` col 4, 12 `- name` entries at col 6.
- All five simulated wrong-depth files are rejected by the same helper through the real embedded bytes path; the real settings.yml was not modified.
- No tree dirt left: only internal/instance/instance_test.go changed; throwaway variants live under /tmp/0220-keeponly-depth-pin/repo.
