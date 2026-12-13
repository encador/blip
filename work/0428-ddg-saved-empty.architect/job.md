---
agent: architect
milestone: M23
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
---

## Why

M23 only, on `redesign`. This successor replaces blocked job
[0426](../0426-direct-ddg.architect/job.md). Runner 0427 measured HTTP/2 200
with ten usable destinations from the direct organic query, but HTTP/2 202
with challenge markers and no no-results HTML from the synthetic query
(`task/0427-ddg-cutover` at `e916861`). There is no implementation to
salvage. Keep direct live success and the existing no-results semantics.
Change only the fixture evidence allowance: Task 1 starts with one new,
bounded direct no-results request in private `/tmp` scratch. Use its
response only if it actually establishes a no-results fixture.

Make `blip search` usable without setup via one DuckDuckGo HTML request.
Search and read are direct by default and share optional SOCKS5 environment
defaults with per-command flag overrides. Preserve read fetch and output
behavior. Remove `doctor` and all SearXNG and managed-runtime behavior.
There are no current users to migrate or old CLI contracts to emulate. A small search is the
endpoint check. The new CLI and install task do not inspect or clean up old
resources.

## Do

Two tasks, one milestone. After Task 1, search works directly and the
managed app surface is gone. Task 2 completes the proxy contract on that
base. This intermediate integration point is not milestone delivery.

### Task 1 — Cut over to direct DuckDuckGo and delete the managed stack

**Direct search.** Apply DESIGN §§6 and 11. Use the fixed
`https://html.duckduckgo.com/html/` endpoint, verified TLS and the
existing `egress.NewBrowserRequest` Chrome navigation profile. Require
exact HTTPS origin and port, and refuse non-public destination IPs. Search
emits JSON only, with up to ten usable results from one page. Do not pad,
page, follow redirects, or fetch result URLs. No search proxy routing until
Task 2; no new dependencies, provider abstraction or production endpoint
overrides for tests.

**Share mechanics, keep command policies separate.** Reuse the transport
under `internal/egress/site.go` for the direct search route instead of
adding another transport stack. Share HTTP/2 negotiation, checked dialing
and disabled ambient proxies. Keep search's exact origin and `read`'s
site rule, manual redirects, address-policy switch and same-origin Referer
separate. Derive the read site rule once for use by both its hop checks and
transport. Keep the existing read timeout behavior; remove the unused
transport timeout argument rather than suggesting it sets a deadline.
Retire the instance-only `NewRequest`, `NewWithTimeout` and test-only
legacy `New` path once callers are gone. Move still-relevant egress cases
to the surviving path; remove just the old instance-wire assertions.
Use the existing Go TLS/HTTP transport, not an alternate fingerprint
stack. No generalized fetch/extraction interface: response limits and
classification, DDG parsing, and read extraction/views stay separate.
Keep result text cleanup, but don't pass already-decoded result text back
through the old SearXNG HTML-string sanitizer: escaped literal markup
must not be stripped or decoded a second time.

Cover the following at the search-package or CLI boundary using measured
HTML shapes and controlled HTTP responses:

