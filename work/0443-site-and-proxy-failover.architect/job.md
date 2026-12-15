---
agent: architect
milestone: M24
files:
  - internal/cli/search.go
  - internal/cli/search_test.go
  - internal/cli/help.go
  - internal/cli/cli_test.go
  - internal/cli/read.go
  - internal/cli/read_test.go
  - internal/proxyconfig/config.go
  - internal/egress/site.go
  - internal/egress/egress_test.go
  - internal/search/search.go
  - internal/search/search_test.go
  - internal/read/fetch.go
  - internal/read/fetch_test.go
---

## Why

Reject unsupported `site:` searches locally with a clear diagnostic and
help text. The owner reported HTTP 202 on these queries; M23 also recorded
202 on an ordinary query. That does not establish why DuckDuckGo challenged
a request or that it challenges every `site:` query. No live challenge
reproduction is needed.

When a proxy pool wins, let both commands recover from network failures
while reaching a proxy or making a request through it, and from HTTP error
statuses and challenges: the M23 close recorded HTTP 202 on the first
proxied attempt and a successful search through a different endpoint, so
those outcomes are exit-dependent in practice — one observation, not proof
of a pattern, and no live challenge reproduction is needed. Rotate on
explicit SOCKS CONNECT rejection and TLS verification failure too, but not
on route-independent local refusals: read's site rule, the
private-address guard, redirect refusals and local target DNS resolution
happen before or independently of the proxy, so another endpoint repeats
the same refusal and only discloses the refused destination further. The
rule is one principle: rotate only on failures a different exit endpoint
could realistically solve, never on local check refusals no exit can
change. Retry only the failed GET, not a completed response. Preserve proxy
precedence, the fixed search origin, read's named-site and redirect
rules, verified TLS, destination checks, total time budgets, and output
schemas and exit codes.

## Do

One milestone, two tasks. Before dispatch, mark M24 open in `PLAN.md` and
freeze the approved rules in `DESIGN.md` §§4, 6, 7 and 11 (including any
related overview wording); append a `DECISIONS.md` entry. The draft alone
does not change the contract or authorize implementation.

### Task 1 — Reject the `site:` search operator locally

In CLI query validation, after existing stdin, blank-query and size checks
and before resolving proxy settings, reject any whitespace-delimited field
that starts with `site:`, case-insensitively, including after one leading
`-`. A bare `site:` is rejected too. Use the same test for a query joined
from argv or read from stdin. Do not search for substrings inside other
words or URLs, and do not add a query grammar, toggle, provider change or
new error code. Exit 2 `invalid_flag`, empty stdout, and one stderr JSON
error with the fixed message `specifying a site with site: is not supported`.
Do not echo the query or site value. Keep this policy in one removable
validation check and one line of composed search help. All other accepted
queries still go through unchanged.

| Fixture and action | Expected outcome |
|---|---|
| Positional `site:example.org` alone, after a word, mixed case, or bare; exclusion `-site:example.org` after `--` | Exit 2 with the fixed diagnostic; empty stdout and no DNS, SOCKS or HTTP. A missing winning proxy file still gives the query diagnostic, not a proxy error. |
| `search -` with padded or multiline text, with `site:` beginning a field after a tab or newline | Same rejection without inspecting the winning proxy input; over-cap stdin and overlong queries keep their existing diagnostics. |
| Ordinary text containing `website:`, `on-site:`, or a URL with `site:` inside its path | Pass the new check and reach existing proxy validation; use a missing pool to prove this without egress. |
| Search and top-level help with invalid proxy values and a trapped endpoint | Exit 0, empty stderr, no egress or pool read. The search section states that specifying a site with `site:` is unsupported, and the same section appears verbatim in top-level help. |

**Edit scope.** `internal/cli/{search,search_test,help,cli_test}.go` only.

**Acceptance.** `task check` and the controlled CLI cases above. No live
provider traffic, no access to the user's pool, and no changes to `read`
or the search transport.

### Task 2 — Rotate a pool on network, status, challenge, and proxy-attributable failures

Keep flag and env precedence and full validation of the winning input.
For `--proxies FILE` or `BLIP_PROXIES`, select randomly without replacement
from distinct proxy addresses: one initial endpoint plus at most three
alternates for the entire invocation. Treat `socks5` and `socks5h` spellings
of the same host and numeric port as the same endpoint, also ignoring DNS
case and equivalent numeric port or IP spellings; do not resolve names for
deduplication. Keep the first trimmed spelling for reporting. Fewer distinct
endpoints means fewer attempts; do not cycle. Single `--proxy` / `BLIP_PROXY`
and direct modes do not gain retries.

