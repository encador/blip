---
agent: architect
milestone: M23
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
---

## Why

M23 only, on `redesign`. This draft succeeds blocked jobs
[0428](../0428-ddg-saved-empty.architect/job.md) and
[0426](../0426-direct-ddg.architect/job.md). Both stopped before implementation:
the only approved empty-query requests returned HTTP/2 202 with challenge
markup, not an empty page. Neither evidence branch contains implementation
to salvage. Do not rerun those preflights. The external Lite fixture pack
records usable organic rows from a 200 and challenge markup from a 202 on one
SOCKS route. Separately, the owner saved `no-results.html` from a manual Lite
search. It has a `.no-results__message` containing an `h1` starting with
`No results found for` and the query in a nested `strong`, with no organic
result markers or known challenge markers. This verifies the saved body shape,
not the original HTTP status or a query guaranteed to return it again.

Make `blip search` work without setup against DuckDuckGo Lite. Keep one
request per invocation, direct by default, with optional explicit SOCKS5.
Preserve independent `read` and remove `doctor`, SearXNG and the managed
stack. The live smoke starts on the host's normal route and can use the
local proxy pool. A run with only recognized upstream challenges can be
inconclusive without blocking delivery when the controlled checks and gate
pass. The application itself neither retries nor switches routes. The Lite
observation supports its result structure, not a guarantee that it
challenges less often on any particular route.

## Do

Two tasks, one milestone. Task 1 makes the direct cutover and removes the
managed stack. Task 2 completes shared proxy routing and runs the live
candidate smoke. The Task 1 close uses controlled checks, not live provider
traffic, so it does not depend on a route the Task 1 candidate cannot use.

**At approval, before dispatch (architect only).** Update `PLAN.md` to point
M23 at this job and state its new acceptance; keep the earlier blocked
attempts as history. Update `DESIGN.md` §§6 and 11 and its introduction
for Lite, the narrow empty-result rule, the wrapper allowlist and the fixed
HTTP 200 challenge diagnostic below. Preserve all other CLI and egress rules,
including exit 3 for empty reads. Append the decision to `DECISIONS.md`,
including that bounded alternate-route attempts and the inconclusive
challenge outcome are acceptance rules only. No contract change or dispatch
is authorized by the draft alone.

### Task 1 — Cut over to DuckDuckGo Lite and delete the managed stack

**Direct search.** Apply DESIGN §§6 and 11 with the fixed endpoint
`https://lite.duckduckgo.com/lite/`. Send one HTTPS GET with `q` as the only
parameter, the existing Chrome navigation profile, verified TLS and HTTP/2
when offered. Enforce the exact HTTPS origin on port 443 and refuse
non-public destination IPs. Use a 1 s connect budget, a 30 s total request
budget, and an 8 MiB decoded-body cap. No search SOCKS until Task 2, no
production endpoint override, no provider abstraction, and no new dependencies.

**Share mechanics, not policies.** Reuse the guarded transport in
`internal/egress/site.go` and `egress.NewBrowserRequest`. Share browser
headers, HTTP/2, checked dialing and disabled ambient proxies. Derive the
read site rule once for its hop checks and transport; preserve its
manual redirects, private-address switch, timeouts and same-origin Referer.
Remove the unused transport timeout argument. Retire instance-only
`NewRequest`, `NewWithTimeout` and test-only legacy `New` when their callers
are gone. Move surviving egress tests to the shared path. Keep the existing
Go TLS/HTTP stack; no shared response/extraction pipeline.

**Lite parsing and fixtures.** Use the observed Lite organic shape:
`a.result-link` in a result row, its following `td.result-snippet` row when
present, and display URL and separator rows that are not results. An absent
snippet stays empty; a skipped result's snippet cannot attach to another
result. Keep the existing text cleanup and caps, but don't send already
HTML-decoded text through the old SearXNG tag stripper/entity decoder.
Recognize `/l/` with `uddg` only on `duckduckgo.com`, `www.duckduckgo.com`
and `lite.duckduckgo.com`, including the observed scheme-relative wrapper
and a Lite-origin-relative wrapper. Decode one wrapper locally, then
validate the destination; never follow it or unwrap other sites' links.

For HTTP 200, explicit challenge structure (`form#challenge-form` or
`.anomaly-modal__modal`) wins over results and empty text and gives exit 5
`invalid_response` with this fixed message:
`DuckDuckGo Lite returned a challenge page`. Otherwise, exit 3 requires no
organic result candidates and a visible message in `.no-results__message`
beginning with `No results found for` followed by nonblank text. Match the
phrase case-sensitively after normalizing whitespace. Do not match text
outside the message container, comments, script/style/hidden text, form
values, or occurrences inside results. Unknown empty layouts remain errors.

