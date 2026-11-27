---
status: done
---
## State
Base: 3d12e116c6d7772a9927ea25bca1f95762bbbce9
Done: dial in `runDoctor` keyed on the resolved base's usability; failing pin and case 8 both green; full gate green.
Blocked: -
## Work
- read: work/0106-doctor-dial-fix.writer/job.md - the job, in full.
- read: internal/cli/doctor.go - the dial condition and `readDoctorState`.
- read: internal/cli/doctor_test.go - `TestDoctorStateNotAURLWithHealthyFlagURL`, `TestDoctorStateURLNotAURL` (case 8), `TestDoctorMalformedStateWithHealthyFlagURL`.
- read: DESIGN.md §8 - confirmed the resolved URL plus `/healthz` reachability is the diagnosis and findings ride the payload; also confirmed `state.invalid` covers a non-usable state url (record stays nil).
- changed: internal/cli/doctor.go - dial condition is now `resolved && usableHTTPURL(base)`; `stateURLUnusable` discarded at the call site (the function still returns it, as the job requires); comments updated to say the dial follows the resolved base and that an unusable state url still records zero requests when it *is* the resolved base.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./internal/cli -run 'TestDoctorStateNotAURLWithHealthyFlagURL|TestDoctorStateURLNotAURL|TestDoctorMalformedStateWithHealthyFlagURL' -count=1 -v` -> all three PASS (case 8 zero-request pin stays green; malformed-state-with-flag pin stays green).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0; every package ok (`internal/cli`, `internal/config`, `internal/egress`, `internal/read`, `internal/search`, `internal/state`), `go vet` silent, `gofmt -l .` empty.
- note: nothing unexpected; exit switch untouched, so dialled-and-reachable with a state problem still exits 5 and `dialled && !reachable` still exits 4.
