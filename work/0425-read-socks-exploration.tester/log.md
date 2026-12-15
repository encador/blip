---
status: done
---
## State
Base: 2a1fb68507a654e05442cc94f9b89a502c9bbd99
Done: Exercised proxy precedence, pool selection over a stdin multi-read (including redirect and failed entry), direct omission of proxy_url, broken winning env pool with a viable lower source, route toggling, blocked private IPv6 literal, dead-route single failure without direct fallback, and socks5h local name resolution against loopback HTTP and synthetic SOCKS5 fixtures.
Blocked: -
## Work
Fixture: disposable `fixture.py` in scratch served dual-stack HTTP on `[::]:18080` (`/a`, `/b`, `/redir` -> `/a`, `/404`) and two unauthenticated SOCKS5 listeners on `127.0.0.1:19080`/`19081` that only CONNECT to loopback and log ATYP. `pool.txt` had blank/whitespace lines plus `socks5://127.0.0.1:19080` and `socks5h://127.0.0.1:19081`; `bad-pool.txt` had one `http://` line. All fixture processes were killed; ports 18080/19080/19081 had no remaining listeners.

Binary calls (10/10, each `timeout --foreground 15s`, `$S=/tmp/pi-tester-0425-y_z792fj`):
- `printf ... | ./bin/blip read --allow-private --proxies $S/pool.txt --max-chars 2000 -` with `/a`, blank line, `/redir`, `/404`: exit 0; three entries in order; all three carried `proxy_url: socks5://127.0.0.1:19080` including the `http_error` entry; redirect final URL was `/a`; blank stdin line ignored.
- `./bin/blip read --allow-private --max-chars 2000 http://127.0.0.1:18080/a`: exit 0; no `proxy_url`; fixture log showed a direct GET.
- `BLIP_READ_PROXIES=$S/bad-pool.txt BLIP_READ_PROXY=socks5://127.0.0.1:19080 ./bin/blip read ... /a`: exit 2; empty stdout; stderr `{"error":{"code":"invalid_flag","message":"invalid BLIP_READ_PROXIES: bad SOCKS5 endpoint on line 1"}}`; no fixture connection, so no fallback to the viable lower source.
- `... --proxy socks5://127.0.0.1:19080 ... /b`: exit 0; `proxy_url` route A; fixture logged route A CONNECT.
- `... --proxy socks5h://127.0.0.1:19081 ... /b`: exit 0; `proxy_url` route B; fixture logged route B CONNECT.
- `... --proxy socks5://127.0.0.1:19080 'http://[::1]:18080/a'` without `--allow-private`: exit 2; empty stdout; stderr `{"error":{"code":"blocked_target","message":"target http://[::1]:18080/a is a private address"}}`; no fixture connection.
- `... --allow-private --proxy socks5://127.0.0.1:19099 ... /404` (dead route): exit 4; empty stdout; stderr `{"error":{"code":"unreachable","message":"fetching http://127.0.0.1:18080/404: the request failed"}}`; fixture log had no HTTP GET, so no direct fallback.
- `... --allow-private --proxy socks5h://127.0.0.1:19081 http://localhost:18080/a`: exit 0; `proxy_url: socks5h://127.0.0.1:19081`; fixture logged `CONNECT ::1:18080 atyp=4`, showing local name resolution rather than passing the hostname.

## Findings
- Contract ambiguity (unverified intent): a private IPv6 literal target blocked by `--allow-private` policy returned exit 2 with `blocked_target`, while `read --help` defines exit 2 as "bad arguments" and lists exit 5 policy errors without naming destination blocking. Setup: `./bin/blip read --max-chars 300 --proxy socks5://127.0.0.1:19080 'http://[::1]:18080/a'`; observed exit 2, empty stdout, JSON stderr as above, no connection attempt. The help does not state which exit code a blocked target should use, so this is recorded as ambiguity rather than a confirmed discrepancy.

## Not tested
- Multi-read where every URL fails (exit 7), single-URL `http_error` exit 5, and redirect refusal outside the registrable domain.
- Unsupported type, too-large responses, unreadable/nonexistent `--proxies` file, blank-env unsetting, and pool 1 MiB/line-boundary limits.
- Successful allowed-private IPv6 literal read (only refusal was exercised).
- Pool random distribution across draws (only one draw observed) and public destinations or managed commands (prohibited).
