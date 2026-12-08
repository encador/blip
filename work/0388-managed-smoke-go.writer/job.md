---
agent: writer
mode: source
files:
  - cmd/managed-smoke/main_linux.go
---

## Why
Port exact reviewed Python prototype to a separate Linux Go stdlib command and fix setup/interrupt cleanup under the frozen executable fixture. Do not run Python or a daemon. Preserve environment, preflight, CNI, timeout, phase policy and trace.

## Do
Read task 1, the preserved prototype and frozen test file. Only create main_linux.go; do not edit tests/docs or commit. Use /tmp/0386 for any new scratch. Register SIGINT/SIGTERM before scratch; preserve first delivered signal and do not cancel teardown. Bound every external setup/cleanup call including descendants; stop scenario group before cleanup. Keep scratch on cleanup failure and attempt independent later teardown steps. Distinguish no creation attempt (only scratch), ambiguous create failure (check/remove partial namespace only), and created. Never delete namespace known present at preflight. For CNI route JSON remember ip can print bare IPv4 host routes as well as CIDRs. Keep trusted shim limited to existing operations and refuse explicit network/runtime overrides before forwarding. Confirm frozen tests and gate stages; no registry calls.

## Read
- work/0385-managed-smoke-cleanup.architect/job.md task 1
- /tmp/0386/prototype (reference only)
- cmd/managed-smoke/main_linux_test.go

## Done when
Source compiles and frozen tests pass, including all interrupt variants and exit statuses. Report measured limits and any unresolved findings in log.

## Stop if
The task requires wider scope or unresolved fixture mismatch.
