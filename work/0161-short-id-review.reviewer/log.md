---
status: done
---
## State
Range: 6eb9fd65b33dbcc5bfea41a416556f2b54b85320..3db947a54a22cc3ae28e05562ca0e21073c5852e
Blocked: partial - not judged: `down`'s id comparisons (no down code in the named files). instance_test.go (at this tree) calls `Down`/`DownOptions`, which instance.go does not define; whether the package compiles at this range depends on a file outside my read set, so the acceptance command is unconfirmed from my side.
## Work
- read: work/0161-short-id-review.reviewer/job.md
- read: work/0161-short-id-review.reviewer/log.md
- read: /tmp/0161/diff.patch
- read: internal/instance/instance.go
- read: internal/instance/instance_test.go (full file, both halves)
- read: internal/runtime/fake.go
- grep: work/0123-m6-instance.architect/job.md (task 5 section, lines ~278-302; contract case list matched against the frozen cases)
## Findings
- none
## Uncovered
- Empty listed id: Seed a container with ID "" carrying the owner label beside a healthy recorded container (default mode, state ContainerID "seeded-1" or testFullID), run Up. Expected: exit 5 state_mismatch, zero mutations. The `a == "" || b == ""` guard is what stops "" matching everything; no case seeds or lists an empty id.
- Length-blind prefix: seed a healthy running container "seeded-10" (state ContainerID "seeded-10", URL port matching), plus a labelled leftover "seeded-1" in default full mode, run Up. Expected: exit 5 state_mismatch (leftover is a different container), zero mutations. Patched code: "seeded-1" is a prefix of "seeded-10", so it passes and Up exits 0. Realism: daemon ids are fixed 64-hex and listed short ids are 12-char, so real runtimes need a 12-char collision; reachable only with the Fake's variable-length ids. The "a genuinely different container still mismatches" claim holds for real ids only.
- Stopped recorded container under ShortIDs: fake.ShortIDs(true), seed testFullID stopped with matching labels and a state record holding the full id, run Up with a zero HostPort or a published port. Expected: exit 0, stop:testFullID then remove:testFullID (the full Inspect id, not the 12-char listed one), one create, then start. No existing case combines the short listing with the recreate path; TestUpStoppedContainerRecreates runs only in default mode.
