---
status: working
---
## State
Base: d0ea92943a5472b18ef8a6e39ee0b18d75e42a37
Done: phase 0 contract edits (3052158); task 1 runtime+detection+docker/podman+fake delivered and squashed (973f97a); task 2 nerdctl delivered and squashed (fcb02f9)
Remaining: task 3 instance up (next); task 4 down + CLI wiring; closing run + live smoke
Tree: clean on dev at fcb02f9
Blocked: -
## Work
- opened: job and log at status: working, Base d0ea929 (user approval)
- commit: 830ffe3 job and log opened
- commit: 3052158 phase 0 — DESIGN §9 error-code registry and pins, §3.1 version clause, three DECISIONS entries; gate green
- dispatch: task 1 runner from 3052158 on task/0124-m6-runtime — drafter 0125 (27d0249, incl. a fall-through follow-up pin), writer 0126 (3905069), review 0127 (8715958), fix 0128 (61b334c), log done f757ae9; 28 frozen cases + the two Fake fidelity fixes
- audit: task 1 accepted — commits read against the log one for one, surface matches the §9 pin exactly, the nerdctl stub seam confirmed in runtime.go; task 2's writer scope corrected to include it
- commit: 973f97a task 1 squashed onto dev — internal/runtime (Backend, Detect chain, docker/podman Engine API client, Fake); branch deleted
- dispatch: task 2 runner from 973f97a on task/0129-m6-nerdctl — drafter 0130 (945d5e3), writer 0131 (b851ff5), review 0132 + pins 0133 (acb9b55/725d52a), fix 0134 (19fcf75), fix-review 0135 (3777ad3, no findings); 12 cases / 44 subtests green, both NotFound phrases measured read-only against real nerdctl 2.4.2
- audit: task 2 accepted — commits read against the log; the port-ownership adjudication (backend allocates on HostPort 0, honours nonzero) is within the shared surface and task 3 passes nonzero per §9; the bind:-marker discard was measured real-input-unreachable
- commit: fcb02f9 task 2 squashed onto dev — nerdctl CLI backend; branch deleted (first squash message mistyped the runner id, amended)
## Decisions
- T1: the nerdctlBackend stub seam — task 2's writer scope widened to runtime.go before dispatch (the stub lived there, not in nerdctl.go)
