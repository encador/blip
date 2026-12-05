---
status: done
---
## State
Base: 0c1f22c73a653ff818a008489e66cdccd8282294
Done: Black-boxed `instance up/down` against artifact `/tmp/0361/blip-0ac8c18` in an isolated rootless namespace `blip-0361-tester-0376` with scratch XDG/TMPDIR and a forwarding `nerdctl` wrapper. Exercised fresh default up, exact explicit `:latest` on a warmed instance, injected pull failure with preservation checks, recovery, a different explicit dated image, help text, and `down`. All observed behavior matched the contract; one planned repeat was not run because the five-up budget was consumed.
Blocked: -
## Work
Setup:
- Scratch `/tmp/pi-tester-0376-pskcf424`; env: scratch `XDG_RUNTIME_DIR`, `XDG_STATE_HOME`, `XDG_CONFIG_HOME`, `TMPDIR`; `BLIP_SEARXNG_URL`/`SEARXNG_URL` unset; `PATH` prefixed with wrapper dir.
- Wrapper `bin/nerdctl` forwards to `/usr/local/bin/nerdctl --namespace blip-0361-tester-0376 --data-root /tmp/pi-tester-0376-pskcf424/data-root`, restores real backend `XDG_RUNTIME_DIR=/run/user/501`/`HOME` only, and logs argv to `logs/nerdctl.log` (secret redacted). With `BLIP_TEST_INJECT_PULL_FAIL=1` it fails any `pull` with a line explicitly labelled `injected: simulated registry pull failure`; no registry config was changed.
- No source, test source, diffs, plan, or other agent logs read. The installed artifact's `--help` was the public contract source. (Disclosure: env var names used for setup were also located by scanning the binary's string table.)
- Pre-existing default-namespace `blip-searxng-501` (port 39045) was never referenced; verified still running afterwards. Test instance used ports 33613 (latest) and 44027 (dated).
- Docker Hub tags API queried once to choose dated ref `docker.io/searxng/searxng:2026.11.23-a7163d091`; no SearXNG engine queries were made.

Checks (all captured stdout/stderr separately under `out/`):
1. Fresh up, no `--image`: exit 0, 11 s. stdout exactly one line `http://127.0.0.1:33613`; stderr had pull progress plus `blip: creating/starting`. Runtime log showed `pull docker.io/searxng/searxng:latest`, digest inspect, create pinned to `sha256:a20a461d…`, start. `instance.json` version `…:latest`; local `/healthz` 200; `/config` 200 JSON.
2. Warmed up `--image docker.io/searxng/searxng:latest`: exit 0, 1 s, same URL line. Log showed `pull …:latest` then digest inspect and no create; container ID `3178393f…` still running. `instance.json` inode/mtime/sha256 and `settings.yml` sha256 unchanged (same values as after step 1).
3. Same explicit latest with injected pull failure: exit 4, 0 s, stdout 0 bytes. stderr: injected line then `{"error":{"code":"pull_failed",…}}`. Container `3178393f…` still `running` with identical `StartedAt`/PID 63340, `/healthz` 200; `instance.json` inode/mtime/sha256 and settings sha256 unchanged.
4. Recovery, same latest command without injection: exit 0, 1 s, same URL and same container ID; log showed a successful `pull …:latest` and reuse; state/settings still byte-identical.
5. Different explicit dated image `docker.io/searxng/searxng:2026.11.23-a7163d091`: exit 0, 4 s, one URL line `http://127.0.0.1:44027`. Log showed only `pull …:2026.11.23-a7163d091` (no latest pull), then stop/rm old ID and create/start new ID `d05d1ee1…`; state updated to dated version/new ID; `/healthz` 200. Across the run: 5 pull invocations, 4×latest (one injected) and 1×dated.
6. Help/streams: `instance up --help` exit 0, stderr empty; names `--image`, the default `docker.io/searxng/searxng:latest`, "pulled on every eligible up", and reuse when digest matches, the instance is healthy, and settings are unchanged. `instance down --image …` exit 2 `invalid_flag`. `down` exit 0, stdout 0 bytes (progress on stderr), container removed and `instance.json` deleted.

Cleanup: removed test images (3 refs), 4 anonymous volumes, and namespace `blip-0361-tester-0376`; scratch state/data emptied. `nerdctl namespace ls` now shows only `default`. No test containers/volumes/images/namespace left.
## Findings
- none
## Not tested
- Healthy repeat of the different explicit dated image (the "does not refresh on healthy reuse" clause): the job cap is five ups and the required sequence already used all five (fresh default, explicit latest, injected failure, recovery, dated override). A sixth up would be needed to observe reuse.
- Settings-changed path (recreate on changed settings) was not exercised; the job asked for the unchanged-settings reuse condition.
- Search/read/doctor behavior was not exercised; only local `/healthz` and `/config` reachability were used.
