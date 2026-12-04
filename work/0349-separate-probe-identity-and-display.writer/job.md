---
agent: writer
files:
  - internal/search/instance.go
  - internal/cli/doctor.go
---

## Why

Config truncates the decoded name before selection and probing. With A/B sharing 500 runes, baseline sends their shared prefix, misses A's failure, rejects the full names, and accepts the prefix.

## Do

In `internal/search/instance.go`, return the exact decoded `InstanceEngine.Name` from `Config`, preserving enabled bit, body order, usability and 8 MiB limit. Leave `Probe` exact matching and existing error cap intact. In `internal/cli/doctor.go`, keep `doctorProbeSet` exact after current --engines parsing and trimming, named priority including disabled engines, and the full candidate name passed to `search.Probe` from `runDoctor`. Cap only the emitted `doctorEngine.Name` at the first 500 Unicode runes, no ellipsis and no dedupe. Keep envelopes, errors, nulls, exits, order, budgets and offline behaviour unchanged. No flags, fields, dependencies or ordinary search changes; update stale comments about where the cap applies.

## Read

- `work/0345-doctor-probe-identity.architect/job.md` Task 1 and `DESIGN.md` §8.
- Frozen `TestConfigEngineNameAtCapKeepsFullName`, `TestConfigTwoEnginesKeepFullNames`, and all five `TestDoctorProbeEngineIdentity` subtests in `internal/search/search_test.go`, `internal/cli/doctor_test.go`.

## Done when

`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` is green with no formatter hits. Runner will rerun gate and run the required built CLI loopback smoke. Only allowlisted source paths and your log may change. No commit.

## Stop if

A fix requires changes outside the two source paths or changes to the frozen contract.
