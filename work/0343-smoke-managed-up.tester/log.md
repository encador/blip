---
status: done
---
## State
Base: 079354456f4d763033a1fd8cc2ea28ada44f193f
Done: Built the reusable fixture `/tmp/0335/smoke-0343.py` and ran its seven scenarios against `/tmp/0335/blip` (sha256 `5f3420ee2ac2eee18cf5191a404118540b729155b74f9e8177c0a4f8cab897fb`) with fresh HOME/XDG dirs per scenario, PATH containing only the nerdctl shim, and a local 127.0.0.1 HTTP server. 97/97 assertions passed on two full runs. Runner rerun recipe: `python3 /tmp/0335/smoke-0343.py [1..7]`; full transcript `/tmp/0335/smoke-0343.log`, per-scenario shim/request logs under `/tmp/0335/smoke-0343-scratch/`.
Blocked: -
## Work
Setup per scenario: `env -i` with fresh `HOME`, `XDG_STATE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`; `PATH=<scratch>/bin` holding only an executable `nerdctl` shim (`#!/usr/bin/python3`, absolute interpreter); no `BLIP_SEARXNG_URL`/`SEARXNG_URL`. Settings fixture `/tmp/0335/settings.yml` (917 bytes, sha256 `bbe56c0830120f55e540b8d775fe10004a60b95105b839e2588040b0d7536aa1`) seeded or compared as the equal bytes. Shim implements `ps -a --filter label=com.blip.searxng=<uid> -q` (short ID), Docker-shaped `inspect --format {{json .}}` (`Id`, `State.Running`, `Config.Labels`, `NetworkSettings.Ports["8080/tcp"]` with string `HostPort`), and pull/create/start/stop/rm; create log records the `-v` bind source mode and the `-e` value is logged as `<redacted>`. Cold/recreate: the shim binds the HTTP server on the `-p` port it receives at create (prebound before `start`).

Commands and results:
- `/tmp/0335/smoke-0343.py` (all seven) -> exit 0, `ALL CHECKS PASSED`, 2 consecutive full runs identical.
1. Healthy canonical state/container at 0600: exit 0; stdout exactly one `http://127.0.0.1:<port>` line; ops ps then inspect of the recorded full ID; exactly one direct `GET /healthz` 200, no `/landing`; state and settings bytes/mode/mtime/inode unchanged (settings remain 0600).
2. `http://localhost:<port>` record with matching port: exit 5 `state_mismatch`, empty stdout; ops ps+inspect only; zero HTTP probes; state and settings unchanged.
3. Existing container, `/healthz` 302 -> `/landing` then 204: exit 0; exactly two `GET /healthz` (302 then 204), zero `/landing`; ops ps+inspect only; state and settings unchanged.
4. Cold, same 302-then-204 sequence: exit 0; exactly two `GET /healthz`, zero `/landing`; state absent at both probes then saved with canonical `url`, full `container_id`, `backend=nerdctl`, `version=<ref>`, RFC3339 `started_at`; settings 0644 at create and after; pull<create<start, no stop/rm.
5. Cold persistent `/healthz` 302 with `/landing` 200: exit 4 `start_failed` after 29.2 s (asserted 25-45 s, run under a 50 s watchdog); 147 `GET /healthz`, all 302, zero `/landing`; empty stdout; no state record; pull<create<start<stop<rm, stop before rm.
6. Cold with aged 0600 equal settings: exit 0; `-v` source mode 0644 at create and exactly 0644 after; bytes/size/mtime/inode unchanged; pull<create<start; canonical URL and full state record.
7. Stale `com.blip.settings-sha256` label, existing container, aged 0600 equal settings: exit 0; pull<stop<rm<create<start; old stop/rm observed while source was still 0600, create and after exactly 0644; bytes/size/mtime/inode unchanged (aged mtime preserved); exact new canonical URL; state `url`/`container_id`/`version` updated to the new container.

Cleanup: the fixture terminates and sweeps every server it spawns (none left); no fixture processes remain. The only visible nerdctl process is a pre-existing `/usr/local/bin/nerdctl _NERDCTL_INTERNAL_LOGGING` (PID 38308, started ~40 min before this run), not started by the fixture.
## Findings
- none
## Not tested
- none
