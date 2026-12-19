# blip — design contract

This is the M23 redesign contract. See [PLAN.md](PLAN.md) for its delivery
status and [job 0430](work/0430-ddg-lite.architect/job.md) for acceptance.
The previous app is recorded at `095a0bc`. Sections 8–10 are retired; section
numbers are retained for references in code and history. M26's approved
`read` contract is described here; see [PLAN.md](PLAN.md#m26--focused-read-output-and-cross-site-redirects)
for delivery status.

blip is a stateless Go CLI for AI agents: search the web through
DuckDuckGo Lite, or read a named resource as Markdown or verbatim text
according to its media type. Every invocation is one short-lived
process. There is no service to start, no cache or history, and no prompts.
Search and read keep no managed state; explicit skill installation only
manages the wrapper files in §3. Search has one provider and one fixed origin. It never falls
back to direct or another provider, but a winning proxy pool may retry
through its alternates on qualifying failures (§6).

## 1. Platform scope

Linux is the tested target. The app needs no runtime, daemon, account-state
directory or background process. Other platforms are not gated.

## 2. Process layout

| path | responsibility |
|---|---|
| `main.go`, `internal/build` | signal cancellation, process exit, build metadata |
| `internal/cli` | flags, dispatch, help and skill, bounded stdin, output and exit codes |
| `internal/search` | fixed DuckDuckGo origin, single-response policy, organic result parsing and sanitization |
| `internal/read` | caller-named URLs and bounded redirect chains, extraction, document model and views |
| `internal/egress` | shared browser-shaped GET builder and guarded direct/SOCKS transport; the caller supplies its destination policy |
| `internal/proxyconfig` | shared SOCKS5 flag/environment precedence, validation and per-invocation route selection |

Search and read share request construction and transport, not a generic
fetch pipeline. Each command owns its time and size budgets, redirect and
response rules, parser, and output.

The previous managed instance and `doctor` are removed. The new app and its
install task do not inspect, adopt, migrate or clean up old resources. No
compatibility mode or old CLI invocation. If an old managed instance needs
teardown, use the old binary separately before replacing it.

## 3. Command surface

The commands are `blip search`, `blip read`, and `blip skill`. `--help` is
available at the top level and on each command and skill subcommand;
`--version` is top-level only. It exits 0 with empty stderr and prints three
text lines: `blip <version>`, `commit <commit>`, and `date <date>`. The defaults
come from Go's embedded build information: the main-module version verbatim
(including pseudo-versions and `+dirty`), the full `vcs.revision`, and `vcs.time`
(the commit timestamp, not a build or release date). An explicit nonempty
linker override takes precedence for its own field. Missing values are
`unknown`; `(devel)` also means no module version. The command does not infer
Git data from the version or look anything up at runtime. See [PLAN.md](PLAN.md#m30--embedded-build-version)
for delivery status.

Bare `blip` and top-level `--help` print the same compact index: the three
commands, global flags, and pointers to command help and `blip skill show`.
Bare `blip skill` and `blip skill --help` print the same subcommand index.
Search and read help remain command references for syntax, flags, output,
exit codes, proxy and target rules. On Linux terminal stdout, only the
command names in the two indexes are cyan (SGR 36 and reset). Non-terminal
stdout, nonempty `NO_COLOR`, and other platforms use plain help. Other
output is never colored.

`blip skill show` prints a complete, plain Markdown agent guide. It teaches
the search-to-bounded-read workflow, search restrictions, choosing a read
view, checking truncation and final URL, preserving exit status instead of
piping to a reducer, and inspecting errors even on partial success. It
points to command help for exact flags and proxy rules. Help, version,
and the guide are text, exit 0, and need no home, harness, proxy, or network.

Stdout carries only the payload: one JSON value on one line for a search
or read result. Help, version, the guide, and skill install/remove results
are plain text. Stderr carries errors as
`{"error":{"code":"…","message":"…"}}`, except for operational failures
from skill install/remove. The binary does not write extraneous transport
logger output to stderr. CLI errors are `usage` when
arguments are present but no command is parsed and neither help nor version
is selected, `unknown_command` for an unrecognized command (with a help
hint), and `invalid_flag` for an invalid flag or argument. Unknown flags are
rejected, including the old global `--url`. The three skill subcommands
accept no arguments or options other than help.

### Skill installation and removal

`blip skill install` installs one portable Agent Skills wrapper under
`~/.agents/skills/blip/SKILL.md` and also at `~/.claude/skills/blip/SKILL.md`
if an executable named `claude` is on `PATH`. It does not run Claude. The
wrapper requires agents to read the full `blip skill show` output without
piping it into `head`, `tail`, or another reducer. Both copies have the
same bytes; an installed exact match is unchanged. These are the default
paths in the invoking user's home; project and custom harness paths are
not managed. No settings, hooks, automatic install, or network activity.

`blip skill remove` checks both paths regardless of `PATH` and removes
only exact matching regular wrappers. Missing files are already absent.
Both commands leave different content, nonregular or symlinked wrapper
files, and symlinked `blip` skill directories untouched and report conflicts.
Remove leaves directories and other files alone. Destinations are processed
independently, without rollback, locks, or crash recovery.

On success, install and remove print two plain-text lines on stdout, in
shared-then-Claude order, with each resolved wrapper path and its outcome.
Install reports `installed` or `unchanged`; when Claude is not detected it
does not inspect the destination and reports `skipped` with the reason
`claude not found on PATH`. Remove reports `removed` or `absent` and never
skips on `PATH`. A conflict or home or filesystem error returns exit 2 and
empty stdout, with a text diagnostic on stderr naming the failed operation
and reason. When paths have resolved, report each path and outcome in the
same order, with reasons for failures or skips and any changes already made.
Escape control characters in displayed paths and diagnostic values. Streams
and formatting are the same whether captured or interactive; syntax and
dispatch errors still use JSON.

## 4. Configuration

Search needs no configuration and has no endpoint override. The old
instance environment settings are ignored.

`search` and `read` share one pair of proxy environment variables:
`BLIP_PROXIES` for a pool file and `BLIP_PROXY` for a single SOCKS5 URL.
Both accept `--no-proxy`, `--proxies FILE` and `--proxy URL` as command-local
flags. Precedence: `--no-proxy` > `--proxies FILE` > `--proxy URL` >
`BLIP_PROXIES` > `BLIP_PROXY` > direct.

`--no-proxy` means no Blip SOCKS5 proxy. It skips proxy configuration
entirely, including validation of proxy flag values and opening a pool
file. Flag syntax is still parsed normally. `--no-proxy=false` leaves
normal proxy selection in effect. Direct requests still follow the host's
network routing, including any VPN, and keep all destination and TLS checks.

Only the winning input is consulted or validated. Blank env values are
unset; a blank winning proxy flag is invalid. Ambient proxy variables and the
old `BLIP_SEARCH_*` and `BLIP_READ_*` proxy names are ignored. Each invocation
selects its own route; sharing a pool does not make separate commands use
the same endpoint.

A pool is a regular plain-text file up to 1 MiB with one endpoint per line.
Trim surrounding whitespace, skip blank lines, keep entry order and
spelling after trimming, and require at least one entry. No comments,
sections or stdin. Endpoints (including a trimmed single URL) are
unauthenticated `socks5://` or `socks5h://` URLs with an ASCII DNS hostname
(including IDNA A-labels) or an IP and explicit numeric port 1–65535. No
userinfo, path, query, fragment, or internal whitespace/control characters.
Invalid selected input is exit 2 `invalid_flag`: name the source and bad
entry's line number where applicable, without echoing invalid endpoint text.

When a pool wins, the invocation draws an ordered random selection
without replacement from the distinct endpoints: one initial endpoint plus
at most three alternates, shared by every command and URL of the
invocation. `socks5` and `socks5h` spellings of the same host and numeric
port are one endpoint, ignoring DNS case and equivalent numeric port or
IP spellings; names are not resolved for deduplication, and the first
trimmed spelling is kept for reporting. Fewer distinct endpoints mean
fewer attempts; endpoints are never revisited. Only a winning pool can
rotate — a single `--proxy` and direct modes make one attempt, and no
mode ever falls back to direct.

## 5. Exit codes

| code | meaning |
|---|---|
| 0 | success (for multi-URL `read`: at least one URL produced content) |
| 2 | bad arguments, blocked read target, or skill installation/removal conflict or local I/O failure |
| 3 | no search results or no extractable read content |
| 4 | target unavailable: request transport failure |
| 5 | upstream or policy error: unexpected response, too large, blocked redirect, unsupported media type, or HTTP error |
| 7 | multi-URL `read` in which no URL produced content (per-URL codes are in the JSON) |

## 6. `blip search`

```
blip search <query…>
blip search -
```

A lone `-` argument reads the query from stdin and trims surrounding
whitespace. Otherwise positional words are joined with spaces, including
any `-` among them. A blank query, a query over 500 runes, or stdin over
64 KiB is exit 2. Interrupting the command while it waits on stdin also
returns exit 2 `invalid_flag` with a stdin-interrupted error, without sending
a request or waiting for EOF. After input checks, reject a whitespace-delimited query
field beginning with `site:` (case-insensitively, including after one
leading `-` and including a bare `site:`; no substring test inside other
words or URLs). Then reject a literal ASCII double quote (U+0022) anywhere
in the query, even if unmatched or preceded by a backslash. These checks
apply to both assembled argv and stdin before any request or proxy
resolution. Each returns exit 2 `invalid_flag`, empty stdout, and the
corresponding fixed message on stderr without echoing the input:

- `search query contains a site: operator. Do not use site: or literal double quotes in search queries.`
- `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.`

Search help warns against both and illustrates shell quoting: `blip search
"two words"` passes text without quotes, while `blip search '"two words"'`
passes literal quotes. Scripts should pass the query text, not its JSON
encoding. Apostrophes and typographic quotes are not affected. The query
is otherwise sent as text, percent-encoded; no client-side engine, language,
category or bang special cases. The only search-specific flags are
`--no-proxy`, `--proxy URL` and `--proxies FILE` (§4).

Search is direct unless a proxy input wins. When a pool wins, the ordered
selection of §4 is the invocation's rotation budget. Retry only the failed
GET on the next distinct endpoint after a qualifying failure: a proxy
address resolution or connection failure; a network failure during SOCKS
negotiation, TLS I/O, before response headers, or in the transfer of an
otherwise successful body (only when the transport identifies a network
interruption, such as an incomplete body of known length); an explicit
SOCKS CONNECT rejection; a TLS verification failure; a terminal HTTP error
status including 202; an unexpected redirect from the fixed origin; or any
200 the parser cannot use, recognized challenge form or unrecognized
markup alike — retrying an upstream markup change is accepted as a bounded
cost (2026-12-14, DECISIONS). A local target DNS failure, a destination
or redirect refusal, an oversized body, an unsupported content type or an
extraction outcome never rotates: these are route-independent or
properties of the answer, so another endpoint only repeats them. An
exhausted rotation reports the last attempt's existing classification and
exit. The 30 s request budget includes every retry, each connection keeping
the 1 s connect budget clipped to the time remaining; cancellation and
deadline expiry start no further attempt. A single `--proxy` and direct
modes never retry.

Issue one HTTPS GET to `https://lite.duckduckgo.com/lite/?q=…` using the
shared Chrome-shaped navigation profile (§11), without `Referer`. Use
normal TLS verification, a 1 s connect budget and a 30 s total request
budget. Cap the decoded response body at 8 MiB. Honor cancellation. No
cookies, redirects, retries or fetching result links or page assets.
To check whether search works, run a small search, not a separate probe.

```json
{"query":"example","proxy_rotations":0,"results":[{"title":"Example","url":"https://example.com/","snippet":"Example description.","truncated":false}]}
```

- `query` is the submitted text. Return the first ten usable organic results
  in page order, or all usable results if there are fewer. Ads, navigation
  and unusable URLs do not count toward ten. Do not pad or fetch another page.
- If an organic result uses DuckDuckGo's `/l/` wrapper, extract its `uddg`
  destination locally and validate it as a URL. Recognize the wrapper only
  on `duckduckgo.com`, `www.duckduckgo.com`, or `lite.duckduckgo.com`,
  including scheme-relative and Lite-origin-relative links. Do not decode
  other sites' redirects or follow wrappers.
- Return only parseable absolute HTTP(S) destination URLs with a host, no
  userinfo, no literal whitespace/control characters, and at most 4096 runes.
  A missing snippet is an empty string.
- Extract visible title and snippet text, decoding HTML entities once.
  Remove ANSI sequences and control characters. Cap each field at 500 runes;
  `truncated` is true when either was capped.
- Exit 0 with usable results. Exit 3 requires no organic result candidates,
  no known challenge structure, and visible text in `.no-results__message`
  beginning with `No results found for` followed by nonblank text. Match
  case-sensitively after normalizing whitespace. Exit 3 emits `results: []`.
  Unknown empty layouts and pages with only unusable result candidates
  are errors, not empty successes.
- `proxy_url` is present only when proxied: the endpoint whose attempt
  completed the response, in its first trimmed spelling. It is not an
  exit IP or proof of a successful connection. Recognized emptiness
  carries it like any success.
- `proxy_rotations` is always present and counts pool advances during
  the request (0 = none). A single `--proxy` and direct report 0.

Failures below leave stdout empty. Search diagnostics do not echo the query,
response body, or redirect location. For HTTP 200, `form#challenge-form`
or `.anomaly-modal__modal` takes precedence over results and empty text:
`invalid_response` with the fixed message
`DuckDuckGo Lite returned a challenge page`.

| code | meaning | exit |
|---|---|---|
| `unreachable` | transport failure before headers, or deadline/cancellation during the request | 4 |
| `unexpected_redirect` | any 3xx response; never followed | 5 |
| `http_error` | other status besides 200, including 202, 403 or 429; report the status, not a guessed cause | 5 |
| `too_large` | decoded response body over 8 MiB | 5 |
| `invalid_response` | unreadable body other than cancellation/deadline, challenge page, or unrecognized/unusable HTML from an HTTP 200 | 5 |

## 7. `blip read`

```
blip read <url…>                # 1..N URLs, or - (one URL per line)
```

| flag | meaning |
|---|---|
| `--max-chars` | character budget per URL, default **20000** (0 selects the default); shared by `content` and the view arrays. Omission markers are not charged to the budget, and it does not bound the size of the serialized JSON response. See allocation and truncation rules below. |
| `--outline` | only the heading outline: `[{id, level, title, chars}]` |
| `--section <id\|heading>` | one section by id or heading text; repeatable |
| `--links` | main-content links only (`{text, url}`); navigation and footer excluded |
| `--allow-private` | permit the §11.3 non-public set (default refused — SSRF guard) |
| `--proxy URL` | use one SOCKS5 endpoint (§4) |
| `--proxies FILE` | use the pool's ordered random selection (§4) |
| `--no-proxy` | use no Blip SOCKS5 proxy for this invocation, regardless of other proxy settings (§4) |

`read` is direct by default. If a pool wins, the ordered selection of §4
is the invocation's rotation budget, shared across URLs: each fetch uses
the current endpoint until a qualifying failure advances the pool, and
later URLs inherit the remaining budget; once it is spent, later URLs run
on the last selected endpoint. Qualifying failures are search's §6 list
minus the search-specific classes: a proxy address resolution or
connection failure; a network failure during SOCKS negotiation, TLS I/O,
before response headers, or in the transfer of an otherwise successful
body (only on an identified network interruption); an explicit SOCKS
CONNECT rejection; a TLS verification failure; and a terminal HTTP error
status. A local target DNS failure, a private-address or redirect refusal,
an oversized body, an unsupported content type or an extraction outcome
never rotates, and read
has no content-level challenge detection; an HTTP status terminates its
attempt even if its body would also fail to read. A retry repeats only the
failed hop of the current URL — completed URLs and earlier redirects are
never replayed, and the redirect count and `Referer` rule are unchanged —
within the 30 s chain budget, each connection keeping the 5 s connect
budget clipped to the time remaining. No direct fallback; a single
`--proxy` and direct modes never retry. An exhausted rotation reports the
last attempt's existing classification; connection or handshake failure
exhausting the pool is `unreachable`, and destination refusals retain
their existing classifications. Each object in the stdout array of a
proxied invocation, including failed multi-URL entries, carries
`proxy_url` naming the endpoint selected when that entry completed,
never rewriting earlier entries, and every object carries
`proxy_rotations` counting the pool advances during that entry's own fetch
(0 = none; the invocation total is the sum across entries). `proxy_url`
is absent on direct reads and is not an exit IP or proof of a successful
connection. Single-URL failures retain empty stdout and the existing
stderr error object, which carries no addresses and no new fields.

**The view flags (`--outline`, `--section`, `--links`) are mutually
exclusive.** Combining different active views is exit `2`; an explicitly
false boolean view flag selects nothing. `--max-chars` composes with any
view. An agent that wants two views makes two calls. `--for` was removed
in M26 and is rejected as an unknown flag.

When `read` emits a stdout payload, it is a JSON array with one object per
URL, in input order, even for one URL:

```json
[
  {"url": "…", "final_url": "…", "title": "…", "published": null, "modified": null,
   "lang": "en", "content_type": "text/html", "extraction": "http",
   "chars": 11, "full_chars": 11, "truncated": false, "needs_js": false,
   "content": "## Service\n", "proxy_rotations": 0}
]
```

- **Markdown is the only body format.** No `--as text`: of the 11–35 % saved
  by stripping, 75–95 % is link targets (which `--links` already exposes);
  the syntax itself is 2–3 %, and dropping it costs heading ids, code-fence
  languages and list structure.
- **No token accounting.** `chars` counts runes in emitted `content`,
  markers included. `full_chars` counts runes in the complete selected
  body for that URL before budgeting, joined as it would be emitted
  without omissions. It includes the body's own separators and newline(s),
  but not markers, metadata, or serialized JSON. It is present on successful
  default and section results only, even if no body text fits. On an
  unchanged default read, `--max-chars <full_chars>` is enough to return
  the body in full; `--section` additionally budgets its metadata.
- **Blip redacts URL userinfo from its output and `Referer`**: `url` is
  the caller's named URL with exactly the userinfo removed; `final_url` and
  diagnostics are also userinfo-free. See the per-request authentication
  rule below.
- **Extraction produces a document model, not a blob**: an ordered list of
  sections (id, level, heading title, char count) plus front matter, links and
  metadata. The flags select views of that model; the same budget applies
  to every view.
- **Section ids** are slugs of the heading with a numeric suffix on
  duplicates (`service`, `service-2`), stable within a run so a follow-up
  `--section` call addresses the same content.
- **Body truncation markers** keep the existing forms, including
  `… 7 sections omitted (14,300 chars)`, `… 2 sections, 3 paragraphs omitted
  (C chars)` for mixed omissions, and `… C chars omitted` for a tail cut
  within a single item. Section metadata omissions still use the section
  entries noun. Markers are not charged to the cap; `chars` still counts
  the emitted content, markers included. Array-only views use `truncated`
  without marker prose.
- **Links** are filtered to the main content region.

**Content types** (2026-11-27, DECISIONS; revised 2026-11-28): the branch
keys on the response's declared media type — the Content-Type up to `;`,
trimmed, lowercased; a value that is not one `type/subtype` token (a comma
list, garbage) is unrecognized. `text/html`, `application/xhtml+xml` and
absent or unrecognized types keep today's pipeline (parse, readability,
markdown). Every other `text/*` and `application/json` pass through
verbatim: decoded by the declared charset parameter only (a decodable
label honoured, else UTF-8 strict — no HTML meta prescan, no
windows-1252 fallback; a leading BOM is stripped; 2026-11-28, DECISIONS),
no start-tag guard, no HTML parse, no readability, no escaping, and
`title` and `lang` empty. When the default body fits, valid decoded UTF-8
is returned as-is, including all original whitespace and with no synthetic
terminator. JSON encoding still replaces invalid UTF-8 bytes. When it does
not fit, reuse the body cascade and its existing end-newline exception;
report `truncated: true` if the preview dropped even just whitespace.
`text/markdown` (and `text/x-markdown`) additionally feeds its own ATX
headings into the section model, so `--outline` and `--section`
work on raw markdown, fences atomic as ever — and a `text/plain` (and
`text/x-plain`) body that passes a conservative markdown test — at least
one ATX heading plus a fenced block or a second ATX heading — feeds the
same markdown branch (the GitHub-raw class, served `text/plain`;
2026-11-28, DECISIONS); prose with a single leading `#` line stays
verbatim. Every other media type is refused `unsupported_type`
(exit 5, the message naming the media type). The body thresholds do not
fire in the passthrough branch — no script can exist there; an empty
passthrough body stays `empty`. The 5 MiB body cap applies upstream of
the branch.

**Extraction notes** (2026-11-27, DECISIONS): heading-wrapper elements are
unwrapped before readability — a `div` or `section` whose element children
are exactly one `h1`–`h6` plus zero or more `a` elements, and whose direct
text children are all whitespace, is replaced by its children; the
transform is generic, no class names, no site list (the GitHub
`div.markdown-heading` shape, measured 27 source headings → 0 surviving,
restored to 15 by the unwrap). Tables render as GFM markdown tables with
minimal cell padding, from the stock `plugin/table` of the html-to-markdown
module (§12's listed packages unchanged). Markdown sniffing, section
splitting, and the cap cascade use the same
raw-line fence rule (2026-12-04, DECISIONS). An opener has zero to three
ASCII spaces (no leading tab), then a run of at least three backticks or
at least three tildes. Only the backtick form forbids backticks in its
info string, so a line-start backtick code span is not a fence. A closer
has the same indentation rule, the same character repeated at least as
many times as in the opener, and only spaces or tabs after the run. A
line-ending CR is ignored for classification, not stripped to make the
line parse. An ATX heading is only recognized outside a fence and with
at most three leading spaces and no leading tab. Trimming preserves a
retained indented marker line's indentation so it does not become a
fence; this is not parsing indented code blocks.

**Known limitations, recorded not chased** (2026-11-28, DECISIONS):
setext (`===`/`---`) headings are not recognised — the markdown branch is
ATX-only; `<h1>` surfaces as level 2 (upstream go-readability rewrites
h1→h2 before the html-to-markdown render, so `level` is relative order,
not absolute depth); `--links` resolves against the userinfo-stripped
`final_url`, not `<base href>`; a section ends at the next heading of
any level (no subtree selection).

**View payloads and cap composition** (M26): each successful URL object
keeps the common metadata, `truncated` and applicable routing fields, plus
only the data keys for the selected view. A selected array is `[]` when
empty; unselected keys are absent. Each URL gets its own budget in runes,
20000 by default. `truncated` is true exactly when the cap dropped or cut
selected data, even if no array entry fits. An empty array with no omitted
entries has `truncated: false`.

- Default: `content`, `chars` and `full_chars`. When decoded pass-through
  text does not fit, and for HTML rendering, the full budget goes to the existing
  body cascade: drop whole trailing sections first, then fit the first
  section or preamble at paragraph, line, or rune boundaries. Drop a
  recognized fence whole if it cannot fit; never cut a heading line.
- `--outline`: `outline` only. Fit the longest prefix of whole entries
  within the full budget. Each entry costs the runes in `id` and `title`
  plus the decimal digits in `level` and `chars`.
- `--section`: `sections`, `content`, `chars` and `full_chars`. Match exact ID first,
  else exact plain-text title (first match on duplicate titles). One
  missing value fails the URL (`no_section`, naming all misses). Matched
  entries are deduplicated, in document order, with the same cost as
  outline entries; fit the metadata first, then use the rest of the
  budget for their Markdown with the existing body cascade. `full_chars`
  counts the assembled body of all matched, deduplicated sections before
  either allocation, without the preamble or section metadata.
- `--links`: `links` in document order as `{text, url}`, no dedup;
  fragment-only hrefs, non-http(s) schemes and empty-text anchors are
  skipped; hrefs resolved absolute against the userinfo-stripped
  `final_url`, and **an href that cannot be parsed or resolved is
  emitted as written** — a malformed target is data, not a drop —
  unless classification says otherwise: ASCII tab/LF/CR are stripped
  first (browsers do the same), an http(s) scheme is kept, a
  non-http(s) scheme is skipped, and any other control byte before
  the scheme terminator marks a smuggled or corrupt target, skipped
  (DECISIONS 2026-11-25). Only `links` is emitted. Fit the longest prefix
  of whole entries within the full budget, each costing the sum of its
  text and URL runes. Never clip or skip ahead past a non-fitting link.

**Redirects may cross sites.** Follow at most five redirects per named URL
regardless of sites or retries; `http`→`https` is allowed, `https`→`http`
never. Malformed or unusable `Location` values, non-HTTP(S) targets and a
sixth redirect are `redirect_blocked`; a 3xx without Location remains an
`http_error`. `Referer` is sent only on same-origin hops, using the
previous URL without its userinfo or fragment but with its path and query.
`final_url` reports the resulting URL, retaining any fragment as `url` does.
The §11.3 address guard applies on every hop unless `--allow-private` was
explicitly selected for the invocation.

**URL credentials apply only to their own request.** A caller's URL or a
redirect's Location can explicitly supply Basic auth userinfo for that
request, also retained on a retry of the same hop. A redirect never
inherits userinfo from the previous URL, even on the same origin. Basic
auth is not encrypted on plain HTTP. Blip does not echo userinfo in URL
fields, diagnostics, or `Referer`.

**No robots.txt.** `read`'s only requests are the target URL and its
redirect hops. The first request and every allowed hop use the shared
Chrome-shaped navigation profile (§11). Only `read` adds a `Referer`, and
only on same-origin hops with the redaction above.

**Single and multiple URL failures.** After argument validation, a failure
for a single URL leaves stdout empty and writes the error object to stderr,
with exit `2`, `3`, `4` or `5` as listed below. With multiple URLs, every URL
is processed even if some fail, and failed entries take the form
`{url, error: {code, message}}` in the stdout array. Exit `0` if at least one
URL produced content, or `7` if none did. `-` reads one URL per line and
cannot be combined with positional URLs. Stdin is capped at 1 MiB
(over → `invalid_flag`, 2026-11-28, DECISIONS); empty stdin is exit `2`.
As with `search -`, interrupting the command while it waits on stdin
returns exit 2 `invalid_flag` without a request or waiting for EOF.

**Failure taxonomy** (in `error.code`, so an agent can retry elsewhere
instead of guessing):

| code | meaning | exit |
|---|---|---|
| `http_error` | non-2xx final status | 5 |
| `unreachable` | transport failure; when identifiable, a safe fixed message names DNS failure, a refused connection, TLS failure, cancellation, timeout, or interrupted transfer. Unknown or ambiguous failures retain a generic message. | 4 |
| `invalid_response` | identified gzip decoding failure, not a wire interruption; no pool rotation. An EOF that transparent decoding cannot distinguish from a transport interruption stays `unreachable`. | 5 |
| `paywall` | reserved — never emitted in v1 (DECISIONS 2026-11-24); a paywalled page surfaces as whatever a plain fetch yields | — |
| `too_large` | body over the internal 5 MiB cap | 5 |
| `redirect_blocked` | malformed or otherwise unusable redirect target, non-HTTP(S) hop, HTTPS downgrade, or hop limit exceeded | 5 |
| `needs_js` | an extracted body that is empty or a placeholder shell while the page carries scripts (2026-11-28, DECISIONS: a below-threshold body that still has content returns normally with `needs_js: true` on the URL object — the flag, not the error, is the agent's escalation hint; the error never discards content blip actually extracted) | 3 |
| `empty` | nothing extractable | 3 |
| `no_section` | a `--section` value matched no section of the page (DECISIONS 2026-11-25); per-URL, all-or-nothing per URL | 3 |
| `blocked_target` | private/refused address without `--allow-private` | 2 |
| `unsupported_type` | a media type `read` does not extract, led by `application/pdf` and covering images, video and octet-stream; the message names the media type. PDF text extraction is deferred (§13) | 5 |

## 11. Egress and privacy invariants

1. The only `search` origin is `https://lite.duckduckgo.com` on port 443;
   no redirects. The connection is direct or tunneled through one explicit
   SOCKS5 endpoint — or, when a pool wins, through its ordered selection of
   at most four distinct endpoints (§4), every attempt applying this
   invariant in full: the origin resolved locally, non-public §11.3
   destinations refused, only checked IP literals to SOCKS even with
   `socks5h://`, the original hostname kept for HTTP Host and TLS
   verification. The proxy, if configured, may itself be private. DNS,
   proxy connection and negotiation fit within the connect and total
   request budgets. A destination or security-policy refusal is terminal
   for the whole invocation: no later endpoint is used to pursue it; only
   §6's qualifying failures advance a winning pool, and a single-proxy or
   direct route never retries and never falls back to direct. DuckDuckGo
   sees the query and the direct or proxy egress IP of each attempt; blip
   does not anonymize search.
2. `read` contacts the caller's named targets and redirect hops allowed
   by §7, including cross-site hops. Ambient proxy environment variables cannot add a
   destination. The optional SOCKS5 proxy is separately authorized by the
   caller and can itself be private. Resolve each destination locally
   (including with `socks5h://`), enforce the destination rules, then pass
   only checked IP literals to the proxy. Keep the original hostname for
   HTTP Host and TLS verification. DNS and SOCKS negotiation remain within
   the connect and chain budgets. No direct fallback; a winning pool may
   advance on §7's qualifying failures while local policy refusals stay
   terminal. No cookies, and `Referer` only on same-origin hops.
3. The destination check refuses non-global-unicast addresses (including
   loopback, link-local and multicast), RFC1918/ULA private addresses, and
   the pinned special-purpose ranges: CGNAT `100.64.0.0/10`, benchmarking `198.18.0.0/15`,
   `192.0.0.0/24`, `192.88.99.0/24`, and `240.0.0.0/4`. IPv4-mapped
   addresses are unmapped before the check. Only `read --allow-private`
   bypasses this address check for both named and redirected targets; it
   does not relax the HTTPS, redirect count or other redirect checks.
4. No telemetry, update checks, query logs, or application state files.

**Shared navigation profile.** Both commands use one GET builder with the
existing read header set:

```http
User-Agent: Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36
Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
Accept-Language: en-US,en;q=0.9
Sec-Fetch-Dest: document
Sec-Fetch-Mode: navigate
Sec-Fetch-Site: none
Sec-Fetch-User: ?1
Upgrade-Insecure-Requests: 1
```

The shared transport negotiates HTTP/2 over TLS when the server supports
it, directly or through the SOCKS tunnel. Go controls compression (its own
gzip support), TLS and HTTP/2 framing. The profile resembles a Chrome
navigation at the header layer; it does not reproduce Chrome's wire
fingerprint, run scripts, add cookies, fetch assets, or change presentation
on an upstream refusal.

## 12. Dependencies

Use `net/http` and explicit bounds, with no HTTP framework or retry library.
Builds are `CGO_ENABLED=0` with no vendoring; `go.mod` declares the toolchain
floor and `go.sum` records module integrity.

| module | why |
|---|---|
| `golang.org/x/net` | HTML parsing and charset decoding; IDNA and public suffix rules for read egress |
| `codeberg.org/readeck/go-readability/v2` | main-content extraction for reads |
| `github.com/JohannesKaufmann/html-to-markdown/v2` | render read content as Markdown |
| `github.com/spf13/pflag` | flags after positionals and repeatable read sections |

`x/net/html` has no DOM node size limit. The read pipeline pre-scans with
`html.NewTokenizer` to enforce the start-tag guard in §7 before building a
DOM. See [PLAN.md](PLAN.md#open-issues) for the tracked IDNA advisory.

## 13. Deferred

Browser navigation, PDF text extraction, caching, completion and other
interfaces are outside M23. Search does not fetch articles; use `read`
explicitly on chosen links.
