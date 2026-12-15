---
agent: tester
runner: 0450
files: []
---

## Why

Independently verify the built `blip` CLI as a public consumer. In a two-endpoint pool, valid gzip succeeds with no rotation; gzip missing four trailer bytes with matching HTTP Content-Length is terminal after one GET (search exit 5 invalid_response/read exit 4 unreachable, body-read diagnostic, stdout empty); declare four more than delivered and the identical bytes instead cause one alternate GET, healthy payload/first result, winning spelling and rotation 1. Read `/first` then `/second` (first route closes before headers) then `/later` must reach first [/first,/second] and alternate [/second,/later], return endpoint-specific content and rotations [0,1,0]. Alias pool of padded first IPv4 spelling and mapped IPv6 same port: two read URLs exit 7, no stderr, two unreachable entries with zero rotations and first trimmed spelling, two listener accepts total. Two genuinely different ports must both be attempted if both reject. Unicode URL over pooled HTTPS must use verified TLS, A-label SNI and Host, and normal output (URL reporting/credential-free Referer unchanged).

## Do

Use the executable only, no repo source, diffs or other worker logs. Exercise independent assertions on a new `unshare -Urn` namespace with `ip link set lo up; ip addr add 192.0.2.10/32 dev lo; ip addr add 192.0.2.20/32 dev lo` and check no external route (`ip route show`, `ip -6 route show` empty). Only local synthetic TCP/UDP services, no host edits, live provider, external services, user pool, or test overrides. `timeout --foreground 35s` on each artifact invocation, entire controlled run <= 600s. Use new `/tmp/0450/tester-0460` scratch and fresh service/readiness file per independent case. Verify binary SHA/build revision. Report expected/observed exit, payload/diagnostic, endpoint and per-path GET counts and winning metadata by case; always tear down services. Write only your tester log in the work tree, set final status, and do not commit.

Fixture executable `/tmp/0450/synthetic-lab MODE h1|h2 /tmp/0450/lab-data/lite.html CERT KEY READY` may be used as setup; it emits JSON request/accept/connect/DNS/direct-trap events on stdout, atomically writes JSON endpoint array to READY, serves loopback SOCKS and synthetic origins and namespace-local DNS at 127.0.0.53:53. Standard CERT/KEY are `/tmp/0450/lab-data/{cert,key}.pem`, use `SSL_CERT_FILE` matching cert and `SSL_CERT_DIR=/tmp/0450/lab-data/empty`, `GODEBUG=netdns=go`, `BLIP_PROXY=` and `BLIP_PROXIES=`. Search DNS maps fixed Lite name to 192.0.2.10, search origin path `/lite/`, first result `Fixture endpoint <index>`. Read h1 `http://192.0.2.20:8800/x`; h2 `https://lab.example/x`; payload has `Endpoint marker <index>`. Fresh fixture modes `search-valid|search-bad|search-short` and `read-valid|read-bad|read-short`, using both h1/h2: first selected endpoint (not pool order) handles fixture condition, others healthy. Mode `read-replay` h1: pass /first, /second, /later; expect exact path sequence regardless which endpoint was randomly chosen. Mode `alias` h1 supplies one rejecting endpoint, construct its mapped alias; mode `ports` h1 supplies two rejecting endpoints, map one of their different ports in the pool. `idn-redirect` h2: visit `https://u:p@café.example.com/first` via pool, relative /middle then same-site `https://résumé.example.com/later`; same endpoint, three h2 GETs with A-label Host/SNI, Referer only on /middle, no credentials in output and zero rotations. `idn` h2 with `wrong.pem` and `wrong-key.pem` (matching cert as trust root, wrong hostname) for `https://café.example/x` should fail before a GET even via alternate. Fixtures should see numeric checked CONNECT and no direct-trap events. Do not constrain successful-hop tunnel counts in successful sequences. You may use other local disposable fixtures within the same limits. Report any omitted case as not tested.

## Read

- Artifact at `3535e6ead96aca54c464eeffd381871af186619b`: /tmp/0450/delivery/blip sha256 ed1b0f62d51a384c2704d72c2ea0e7a4d7ea95a14cbccc5bd72ba460c6d7464c
- Scratch: `/tmp/pi-tester-0460-uanxkxey`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
