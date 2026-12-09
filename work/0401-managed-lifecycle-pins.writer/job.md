---
agent: writer
mode: tests
files:
  - internal/instance/instance_test.go
  - internal/runtime/nerdctl_test.go
  - internal/cli/instance_test.go
  - internal/state/state_test.go
  - internal/cli/cli_test.go
  - internal/cli/config_test.go
  - internal/cli/search_test.go
  - internal/cli/doctor_test.go
  - internal/config/config_test.go
---

## Why

Freeze the deterministic behavior contract for explicit managed lifecycle; substantial existing fixtures need repurposing without losing compatible protections.

## Do

Tests only. Cover Task 1 rows, migrate fixed-path fixtures, update incompatible expectations only as approved. Reuse existing public flow and CLI fixtures; no live runtime, loopback HTTP only. For isolation use forthcoming `state.LookupAccountHome func(uid string) (string, error)` replacing/restoring it via t.Cleanup (nonparallel). To measure baseline, you may use a scratch Go overlay of state.go adding the seam and returning fixture home + `.local/state/blip/instance.json` when overridden; do not edit source or commit. Keep scratch under /tmp/0400/pins. Record what was measured, intended red checks, fixture prerequisites and any gaps. Source will use actual UID (os.Getuid), no env fallback. Prioritize lifecycle cases and check that the gate cannot touch real managed files.

## Read

- `work/0399-managed-instance-output.architect/job.md` Task 1 in full
- Existing fixture helpers and scoped source as needed

## Done when

- Allowed tests pin all approved outcomes and preserve unaffected coverage; baseline evidence recorded in your log.

## Stop if

- Required fixture cannot be produced with existing public flow plus agreed state seam; report evidence. Do not commit or perform any branch operation.
