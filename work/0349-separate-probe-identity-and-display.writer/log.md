---
status: done
---
## State
Base: b1e098cbb0f528a430a13f66daeda0cd1c3a7262
Done: Search Config returns exact decoded names; doctor keeps full names for selection/probe and caps only the emitted engines[].name at 500 runes. Full gate green.
Blocked: -
## Work
- read: work/0349-separate-probe-identity-and-display.writer/job.md - the task.
- read: work/0349-separate-probe-identity-and-display.writer/log.md - the log to finish (Base stamped).
- read: work/0345-doctor-probe-identity.architect/job.md - Task 1 contract and rationale, named by the job.
- read: internal/search/instance.go - Config/Probe/InstanceEngine and the echo-cap comments to change.
- read: internal/cli/doctor.go - doctorProbeSet, runDoctor probe loop and doctorEngine emission.
- read: DESIGN.md (lines 490-609, §8) - confirmed the revised contract: full decoded name for selection, request and matching; 500-rune cap only on the JSON echo.
- read: internal/search/search_test.go (lines 1390-1620) - frozen TestConfigEngineNameAtCapKeepsFullName and TestConfigTwoEnginesKeepFullNames, plus the retained Probe error-cap pins.
- read: internal/cli/doctor_test.go (lines 1650-1870 and earlier helpers via grep/read) - frozen TestDoctorProbeEngineIdentity rows, startDoctorIdentityFake, wantDoctorTrace and wantDoctorIdentityRows.
- read: internal/search/sanitise.go (capRunes via grep) - confirmed the existing rune-safe cut semantics to mirror in the CLI; needed because capRunes is unexported and the search package must no longer apply it to names.
- read: internal/cli/search.go (grep hits only) - checked for an existing CLI rune-cap helper to reuse; none suitable, so doctor.go gained its own small helper.
- changed: internal/search/instance.go - Config now copies the exact decoded e.Name instead of capRunes(e.Name, maxEchoRunes); moved the maxEchoRunes and InstanceEngine comments to say the cap is Probe.Error only and the name is full identity.
- changed: internal/cli/doctor.go - added doctorNameRunes (500) and doctorDisplayName (first 500 runes, no marker) and emit that as doctorEngine.Name; search.Probe still receives candidate.Name in full; doctorProbeSet untouched, so parsed/trimmed --engines still match exact full names, named wins over all, disabled included.
- ran: go test ./internal/search ./internal/cli -count=1 (baseline before edits) -> FAIL: TestConfigEngineNameAtCapKeepsFullName (500 vs 8388319 runes), TestConfigTwoEnginesKeepFullNames (500 vs 501), all five TestDoctorProbeEngineIdentity subtests (exit 0/2 mismatches), reproducing the job's diagnosis.
- ran: go test ./internal/search ./internal/cli -count=1 after edits -> ok (search 2.522s, cli 0.178s).
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> exit 0, no gofmt hits; every package ok (cli, config, egress, instance, read, runtime, search, state).
