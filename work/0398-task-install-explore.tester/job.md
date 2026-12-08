---
agent: tester
runner: 0396
files: []
---

## Why

The public entry point is `task install`, a manual dev task. It builds the
candidate first, asks Go for its native install directory, runs `instance down`
with the executable at that destination or falls back to the fresh candidate,
and copies that candidate as executable `blip`. It must never look up `blip`
on PATH or restart an instance. A failed down warns but can still install; a
failed copy must not report success. The install changes which executable a
subsequent install uses for teardown, worth exploring beyond one-shot checks.

## Do

Choose a small exploratory pass (at most 3 minutes, with a 90-second per-Task
bound) for risks such as repeated install selecting the now-installed binary,
or an unusual existing path type or mode. From the repository root start Bash
and run `d=$(mktemp -d /tmp/0396/explore.tester.XXXXXXXX); cd "$d"; source /tmp/0396/explore-setup.sh`.
The setup expands the committed workflow snapshot (same source as the given
binary) into the sandbox without inspecting its source. Run the public workflow
only through the setup's `run install` function, which enables real Task, Go,
and install with scratch-only HOME, settings, lock, state and a strict PATH.
`$dest` is the scratch install directory (contains spaces); `$EVENTS` records
fake `nerdctl` calls with the caller's executable path and detects PATH decoy
invocation. You may manipulate `$dest` and inspect installed and built binaries,
statuses and outputs. Cache reads/writes through Go and the inert runtime are
authorized; no network, real runtime, host CLI/Go settings, live smoke, source,
diffs or worker logs. Leave concise observed evidence and omissions in your log.


## Read

- Artifact at `c3ba68f8e9033391d2e4fc1a29814c66fc83b28f`: /tmp/0396/candidate-blip
- Scratch: `/tmp/pi-tester-0398-4nt3jq7w`
- Disposable public workflow setup: `/tmp/0396/explore-setup.sh`; snapshot `/tmp/0396/candidate.tar` from `0e58033149597cb87d757c728dcb1596aca23e5a` (do not inspect source).


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
