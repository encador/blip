---
status: done
---
## State
Range: d2d0db389ad005bdc4d2991f8be8bcc268418cbe..34cb7b8a824ed5a8a9b84b405a17bffc60fe118e
Blocked: -
## Work
- read: /home/pi.guest/dev/blip/work/0111-doctor-probe-review.reviewer/job.md
- read: /home/pi.guest/dev/blip/work/0111-doctor-probe-review.reviewer/log.md
- read: /tmp/0111/diff.patch
- read: /home/pi.guest/dev/blip/internal/cli/doctor.go (full; lines 248-256 re-read for numbering)
- read: /home/pi.guest/dev/blip/internal/search/instance.go (full)
- read: /home/pi.guest/dev/blip/internal/cli/doctor_test.go (full, in two reads)
## Findings
- internal/cli/doctor.go:255 - under --probe, a no-dial run (nothing usable resolved) with a state finding exits 4 (exitNoConfig) instead of 5: `case *probe:` takes `!probing` to exitNoConfig before the `len(problems) > 0` rule. Breaks the offline precedent (unconfigured + malformed state, or state url "not a url" as the base → exit 5, no dial) and the comment's "with no dial, a state finding is exit 5"; the contract's exit 5 for problems.
## Uncovered
- --probe, preflight answers 302 with a Location to another host/path → search.unavailable, exit 5, engines [], the redirect target is never requested (recording shows only /healthz, /config, the one preflight).
- --probe, /config 200 with `{"Engines": [...]}` (wrong-case key) → config.unreadable, exit 5, version/limiter/public_instance/engines all omitted, zero /search requests.
- --probe --engines " duckduckgo " (padded name) → exactly one entry named duckduckgo, enabled per /config, one probe recorded with engines=duckduckgo (trim applied on the probe path, not only in the blank-name argument check).
- --probe --all-engines with the disabled engine unresponsive (`unresponsive_engines: [["wikipedia","boom"]]`) → entry enabled:false, ok:false, error "boom", exit 5 (enginesOK covers disabled entries too).
- --probe --engines nonexistent with healthz answering 404 → exit 4, payload reachable:false with the four probe keys absent, zero /config and zero /search requests (dial failure is decided before the name check, per the contract's order).