Base the empty fixture on the owner's saved Lite page: keep the message
container and `h1` with a placeholder query in the nested `strong`. Serve
it locally as HTTP 200 without claiming that status for the original capture.
Only the reduced fixture may enter the repo; omit the raw body and original
query, forms and tokens, trackers, and unrelated markup. Use only reduced,
redacted cases from the external pack for other fixtures. If any external
file is unavailable, reconstruct from the observed shapes recorded here;
no live empty query or organic capture is required, and the tests never
depend on an external path. Exercise each fixture through the real parser
or CLI before pinning expectations.

| Fixture and action | Expected outcome |
|---|---|
| Positional text with literal punctuation and Unicode, `-` among several words, or a lone `-` with padded stdin | Only the lone `-` reads stdin. One GET to `/lite/` with the intended literal `q`; stdout `query` matches submitted text. No rewriting or interpreting old SearXNG prefixes. |
| Missing or blank query, blank/padding-only stdin, stdin over 64 KiB, or 500 vs 501 runes | Invalid input exits 2 `invalid_flag` before HTTP, no stdout. Accept the 500-rune boundary. |
| Controlled HTTPS offering HTTP/2 and the existing read header/redirect fixtures | Assert received Chrome navigation headers and HTTP/2, no blip UA, no search Referer or cookies, Go-managed compression. Preserve read headers, negotiation and Referer on first hop and redirects. |
| Eleven or more usable organic Lite rows mixed with ads/navigation and unusable links, plus display URL rows and a pagination form | First ten usable organic results in page order. Drop hostless, userinfo-bearing, whitespace/control-bearing, overlong (>4096 runes) and non-HTTP(S) destinations. Unwrap known DDG links locally and preserve a destination with its own query parameters; do not unwrap another host. Do not fetch or submit anything. Exact keys `query`, `results`; each result has `title`, `url`, `snippet`, `truncated`. |
| Organic page with fewer than ten usable URLs; missing snippet before another result; unusable organic row followed by its snippet | Exit 0; no padding or paging; snippets remain with their own rows; the invalid row's snippet does not leak to the next usable row. |
| Nested markup, escaped literal markup, Unicode, ANSI/control sequences, and independent 500 vs 501-rune title/snippet cases | Decode visible text once. Remove ANSI/control characters, cap each field at 500 runes, set `truncated` if either was capped, and emit an empty string for missing snippet. |
| Reduced saved Lite empty-page shape served as HTTP 200, with nested placeholder text and no result candidates or challenge | Exit 3, one-line JSON with the submitted `query` and `results: []`; empty stderr. |
| Measured challenge structure under 200 (alone and mixed with a no-results message or organic result); unrelated 200 layout including the same phrase outside `.no-results__message`; marker only in ignored content; recognizable organic candidates but all URLs unusable, even with the no-results message | Exit 5 `invalid_response` and no stdout. Only the structural challenge gets the fixed challenge diagnostic. Valid organic results are not suppressed by a result title or snippet containing the phrase. |
| Relative, same-host, foreign and malformed-Location 3xx; 202 with challenge markup, 403, 429 or other non-200 non-3xx | Exit 5 `unexpected_redirect` or `http_error` respectively, with no stdout or second request. Report status, not guessed cause or raw Location. Test malformed Location where `net/http` can reject before `CheckRedirect`. |
| Closed connection before headers, stalled response or cancellation, body read error without cancellation/deadline, compressed response over the decoded cap | Exit 4 `unreachable` for transport/deadline/cancellation, 5 `invalid_response` for other body read failures, 5 `too_large` for overflow. No stdout. Pin cancellation both before headers and during the body read. |
| Non-public resolved address, unexpected scheme/host/port, wrong TLS name or untrusted certificate | Refuse the target; never bypass TLS verification. Exit 4 `unreachable` with no payload. |
| Ambient proxy vars, retired SearXNG URL vars and old command-specific proxy env vars point at traps | No settings or traps consulted. No retry, asset request or follow-up. Network errors echo neither query, raw body, nor redirect location. |

**Removal and regressions.**

- Delete `internal/{instance,runtime,state,config}/`,
  `internal/cli/{doctor,doctor_test,instance,instance_test,config_test}.go`,
  `internal/search/{instance,bangs}.go`, and the fake SearXNG in
  `internal/testutil/`. Remove now-unused format negotiation, health probes,
  engine and settings code and tests. Keep `internal/proxyconfig` and the
  read site rule, address checks and SOCKS routing.
- `doctor` and `instance up|down` become unknown commands (exit 2).
  `--url` before the command or after either surviving command, and
  `search --limit`, `-n`, `--urls`, `--time-range`, and `--query` become
  unknown flags (exit 2), without aliases or compatibility diagnostics.
  Help has exactly two sections, each byte-identical to per-command help;
  help and version never dial. Document Lite and the search exit codes;
  leave read proxy help as-is until Task 2.
