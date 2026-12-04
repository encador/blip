---
agent: tester
runner: 0346
files: []
---

## Why

`blip doctor --probe` treats each exact decoded /config name as identity, preserving config order; it selects enabled engines by default and all with --all-engines. Explicit --engines values use existing parsing and trimming, select exact names including disabled, and override --all-engines; unknown names exit 2 (single invalid_flag JSON on stderr, no stdout) after /config and before any /search. Every probe sends the full selected name and fails only on the exact corresponding unresponsive entry in a usable 2xx result. JSON engine name and error echoes stop at 500 Unicode runes; overlapping displays are permitted and successful error is null. Healthy diagnosis exits 0 and an engine failure exits 5, each with JSON stdout and empty stderr. Reachability, probe order (/healthz, /config, no-engines search preflight then probes) and offline behaviour are unchanged.

## Do

Exercise the changed feature through the artifact, within this job's setup and limits. Explore cases beyond a basic shared-prefix check, e.g. decoded query identity for punctuation and mixed-width Unicode around the cap, config order versus explicit selection order, and offline isolation. Bind only ephemeral IPv4 loopback via disposable local HTTP fixture; pass --url; isolate HOME and XDG_STATE_HOME / XDG_CONFIG_HOME / XDG_RUNTIME_DIR under scratch, unset BLIP_SEARXNG_URL and SEARXNG_URL. No real SearXNG, container, external network, repository source, diffs, or prior logs. Maximum 10 CLI invocations, watchdog 5 seconds each. Check decoded trace, stdout/stderr, exits; clean up servers and scratch. Only write your job log in the repository.


## Read

- Artifact at `6864f480fdfcaa46b856b0c1412e54944616f3de`: /tmp/0346/blip
- Scratch: `/tmp/0346/pi-tester-0352-51r0kigo`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
