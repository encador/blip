---
agent: tester
runner: 0518
files: []
---

## Why

Independent executable acceptance of `blip read`. Same origin gets previous path/query only in Referer, no credentials/fragment; cross-origin gets no header. URL and final URL keep their respective escaped fragments and no userinfo; Basic auth applies to the named hop only. Identifiable transport failure uses exit 4, code `unreachable` and a safe class with the redacted requested URL. Known gzip corruption yields exit 5, `invalid_response` and a safe decoding message, without pool rotation. Preserved pool wire shortfall rotates (with consistent routing metadata). Single errors have no stdout and one JSON stderr line; multi-URL partial success is exit 0 with array stdout, one failed entry with routing and no content keys, no stderr. Read help lists the exit-5 code.

## Do

Verify the provided SHA-256 and use only this exact freshly built `./bin/blip`, no installed CLI. Independently create fixtures/scripts in new disposable scratch (setup inside `/tmp/0518/0528` or the scaffold scratch). Do not inspect source, diff, tests or worker logs. Use only disposable loopback HTTP(S), local fake SOCKS5 tunnel endpoints (restrict to the fixture's numeric loopback addresses/ports), no external DNS/service/provider. Prefer a private loopback-only network namespace (`unshare -Urn`, `ip link set lo up`). Generate untrusted self-signed TLS cert in scratch, do not modify trust. Clear ambient proxy configuration in both cases (`HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, `NO_PROXY` and lowercase variants; `BLIP_PROXY`, `BLIP_PROXIES`); direct `--no-proxy`, pool use explicit `--proxies` only, `--allow-private` only for loopback fixtures. Use new fixture/listener state and readiness for every launch (fresh server state, fresh marker if subprocess). `timeout --foreground 5s` per CLI launch; entire smoke `timeout --foreground 90s`. No installs/configuration writes. Record exact commands or reproducible fixture descriptions, exit/status/streams, observations and omissions. Preserve evidence of failures.

1. Same and cross origin: initial `http://user:secret@127.0.0.1:<port>/start?q=%2F#src%20note`, 302 to `/next?q=1#dst%2Fnote` same or a different loopback port cross, then nonempty `text/plain`. Observe wire Referer/auth and the `url`/`final_url` fields; assert the named Basic Authorization is sent once and not inherited.
2. Closed loopback port (credentialed/query/fragment), untrusted loopback HTTPS, and 200 `Content-Length` greater than delivered plain body. Assert exit 4 single envelope with matching redacted URL and refusal/TLS/transfer-interruption class, not raw Go diagnostics. Also try a plaintext HTTP reply to HTTPS ClientHello (TLS class on exit 4).
3. Fully delivered bad gzip header (enough bytes to be invalid, not just EOF) and/or corrupted valid gzip checksum through direct and a two-entry fake SOCKS pool. Counter/traffic evidence that alternate stays untouched on corruption. A mixed run with a failed gzip and healthy URL checks routing and no content keys on failure (two endpoints may be selected in random order). Check help identifies `invalid_response` in exit 5.
4. On a pool with two healthy tunnel endpoints, complete HTTP framing with truncated gzip trailer gives exit 5 without rotation. Send identical first-response bytes with longer declared Content-Length to a fresh fixture and serve valid gzip on the second attempt; expect exit 0, alternate proxy_url, proxy_rotations=1, exactly one contact to each endpoint and expected content. Make response depend on origin request count, not assumed random initial order.

Local DNS and context deadlines/cancellation are covered by controlled project tests and are outside this independent smoke. Do not repeat earlier tasks, review source, or modify tests.


## Read

- Artifact at `8fd07856109f9422397ba9e034f2c268a233d589`: /home/pi.guest/dev/blip/bin/blip sha256:95bc7d400a20ab1deab45a8270e4e1a0d34f388d5cc8b5f6b8f342e32d01ee6e
- Scratch: `/tmp/pi-tester-0528-8vv7de4t`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