| Fixture and action | Expected outcome |
|---|---|
| Positional query with literal punctuation and Unicode, a `-` among multiple query words, or `blip search -` with padded stdin | Only the lone `-` argument selects stdin. One GET to `/html/` with the intended `q` as its only parameter; stdout `query` is the submitted text. Do not interpret old SearXNG prefixes. |
| Missing or blank positional query, blank/padding-only stdin, stdin over 64 KiB, or 500 vs 501 runes | Invalid input exits 2 `invalid_flag` before HTTP, empty stdout; the 500-rune boundary is accepted. |
| Direct search against controlled HTTPS offering HTTP/2; existing read header/redirect fixtures | The server sees the documented Chrome navigation headers and negotiated HTTP/2. Search sends no blip UA, `Referer` or cookie. Compression stays Go-managed. Existing read first-hop/redirect headers, HTTP/2 and Referer behavior remain unchanged. Assert what the fixture receives, not just what the shared constructor returns. |
| At least eleven usable organic results mixed with ads/navigation and unusable destinations; direct and measured DDG-wrapped URLs | Return the first ten usable organic results in page order, filtering ads, navigation and invalid destinations before counting to ten. Decode known wrapper URLs locally without fetching them. Drop hostless, userinfo-bearing, overlong and non-HTTP(S) URLs. Exact JSON keys `query` and `results`; result keys `title`, `url`, `snippet`, `truncated`. |
| An organic results page with fewer than ten usable URLs | Exit 0 with all usable results, in page order; no padding or second request. |
| Nested markup, literal escaped markup, Unicode, ANSI/control sequences, missing snippet and long title/snippet | Visible text decoded once, control/ANSI sequences removed, each field capped at 500 runes, `truncated` true if either was cut, missing snippet empty. |
| Recognized no-results page | Exit 3; JSON `results: []`; no error. |
| HTTP 200 challenge, unrelated HTML, missing recognizable content, or recognizable organic cards but all URLs unusable | Exit 5 `invalid_response`, not exit 3; no stdout. |
| Relative, same-host, foreign, and malformed-Location 3xx; 202, 403, 429 or other non-200 non-3xx | Exit 5 `unexpected_redirect` or `http_error` respectively, no second request and no stdout. Report status, not guessed cause or raw Location. Standard Go clients can reject a malformed Location before invoking `CheckRedirect`; verify the behavior at the boundary. |
| Closed connection before headers, stalled response or cancellation, body read failure without cancellation/deadline, compressed response over the 8 MiB decoded-body cap | Exit 4 `unreachable` for transport/deadline/cancellation, 5 `invalid_response` for other body read failure, 5 `too_large` for overflow; no stdout. Pin cancellation while reading the body as well as before receiving headers. Keep 1 s connect / 30 s total request budgets. |
| Non-public address returned for the fixed origin, unexpected host or port, wrong TLS name or untrusted certificate | Refuse the invalid address or authority; never bypass TLS verification. Exit 4 `unreachable` with no payload. |
| Ambient proxy vars, retired SearXNG URL vars and retired command-specific proxy env vars point to traps | Search ignores those settings. No cookie, asset request, retry, follow-up or fallback on failure. Network error text never echoes the query, raw body, or Location. |

**Removal and regressions.**

- Delete `internal/{instance,runtime,state,config}/`,
  `internal/cli/{doctor,doctor_test,instance,instance_test,config_test}.go`,
  `internal/search/{instance,bangs}.go`, and the fake SearXNG in
  `internal/testutil/`. Remove the old format negotiation, health probes,
  engine and settings logic, and corresponding test cases. Delete leftover
  code only used by those paths. Keep `internal/proxyconfig` and the read
  site rule, DNS/address checks and SOCKS routing.
- Plain `doctor` and `instance up|down` become unknown commands (exit 2).
  `--url` before the command and after either surviving command, and
  `search --limit`, `-n`, `--urls`, `--time-range` and `--query` become
  unknown flags (exit 2). No aliases or compatibility diagnostics.
  Composed help contains exactly the surviving command sections with
  byte-identical per-command help. Help and version never dial. Simplify
  dispatch to the surviving commands without a framework or config router.
  Document the fixed search endpoint; keep read proxy help as-is in Task 1.
- Keep the existing read behavior tests, adapting shared helpers as needed.
  In particular, `internal/cli/read.go` uses `readCappedStdin` and
  `read_test.go` uses `stdinOf` and the old state-backed `isolate` helper.
  Keep one bounded stdin helper in `internal/cli`; query and URL-list
  interpretation stay command-specific. Keep coverage of read views,
  stdin, partial failures, proxy precedence and metadata, redirect
  boundaries and blocked targets. Reject `--url` for `read`, but preserve
  existing read proxy configuration and all other read behavior until Task 2.
- Simplify `task install` to build and copy to the existing Go install
  destination. With a disposable `GOBIN` and a sentinel old executable,
  prove install replaces the file without running it. Do not replace the
  real installed CLI. Neither app nor install invokes any runtime,
  consults managed state, or creates/removes old resources. Drop flock
  and only dependencies rendered unused. Remove obsolete runtime and
  install teardown instructions in `AGENTS.md`; retain the project gate.

**Edit scope.** The source and test directories named above,
`internal/cli/{cli,cli_test,help,search,search_test,read,read_test}.go`,
the remaining `internal/search/` files, `internal/egress/` (shared guarded
transport and tests), `internal/read/fetch{,_test}.go` (transport wiring
and wire regressions only; no read-policy or extraction changes),
`Taskfile.yml`, `go.mod`, `go.sum`, `AGENTS.md`.
Contract docs stay with the architect. The pool ignore entry was committed
with job 0426 (`d1ebaf8`); never stage or commit `proxies.txt`.

**Acceptance.** `task check`; `govulncheck ./...` (report findings and
failures and compare with the tracked GO-2026-7051); the controlled cases
and disposable install proof above; audit live source/build paths for
retired runtime, URLs, flags, state and settings (exclude historical
records and negative test cases). No nerdctl, container, or old-state
access in live acceptance.

