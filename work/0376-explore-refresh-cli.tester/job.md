---
agent: tester
runner: 0361
files: []
---

## Why

Public contract: managed `blip instance up` defaults to `docker.io/searxng/searxng:latest`; selecting that exact ref explicitly also pulls each eligible run. An unchanged digest and healthy settings/instance reuse the URL and ID without rewriting state. Pull failure is exit 4 `pull_failed`, stdout empty, existing healthy container and settings/state unchanged. A different explicit `--image` pulls only the selected ref before create/recreate and does not refresh on healthy reuse. Help names the default, override, refresh and reuse. `up` prints one loopback URL line, `down` no stdout.

## Do

Black box the artifact only; no source, diffs, prior records, or existing user instances. Isolate with new rootless nerdctl/containerd namespace (use prefix `blip-0361-tester-`), scratch `--data-root` and fresh XDG runtime/state/config/TMPDIR. PATH wrapper can forward to `/usr/local/bin/nerdctl` restoring real rootless XDG_RUNTIME_DIR/config env only for backend, log nonsecret argv, and simulate a controlled failed pull on demand (label it injected, no production registry config changes). Unset BLIP_SEARXNG_URL and SEARXNG_URL. Explore beyond ordinary migration: exact explicit latest on a warmed instance and injected failed refresh/correct recovery preserving ID/URL/state/settings; then a different explicit dated or digest override with healthy repeat, and help as useful. Use Docker Hub and loopback endpoints (/healthz, optionally /config); no external engine queries. Individual limits: up 100 s, down 35 s, runtime commands 25 s, curl 12 s; total 6 min, no more than five ups. Cleanup containers/state, volumes/images/namespace on exit; report optional skips honestly. Artifact was built from bared source revision `0ac8c18`; subsequent commits are records only.


## Read

- Artifact at `0c1f22c73a653ff818a008489e66cdccd8282294`: /tmp/0361/blip-0ac8c18
- Scratch: `/tmp/pi-tester-0376-pskcf424`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
