---
status: done
---
## State
Base: d474a18fd6c71e84a5b6d608d699e0695c5f6e00
Done: 14 planned scenarios against the candidate CLI inside `unshare -Urnm` with only the synthetic lab (route labels A/B/refuse; fixture hosts read.fixture.test / lite). Checked direct, flag, env, pool and --no-proxy precedence; winner-only validation; no fallback after a refused SOCKS endpoint; search organic/empty/challenge exits 0/3/5; bad pool line 2; help over invalid config; read same-site redirect; proxy_url on proxied entries (including mixed errors) and absent on direct entries.
Blocked: -
## Work
- Setup: job's unshare block; clean `lab/` per run; artifact `/tmp/0438/candidate/bin/blip`; every invocation bounded `timeout --foreground 8s`; stdout/stderr captured separately; counts sampled after 200 ms (retry until valid JSON); endpoint/pool-path leak checks done by local equality only.
- Route/precedence results (counts deltas): BLIP_PROXY=P -> A; --proxy Q over BLIP_PROXY=P -> B; --proxies P over --proxy Q -> A; BLIP_PROXIES=Q over BLIP_PROXY=P -> B (3/3 repeats); --proxies {P,Q} over BLIP_PROXY=refuse -> success, picked A once and B once; --no-proxy with refuse proxy + unreadable pool file -> direct, origin=1/wire=1, proxy=refuse=0; refuse alone -> exit 4, refuse=1, origin=0/wire=0 (no fallback).
- Search: organic exit 0 (2 results, keys query/results); `recognized-empty` exit 3 (results []); `recognized-challenge` exit 5 (single-line stderr, code invalid_response); 1 wire request per proxied search; no proxy_url key; no A/B/refuse token, pool path or pool-file string in stdout or stderr.
- Pool: bad endpoint on line 2 -> exit 2, invalid_flag, message names "line 2", does not echo the line value, endpoint or pool path.
- Read: direct `read-start` + `/missing` -> exit 0, 2 entries, content 163 chars, final_url ends `/read-final`, both entries omit proxy_url, missing entry http_error; proxied `read-start` -> exit 0, proxy_url=B, same redirect/content; proxied mixed -> exit 0, both entries proxy_url=B, missing entry http_error; one proxy connection, wire 2/3.
- Help: `--help` with invalid --proxy and unreadable --proxies -> exit 0, usage text on stdout, zero origin/wire/proxy counts.
- Clean 10-case pass counts reconcile exactly: origin_tcp=7, proxy_a=2, proxy_b=4, refusing_proxy=1, wire_http=10 (5 searches + 2 + 3 redirect/mixed read requests; 6 proxied invocations, 1 connection each).
- Execution count: 32 CLI invocations (14 distinct cases; 22 valid executions, 10 invalidated by stale lab state) plus 3 contract-reading `--help` invocations (no network). Above the 14-invocation plan because the stale-state and counter-attribution reruns were needed; no further runs.
- Cleanup: scratch outputs and lab fixtures removed.
## Findings
- incidental: reusing the scratch directory without clearing `lab/` leaves the previous run's `counts.json`/`lab.env`; the documented readiness loop (`test -f lab/counts.json`) then passes before the new lab publishes, so the shell sources the prior run's random proxy ports. Proxied invocations failed exit 4 `unreachable` in ~5 ms with zero proxy/refusing counts while direct search still worked; after `rm -rf lab` the same cases succeeded. Job setup/scratch hygiene, not artifact behavior. Reproduced: yes (one 10-case pass invalidated, then clean rerun).
- No candidate-behavior discrepancy observed.
## Not tested
- `--no-proxy=false` normal-precedence path.
- Flag-syntax errors under `--no-proxy`/`--help`, and an invalid single `--proxy` value (only a bad pool line was exercised).
- Pool parsing edges: blank lines, surrounding whitespace, empty pool, >1 MiB.
- Single-URL read 404 exit 5 (mixed-entry http_error was covered).
- Refused or cross-site redirect handling (only the permitted same-site redirect was exercised).
- Search empty/challenge pages through a proxy.
- BLIP_SEARCH_*/BLIP_READ_* per-command overrides.
