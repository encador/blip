---
status: done
---
## State
Range: 1ec336807299c7b52a05a3aadce9bfd67441808d..f24788a287b78ccb6db3b8ad206b9a0e7f3dbabd
Blocked: -
## Work
- read: work/0415-doctor-enabled-probes.reviewer/job.md
- read: /tmp/pi-reviewer-0415-u8jq51do/diff.patch
- read: internal/cli/doctor.go
- read: internal/cli/cli.go
- read: internal/cli/help.go
- read: internal/cli/doctor_test.go
- read: internal/cli/cli_test.go
- read: work/0415-doctor-enabled-probes.reviewer/log.md
## Findings
- none
## Uncovered
- material: `doctor --engines google --help` (and `doctor --engines google --url=garbage`) — old flag composed with help or a bad --url; expect exit 2 invalid_flag naming "unknown flag: --engines", empty stdout, no HTTP. The four removed-flag cases use only a healthy --url and no --help, so a special case letting the old flag win help/URL validation would break the ordinary unknown-flag rule.
- optional: /config with two enabled 501-rune names sharing a 500-rune prefix, per-engine /search carrying 2 results plus an unresponsive entry naming the full first name with a 501-rune reason, `doctor --probe --url <fake>` — expect exit 5, problems [], two rows capped to the prefix, first ok:false results:2 with the reason's first 500 runes, second ok:true, full names in engines params; composes the identity cap with a nonzero raw result count on a failing entry.
- optional: /config whose every engine is disabled, `doctor --probe --url <fake>` — expect /healthz, /config, one unrestricted JSON preflight and no per-engine /search, engines [], exit 0; composes the disabled filter with the unconditional preflight and the empty-list schema.
- optional: managed (state) URL with one enabled engine in unresponsive_engines, `doctor --probe` — expect exit 5, problems [], that row ok:false with the exact reason and a full-name probe trace; the only managed probe fixture is healthy.
- optional: `doctor --probe --engines=google --url <fake>` and `--all-engines=true` — expect exit 2 invalid_flag naming the unknown flag, empty stdout, no HTTP; equals-form spellings of the removed flags are untested.
