---
status: done
---
## State
Range: d9611739f64610f4e7b93b95f792743880bcc9e5..817f3a05e47a8bd3e84a3868254a2c21383dca38
Blocked: -
## Work
- read: /tmp/pi-reviewer-0339-hwnkgt3u/diff.patch (patch; touches internal/instance/instance.go only)
- read: internal/instance/instance.go (review head, full)
- read: internal/instance/instance_test.go (review head: lines 1-1459, 1801-1990, 3560-4119 read; the rest by grep of test names and row names only)
- read: internal/egress/egress.go (lines 60-150; NewWithTimeout, NewRequest; checked the client has no CheckRedirect of its own before waitReady sets one)
- limitation: instance_test.go lines 1460-1800, 1991-3559 not opened; cleanup, leftover, lock, Down and recreate-failure cases were not judged beyond their names.
- limitation: the patch removes portOfURL and the net/url import. Other files in package instance were not in the read list, so any remaining reference is unjudged; the build claim rests on the job's gate statement.
- limitation: the required seven-scenario isolated CLI smoke is pending and is not claimed as passed.
- limitation: test race check covered only the read parts: testTrace and testObserveBackend lock their state; the cold transient onDirect channel is buffered 1 and sent once. No race found in the read parts.
## Findings
- internal/instance/instance.go:510 - enforceSettingsMode compares info.Mode().Perm() (the 0777 bits only), so equal-bytes settings at 04644, 02644 or 01644 are skipped as "already 0644" and reach create with setuid/setgid/sticky still set; the settled rule says the bind source must be exactly 0644. Reach is narrow: it needs those special bits set on the file.
- internal/instance/instance.go:250 - a running container that publishes HostPort 0 or a value above 65535 gets state_mismatch exit 5 and is never recreated. The settled phrase "stopped/portless recreates" can be read to cover running-portless; this is a contested reading, not a clear break. The old code also returned exit 5 here, so this is not a regression.
## Uncovered
- Running record with url "http://localhost:<port>" for a running container that answers /healthz 204 on that port: expect exit 5 state_mismatch, empty stdout, zero HTTP requests, no mutation, state and settings bytes/inode/mtime unchanged. TestUpRecordedURLDisagreement has only foreign host, https, path, query and fragment rows.
- Running container that publishes HostPort 0 while running, state url "http://127.0.0.1:41000", /healthz 204: expect exit 5 state_mismatch, no probe, no mutation. Only the stopped port-0 row and the running row with port 41000 exist.
- Running container publishing HostPort 70000, state url "http://127.0.0.1:70000": expect exit 5 state_mismatch with no probe. The upper bound of validPort is untested. The cold-start half (Inspect after Start reports 70000) expects start_failed, stop and remove of the new container, and no state record.
- Running record whose /healthz always answers 302 to a same-origin /landing that returns 200: expect GET /healthz only, never /landing; the flow pulls before stop and remove, and a caller deadline shorter than the ceiling yields start_failed. Only the cold persistent-redirect case exists; the running path is untested.
- Settings file holding the embedded bytes at mode 0000 (or 0200): expect settings_write exit 5 with no pull and no create, since os.ReadFile fails before enforceSettingsMode runs. Only the directory-at-settings-path case is tested for settings_write.
