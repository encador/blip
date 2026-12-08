---
status: done
---
## State
Base: c3ba68f8e9033391d2e4fc1a29814c66fc83b28f
Done: Exercised install in four fresh disposable sandboxes: first and repeated install, non-executable destination file, destination directory, read-only destination (copy failure), failed teardown, missing install directory, and recovery. Installed binaries, modes, hashes, statuses, streams, and runtime-call events were checked; no discrepancy found.
Blocked: -
## Work
From the repository root, each scenario used a fresh sandbox and the setup's `run` function:

    d=$(mktemp -d /tmp/0396/explore.tester.XXXXXXXX); cd "$d"; source /tmp/0396/explore-setup.sh
    run install >stdout 2>stderr; echo $?

Evidence is in `/tmp/pi-tester-0398-4nt3jq7w/phase{1..4}/` (stdout, stderr, status, events, stat/hash summaries). All sandboxes under `/tmp/0396` were removed afterwards.

- Fresh install: status 0; stdout `Installed blip to .../dest with spaces/blip`; `dest/blip` regular 0755, hash identical to `repo/bin/blip`; one runtime event, caller `repo/bin/blip | ps -a --filter label=com.blip.searxng=501 -q`.
- Repeated install: status 0; teardown caller changed to `.../dest with spaces/blip`; destination binary still identical to the build; no PATH-decoy call.
- Non-executable regular file at `dest/blip` (0644): status 0; down fell back to `repo/bin/blip`; no actual warning line; destination replaced with a 0755 identical binary.
- Directory at `dest/blip`: status 201; stdout empty; stderr `install: cannot overwrite directory ... with non-directory ./bin/blip`; directory left in place.
- Read-only destination directory (0555): status 201; stdout empty; stderr `install: cannot create regular file ...: Permission denied`; no `dest/blip`; after restoring 0755 a retry was status 0 with an identical binary.
- Installed CLI replaced by an executable that exits 3: status 0; stdout reported installation; actual stderr line `Warning: the old managed instance may still be running`; no runtime event that run; destination was replaced, and the next install used the replacement for teardown with no warning.
- `$dest` removed before install: status 0; directory and `blip` (0755, identical hash) created; teardown used the fresh candidate.
- Across all runs: zero PATH-decoy invocations; only the allowed `ps -a --filter ... -q` runtime call. `task` echoed its install recipe to stderr; the install success line was on stdout.
## Findings
- none
## Not tested
- `GOBIN` unset/empty and `go env GOBIN` failure branches; setup pins `GOBIN=$dest`.
- Real nerdctl/managed instance, live `instance up/down`, network-dependent setup, and candidate-down failure against a real runtime.
- Symlink at `$dest/blip`, a regular file at `$dest`, ACL/ownership/disk-full copy failures, and concurrent installs.
