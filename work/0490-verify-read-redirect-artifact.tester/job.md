---
agent: tester
runner: 0474
files: []
---

## Why

Independent runtime acceptance for M26 Task 2 on the clean reviewed revision and checksum below; build/vet/format/test are green. Public contract: read follows cross-site HTTP(S) with normal TLS, local destination guard (opt-in private only), max five redirects per URL across all routes, no HTTPS downgrade. Same-origin Referer only and always sanitized. A named URL (positional or stdin) or explicit Location supplies Basic auth for its own GET/retries, never to later hops; URL fields and diagnostics remove userinfo. Successful read emits a one-line array on stdout, one success per URL, final_url the reached URL, explicit proxy selection/rotation metadata as applicable. Single failures emit stderr-only JSON. Help is composed.

## Do

Verify checksum; run independent CLI invocations and assertions (do not use runner assertions or results). Use only supplied disposable service script `/tmp/0474/fixture.py` (service definitions, no expectations); run `python3 /tmp/0474/fixture.py MODE NEW_CASE_DIR` inside each `unshare -Urn` Linux namespace with `lo` up, `192.0.2.10/32` and `192.0.2.20/32` on lo and no IPv4/IPv6 external routes. Same namespace for fixture and CLI; 127.x stub DNS from unchanged resolv.conf. Use fresh test scratch under `/tmp/0474/0490` and fresh readiness/files for each fixture launch, wait for its `ready` then use `SSL_CERT_FILE=NEW_CASE_DIR/ca.pem`, `SSL_CERT_DIR` to an empty/nonexistent fixture path and `GODEBUG=netdns=go`, clean environment with no user proxies, and explicit `--no-proxy`, `--proxy socks5h://127.0.0.1:18102`, or `--proxies NEW_CASE_DIR/pool`. Only synthetic hosts defined in fixture, no live sites/host edits/TLS bypass. Each CLI via `timeout --foreground 35s`, entire controlled run via `timeout --foreground 600s`, terminate servers on exit.

Independently exercise at least:
- TLS cross-site direct and single SOCKS, upgrade, and a wrong-host TLS control. Origins A=alpha.m26-example.org/.10, B=beta.m26-example.net/.20, ports TLS 8843 / HTTP 8880. `/cross` -> B `/ok`; `/upgrade` from A HTTP -> B HTTPS; `/wrong` -> wrong.m26-example.net (cert valid only for B); expect exit 4 and zero GET at wrong host. No Referer on origin changes; numeric CONNECTs only, no direct fallback.
- Credentials direct (including stdin), single SOCKS, pool with alternate. `/start` on A with `CREDS[0]` -> relative `/middle` -> B `/finish?tag=1#tail` with `CREDS[1]`. Only first and final authorized with matching sentinels, same-origin sanitized Referer at /middle, no Referer at cross-site hop, exact stripped url/final_url; fixture records labels only. `auth-retry` mode makes /finish first HTTP 503; check only failed hop retried, matching auth both attempts and rotation/output correct. Credentials must not appear in failed diagnostic or streams.
- A `/private` -> credentialed trap.m26-example.com /trap at 127.0.0.7. Both direct and pool: exit 2 blocked_target, zero target TCP accepts or SOCKS CONNECT, no alternate contacts, credential-free diagnostic. `--allow-private` direct and pool: success on same route with actual target GET and correct routing metadata. `down` A HTTPS /down -> B plain HTTP: exit 5 redirect_blocked, named sanitized target, no target connect even with opt-in; prove terminal on a pool.
- `/h0` alternates A/B: modes `five`, `six`, `five-retry` or `six-retry` (one /h2 503); five followed yields /h5, sixth is exit 5 redirect_blocked with /h6 named, zero contacts to it; for failed /h2 prove no earlier GET replay or count reset, alternate chosen once, all SOCKS targets numeric. Endpoint choice in pools is randomized; derive first/alternate from events, not line order.
- Check new public help facts and that command read help is byte-identical in composed top-level help. Help is text with no fetching. Add limited adjacent cases if useful under time budget. Log exact artifact/revision, stream/exit status, sanitized JSON fields, observed per-path GET/TCP/CONNECT counts, auth matches/absences and Referer (no raw credential headers). Report any discrepancy, omission or limit; no delivery verdict.


## Read

- Artifact at `211e806581bdb12f79e2c6354c4ddbeb3be8c546`: /tmp/0474/artifact/blip SHA-256 2df44fa71daced1f0b9aa9026ba857ef575368a0b3b3eb0b447c771bcd17b1b7
- Scratch: `/tmp/pi-tester-0490-96eqea51`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
