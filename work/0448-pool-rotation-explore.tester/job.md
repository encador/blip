---
agent: tester
runner: 0446
files: []
---

## Why

The artifact is the freshly built blip candidate carrying bounded SOCKS5
pool rotation (M24 task 2): a winning pool (`--proxies FILE` /
`BLIP_PROXIES`) draws one initial endpoint plus at most three distinct
alternates per invocation; search and read retry the failed GET (read:
only the failed hop) through the next distinct endpoint after a
qualifying failure — reaching the proxy or moving bytes through it, an
explicit SOCKS CONNECT rejection, a TLS verification failure, a terminal
HTTP error status including 202 challenges, search's unexpected
redirects, and search's whole invalid_response class — while local
policy refusals (site rule, private-address guard, redirect refusal,
local target DNS), oversized bodies, unsupported content types and
extraction outcomes stay terminal, with one 30 s request/chain budget
including every retry. Public contract surface to observe: stdout
payloads — search's envelope `{"query","proxy_url"(proxied
only),"proxy_rotations","results"}`, read's per-URL entries
`{"url",…,"proxy_url"(proxied only),"proxy_rotations"}` where an
invocation's total is the sum across entries — plus unchanged exit codes
(2 blocked target/invalid flag, 3 no results/no content, 4 unreachable,
5 upstream/policy, 7 all-failed multi-URL read) and single-line JSON
stderr error bodies carrying no addresses. Direct and single `--proxy`
never retry; no mode falls back to direct. `blip search --help` /
`blip read --help` document the retry rule and both debug fields.

## Do

Disposable setup: a controlled lab already exists at `/tmp/0446/lab` —
read `run.sh`, `spec.a.json`, `labd.go` there first; `labd` (binary
`/tmp/0446/lab/labd`) is a spec-driven synthetic SOCKS/DNS/origin daemon
whose JSON spec format those files show (socks modes: close, reject,
connectrefuse, tunnel, with optional `remap` of
`target-addr -> upstream-addr`; read origins: 503, 200, 503then,
cutthen200, gzipbad, hang; lite origins: organic, challenge202, 202then,
cutthen, gzipbad, hang; a DNS answer map on 127.0.0.53). Run your own
phases by copying the `unshare -Urn sh -ec '…'` pattern from run.sh:
`ip link set lo up; ip addr add 192.0.2.x/32 dev lo` for any documentation
addresses you need, a fresh labd with YOUR spec (write specs under
`/tmp/pi-tester-0448-voo1fj8c` or /tmp/0446/lab), and invocations of the
artifact with `env GODEBUG=netdns=go BLIP_PROXIES= BLIP_PROXY=
SSL_CERT_FILE=<labd ca.pem> SSL_CERT_DIR=<empty dir> timeout
--foreground 35s /tmp/0446/lab/blip …`. The GODEBUG pin is required on
this host (its nss resolve module otherwise escapes the namespace);
mounts are denied here, so all name mapping must ride the DNS answer
map. The scripted matrix in run.sh (40 checks, all PASS) covers single
qualifying and refusal classes; explore what it does not.

Risk areas worth realistic scenarios: rotation in the middle of a
multi-hop redirect chain (read: hop 2 of 3 fails qualitatively — the
retry must repeat only that hop, keep the Referer rule and the hop
count); multi-URL invocations with mixed failure orders across 3+
endpoints (later URLs inheriting the remaining budget and the last
selected endpoint); the 30 s budget spanning several quick retries (no
fresh budget per endpoint); cancellation mid-sequence; pools whose
distinct-count is 1–3 after alias dedup; search's exit 3 recognized
emptiness through a rotated endpoint; anything you find where the
observed payload, exit code or contact count disagrees with the contract
above.

Authorized services and limits: everything synthetic on loopback inside
the namespace only — no live DuckDuckGo or other remote HTTP, no real
pool, no installed binary, no host file edits, no mounts. Bound every
CLI invocation with `timeout --foreground 35s`. Keep the whole
exploration under 20 minutes of wall time and under ~40 invocations.

Write only your log at `work/0448-pool-rotation-explore.tester/log.md`;
record observed discrepancies with evidence (command, exit, payload,
event counts) and record checks you did not run under `## Not tested`.

## Read

- Artifact at `/tmp/0446/lab/blip` (candidate `880dc8d`, sha256 `c15b901d62789da0b6346408a0107f17607e57730d9c57a7cef45b986e930d95`)
- Scratch: `/tmp/pi-tester-0448-voo1fj8c`
- `/tmp/0446/lab/run.sh` - lab harness: namespace pattern, labd spec format, assertion idioms
- `/tmp/0446/lab/spec.a.json` - worked spec example
- `/tmp/0446/lab/labd.go` - labd behaviors (read only; do not rebuild)

## Done when

Record observed discrepancies and checks not run; no delivery verdict.