- Keep the read behavior tests: views, stdin, partial failures, proxy
  precedence and metadata, redirect boundaries and blocked targets. Preserve
  one bounded CLI stdin reader and independent query and URL-list parsing.
  Preserve helpers still needed by `read_test.go` (`stdinOf`; replace
  instance-dependent `isolate` setup). Only remove `--url` from read here;
  change its proxy inputs in Task 2.
- Simplify `task install` to build and copy to the existing Go install
  destination. With disposable `GOBIN` and a sentinel old executable, prove
  it replaces but never invokes the old file. Do not replace the real installed
  CLI. Neither app nor install invokes a runtime, consults managed state,
  or creates/removes old resources. Drop flock and other dependencies only
  if made unused. Remove obsolete runtime/install instructions from
  `AGENTS.md` while keeping the project gate.

**Edit scope.** The removal paths above, remaining `internal/search/`
(including test fixtures in its `testdata/` if needed), `internal/egress/`,
`internal/cli/{cli,cli_test,help,search,search_test,read,read_test}.go`,
`internal/read/fetch{,_test}.go` (transport wiring and wire regressions only),
`Taskfile.yml`, `go.mod`, `go.sum`, `AGENTS.md`. Contract docs are architect
owned. `proxies.txt` is already ignored; never stage or commit it.

**Acceptance.** `task check`; `govulncheck ./...` (report findings and scan
failure, compare with tracked GO-2026-7051); the controlled cases and
disposable install proof above; audit active source/build paths for retired
runtime, URLs, flags, state and settings (excluding historical records and
negative tests). No live DuckDuckGo request, pool access, nerdctl, containers
or old-state access at this boundary.

### Task 2 — Route search through SOCKS5 and share proxy defaults

**Routing.** Add `--proxy` and `--proxies` to search and `--no-proxy` to
both commands. Precedence: `--no-proxy` > `--proxies FILE` > `--proxy URL`
> `BLIP_PROXIES` > `BLIP_PROXY` > direct. `--no-proxy` skips lower-priority
input validation and file reads, not flag syntax checks. `--no-proxy=false`
leaves normal precedence. Direct means the host route, including its VPN.
Use one path in `proxyconfig` to resolve and validate the winning input and
return the selected route. Remove the four `BLIP_{SEARCH,READ}_{PROXY,PROXIES}`
names without aliases. Keep existing pool validation and select one entry
uniformly at random per invocation, without retained state.

Use the existing SOCKS dialer and cancellation handling under the common
transport with search's exact origin rule. Resolve locally, refuse non-public
origin IPs in both modes, send only checked IP literals to SOCKS (including
`socks5h://`), and keep the original HTTP Host, TLS SNI and certificate checks.
Proxy endpoints can be private. DNS, connect and handshake fit the existing
1 s connect / 30 s request budgets. The application still makes at most one
request, with no proxy retry or fallback. Search discloses neither proxy
address nor pool path in its payload or network diagnostics. Preserve read's
existing `proxy_url` behavior.

| Fixture and action | Expected outcome |
|---|---|
| No proxy settings; each flag and shared env var separately; conflicts with unusable lower-priority inputs | Only the winner is consulted. Both commands honor both shared envs and overrides, including single flag vs pool env and pool flag vs single env; a flag overrides only the current invocation. Ignore all four old names. |
| Blank env, empty winning flag, missing/non-regular/oversized/empty pool, invalid line, help with invalid inputs | Blank env is unset. Invalid winning input exits 2 `invalid_flag` without egress or echoing sensitive input; bad pool entry names its line. Help neither opens the pool nor dials. |
| Both commands with `--no-proxy` plus both proxy flags and both env vars, bad pool input and a valid SOCKS trap; repeat with `--no-proxy=false` | True selects the host route without consulting lower inputs or the trap, and direct read omits `proxy_url`; still enforce destination and TLS rules. False uses normal precedence. Malformed flag syntax still fails. |
| Single endpoint and multi-entry pool through local SOCKS with HTTPS/HTTP2, organic success and recognized emptiness | Exactly one selected proxy handles search; a pool test accepts any configured entry. SOCKS receives a checked numeric target on port 443 even for `socks5h://`; origin sees the correct Host, SNI, headers and HTTP/2. Output matches the direct contract. |
| Non-public resolved origin (direct and SOCKS), bad TLS name/untrusted cert, refused or stalled SOCKS connect/handshake and cancellation | Refuse the non-public target before connecting or sending it to SOCKS; never bypass TLS verification. Exit 4 `unreachable` without stdout or endpoint disclosure. No second proxy or direct fallback; assert bounds and cancellation. |
| Redirect from origin over SOCKS; unexpected other host or port | No follow-up; redirect is exit 5, and an out-of-policy authority cannot be reached. |

