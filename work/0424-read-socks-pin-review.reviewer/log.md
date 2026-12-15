---
status: done
---
## State
Range: 5773c2ffbe29b4202ce4291f0e9b07cb2e25006d..13b8f49fa64651f85423cb10096309d465cfd62a
Blocked: -
## Work
- read: work/0424-read-socks-pin-review.reviewer/job.md, /tmp/pi-reviewer-0424-6m4evs8d/diff.patch, internal/cli/read_test.go
## Findings
- none
## Uncovered
- material: `BLIP_READ_PROXIES` pointing at a whitespace-only pool file with no `--proxy`, then `read --allow-private <httptest origin>`; expect exit 2 `invalid_flag` naming `BLIP_READ_PROXIES`, empty stdout and no origin hit. A regression that treats an empty env pool as unselected would fetch directly or through ambient proxies, and only the `--proxies` flag path is pinned.
- material: whitespace-only pool file together with a valid `--proxy socks5://...`, then `read --allow-private <httptest origin>`; expect exit 2 `invalid_flag` for the selected pool, no origin hit and no CONNECT. A "skip empty pool" fallback would silently use the single proxy and reach loopback HTTP.
- material: `http://[::1]:port` through `socks5h://...` without `--allow-private`; expect exit 2 `blocked_target` containing `::1`, zero SOCKS CONNECTs and zero origin hits. The added IPv6 case only covers the allowed path, so an IPv6-specific hole in the private-target guard escapes.
- material: `--proxies` file holding one stalling SOCKS endpoint with an https dead URL, cancelling the request context after `p.stalling`; expect `p.finished` within 2s and exit 4. Request-context preservation could be lost only on the pool-selection dial path; the cancellation loop pins `--proxy` only.
- optional: whitespace-only pool at a distinctively named temp path; `read --allow-private --proxies <path> <origin>` should give exit 2 `invalid_flag` with `invalid --proxies: pool file has no endpoints` and no pool path or whitespace lines in the message. The shared loop checks only `badPool` and `sensitive-user`, so a path leak in this new diagnostic would pass.
