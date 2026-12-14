---
status: done
---
## State
Base: 3535e6ead96aca54c464eeffd381871af186619b
Done: Exercised all named pool/gzip/alias/ports/replay/IDN scenarios against /tmp/0450/delivery/blip in fresh `unshare -Urn` namespaces using /tmp/0450/synthetic-lab fixtures; all promised behaviors matched, artifact SHA and embedded revision verified, all fixture processes torn down.
Blocked: -
## Work
Artifact check: sha256 `/tmp/0450/delivery/blip` = `ed1b0f62d51a384c2704d72c2ea0e7a4d7ea95a14cbccc5bd72ba460c6d7464c` (matches job). `blip --version` prints `blip dev` / `commit dev` / `date dev`; `go version -m` shows module version `v0.0.0-20261214211412-3535e6ead96a`, `vcs.revision=3535e6ead96aca54c464eeffd381871af186619b`, `vcs.modified=false`.

Namespace/env per case: fresh `unshare -Urn` with `ip link set lo up; ip addr add 192.0.2.10/32 dev lo; ip addr add 192.0.2.20/32 dev lo`; verified `ip route show` and `ip -6 route show` empty. Each case used fresh scratch dir `/tmp/0450/tester-0460/<case>`, fresh fixture/READY file, pool written from its READY endpoints (except constructed alias/ports pools), `SSL_CERT_FILE` = fixture cert (or wrong.pem for bad-cert case), `SSL_CERT_DIR=/tmp/0450/lab-data/empty`, `GODEBUG=netdns=go`, empty `BLIP_PROXY`/`BLIP_PROXIES`, and `timeout --foreground 35s` on every blip command. Fixtures killed after each case.

Case results (exit; stdout/stderr; fixture endpoint accepts/GETs and winning metadata):
- search-valid h1 (`case-probe`): exit 0; result `Fixture endpoint 1`; proxy_url endpoint 1, proxy_rotations 0; endpoint 1: 1 accept, 1 GET `/lite/` (HTTP/1.1).
- search-valid h2: exit 0; result `Fixture endpoint 1`; proxy_url endpoint 1, rotations 0; endpoint 1: 1 accept, 1 GET `/lite/` (HTTP/2.0).
- search-bad h1: exit 5; stdout empty; stderr `{"error":{"code":"invalid_response","message":"DuckDuckGo Lite response body could not be read"}}`; endpoint 0: 1 accept, 1 GET `/lite/`; no alternate.
- search-bad h2: exit 5; stdout empty; same invalid_response diagnostic; endpoint 0: 1 accept, 1 GET `/lite/`; no alternate.
- search-short h1: exit 0; result `Fixture endpoint 0`; winning proxy_url endpoint 0, rotations 1; endpoint 1: 1 GET `/lite/`, endpoint 0: 1 GET `/lite/`.
- search-short h2: exit 0; result `Fixture endpoint 0`; winning proxy_url endpoint 0, rotations 1; endpoint 1: 1 GET `/lite/`, endpoint 0: 1 GET `/lite/`.
- read-valid h1: exit 0; marker 0; proxy_url endpoint 0, rotations 0; endpoint 0: 1 accept, 1 GET `/x`.
- read-valid h2: exit 0; marker 0; proxy_url endpoint 0, rotations 0; Host/SNI `lab.example`; endpoint 0: 1 accept, 1 numeric-connect GET `/x` (HTTP/2.0).
- read-bad h1: exit 4; stdout empty; stderr `{"error":{"code":"unreachable","message":"reading http://192.0.2.20:8800/x: the response body could not be read"}}`; endpoint 0: 1 GET `/x`; no alternate.
- read-bad h2: exit 4; stdout empty; stderr unreachable `reading https://lab.example/x: the response body could not be read`; endpoint 1: 1 GET `/x`; no alternate.
- read-short h1: exit 0; marker 0; winning proxy_url endpoint 0, rotations 1; endpoint 1: 1 GET `/x`, endpoint 0: 1 GET `/x`.
- read-short h2: exit 0; marker 0; winning proxy_url endpoint 0, rotations 1; endpoint 1: 1 GET `/x`, endpoint 0: 1 GET `/x`.
- read-replay h1: exit 0; `/first` marker 1, proxy_url endpoint 1, rotations 0; `/second` marker 0, proxy_url endpoint 0, rotations 1; `/later` marker 0, proxy_url endpoint 0, rotations 0. Paths per endpoint: endpoint 1 `[/first,/second]`, endpoint 0 `[/second,/later]` (4 requests, 3 accepts).
- alias h1: READY one endpoint `socks5://127.0.0.1:38889`; pool lines `  socks5://127.0.0.1:38889  ` and `socks5://[::ffff:127.0.0.1]:38889`. Two read URLs (`/x`, `/y`): exit 7; stderr empty; two stdout entries `unreachable` with proxy_url first trimmed spelling `socks5://127.0.0.1:38889`, rotations 0 each; endpoint 0: exactly 2 accepts, 2 numeric connects, 0 GETs.
- ports h1: READY ports 35087, 37981; pool `socks5://127.0.0.1:35087` and `socks5://[::ffff:127.0.0.1]:37981`. One read URL `/x`: exit 4; stdout empty; stderr unreachable; endpoint 1 and endpoint 0 each 1 accept + numeric connect (both ports attempted), 0 GETs; no direct fallback.
- idn-redirect h2: pool two endpoints; input `https://u:p@café.example.com/first`; exit 0; single entry url `https://café.example.com/first`, final_url `https://r%C3%A9sum%C3%A9.example.com/later`, marker 1; proxy_url endpoint 1, rotations 0. Endpoint 1: 3 accepts, 3 HTTP/2 GETs `/first`, `/middle`, `/later`; Host/SNI `xn--caf-dma.example.com`, `xn--caf-dma.example.com`, `xn--rsum-bpad.example.com`; Referer empty, `https://caf%C3%A9.example.com/first` (credential-free), empty respectively; DNS queried A-labels; output contains no `u:p`.
- idn bad-cert h2: fixture CERT/KEY wrong.pem/wrong-key.pem, `SSL_CERT_FILE=wrong.pem`, URL `https://café.example/x`: exit 4; stdout empty; stderr `unreachable` (`fetching https://café.example/x: the request failed`); endpoint 1 then endpoint 0 each 1 accept + numeric connect, 0 GETs on either endpoint; fixture logged 2 TLS handshake `bad certificate` errors.

Across all case event logs: 0 `direct-trap` events, 0 `checked:false` connects, all connect hosts numeric `192.0.2.10`/`192.0.2.20`; all artifacts/bash scripts and evidence remained under `/tmp/0450/tester-0460`. No `synthetic-lab` processes left running.
## Findings
- none
## Not tested
- none