Advance on a proxy address resolution or connection failure, when a
network failure interrupts a request through that proxy, on an explicit
SOCKS CONNECT rejection, on a TLS verification failure, on a terminal
HTTP error status — including search's HTTP 202 challenge and read's
4xx/5xx answers — on search's unexpected redirect from the fixed origin,
or, for search, on any 200 the parser cannot use, recognized challenge
form or unrecognized markup alike. The network class covers refused connections, resets,
premature closes and transport timeouts (if time remains), whether during
SOCKS negotiation, TLS I/O, before response headers, or during transfer of
an otherwise successful response body. Only retry a body failure when the
transport identifies a network interruption (for example, an incomplete
HTTP body with a known length); malformed compression or a decoding error
is not by itself a network failure. Do not infer eligibility from the
final `unreachable` code or from error text: the transport must classify
each failure.

Do not rotate on a local target DNS failure, a destination or redirect
refusal (the site rule or the private-address guard — read's allowed
redirects are followed, not errors), an exceeded size bound, an
unsupported content type, or an extraction outcome. These are
route-independent local decisions or properties of the answer: another
endpoint repeats the same outcome and only discloses the refused
destination further, and an oversized body is not plausibly exit-dependent
while its retry would re-download up to the full cap through every
alternate. Every other detected external error rotates — search's whole
`invalid_response` class rotates as one kind, accepting that an upstream
markup change, which every exit answers identically, costs up to four
bounded attempts before the same honest error (owner decision
2026-12-14: recovery coverage outweighs that cost). Do not change HTTP
202 classification in either command — an exhausted rotation reports the
last attempt's existing classification, and a status that terminated its
attempt still controls even if that attempt's body would also have failed
to read. The retry decision uses the parser's classification kinds, not
matched error text. No direct fallback or other CAPTCHA detection
changes.

Retry only the failed GET: the same Lite query for search, or the current
hop of the current URL for read. A read retry does not replay earlier
redirects or completed URLs, clear the hop count, or change the Referer
rule. Keep using the current proxy for later fetches until a qualifying
failure advances the pool. All qualifying failure classes draw from the
same three alternates; a challenge gets no separate retry budget. Later
URLs share the remaining rotation budget; once it is spent they still run
on the last selected endpoint, with no further switching. Keep existing same-proxy transport behavior for modes
without a pool and preserve read's same-proxy address iteration.

Keep one 30 s request budget for search and one 30 s chain budget per
named read URL, including every retry and redirect. Each new connection
still has at most the existing connect budget (1 s search, 5 s read),
clipped to time remaining. Stop on caller cancellation or expiry of the
whole request/chain budget; do not start another attempt just because an
expired context surfaced as a network error. Apply the existing local
resolution, destination checks, numeric SOCKS targets and TLS verification
on every attempt.

Share pool selection and the retry decision where possible, not a combined
search/read fetch pipeline. Both help sections should describe the pool's
retry limit and say detected external errors — HTTP error statuses,
challenges, and unusable search pages — are retried through pool
alternates, while local policy refusals and oversized bodies are not.
Preserve the exit taxonomy and terminal diagnostics; report the last
attempt's existing error if retries are exhausted. For proxied `read`, keep
`proxy_url` on each emitted entry, including per-URL errors: report the
endpoint selected when that entry completes, without rewriting earlier
entries. Direct entries still omit it. Search gains the same field on its
envelope: `proxy_url`, present only when proxied, naming the endpoint
whose attempt completed the response. Both commands also add
`proxy_rotations`, always present on stdout payloads (0 = none), counting
pool advances during that payload's own fetch — search's whole request,
read's one entry — so a read invocation's total is the sum across entries.
Direct and single-proxy modes report 0. Both help sections document the
two debug fields; stderr error bodies keep their existing shape with no
addresses. No dependencies, persistent state, or production test flags.

