---
status: done
---
## State
Base: 4eda7052aa58b0ee3054dc1782edacc4341e9a16
Done: exit switch in `runDoctor` re-keyed to one probe-agnostic switch; the failing pin `TestDoctorProbeNothingConfiguredMalformedState` now passes, all doctor/probe/offline pins and the full gate are green.
Blocked: -
## Work
- read: internal/cli/doctor.go — the exit switch, `probing`, `enginesOK`, argument rules and probe flow to confirm nothing else needed touching.
- read: internal/cli/doctor_test.go (failing pin at 1436, `TestDoctorUnreachableWinsOverStateProblem` at 670, and the probe-case block header at 720) — to confirm the pinned expectations the fix must honour.
- changed: internal/cli/doctor.go — replaced the `case *probe:` switch (with its `!probing → exitNoConfig` arm) and the offline switch with one switch: `payload.OK` → 0; `dialled && !reachable` → 4 (wins over problems); `len(problems) > 0 || !enginesOK` → 5; default → 4. Comment rewritten to state the rules are the same with and without `--probe`. Everything else (args, payload build, probe order, doctorUsage, `probing` var) untouched.
- ran: `go test ./internal/cli/ -run TestDoctorProbeNothingConfiguredMalformedState -count=1` -> FAIL (exit 4, want 5) before the change, confirming the pinned baseline.
- ran: `go test ./internal/cli/ -run TestDoctor -count=1` -> ok (all doctor pins, probe and offline, green).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build/vet clean, `gofmt -l` empty, all packages ok (cli 0.061s, config, egress, read, search, state).
