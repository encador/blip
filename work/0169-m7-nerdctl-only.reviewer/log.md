---
status: done
---
## State
Range: 026413b765b9cb7c7c94b1faa705f2092bf861b5..fdfc3cc3c49a4d2c8ca3d235b3ee40b534d47099
Blocked: -
## Work
- read: /tmp/0169/diff.patch (full)
- read: work/0169-m7-nerdctl-only.reviewer/job.md
- read: internal/instance/down.go (full)
- read: internal/instance/instance.go lines 1-420
- read: internal/cli/instance.go (full)
- read: internal/cli/cli.go lines 60-220
- read: internal/runtime/fake.go lines 120-360
- grep (call-site check for removed symbols and Fake ids, not background): internal/ for exitUsage, codeInvalidFlag, validRuntime, opts.Runtime, ShortIDs, statusError, envList, okOrNotModified, engineClient, enginePort, searxngPort, labelImage, Detect(, runtime.<Name>; internal/cli/doctor.go for runtime/podman/docker; instance_test.go for testFullID and long seeded ids
- nerdctl.go and nerdctl_test.go were checked by grep only (removed-symbol references); not read in full
## Findings
- internal/runtime/fake.go:306 - Stop (and Start at :286, Remove at :322) look up the exact key only, while ListByLabel (:134, listedID :176) now answers 12-char ids for any id over 12 chars. instance/down.go:73 stopAndRemoveBestEffort treats the NotFound as "already gone", so the labelled sweep (down.go:128) or a 12-char recorded id leaves a 64-char container in the Fake, prints no "removed" line and exits 0. No test seeds a labelled id over 12 chars on the down path (testFullID appears only in Up tests), so nothing catches it.
- internal/instance/instance_test.go:1119-1127 - TestUpStoppedShortListedIDRecreateUsesFullID dropped its check that the listed id is the 12-char prefix. The precondition (the list answers short) is now unasserted, so the case still passes if the Fake's listing reverts to full ids, since Inspect resolves either form. Job 0162's pin no longer measures its wire fact.
- internal/instance/instance_test.go:758 - TestUpIdempotentShortRecordedID's "measurement" is now len(testFullID) != 64, a check on a constant. The listed form its comment describes is asserted nowhere, against the measure-before-pinning rule in AGENTS.md. Low impact.
## Uncovered
- Down with no state file and a labelled container seeded as testFullID (64 chars): run Down on the Fake. Expected: Stop and Remove on testFullID, a "removed container" stderr line, and ListByLabel empty afterwards. Actual per fake.go:306,322: exit 0, container still listed, no line.
- Down with a state record whose ContainerID is testFullID[:12] and testFullID seeded running: run Down. Expected: state file deleted, testFullID stopped and removed, exit 0. Actual: both calls return NotFound, which Down swallows, so the container survives.
- Up on a stopped container with the state ContainerID set to testFullID[:12] (seeded stopped testFullID, fake.Publish(port) set): run Up. Expected: exit 0, the URL line, recreate, and every stop/remove call carrying testFullID. The existing stopped case records the full id (instance_test.go:1103), so the short-recorded stopped path is unexercised.
- instance up with no backend injected and a non-executable file named nerdctl (mode 0644) first on PATH: expected exit 4 no_runtime whose message suggests --url, with no mutation. Detect uses exec.LookPath, so this is the non-exec error path that no named test plants.