| Fixture and action | Expected outcome |
|---|---|
| Deterministically ordered unreachable proxy or premature close during SOCKS/TLS I/O, followed by a working proxy | Rotate and complete the GET; a single explicit proxy or direct invocation does not acquire alternate-route behavior. |
| First proxy tunnels the GET, then connection closes before response headers; repeat with a successful status whose uncompressed body is cut off before the announced length, and a working alternate | Both commands retry the same GET. A fresh response is returned; incomplete content is not emitted. Confirm the retry happened after proxy TCP success. Malformed compressed data without a demonstrable network failure does not rotate. |
| Multi-URL read: first URL succeeds, next URL returns an allowed redirect, then that hop has a network failure; following URLs then succeed | Retry only the failed hop via the alternate; preserve redirect limit, hop policy and Referer. Completed URL and earlier redirect are not replayed; `proxy_url` in each entry names the route selected when it completed. |
| Five or more distinct proxy addresses that all immediately fail; repeat with a pool that reduces to one or two addresses after duplicates, scheme aliases and equivalent spellings | With time remaining, try exactly four distinct endpoints for the larger pool and exactly the available distinct endpoints for the smaller pool. No direct egress or return to discarded endpoints. Later URLs do not get new alternate routes; existing per-URL errors and aggregate exit 7 remain. Inspect sampling without relying on random ordering or a lucky draw. |
| Explicit SOCKS CONNECT rejection, or a wrong TLS name or untrusted certificate through a responding proxy | Rotate to the next distinct endpoint and retry the same GET; destination checks and TLS verification are not weakened on any attempt. |
| Local target DNS failure, private destination, or blocked redirect | Preserve the existing terminal outcome without rotation or weakening checks; no proxy contact for an initially refused IP. |
| Search 202, 403, 429 or 503 and read's terminal HTTP statuses, each followed by a working alternate | Rotate and retry the same GET on the next distinct endpoint; on exhaustion report the last attempt's existing classification and payload. Also serve an HTTP error with a truncated body; its status still controls the retry decision. |
| Search 200 that is a recognized challenge page or unrecognized markup, and search's unexpected redirect from the fixed origin; each followed by a working alternate | Rotate and retry the same GET on the next distinct endpoint; on exhaustion report the last attempt's existing classification. A markup change repeats across all four attempts and still ends in the existing error. |
| Recognized empty search page, read extraction outcome, or unsupported content type | No rotation; honest answers or properties of the target, not exit-dependent errors. Read has no special CAPTCHA handling. |
| Oversized body — search past the 8 MiB cap, read past the 5 MiB cap | No rotation; not plausibly exit-dependent, and a retry would re-download up to the full cap through every alternate. |
| Rotated search and rotated read entries, plus direct and single-proxy runs | Search envelope carries the winning `proxy_url` and `proxy_rotations`; read entries carry per-entry counts that sum to the invocation total; single-proxy shows `proxy_url` with 0 rotations, direct omits `proxy_url` with 0. |
| Cancel during a stalled attempt, and exhaust the original overall budget during a retry sequence | Do not start a later retry once canceled or out of time. Preserve the overall deadline, rather than giving a fresh 30 s per endpoint. |
| `--proxy`, `--no-proxy`, pool flag and pool env, plus conflicting invalid lower settings | Only a winning pool can rotate. Existing input precedence, errors, help composition and direct metadata remain intact. |

**Edit scope.** `internal/proxyconfig/config.go`, `internal/egress/{site,egress_test}.go`,
`internal/search/{search,search_test}.go`, `internal/read/{fetch,fetch_test}.go`,
`internal/cli/{search,search_test,read,read_test,help,cli_test}.go`. Use the
existing package-boundary and CLI fixture idioms. Reuse existing local SOCKS
and Lite fixtures; do not add a production origin or DNS override.

**Acceptance.** `task check` and the controlled cases above. On the built
candidate, prove for each command that a network failure after a proxy
accepts TCP can rotate, an HTTP error status or challenge can, and a
route-independent local refusal cannot. Use a disposable
network/mount setup with no external route, locally mapped Lite origin and
trusted fixture certificate (the M23 lab prerequisites), synthetic SOCKS
endpoints, and a local read origin. Preserve TLS hostname verification and
use a checked documentation-range IP for the Lite origin. Bound each CLI
invocation by `timeout --foreground 35s`. Use only synthetic inputs:
no live DuckDuckGo or other remote HTTP, no real pool, no installed binary.
Record endpoint-attempt counts, origin request counts and redacted outcomes.

## Read

- `AGENTS.md`, `PLAN.md` M23–M24, `DESIGN.md` §§3–7 and 11, `Taskfile.yml`.
- `internal/cli/{search,read,help}.go`, `internal/proxyconfig/config.go`,
  `internal/egress/site.go`, `internal/search/{search,lite}.go`,
  `internal/read/fetch.go`, and neighboring tests.
- [M23 runner evidence](../0438-ddg-lite-routing.runner/log.md): isolated
  route fixtures, preserved read and search transport differences, and the
  HTTP 202 observation on the ordinary query.

## Done when

Both tasks are integrated and audited. At close independently rerun
`task check` and the controlled built-candidate checks: a `site:` invocation
with an unusable pool rejects locally and both help spellings include the
limitation; search and read each show bounded pool rotation after a proxy
has accepted TCP, rotation on an HTTP error status, challenge, or
unusable search page, and no rotation on a route-independent local
refusal or an oversized body, with a rotated success reporting the
winning endpoint and rotation count on stdout. Use
Task 2's local prerequisites and limits. Record only verified results. Mark M24 done and remove scratch
in the closing commit.

## Stop if

The controlled acceptance or project gate cannot pass within scope, the
local lab prerequisites are unavailable, or delivery requires a contract
change. Do not use a live service instead of a controlled fixture or widen
the retry trigger.
