---
agent: tester
runner: 0461
files: []
---

## Why

Following an upstream dependency update, verify ordinary `blip read` behavior as a consumer. A two-endpoint synthetic SOCKS5 pool chooses either endpoint; only that endpoint should see the allowed chain's numeric CONNECTs. A named site includes its registrable domain and its sibling subdomains; Unicode and punycode names compare equivalently. Same-site HTTPS transfer succeeds with verified original hostnames, nonempty fixture content, original URL and followed final_url, selected proxy_url and proxy_rotations:0, stderr empty. A cross-site redirect is terminal: exit 5, empty stdout, stderr JSON `redirect_blocked` naming the refused target; no target contact, alternate use or direct fallback.

## Do

Independently run those two cases (one CLI invocation each) against the provided artifact. Prefer an ordinary Unicode/punycode spelling and a multi-label public suffix such as co.uk, with different hostnames for the redirect(s) and a bound cross-site trap. Record per-endpoint accepts and decoded CONNECT targets and per-origin TCP/GET counts, distinguishing proxied from any direct contact. Don't assert which endpoint was picked. Use fresh scratch and a fresh `unshare -Urn` network and readiness state per fixture launch, loopback and only locally bound TEST-NET aliases (no external route). Only synthetic DNS, two SOCKS listeners, local origins including the trap, and a local mapping for Lite are authorized; no Lite request is needed. This host uses 127.0.0.53 in resolv.conf; namespace-local DNS with GODEBUG=netdns=go works without editing host files. Use a disposable trusted certificate with SANs for all fixture HTTPS names and local Lite mapping, normal TLS hostname verification, and a fresh temporary environment (no user proxy inputs). Use `timeout --foreground 35s` per CLI invocation and finish within ten minutes, including cleanup. No live provider/remote HTTP, vulnerability reproduction, production overrides, source/diff/log inspection, or installed CLI. Clean up every process and record any omissions.


## Read

- Artifact at `40c2bebffe13387e44f30f999533866049c4b024`: /tmp/0461/candidate/blip (sha256 8c12c0708c5fe43df1d1c4b47ab98c1cb87a4fb4ee79942688cce1f2a214e846)
- Scratch: `/tmp/pi-tester-0464-ohk9xw8b`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
