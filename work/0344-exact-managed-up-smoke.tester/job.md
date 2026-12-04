---
agent: tester
runner: 0335
files: []
---

## Why

Verify exact managed-instance `up` CLI acceptance using the already built artifact: canonical URL, direct 204 readiness (no redirected landing), lifecycle cleanup, settings chmod before create.

## Do

Use the disposable smoke script `/tmp/0335/smoke-0343.py` as setup input only. Save corrected fixture as `/tmp/0335/smoke-0344.py`, run all seven scenarios, keep script for runner rerun. Maintain exact assertions for those scenarios, with three compulsory corrections: (1) healthy canonical fixture must return direct 204, not 200; (2) the refusal URL must use `example.invalid` at the same port, not localhost (no connection attempted); (3) each cold/recreate HTTP server must bind an ephemeral IPv4 loopback port before launching the CLI; inspect reports that prebound port (do not start/bind a server from shim and do not require it to equal CLI requested create port). Assert cold state absent while direct 204 is served. For cold/recreate no-redirect fixtures use direct 204 as well. Keep exactly two GET /healthz on transient paths and use the production ~30 s ceiling with 50 s watchdog on cold persistent. Maintain isolated config/state/runtime/home, single-command PATH, both URL variables unset, synthetic ref, short ID listing, and no sensitive argument logging. Use no real runtime or nonloopback network. Finish with servers stopped. Read no repo source or logs, no commits; only your tester log and disposable scratch.


## Read

- Artifact `/tmp/0335/blip` from clean `079354456f4d763033a1fd8cc2ea28ada44f193f` (the intervening scaffold HEAD changes only job records); sha256 `5f3420ee2ac2eee18cf5191a404118540b729155b74f9e8177c0a4f8cab897fb`.
- Disposable fixture data: `/tmp/0335/settings.yml`; starting setup: `/tmp/0335/smoke-0343.py`.
- Scratch: `/tmp/pi-tester-0344-nvnt08g9`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
