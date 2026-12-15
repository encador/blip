---
status: done
---
## State
Range: ee95200c15c9e9006589497bfe80ffae76224010..fe3e3174c6c37ddc7acd83d8266aa3d45edb4983
Blocked: -
## Work
- read: work/0440-shared-proxy-input-review.reviewer/job.md, /tmp/pi-reviewer-0440-i5qr9vd0/diff.patch, internal/cli/cli_test.go, internal/cli/help.go, internal/cli/read.go, internal/cli/read_test.go, internal/cli/search.go, internal/cli/search_test.go, internal/proxyconfig/config.go
- limitation: the internal/cli/search.go hunk (search.Do(ctx, query, endpoint), failSearch) and the new search help claims about one selected route, local name resolution and non-disclosure depend on internal/search wire/transport source, which is outside the read list (the job assigns it to a separate slice); that the endpoint is actually used, that the payload is unchanged, and that failure reasons never carry the endpoint cannot be judged here.
## Findings
- none
## Uncovered
- material: pool file with a valid endpoint on line 1 and an authenticated socks5 URL on line 3, `read --allow-private --proxies <pool> <loopback origin>`; expect exit 2 invalid_flag naming "line 3", no origin hit and no SOCKS accept. Named bad-pool fixtures put the bad line before any valid entry, so selecting a random entry before validating the whole winning pool would escape the moved validation/selection contract.
- material: a non-canceled search request with a winning `--proxies`/`BLIP_PROXY` endpoint, and the same invocation with `--no-proxy` over it; expect exact route counters and no endpoint string in stdout JSON or stderr. Every named search proxy test uses a canceled context and only pins that the trap SOCKS server saw no connection, so endpoint wiring, host-route selection for search, and endpoint non-disclosure are unprotected here.
- material: `BLIP_PROXY` set to a valid trap endpoint, `read --allow-private --no-proxy <loopback origin> <failing loopback URL>`; expect exit 0 with one success and one error entry, neither carrying proxy_url, and no SOCKS accepts. Only proxied failure entries are pinned by TestReadProxyPoolUsesOneEndpoint / TestReadProxyFailureNoFallback, so a proxy_url leaking into direct failed entries escapes.
- optional: `BLIP_PROXY="  socks5://127.0.0.1:<port>  "` (or `--proxy` with the same padded value) and no other input, then `read --allow-private <loopback origin>`; expect the trimmed endpoint in proxy_url, one SOCKS CONNECT to the origin, exit 0. Pool-line trimming is pinned, but trimmed flag/env URL values are not.
- optional: `--no-proxy --proxies=` with `BLIP_PROXY` set to a bad endpoint, then a direct read; expect exit 0, no proxy_url and no SOCKS accepts. Blank winning lower flags are only pinned as errors without --no-proxy; this composes true with a blank winner.
