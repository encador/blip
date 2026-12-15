---
agent: writer
mode: tests
files:
  - internal/cli/instance_test.go
  - internal/cli/cli_test.go
  - internal/cli/search_test.go
  - internal/cli/doctor_test.go
  - internal/instance/instance_test.go
  - internal/state/state_test.go
---

## Why

Freeze the managed proxy lifecycle contract through existing fake-runtime CLI fixtures; no live runtime, private files or external requests.

## Do

Pin all Task 2 cases from the contract: provisioning/precedence, invalid selected values with redaction and no mutation, reuse/mismatch/refresh/clear, managed search and doctor source reporting and independent drift refusals. Extend existing no-proxy pins only if necessary. Use synthetic endpoints and independently verify settings shape, digest and recorded fields via files/CLI, not implementation internals. Existing readiness fixture and fake runtime are the real test pipeline. New tests must compile and fail on the pre-feature candidate for missing behavior, not bad fixtures. Don't commit.

## Read

- `work/0413-managed-proxies-and-doctor.architect/job.md` Task 2 only
- existing test fixtures within the allowlist

## Done when

- Formatted tests, with baseline measured and intended reds documented in your log.

## Stop if

- A case cannot be produced with existing hermetic fixtures; record measured evidence. No source edits.
