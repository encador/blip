---
agent: tester
runner: 0386
files: []
---

## Why

The Linux helper runs a trusted command in fresh rootless-runtime state with a scoped, redacted nerdctl shim. Only the allowlisted operations are forwarded. Read-only phase allows ps/inspect only, deny-pull rejects pull, explicit runtime/network overrides are refused, known local ps/images/start options still forward. Setup and teardown are bounded and use only owned resources. Once the helper owns scratch, first SIGINT/SIGTERM wins on successful cleanup and must not cancel it. Scenario default timeout 240s (allowed explicit 1–900), invalid syntax exit 2. Successful scenario status is preserved. Focus on risk-driven exploration, not lifecycle gate replay.

## Do

Exercise the changed feature through the artifact, within this job's setup and limits. Do not read repo source, test code, diff, or worker logs. No real daemon, registry, or network services; no Python; no Go builds of repo code. Use user-owned temporary fake rootless environment under tester scratch and an actual local Unix socket (disposable stdlib Go is fine) at `$XDG_RUNTIME_DIR/containerd/containerd.sock` and a `containerd-rootless/child_pid` with a live user PID. Control PATH with shell fakes: nsenter consumes `--target PID --user --net`, returns a synthetic distinct namespace ID for readlink, otherwise invokes fake ip or authorized scratch rm. Fake ip returns JSON route/link arrays. Fake nerdctl logs scoped args and maintains namespace markers; `namespace ls -q`, create/remove, `ps -aq`, `image/volume prune` handled locally. Bound exploration to 5 minutes, per helper --timeout <=15 when testing explicitly; set an outer bound for hangs but avoid killing cleanup unless necessary. Choose scenarios from alias/local-option combinations, argument misuse/default and early or repeated interrupts; only new risks, not all existing acceptance rows. Keep any evidence needed for findings in tester scratch and cite exact commands/output. Write only the tester log in the repo.


## Read

- Artifact at `1ffca378a58a154c292924e9646fbd08e9ddb3e3`: /tmp/0386/managed-smoke
- Scratch: `/tmp/pi-tester-0391-9g8v_bk6`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
