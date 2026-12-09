---
status: done
---
## State
Range: 654b3e244efdd9b142ca524ddc9dbefa5605a647..fdd798aae4bdbf33d2b7a6618778d08bd0984c57
Blocked: -
## Work
- read: work/0406-managed-lifecycle-diagnostics-review.reviewer/job.md; /tmp/pi-reviewer-0406-ows9wl2o/diff.patch; internal/runtime/nerdctl.go; internal/runtime/nerdctl_test.go; internal/instance/instance_test.go; work/0406-managed-lifecycle-diagnostics-review.reviewer/log.md
- limitation: internal/runtime/nerdctl.go:208 (anonymousVolumeWarning) - the named files do not include nerdctl's emitted stderr shape, only the measured diagnostic substring; same-line chatter or split diagnostics could not be checked against the real emitter.
## Findings
- none
## Uncovered
- material: zero-exit `rm --volumes` emits `failed to remove anonymous volumes [vol-1]` without any `warning` marker plus unrelated progress; call `Remove`; expect `*runtime.VolumeWarningError` carrying that diagnostic and no unrelated text.
- material: zero-exit `rm --volumes` emits an unrelated `level=warning` line and a separate "anonymous volume" progress line but no `failed to remove...` diagnostic; call `Remove`; expect nil, not a warning.
- material: zero-exit `rm --volumes` emits two volume-warning lines with unrelated chatter after them; feed the resulting typed error to `Down` after a first generic removal failure; expect one JSON error and exactly one later warning line containing both diagnostics and the container id, with no chatter.
- material: `Down` sees a first `VolumeWarningError` and a second container's later `VolumeWarningError`; expect the first in the JSON error once and the second attributed in exactly one plain-text line.
- optional: cold `/healthz` answers 500, then 302 with `Location: /landing`, then 204; run `Up`; expect exactly three `GET /healthz` requests, no `/landing` request, no state file while 204 is served, and a saved state record afterward.
