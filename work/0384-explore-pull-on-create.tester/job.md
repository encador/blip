---
agent: tester
runner: 0378
files: []
---

## Why

`blip instance up` selects official `docker.io/searxng/searxng:latest` by default; explicit nonempty refs follow same lifecycle. Healthy matching ref and settings are reused without pull or mutation (even explicit exact default); a changed ref pulls exactly once before stopping/removing, and creates by selected ref. A pull failure exits 4 `pull_failed` with no stdout or changes to old ID/URL/settings/state; recovery with a valid selected ref works. `up` outputs one URL line and `down` has empty stdout and leaves image cache alone. Help explains deliberate default refresh as down then up.

## Do

Artifact-only black box. On a fresh default container, explore explicit exact-default healthy reuse with pull/image denied; then inject pull failure on a different explicit ref (available dated example `docker.io/searxng/searxng:2026.11.23-a7163d091`), check old ID/URL/files/health survive, retry when pull allowed, and repeat the healthy explicit override denying pulls (max five ups total). Real Docker Hub only for actual pulls and loopback direct health; no external engine queries. Do not access existing containers, caches or CLI state. Check output/streams and help if useful.

Isolate a new namespace named `blip-0378-tester-*`, separate nerdctl `--data-root`, and fresh 0700 XDG state/runtime/config/TMPDIR. Unset both `BLIP_SEARXNG_URL` and `SEARXNG_URL`. PATH shim prefixes explicit namespace/data root and restores host XDG_RUNTIME_DIR only for real daemon connection, logs sanitized argv and can deny pulls (log attempted operations) without changing registry config. The daemon's default kernel bridge is shared: set NETCONFPATH under scratch and seed `nerdctl-bridge.conflist` from the setup template below, with `.plugins[0].bridge` set to a unique new bridge name <=15 characters and `.plugins[0].ipam.dataDir` to a scratch absolute path (`jq` can set both). The template uses 10.237.78.0/24; the prior isolated bridge has been removed. Verify your bridge name is absent before starting. Use the rootless child PID from `$host_XDG_RUNTIME_DIR/containerd-rootless/child_pid` and `nsenter --target <pid> --user --net ip` to inspect and later delete only your created bridge. Never point a command at the default namespace. Cleanup `down`/container sweep, scoped volumes/images/namespace/bridge and scratch. Bound each up to 100s, down 35s, runtime calls 25s, curl 12s, and total to 6 minutes. No source/diffs/previous checks or agent records.


## Read

- Artifact at `505558ecdbf1c44aefd3eb857a2e90f954dc3726`: /tmp/0378/bin/blip
- Scratch: `/tmp/pi-tester-0384-8g5hkgld`
- Disposable CNI setup template: `/tmp/0378/bridge-template.json`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