**One direct no-results sample (Task 1 preflight).** Before implementation,
fixture freeze, or the optional organic sample, make one HTTPS GET to the
fixed `https://html.duckduckgo.com/html/` endpoint with the synthetic
literal `"blipm23qzvpxkxnrtwhfydsg"` as `q`, including its quotes. Use the
same §11 navigation profile and Go transport as search, on the host's
normal route. No SOCKS or ambient proxy, redirects, cookies, alternate
query, profile, route, VPN change, or retry. Bound the request to 30 s
(1 s connect, 8 MiB decoded body). Use private scratch under `/tmp`, not
repository files, for the raw response. Record capture date, origin,
status, and structural evidence without logging the body.

Require HTTP 200 with explicit no-results markup, no organic result
cards, and no challenge markers. If the request fails, or the response
cannot establish this shape, stop. Do not guess the marker or classify a
challenge as no results.

Keep only a reduced, redacted fixture in the tests: preserve the
distinguishing structure while removing original query text, form
tokens, cookies, tracking data and unrelated content. Record provenance
and the structural assertion, not the original body. Remove raw capture
scratch once the redacted evidence is recorded. Measure the reduced fixture
through the real parser before pinning it. It still must return exit 3;
challenge, unrecognized and unusable pages still fail.

**Optional organic sample (Task 1 only).** Use runner 0427's measured
organic evidence first. If it lacks the markup needed to pin the result
fixture, take at most one bounded direct HTTPS sample from the fixed
endpoint with `Go net/http package`. Use the same §11 navigation profile
and Go transport as search. No alternate profile, proxy, redirect, cookie,
endpoint or retry. Bound it to 30 s (1 s connect, 8 MiB decoded body);
record status and structural evidence, not a body dump. This is not a
substitute for the required live candidate check at task close.

At Task 1 close, run `task build` and one
`timeout --foreground 35s ./bin/blip search "Go net/http package"`.
Search is direct-only at this boundary. Require the same exit, payload,
and time bounds as the live acceptance below. Do not read the pool or
run the proxied check in Task 1.

### Task 2 — Route search through SOCKS5 and share proxy defaults

**Search routing and shared defaults.** Move `--proxy` and `--proxies` to
`search` and add `--no-proxy` to both commands. Precedence is `--no-proxy` >
`--proxies FILE` > `--proxy URL` > `BLIP_PROXIES` > `BLIP_PROXY` > direct.
`--no-proxy` skips validation of all lower-priority proxy inputs and does
not open the pool. Flag syntax is still parsed normally; `--no-proxy=false`
uses normal proxy precedence. Direct requests continue to use the host's
route (including its VPN) and retain all security checks.

`BLIP_PROXIES` names a pool file; `BLIP_PROXY` carries one SOCKS5 URL. Use
one shared path in `proxyconfig` that resolves inputs, reads and validates
the winning source, and returns one selected endpoint or direct. The CLI does not need the old distinction
between a provisioned source and its active routing. Remove the old
`BLIP_{SEARCH,READ}_PROXY` and `BLIP_{SEARCH,READ}_PROXIES` environment
names without aliases. Reuse the existing SOCKS dialer and cancellation
handling under the shared transport, with search's exact origin rule.
If a pool wins, draw one entry uniformly at random per invocation, without
retaining state or sharing the selected endpoint.
Use local DNS, reject non-public origin addresses in both modes, and
send only checked IP literals to SOCKS (also for `socks5h://`). The proxy
endpoint can be private. Preserve target hostname for HTTP Host, TLS SNI
and certificate verification. Proxy connect, DNS and handshake fit the
1 s connect and 30 s total request budgets. Keep the same one-request
and output contracts on both routes; no proxy address or file path in
the search payload or network error text.

Cover routing with controlled DNS, HTTPS and SOCKS fixtures, not the real
pool in the ordinary test suite:

