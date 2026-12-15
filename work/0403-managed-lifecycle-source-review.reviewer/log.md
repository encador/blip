---
status: done
---
## State
Range: ba92fa6db287a726472cfdfdb7c2ac29fd70c427..7d87af0cb078a054a962974ba57eb8045f2c2c09
Blocked: -
## Work
- read: work/0403-managed-lifecycle-source-review.reviewer/job.md, work/0403-managed-lifecycle-source-review.reviewer/log.md, /tmp/pi-reviewer-0403-5w31lvai/diff.patch, internal/instance/instance.go, internal/instance/down.go, internal/runtime/nerdctl.go, internal/state/state.go, internal/cli/help.go, internal/instance/instance_test.go, internal/runtime/nerdctl_test.go, internal/cli/instance_test.go, internal/state/state_test.go, /home/pi.guest/go/pkg/mod/github.com/gofrs/flock@v0.13.2/flock.go, /home/pi.guest/go/pkg/mod/github.com/gofrs/flock@v0.13.2/flock_unix.go
- limitation: state.DefaultPath hunk - other managed-client URL/state resolvers are not in the named files, so the settled "managed clients still only read the fixed path" rule cannot be verified.
- limitation: helpDocument/CLI-routing hunk - top-level CLI dispatch and the 18-spelling built-CLI harness are not in the named files, so top-level embedding and empty-PATH/empty-stderr behaviour cannot be checked here.
- limitation: nerdctl Remove/anonymousVolumeWarning hunk - nerdctl 2.4.2's zero-exit warning corpus is not in the named files, so benign keyword matches that would become false failures are unjudgeable.
## Findings
- internal/cli/help.go:194 - help says progress goes to stderr, but cold start discards pull progress and emits no progress lines; stderr is only the JSON error and warnings, so the documented stream contract is wrong.
- internal/instance/down.go:96 - the recorded ID is skipped whenever inst.Backend differs from the current backend, so a backend-mismatched record plus a failed label sweep leaves an owner-labelled container; ownership should come from Inspect, not the record's backend.
## Uncovered
- material: record http://127.0.0.1:<port>/ (or ?x/#frag) with a healthy labelled container and matching settings; run up; expect exit 5 state_mismatch with down/up hint, no /healthz, pull or mutation and untouched files. Named cases only vary host/port, so a loose URL comparison could probe a non-exact endpoint.
- material: healthy reuse with the caller context cancelled while /healthz hangs; run up; expect exit 4 runtime_error, empty stdout, one JSON error naming interruption and unchanged state/settings. Named tests cover 500 and cold-start cancellation, not this branch; a cancellation regression would be reported as state_mismatch 5.
- material: record Backend "podman" but current fake/nerdctl backend has the recorded ID owner-labelled and ListByLabel fails; run down; expect Inspect then stop/rm --volumes of the recorded container, exit 4 for the list failure, no success stdout and generated files removed. Named list-failure case uses a matching backend, so the skip at down.go:96 would escape.
- material: blip --help with PATH empty; expect exit 0, stderr empty and helpInstance byte-for-byte contiguous inside stdout. Named instance tests only compare subcommand spellings, so a helpDocument join/order regression could escape top-level embedding.
- optional: leave a real state.Save temp `.instance-<digits>.json` beside `.instance-ab.json`; run down; expect only the numeric temp removed, look-alike retained, directory inode retained, exit 0 and one down line. Named tests seed temp names manually rather than through Save.
