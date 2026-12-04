---
agent: tester
runner: 0335
files: []
---

## Why

`blip instance up --image <ref>` prints exactly a canonical loopback URL line only after a direct GET /healthz 2xx, never a redirected 200. A running record with a foreign URL at the matching port refuses with exit 5 `state_mismatch` and no probe or mutation. A new persistent-redirect start fails after the production readiness ceiling (30 s), exits 4 `start_failed`, stops then removes the new container, and emits no URL or record. Before create equal embedded settings at 0600 become exactly 0644 without rewriting, replacing or moving mtime, after old stop/remove on recreate. Healthy running changes neither state nor settings.

## Do

Only run the named CLI artifact, Python 3 or equivalent fixture, local ephemeral IPv4 loopback HTTP, and disposable files. No actual runtime, SearXNG, registry, DNS or public network. Each scenario has fresh HOME, XDG_STATE_HOME, XDG_CONFIG_HOME, XDG_RUNTIME_DIR and a PATH containing only an executable `nerdctl` shim with absolute interpreter. Do not inherit BLIP_SEARXNG_URL/SEARXNG_URL. Use a synthetic image. State path `$XDG_STATE_HOME/blip/instance.json` fields `url`, `container_id` (full ID), `backend` (`nerdctl`), `version` (selected ref), `started_at` (RFC3339); settings alongside. The supplied settings fixture is the required equal bytes. Seed owner label `com.blip.searxng` with UID, `com.blip.image` with ref, and `com.blip.settings-sha256` with fixture SHA-256 (deliberately stale for recreate). Shim `ps` lists short ID, `inspect` reports Docker-shaped `Id`, `State.Running`, `Config.Labels`, `NetworkSettings.Ports` key `8080/tcp` with string `HostPort` (cold/recreate use the prebound server port). Simulate `pull`, `create`, `start`, `stop`, `rm`; do not log secret environment args. Log operation names and relevant bind-source modes at stop/rm/create (capture create source from -v).

Implement and execute a reusable smoke fixture script under `/tmp/0335/` with exact assertions for seven fresh scenarios: (1) healthy canonical at equal 0600, one GET /healthz, read-only runtime, byte/mtime/mode unchanged for state and settings; (2) healthy otherwise but foreign-host same port, empty stdout, exit 5 URL disagreement, zero HTTP/pull/mutation, unchanged files; (3–4) existing and cold, first GET /healthz 302 /landing, then direct 204; exactly two GET /healthz and zero landing, canonical URL only, no existing mutation, cold state absent at the direct request then saved; (5) cold persistent 302 to 200 landing, watchdog up to 50 s, ~30 s ceiling, repeated GET /healthz only, empty stdout and no record, stop then rm; (6–7) cold and stale-label recreate with aged 0600 equal settings, source at create and after 0644, bytes/mtime/inode unchanged, exact canonical URL, old mode at stop/rm with pull before them. Generate diagnostic summaries and ensure all instances/servers are closed. Leave script for runner reproduction; paste a concise recipe/result into your log. The runner will independently execute the fixture and run the gate. Do not open source, commits or worker logs; do not commit.


## Read

- Artifact at `079354456f4d763033a1fd8cc2ea28ada44f193f`: /tmp/0335/blip
- Scratch: `/tmp/pi-tester-0343-9wkm6tzl`; put fixture script and scenario scratch under `/tmp/0335/`
- Equal-settings data fixture: `/tmp/0335/settings.yml`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
