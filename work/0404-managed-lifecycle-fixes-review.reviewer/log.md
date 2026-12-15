---
status: done
---
## State
Range: 7d87af0cb078a054a962974ba57eb8045f2c2c09..41247f0e1c08a8007848f30154d35049b11a64d9
Blocked: -
## Work
- read: work/0404-managed-lifecycle-fixes-review.reviewer/job.md
- read: /tmp/pi-reviewer-0404-9c8cvr5c/diff.patch
- read: internal/cli/help.go
- read: internal/cli/cli_test.go
- read: internal/instance/instance.go
- read: internal/instance/down.go
- read: internal/instance/instance_test.go
- read: internal/state/state.go
- read: internal/state/state_test.go
- read: /usr/lib/golang/src/os/user/lookup.go
- read: /usr/lib/golang/src/os/user/lookup_stubs.go
- read: /usr/lib/golang/src/os/user/lookup_unix.go
- read: work/0404-managed-lifecycle-fixes-review.reviewer/log.md
## Findings
- none
## Uncovered
- material: input `--image` = `test:bad\nforged line\r` with a fake that fails `pull`; action `Up`, inspect `fake.Pulled()` and the create argv (and the label/state version when the runtime accepts the ref); expected the byte-exact raw ref at the runtime boundary while stdout is the single escaped starting line. The new test only counts one pull call, so escaping or normalizing `f.image` for the runtime (e.g. reusing `statusRef` globally) passes every named test and makes pull/create select an image the caller never asked for.
- material: input the unstubbed production `state.LookupAccountHome` default with `USER` and `HOME` pointing at a disposable directory; action call it for `os.Getuid()` and, in an unmapped-UID container, for a UID absent from /etc/passwd, then call `DefaultPath()`; expected the /etc/passwd absolute home in the path, the env directory absent, and an error with an empty path when no local entry exists. Every named test replaces the seam, so restoring `os/user.LookupId`'s `Current()` env synthesis or any HOME-based lookup escapes the suite and relocates managed state and the ownership label to an env-selected directory in a CGO_ENABLED=0 build.
- material: input a CR/LF-bearing `--image` matching a seeded labelled container's image label and state version (reuse), and a fake runtime that accepts the same raw ref on a cold start; action `Up` in both paths; expected exactly one `already` and one `started` stdout line with literal `\n`/`\r` and no forged extra lines. Only the `starting` line is pinned, so dropping `statusRef` from either of the two other sites this patch changed escapes the checks and lets a caller inject additional stdout lines that read as lifecycle status.
- optional: input a record with `Backend: "other-backend"` whose `ContainerID` names a container carrying another UID's owner label, plus one current-user labelled leftover; action `down`; expected the foreign container untouched (no stop/remove), the leftover stopped and removed, generated files deleted, exit 0 with the one summary. Composes the newly ungated recorded inspection with verified ownership and an always-attempted sweep.
- optional: input a mismatched-backend record carrying a 64-char container ID while `ListByLabel` returns that container's 12-char prefix; action `down`; expected exactly one stop and one remove of the canonical ID, exit 0 and one summary with no duplicate failure. Composes the `attempted` dedup across the recorded path and the sweep.
