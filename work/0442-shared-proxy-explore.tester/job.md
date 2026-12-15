---
agent: tester
runner: 0438
files: []
---

## Why

Exercise real consumer workflows that mix search/read, proxy overrides, a changing disposable environment or pool, failures and a new invocation. Each call is independent: true --no-proxy > --proxies FILE > --proxy URL > BLIP_PROXIES > BLIP_PROXY > host route. False leaves normal flag precedence; true ignores lower flag values/envs and file contents, not flag syntax. Only the winner is validated; no fallback or retained route. A valid pool picks any one member. Bad winning input gets exit 2 invalid_flag with file line number as applicable, not values; refused SOCKS gets 4 unreachable. Search uses fixed Lite with one request: exit 0 organic, 3 recognized empty, 5 recognized structural challenge. Search streams never identify the proxy endpoint or pool path. Read follows permitted same-site redirects, and proxied stdout entries (including mixed errors) have selected proxy_url; all direct entries omit it. Help wins over invalid configurations without network. Use this contract and the artifact only.

## Do

Use `/tmp/pi-tester-0442-0ixgsyv1` only, with a private user/network/mount namespace and no external route. Choose up to 14 invocations, each `timeout --foreground 8s`, and stop by 120 s total. The lab offers only controlled Lite `/lite/` (query `recognized-empty` or `recognized-challenge` chooses the special page; all other queries organic), and `https://read.fixture.test/read-start` redirecting to `/read-final` with article content, plus `/missing` returning 404. Two private synthetic tunnel proxies and one refusing proxy are available. Never use actual pool, provider routes, endpoint lists, VCS, installed CLI, or source/diff; no arbitrary result fetching. Capture streams separately in private scratch, check endpoint omission with local comparisons, and log only route labels, counts, exit and safe error code or schema facts, not raw endpoints, paths holding pools, payloads or bodies.

Setup inside `unshare -Urnm sh` (put your chosen checks after setup in the same shell or script):

```sh
cd /tmp/pi-tester-0442-0ixgsyv1
umask 077
mkdir -p lab
ip link set lo up
ip addr add 192.0.2.1/32 dev lo
ip addr add 192.0.2.2/32 dev lo
ip addr add 192.0.2.3/32 dev lo
: > lab/hosts
mount --bind "$PWD/lab/hosts" /etc/hosts
app=/tmp/0438/candidate/bin/blip
/tmp/0438/lab "$app" "$PWD/lab" /tmp/0438/public-fixtures serve >/dev/null 2>&1 &
labpid=$!
trap 'kill "$labpid" 2>/dev/null || :; wait "$labpid" 2>/dev/null || :' EXIT
for i in 1 2 3 4 5 6 7 8 9 10; do [ -f lab/counts.json ] && break; sleep 0.1; done
test -f lab/counts.json || exit 1
unset BLIP_PROXIES BLIP_PROXY BLIP_SEARCH_PROXIES BLIP_SEARCH_PROXY BLIP_READ_PROXIES BLIP_READ_PROXY
. lab/lab.env
```

`P` and `Q` hold synthetic SOCKS5H URLs for tunnel A/B; `BAD` is the refusing proxy. `LAB_POOL` is a synthetic two-member pool; copy only that fixture within scratch if you want to mutate it. `SSL_CERT_FILE` points to the generated CA. `lab/counts.json` publishes only cumulative route/TCP/HTTP counts, refreshing every 50 ms. Sample after an invocation with at least 100 ms settle time. Leave no private outputs after summarizing.


## Read

- Artifact at `d474a18fd6c71e84a5b6d608d699e0695c5f6e00`: /tmp/0438/candidate/bin/blip
- Scratch: `/tmp/pi-tester-0442-0ixgsyv1`


## Done when

Record observed discrepancies and checks not run; no delivery verdict.
