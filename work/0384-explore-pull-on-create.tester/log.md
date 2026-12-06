---
status: done
---
## State
Base: 505558ecdbf1c44aefd3eb857a2e90f954dc3726
Done: Ran 5 `up` scenarios against /tmp/0378/bin/blip in an isolated namespace (blip-0378-tester-0384), data root, XDG dirs and NETCONFPATH: first create/default pull, explicit exact-default reuse with pull denied, changed-ref pull denial, recovery with pull allowed, healthy explicit-override reuse with pull denied; plus `down` twice. Core promises held: no pull/mutation on healthy reuse, `pull_failed` exit 4 with empty stdout and preserved old instance, one pull before stop/remove on ref change, empty-stdout idempotent `down`, images retained. Cleaned up containers, images, namespace, scratch bridge and scratch dir.
Blocked: -
## Work
Setup: scratch /tmp/pi-tester-0384-8g5hkgld with 0700 xdg-state/runtime/config/cache/tmp; copy of bridge template with `.plugins[0].bridge="blip0384"`, ipam dataDir in scratch, network `name` kept as `bridge` (my first attempt had renamed the conflist `name`, which made `nerdctl create` fail `no such network: "bridge"`; corrected before counting scenarios). PATH shim logs argv, prefixes `--namespace blip-0378-tester-0384 --data-root <scratch>/data-root`, sets XDG_RUNTIME_DIR=/run/user/501 for the real daemon, and exits 1 on `pull` when BLIP_TEST_DENY_PULL=1. Bridge name verified absent before start.

1. Fresh default create, pull allowed: `timeout 100 blip instance up` -> rc 0, stdout exactly `http://127.0.0.1:41901`; state instance.json (ID 4fe14682..., version ...:latest); container Up; `curl URL/` 200.
2. Explicit exact default + pulls denied: `instance up --image docker.io/searxng/searxng:latest` -> rc 0, same URL, no `pull` in shim log (only ps/inspect), instance.json and settings.yml sha256 unchanged, same container ID, health 200.
3. Changed ref + pulls denied: `instance up --image docker.io/searxng/searxng:2026.11.23-a7163d091` -> rc 4, stdout 0 bytes, stderr warning line then `{"error":{"code":"pull_failed",...}}`; shim shows one denied `pull`; old ID/URL/settings/instance.json unchanged, old container still Up, health 200.
4. Same changed ref, pull allowed: rc 0, stdout new URL `http://127.0.0.1:38729`; shim shows exactly one `pull` then `stop`, `rm`, `create` by the dated ref, `start`; state version updated, old ID removed, new ID c8e9a0cc... Up, health 200.
5. Healthy explicit override + pulls denied: `instance up --image docker.io/searxng/searxng:2026.11.23-a7163d091` -> rc 0, same URL, no pull, state unchanged, health 200.

`instance up docker.io/...` (positional) is rejected rc 2 `invalid_flag`; documented interface is `--image`.

`instance down`: rc 0, stdout 0 bytes, stderr stop/remove lines, container gone, instance.json gone; image list before/after identical (both refs kept). Second `down` rc 0, stdout 0 bytes, no stderr. `up --help` documents the deliberate default refresh as down then up.

Cleanup: rmi both images in the test namespace, removed namespace blip-0378-tester-0384, deleted bridge blip0384 via nsenter on child_pid, removed scratch (volumes needed nsenter -U for rootless ownership). No test containers, namespaces, bridge or processes left.
## Findings
- Ambiguity: after `blip instance down`, `$XDG_STATE_HOME/blip/settings.yml` remains while help says down will "delete its state". Reproduced once (state dir then held only settings.yml); instance.json was removed. Contract does not say whether the settings file counts as state or is intentionally retained for the next up.
- Ambiguity: each `create` left a nerdctl volume directory under the test data root (`volumes/blip-0378-tester-0384/<hash>/_data/settings.yml`, 0 bytes) that `down` did not remove; 3 volumes for 3 creates. Help says down will "sweep leftovers" but does not define whether volumes count. Whether the volume is created by blip or by nerdctl's handling of the `-v settings.yml` mount could not be determined from black-box observation; image cache was correctly left intact.
## Not tested
- `blip search`/`read` against the instance, and settings-mismatch/replacement-forcing paths: outside the changed pull-on-create behavior and not needed for the selected scenarios.
- Cross-namespace/adopt behavior, volumes cleanup via CLI, and real daemon/engine queries: not authorized or out of scope.
