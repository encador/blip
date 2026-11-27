---
status: done
---
## State
Range: 4eda7052aa58b0ee3054dc1782edacc4341e9a16..e0b626a05b5fdc22d891950d3c0fe5f626a17958
Blocked: -
## Work
- read: /home/pi.guest/dev/blip/work/0114-doctor-probe-exit-fix-review.reviewer/job.md
- read: /home/pi.guest/dev/blip/work/0114-doctor-probe-exit-fix-review.reviewer/log.md
- read: /tmp/0114/diff.patch
- read: /home/pi.guest/dev/blip/internal/cli/doctor.go
- read: /home/pi.guest/dev/blip/internal/cli/doctor_test.go (full, in two reads)
## Findings
- none
## Uncovered
- --probe, BLIP_SEARXNG_URL=garbage, no state file, no flag → exit 4, payload url "garbage" source "env" reachable false, zero requests (offline analogue is TestDoctorUnusableEnvURL; the --probe path is untested)
- --probe, BLIP_SEARXNG_URL=garbage, malformed state file → exit 5 (resolved but undialled base plus a state.invalid finding; the old `case *probe` returned 4 here), one state.invalid problem, zero requests
- --probe, state record with url "not a url", no flag or env, healthy fake started → exit 5, one state.invalid problem, zero requests (the state-url variant of the no-dial probe case; only the malformed-bytes variant is pinned)
- --probe, state record whose url is a closed port with a malformed state file alongside a flag/env closed port → exit 4 with the state.invalid problem riding an ok:false, reachable:false payload and no /config request (unreachable-wins-over-problems under --probe; Pin 6 covers only the offline form)
- --probe, healthy /healthz and /config, malformed state file, and one engine unresponsive → exit 5 with state.invalid and the failed engine both in the payload (both probe-side and offline problem sources feeding the exit together; no test combines them)