| Fixture and action | Expected outcome |
|---|---|
| No proxy settings; each flag and shared environment variable individually; conflicting settings with unusable lower-priority inputs | Direct with no input; otherwise only the winning source is consulted. Cover both flags, both env vars, single-URL flag versus pool env, and pool flag versus single-URL env. Validate on both commands that shared settings apply, a flag overrides only the current call, and the four old proxy env names are ignored. |
| Blank env, empty winning flag, missing/non-regular/oversized/empty pool, invalid endpoint in a pool; help with invalid proxy input | Blank env is unset. Invalid winning inputs exit 2 `invalid_flag` without egress or echoing sensitive input; a bad pool entry names its line. Help does not open the pool or dial. |
| On both commands, set `--no-proxy` alongside both proxy flags and shared env settings, including a missing or malformed selected pool and a valid SOCKS trap; then test `--no-proxy=false` | With `--no-proxy`, only the direct origin is reached. No pool is opened, no proxy input is validated, no trap is contacted, and direct read output omits `proxy_url`. Destination and TLS policy still apply. False leaves normal precedence in effect. Malformed flag syntax still fails as usual. |
| Single endpoint and multi-entry pool through synthetic SOCKS, with HTTPS offering HTTP/2, 200 success and recognized emptiness | Exactly one selected endpoint handles the search; a pool case accepts any configured entry. SOCKS sees a checked numeric address for the fixed origin on port 443, including for `socks5h://`. The origin sees the correct Host and TLS SNI, the same navigation profile as direct search, and HTTP/2 negotiation. Output is identical in shape to direct mode. |
| Non-public IP returned for origin (direct and via SOCKS), wrong TLS name or untrusted cert, proxy connection or handshake failure, stalled handshake and cancellation | Refuse non-public origin IPs before connecting or sending them to SOCKS; never bypass TLS verification. Exit 4 `unreachable` with no payload or proxy endpoint disclosure. No second proxy or direct fallback; assert bounds and cancellation. |
| Redirect from the origin over the proxy; unexpected other host or port for the search transport | No follow-up request; redirect is exit 5. Egress policy does not allow the foreign host or port. |

**Edit scope.** `internal/proxyconfig/`, `internal/egress/`,
`internal/search/` for routing only, and
`internal/cli/{search,search_test,read,read_test,cli_test,help}.go`.
Update both help sections for the flags and precedence; define the shared
environment settings once in the composed help. Preserve the two command
sections, non-dialing help/version, the search JSON, and read behavior
outside the planned proxy input changes. Do not add dependencies.

**Acceptance.** `task check`; `govulncheck ./...` on the joined app (report
findings or scan failure and compare with Task 1); the controlled routing
cases above, retaining the earlier direct and read regressions. Run the
required direct and conditional proxy checks below.

**Live acceptance (Task 2 and milestone close).** From the repository
root, run `task build` and always run the direct check once:

```sh
timeout --foreground 35s ./bin/blip search --no-proxy "Go net/http package"
```

If `./proxies.txt` is absent, record `proxies.txt missing at repository
root; skipped live proxy check.` Do not look elsewhere or run another live
search. The missing file does not block acceptance; controlled SOCKS
coverage is still mandatory.

If `./proxies.txt` is present, require it to be a readable regular file,
ignored and untracked, and run the proxied check once. A present file that
does not meet those conditions is a failed prerequisite, not a skip.

```sh
env -u BLIP_PROXY BLIP_PROXIES=./proxies.txt timeout --foreground 35s ./bin/blip search "Go net/http package"
```

Every live check that runs must exit 0 with empty stderr and the exact
one-line JSON shape containing one to ten usable organic destinations.
The direct check uses the host's normal network route; do not alter the
VPN or change exit nodes to make it pass.
Neither check pins ranking or fetches result URLs. The proxied check uses
one pool entry and proves only a sample; controlled tests prove routing
and no fallback. Keep the pool read-only. Do not stage it, reproduce
endpoints or exit IPs, or run a pool sweep. Preserve status and redacted
failure evidence only. The fixed DuckDuckGo HTML origin and, when used,
the one selected SOCKS endpoint are the only authorized destinations.

## Read

- `DESIGN.md` (§6 search rules and §7 read guarantees), `PLAN.md`,
  `AGENTS.md`, `Taskfile.yml`.
- Prior direct evidence: `git show e916861:work/0427-ddg-cutover.runner/log.md`.
- `internal/cli/{cli,search,doctor,help,read}.go`, `internal/search/`,
  `internal/egress/`, `internal/proxyconfig/` and neighboring tests.

## Done when

Both runner tasks are audited. At milestone close, `task check` and the
direct live check pass; the proxied live check passes if `./proxies.txt`
is present, or the missing-file skip is recorded. PLAN marks M23 done.
Help and the contract describe one stateless DuckDuckGo HTML search
client and independent page reads. Historical decisions and milestone
records remain.

## Stop if

The one direct no-results attempt does not establish genuine no-results
HTML; there is not enough organic evidence after the bounded allowance;
a required live search fails; or delivery would need to change the approved
contract. Record the result and stop. Do not repeat the empty query, add
retries, change the VPN, select another proxy, or use a second provider.
