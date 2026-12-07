---
status: done
---
## State
Range: e8b5a8233eb241ebe98c454cdb00be151cc03f91..1ffca378a58a154c292924e9646fbd08e9ddb3e3
Blocked: -
## Work
- read: work/0390-managed-smoke-review-fix.reviewer/job.md
- read: /tmp/pi-reviewer-0390-7gfdkvne/diff.patch
- read: cmd/managed-smoke/main_linux.go
- read: cmd/managed-smoke/main_linux_test.go
- read: work/0390-managed-smoke-review-fix.reviewer/log.md
## Findings
- none
## Uncovered
- material: scenario invokes nerdctl create --runtime <path> <ref>, --bridge-ip <ip> <ref>, --net=host <ref>, and separated short -H <addr> / -n <ns> / -a <addr> overrides; helper run should make each shim exit 2 before trace/forwarding and leave no such args in nerdctl.calls.
- material: scenario invokes nerdctl ps -n 1 (read-only), images -a, and start -a c1 without the read-only gate; helper run should forward all three with exit 0 and trace ps/images/start, not refuse them as -n/-a overrides.
- material: scenario invokes nerdctl ps -aH<addr>, images -aH<addr>, and start -aH<addr>; helper run should reject each with exit 2 before trace/forwarding, exercising boolShort after a local -a in a bundle.
- material: invoke helper with --timeout -- <scenario>, --timeout= -- <scenario>, -- alone, and --timeout 5 extra -- <scenario>; each should exit 2, never run the scenario, and leave no scratch.
- material: run -- <scenario> where the scenario sleeps 2s then writes its marker; expected exit 0 with the marker after >2s, so a regression to a 1s default cannot pass without a 240s wait.