**Edit scope.** `internal/proxyconfig/`, `internal/egress/`,
`internal/search/` (routing and its tests only), and
`internal/cli/{search,search_test,read,read_test,cli_test,help}.go`.
Update both help sections for the flags and precedence, defining the shared
env settings once in composed help. Preserve all unrelated read behavior
and prior search and help contracts. No added dependencies.

**Acceptance.** `task check`; `govulncheck ./...` on the joined app (report
findings or scan failure; compare with Task 1); controlled routing cases
above and earlier regressions. Run the live acceptance below.

**Live acceptance (Task 2 and milestone close only).** Build with
`task build` and run the candidate on the normal dev VM route, never the
installed CLI. Use the fixed positive query `Go net/http package` for every
attempt. Start once with:

```sh
timeout --foreground 35s ./bin/blip search --no-proxy "Go net/http package"
```

A passing attempt exits 0 with empty stderr and one-line JSON matching the
exact search schema, the submitted query, and 1–10 usable organic URLs.
Do not pin ranking or fetch result URLs. For smoke classification only, a
recognized challenge is `http_error` reporting HTTP 202 (the measured
challenge status), or `invalid_response` with the fixed structural challenge
message. A direct attempt that is neither a pass nor a recognized challenge
fails the smoke. An unexpected exit 3, invalid payload, or a different HTTP
error (including a bare 403 or 429) is not a recognized challenge.

If `./proxies.txt` is absent, record the proxied check as skipped. A present
pool must be a readable regular file, ignored and untracked, within the 1 MiB
pool limit. Run the proxied check if present, even after a direct pass. Use
only listed entries, one at a time, with a private one-entry scratch pool
passed to `--proxies` (no endpoint in command arguments or logs). Keep the
source file read-only. Start with one entry; after a recognized challenge or
proxied exit 4 `unreachable`, try another configured endpoint. Stop on the
first pass, any other failure, or after trying three distinct host/port
pairs (or all available pairs if fewer). Use `timeout --foreground 35s`
per invocation, at most four total per boundary. No persistent harness, VPN
or query change, challenge submission, or other proxy source, provider or
endpoint.

Record the direct and proxied outcomes separately. A direct challenge is
not a direct pass, even if a proxy passes. If the proxied check exhausts its
allowance without a pass, it is inconclusive only if every proxy attempt
returned a recognized challenge. A present but unusable pool, a terminal
non-challenge error, or exhaustion with a proxied `unreachable` and no pass
fails the smoke. If no route passes, but the direct check and all attempted
proxy checks were challenged (or the pool was absent), record `live smoke
inconclusive: upstream challenge`; do not claim live success. A recognized
challenge that leaves a route unverified does not block acceptance as long
as the required controlled checks and project gate pass.

The only authorized remote HTTP origin is DuckDuckGo Lite. SOCKS attempts
may connect to their selected configured endpoints; keep local DNS and the
normal TLS/address policy. Record route class, attempt count and redacted
status/diagnostic only. Never record endpoints, exit IPs, bodies or tokens.
Delete private scratch afterward. Controlled tests, not the live smoke,
prove the CLI's one-request behavior, pool selection and lack of fallback.

## Read

- `PLAN.md` M23, `DESIGN.md` §§3–7 and 11, `AGENTS.md`, `Taskfile.yml`.
- [Prior 0428 log](../0428-ddg-saved-empty.architect/log.md); runner evidence
  `git show 10f1fa6:work/0429-ddg-cutover.runner/log.md` and
  `git show e916861:work/0427-ddg-cutover.runner/log.md`.
- Fixture sources: `/home/pi.guest/plans/blip/fixtures/README.md` and its
  `lite-*.html` reconstructions for organic and challenge shapes; the separate
  `/home/pi.guest/plans/blip/fixtures/no-results.html` is the owner's unredacted
  Lite empty-page capture. The draft records the relevant structure so these
  local files are not prerequisites.
- `internal/cli/{cli,search,doctor,help,read}.go`, `internal/search/`,
  `internal/egress/`, `internal/proxyconfig/`, and neighboring tests.

## Done when

Both runner tasks are audited. At milestone close, `task check` passes and
the live smoke has no blocking outcome under the rules above. Record each
route as passed, challenged/inconclusive, or skipped for a missing pool;
never report a challenge as a live pass. `PLAN.md` marks M23 done. Help and
DESIGN describe DuckDuckGo Lite search and independent reads; earlier records
remain intact.

## Stop if

The task cannot deliver the controlled cases or project gate within scope,
the bounded live smoke has a blocking failure under its stated rules, or
delivery needs a different approved contract. Recognized upstream challenges
alone do not block. The empty-page case uses a reduced local fixture, not a
fresh capture. Do not add live no-results attempts or extend the proxy attempt
allowance.
