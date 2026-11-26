---
status: done
---
## State
Base: 5043861ea52f0aeebeceabbd72ff71811f61a8db
Done: internal/instance/down.go, internal/cli/instance.go and the cli.go instance branch landed; whole-tree gate (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`) exits 0; every 0151 case green; no test file edited, no M1–M5 pin changed
Blocked: -
## Work
- read: work/0152-m6-down-cli-impl.writer/job.md
- read: work/0152-m6-down-cli-impl.writer/log.md
- read: work/0151-m6-down-cli-tests.drafter/job.md, work/0151-m6-down-cli-tests.drafter/log.md (the frozen cases, case by case)
- read: internal/instance/instance.go (Up idiom, flow/stopAndRemove, registry/exit constants, acquireLock, failAs)
- read: internal/cli/cli.go (the instance stub branch, checkURLFlag, fail/failAs)
- read: internal/cli/search.go (own-flagset idiom: help/version, last-wins --url, checkURLFlag order)
- read: internal/cli/instance_test.go (new CLI cases; the InstanceBackend seam, isolate, registry table)
- read: internal/instance/instance_test.go (helpers at 1–420 and the seven down cases at 1864–2250)
- read: internal/cli/search_test.go (the re-frozen "valid url before up", TestInstanceBranchLocks, isolate/runCLI helpers)
- read: internal/cli/cli_test.go (runCLI/decodeErr, TestHelpIsAlwaysTextWhenPiped, unknown-command pins; audited for stub-era expectations)
- read: internal/runtime/fake.go (Seed/Fail/Calls semantics the down cases ride)
- read: internal/runtime/runtime.go — beyond ## Read: needed Backend, NotFound and Detect's named-runtime error text (the no_runtime case pins "--url")
- read: internal/state/state.go — beyond ## Read: Down's best-effort read and the record path delete need Load/DefaultPath's exact error shape
- read: DESIGN.md lines 421–560 (§9 down order, outputs, pins) and grepped DECISIONS.md's 2026-11-26 rows (registry, `--` resolution); §3–§5 bodies not re-read — their exit map is already encoded in instance.go's exit constants
- read: /tmp/0151-m6-down-cli-tests.drafter/cli_ref.go, /tmp/0151-m6-down-cli-tests.drafter/instance_ref.go — scratch reference the drafter verified the frozen suite against; read because the job's branch description (globals-only ifs, then dispatch) cannot pass the frozen `instance up --runtime …` cases: a flags-only flagset rejects an unknown `--runtime` at parse time, so the subcommand word must be recognised before the globals-only parse. The reference uses the same staged shape; I kept its behaviour and wrote the branch in production form
- changed: internal/instance/down.go — new: DownOptions + Down (runtime validation → invalid_flag 2, blocking lock, Detect when Backend nil → no_runtime 4, state.DefaultPath), downFlow embedding Up's flow to reuse stopAndRemove (stop -t 5, remove, NotFound tolerated, Up's plain-text lines); best-effort state read, delete the record (absent ok, other failure runtime_error 4 naming the path), then always sweep ListByLabel(ownerLabel, uid)
- changed: internal/cli/instance.go — new: the exported `InstanceBackend runtime.Backend` seam (nil in production, DESIGN §2 doc comment), runInstanceUp (--runtime/--image/--url/--help/--version, help/version text first, last-wins --url + checkURLFlag, positional after the parse → invalid_flag 2 incl. after `--`, empty --image → 2), runInstanceDown (no --image), runInstance dispatcher, up/down usage texts (down lists --runtime only)
- changed: internal/cli/cli.go — `instance` branch: a direct up/down word owns the rest of argv and goes to its own flagset; a global flag before the word is parsed up to it with an interspersed-off globals flagset (help/version/url precedence kept: `instance --help up` → top-level usage, `instance --url=garbage up` → invalid_flag 2); bare instance / unknown word keep the M1 interspersed globals parse and unknown_command; removed runStubCommand, notImplemented and codeNotImplemented (nothing calls them)
- deviated: the job's sentence "after the existing globals-only ifs … dispatch words[0]==up" conflicts with the frozen flag surface: `instance up --runtime nerdctl` would die as an unknown flag in that flagset before dispatch. Evidence: pflag returns "unknown flag: --runtime" for a globals-only set; the frozen TestInstanceUpRuntimeFlagSurface requires exit 0 for all four runtime names. Resolved in favour of the frozen cases (the job's own Done-when) by dispatching the subcommand word first and using the globals-only set only for the pre-word and unknown-word paths; the M1 precedence cases were re-run and stay green
- ran: go build ./... -> pass
- ran: go vet ./... -> exit 0, no output
- ran: gofmt -l . -> no output
- ran: go test ./... -count=1 -> ok cli 0.086s, config, egress, instance 14.132s, read, runtime, search 1.553s, state; no failures (build+vet+gofmt+test chained -> exit 0)
- ran: go test ./internal/instance -run TestDown -v -count=1 -> 7/7 PASS (incl. the three TestDownToleratesNotFound subtests and TestDownLockSerialises)
- ran: go test ./internal/cli -run 'TestInstance|TestDown' -v -count=1 -> 14/14 PASS (TestInstanceSubcommandWithGlobalsBeforeWord and TestInstanceBranchLocks included)
- note: no test file was edited, added or skipped; the only changed paths are the three job `files:`
