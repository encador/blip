# blip — design contract

blip is a stateless Go command-line program whose primary consumers are AI
agents. It answers search queries from a SearXNG instance — one the user
provides (`--url` / `BLIP_SEARXNG_URL`) or one blip itself starts
(`blip instance up`) — and it reads web pages into markdown. Every invocation
is one short-lived process: no daemon, no cache, no history.

This document is the contract: commands, flags, output encoding, exit codes,
on-disk state, egress rules, dependencies. Where a fact is stated plainly
(e.g. "`!!` bangs answer with a 302 to the external engine"), it was verified
empirically during planning against `searxng/searxng` on Linux; the contract
does not rest on untested assumptions.

**Non-goals, fixed for v1:** no provider registry or fallback chain (exactly
one search destination; unreachable is a terminal error, never a reroute), no
detached supervisor or daemon, no cache of any kind, no plain-text view
flag for `read` (non-HTML media types pass through verbatim by content
type, §7; HTML pages are markdown only), no robots.txt consultation, no
external (`!!`) bangs, no interactive prompts. Section 13 lists what is
deferred rather than rejected.

---

## 1. Platform scope

- v1's contract — tests and acceptance — targets **Linux**.
- `read` and user-managed `search` and `doctor` are pure Go and are expected
  to work on macOS/Windows without being gated. Managed `search` and `doctor`
  use the managed runtime's read-only validation (§9).
- `instance up|down` is **Linux-only in v1**; container-runtime detection on
  Windows is untested and deferred (§13).

## 2. Process layout

```
agent ──exec──> blip (one short-lived process)
                  │
                  ├─ config: --url | env | validated managed state
                  └─ HTTP/1.1 + JSON ──> SearXNG
                                         (user's instance, or 127.0.0.1:<port>)
```

| package | responsibility |
|---|---|
| `main.go` | thin: signals → `os.Exit(cli.Run(ctx, os.Args[1:], stdout, stderr))` |
| `internal/cli` | argv, flags, dispatch, rendering, error → exit code; the only writer of stdout |
| `internal/search` | SearXNG client: `/search`, `/config`, `/healthz`; param mapping, response verification, sanitising |
| `internal/read` | one-shot page fetch + extraction; document model and views; no store |
| `internal/runtime` | the nerdctl container backend, detection, fake for tests |
| `internal/instance` | managed lifecycle and read-only state/container validation |
| `internal/config` | URL precedence and override source |
| `internal/state` | `instance.json` read/write (atomic, 0600) |
| `internal/egress` | `http.Client` whose dialer enforces the host allowlist for that call |
| `internal/build` | version/commit/date from ldflags |
| `internal/testutil` | test-only fake SearXNG (`/search`, `/config`, `/healthz`) |

The nerdctl CLI is spoken to directly via `os/exec`; there is no
Docker client library and no Engine API client (§9, 2026-11-27).

## 3. Command surface

Commands: `blip search`, `blip read`, `blip doctor`,
`blip instance up|down`. Version and help are flags (`--version`,
`--help`), not subcommands. Global flags on every command: `--url`,
`--help`; `--version` is top-level only (2026-12-02, DECISIONS — a
per-command version has no command-specific content, the same
duplicate-surface rule that refuses a `help` subcommand; subcommand
`--url` stays a uniform global flag, the 2026-11-26/28
validated-not-used pins hold).

**Help is one composed document (2026-12-02, user decision).** Each
command owns exactly one help text — its *section* — and the
sections are the only sources: `blip --help` prints the complete
document, the shared header plus every section in command-list order,
assembled from the section constants at print time, never copied;
`blip <command> --help` prints that command's section,
byte-identical to its place in the complete document. `instance` is
one section covering `up` and `down`. Help is always text, exit 0,
dials nothing, needs no configured URL, and wins over a bad `--url`
at every level; no help surface emits ANSI escapes. Help is the
single source of truth for an agent's use of blip: the header
carries the cross-cutting rules — what blip is, bounding with the
tool's own flags (never a `head`/`wc` pipeline: one envelope is the
whole output and a pipeline reports the last stage's exit code), the
stdout-payload / stderr-hints split, the §5 exit-code table,
configuration — and every section carries every rule that applies to
its command. Inside the document one fact lives in one place: global
flags appear in the header alone, sections list only their own flags.
An unknown command word is `unknown_command` with the message naming
the word and suggesting `blip --help`.

**Output encoding is JSON always.** When `search`, `read` or `doctor`
returns a payload, stdout carries it as a single-line JSON value,
regardless of whether stdout is a terminal or a pipe. Exceptions,
always text, never JSON:

- `instance up` and `instance down` print normal lifecycle status to stdout
  (§9), not a bare URL or a script mode;
- `--urls` always prints one URL per line;
- `--help`/`--version` are always text.

stdout carries only the payload or the specified text output. stderr carries
hints, warnings and errors — errors always as a single-line object of the shape
`{"error":{"code":"…","message":"…"}}`, warnings always as plain
text lines; the mode does not exist. CLI-level error codes in v1:
`unknown_command` (the message names the word and suggests
`blip --help`), `invalid_flag` (unknown or malformed flag or value,
including a bad `--url` value — and `--version` after a command
word, top-level-only since 2026-12-02), `usage` (no command given,
the message naming `blip --help`; the help document is never printed
on an error path), and `no_url` (nothing configured, exit 4). `--version` prints three text lines — `blip <version>`,
`commit <commit>`, `date <date>`, ldflags-injected with `dev`
defaults — and is always text.

Nothing ever prompts.

Only `instance up` and `instance down` mutate managed resources. `search`,
`doctor` and `read` do not create or change managed files or containers.
There is no query cache or history.

### 3.1 Names

| thing | value |
|---|---|
| managed directory | `~/.local/state/blip/` — home from the OS account of the UID in the ownership label, not from environment variables |
| state file | `instance.json` in the managed directory — `{url, container_id, backend, version, started_at}` plus optional `proxy_file` or `proxy_url` (§9); `version` is the selected image ref, also carried by `com.blip.image` |
| lock | nonblocking exclusive `flock` on the managed directory itself; no lockfile |
| settings file | `settings.yml` in the managed directory — embedded defaults plus optional installed proxy settings (§10) |
| container | name `blip-searxng-<uid>`; labels `com.blip.searxng=<uid>`, `com.blip.settings-sha256`, `com.blip.image` |
| env | `BLIP_SEARXNG_URL` (accepted alias: `SEARXNG_URL`) |

## 4. Configuration precedence

1. `--url` flag
2. `BLIP_SEARXNG_URL` env (alias `SEARXNG_URL`; when both are set,
   `BLIP_SEARXNG_URL` wins)
3. Managed state from a previous `blip instance up`, validated per §9
4. When there is neither an override nor a record nor a positively
   identified orphan, exit `4` with the `no_url` hint (set
   `BLIP_SEARXNG_URL` or run `blip instance up`). A missing runtime to
   check for an orphan does not change the hint; a backend query failure
   is not evidence of an orphan. If the account path cannot be resolved,
   managed clients have no configured URL and do not guess another path.

A passed `--url` must be an HTTP(S) URL with a non-empty host; an empty,
hostless, port-only, or scheme-less value is exit `2` `invalid_flag` and
never falls through. Flag and env URLs are user-managed by source, even
when their text matches the saved URL. They bypass container and settings
validation and do not cause managed writes. Doctor retains its file-only
state diagnostic on that route (§8). `read` is independent of the instance URL.

**Proxy inputs** (`instance up` and `read` only): `--proxies FILE` >
`--proxy URL` > pool-file environment setting > single-URL environment
setting > no proxy. The environment names are `BLIP_SEARCH_PROXIES` and
`BLIP_SEARCH_PROXY` for `instance up`, and `BLIP_READ_PROXIES` and
`BLIP_READ_PROXY` for `read`. Only the winning input is consulted or
validated. Blank env values are unset; a blank winning flag is invalid.
There are no global proxy flags, ambient proxy settings, or aliases.

A pool is a regular plain-text file up to 1 MiB with one endpoint per line.
Trim surrounding whitespace, skip blank lines, keep entry order and
spelling after trimming, and require at least one entry. No comments,
sections or stdin. Endpoints (including a trimmed single URL) are
unauthenticated `socks5://` or `socks5h://` URLs with an ASCII DNS hostname
(including IDNA A-labels) or an IP and explicit numeric port 1–65535. No userinfo, path, query, fragment, or
internal whitespace/control characters. Invalid selected input is exit
`2` `invalid_flag`: name the source and bad entry's line number where
applicable, without echoing invalid endpoint text.

## 5. Exit codes

| code | meaning |
|---|---|
| 0 | success (for multi-URL `read`: at least one URL produced content) |
| 2 | bad arguments: bad flag or value, query ≥ 500 chars, blocked target, combined `read` view flags, `!!` external bang |
| 3 | no results / no extractable content (distinct from failure) |
| 4 | target or runtime unavailable: no URL configured, instance unreachable, runtime/lock failure, container failed to start, fetch failed |
| 5 | upstream or policy error: search returned HTTP 403, response too large, blocked redirect, unsupported media type, settings write failure, state inconsistency |
| 7 | multi-URL `read` in which no URL produced content (per-URL codes are in the JSON) |

Per command: `search` 0/2/3/4/5 · `read` 0/2/3/4/5/7 · `doctor` 0/2/4/5 ·
`instance up` 0/2/4/5 · `instance down` 0/2/4. (6 is retired; nothing in blip
rate-limits itself.)

## 6. `blip search`

```
blip search <query…>            # positional words joined
blip search --query -            # query from stdin (long/unsafe text)
```

| flag | meaning |
|---|---|
| `-n, --limit` | client-side slice of results (default 10; SearXNG has no limit param) |
| `--time-range` | `day|week|month|year` |
| `--urls` | one URL per line instead of the envelope |
| `--query -` | read query from stdin; positional words joined otherwise |

**Engine, category and language selection are query syntax, not flags** —
SearXNG parses them itself: `!gh nerdctl`, `!images red panda`,
`:fr !wp Wau Holland`. A matched bang is stripped from the echoed `query`;
engine/category names and abbreviations both work. `--help` lists the common
ones. There are no `--engines`, `--categories`, `--language`, `--safesearch`,
`--page` or `--format` flags.

**`!!` external bangs are refused.** SearXNG answers with a 302 pointing
at a third-party engine rather than returning results. Search never follows
redirects. When the client receives a 3xx response, it returns exit `2`
(`external_bang`) if `Location` is an absolute HTTP(S) URL with a hostname
different from the instance's. The hostname comparison is case-insensitive;
a change of scheme or port alone does not count. Other 3xx responses are
exit `4` (`unexpected_redirect`). Both errors say the redirect was not
followed and name the target if available (2026-11-28, DECISIONS).

**Typo detection without `/config`:** if the echoed `query` still contains a
token with a `!` or `:` prefix, that bang was not consumed and was searched as
literal text. Those tokens are reported in `unknown_bangs` and on stderr — a
warning, not an error, because a literal `!important` in a CSS query is
legitimate.

After argument validation, a managed search uses §9's read-only structural
check. Confirmed invalid state returns exit `5` `state_mismatch` with the
reason and `blip instance down` then `blip instance up` recovery hint. If the
runtime cannot verify a present record, return exit `4` (`no_runtime` or
`runtime_error`). Both return one JSON error on stderr, no payload and no
SearXNG request. A valid managed search adds no readiness HTTP request.

One `GET <base>/search?q=<query>&format=json[&time_range=…]` per invocation;
the query is forwarded verbatim apart from percent-encoding. Timeouts: dial
1 s, whole request 30 s (SearXNG's own budget is 3 s per engine with a 10 s
ceiling). No paging flag; re-query instead.

Envelope:

```json
{
  "schema": 1,
  "query": "nerdctl",
  "results": [
    {"title": "...", "url": "...", "content": "...", "truncated": false,
     "engines": ["google cse"], "published": null}
  ],
  "unresponsive_engines": [["brave", "Suspended: too many requests"]],
  "unknown_bangs": []
}
```

- SearXNG returns ~24 keys per result, many UI-only; emit exactly the set
  above — six keys, no `score`: SearXNG's `score` is a 1/n positional
  artefact, not a confidence, and the array position is the rank
  (2026-11-27, DECISIONS).
- A result whose `url` is not a parseable http(s) URL with a non-empty
  host is dropped before limit slicing, so a drop never consumes the
  limit (2026-11-27, DECISIONS; the brave-shell `http:///go/v1/…` class);
  a result `url` over 4096 runes is dropped by the same rule
  (2026-11-28, DECISIONS). When every result is dropped, the envelope is
  `results: []` and the
  exit is 3 — the zero-results signal, not a failure.
- Sanitise `title`/`content`: strip HTML entities and tags, strip
  ANSI/control characters, cap **each** at **500 chars** with
  `truncated: true` when either fired (2026-11-28, DECISIONS, revising
  the 2026-11-24 content-only pin — a hostile `--url` instance echoes
  an 8 MiB title otherwise, measured). `published` passes through only
  JSON scalars; a string over 500 runes becomes null.
- `unresponsive_engines` is SearXNG's own field, passed through unmodified
  (bounded by the instance-facing response-body cap). It is incomplete (an
  engine can return 0 results with no entry), so an empty list means "no
  classified failure", not "everything ran". The stderr warnings cap at
  10 entries plus one summary line (2026-11-28, DECISIONS).

**Instance-facing bounds and failure taxonomy** (2026-11-28, DECISIONS):
one `GET` with dial 1 s / whole request 30 s, and the response body caps
at **8 MiB** (`too_large`, exit 5). A 403 is `format_refused` (5) with the
message stating the fact and the advice conditional — the cause is not
knowable from the 403 itself. A 2xx whose body is not a usable search
response is `invalid_response` (5) naming what failed — never
`unreachable`: the instance answered. Any error message echoing caller
input truncates the echo (200 runes). `--query -` caps stdin at 64 KiB
(over → `invalid_flag`, never a silent buffer).

## 7. `blip read`

```
blip read <url…>                # 1..N URLs, or - (one URL per line)
```

| flag | meaning |
|---|---|
| `--max-chars` | character budget per URL, default **20000** (0 selects the default); shared by `content` and the view arrays. Omission markers are not charged to the budget, and it does not bound the size of the serialized JSON response. See allocation and truncation rules below. |
| `--outline` | only the heading outline: `[{id, level, title, chars}]` |
| `--section <id\|heading>` | one section by id or heading text; repeatable |
| `--for <query>` | rank sections against the query (BM25 over heading+paragraph chunks); top 3 passages |
| `--links` | main-content links only (`{text, url}`); navigation and footer excluded |
| `--allow-private` | permit the §11.3 non-public set (default refused — SSRF guard) |
| `--proxy URL` | use one SOCKS5 endpoint (§4) |
| `--proxies FILE` | use one random endpoint from the pool (§4) |

`read` is direct by default. If a pool wins, draw one entry uniformly at
random per invocation and use it for every URL and redirect. No alternate
proxy or direct fallback on failure. Connection or handshake failure is
`unreachable`; destination refusals retain their existing classifications.
Each object in the stdout array of a proxied invocation, including failed
multi-URL entries, adds `proxy_url` with the selected endpoint. The field
is absent on direct reads. It is not an exit IP or proof of a successful
connection. Single-URL failures retain empty stdout and the existing stderr
error object.

**The view flags (`--outline`, `--section`, `--for`, `--links`) are mutually
exclusive.** Any two in one call is exit `2`; an explicitly false view flag
(`--outline=false`) selects nothing (2026-11-28, DECISIONS). `--max-chars`
composes with any
of them. An agent that wants two views makes two calls.

When `read` emits a stdout payload, it is a JSON array with one object per
URL, in input order, even for one URL:

```json
[
  {"url": "…", "final_url": "…", "title": "…", "published": null, "modified": null,
   "lang": "en", "content_type": "text/html", "extraction": "http",
   "chars": 12, "truncated": false, "needs_js": false,
   "content": "## Service\n…",
   "outline": [{"id": "service", "level": 2, "title": "Service", "chars": 12}],
   "sections": [], "links": []}
]
```

- **Markdown is the only body format.** No `--as text`: of the 11–35 % saved
  by stripping, 75–95 % is link targets (which `--links` already exposes);
  the syntax itself is 2–3 %, and dropping it costs heading ids, code-fence
  languages and list structure.
- **No token accounting.** `chars` counts runes in `content` alone
  (2026-11-28, DECISIONS). It does not measure how much of the shared
  `--max-chars` budget was used.
- **The payload's `url` is the caller's named URL with userinfo stripped**
  (as `final_url` always was; 2026-11-28, DECISIONS): a credential in a URL
  never reaches stdout, stderr or the `Referer`.
- **Extraction produces a document model, not a blob**: an ordered list of
  sections (id, level, heading title, char count) plus front matter, links and
  metadata. The flags select views of that model; the same budget applies
  to every view.
- **Section ids** are slugs of the heading with a numeric suffix on
  duplicates (`service`, `service-2`), stable within a run so a follow-up
  `--section` call addresses the same content.
- **Chunking for `--for`**: sections split further at paragraph boundaries to
  ≤900 chars, so ranking works on pages with few or one huge heading. Output
  is deterministic — BM25, no model calls.
- **Bounded default**: a page larger than `--max-chars` returns its leading
  sections *plus* the outline, so the next call can be targeted instead of
  re-fetching blindly.
- **Truncation markers** (2026-11-27, DECISIONS): `… 7 sections omitted
  (14,300 chars)` — sections, paragraphs, links, passages, outline entries
  and section entries counted whole; the mixed form `… 2 sections, 3
  paragraphs omitted (C chars)` when whole
  sections were dropped and a kept section was cut inside; and `… C chars
  omitted` for a tail cut inside a single item. The marker is never charged
  against the cap (a bounded overshoot), and `chars` never exceeds the cap
  plus the marker's own length. `truncated: true` iff anything was dropped
  or cut anywhere in the payload (2026-11-28, DECISIONS) — the flag is the
  payload's, not `content`'s.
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
no start-tag guard, no HTML parse, no readability, no escaping, the
shared cap's cascade on `--max-chars`, `title` and `lang` empty;
`text/markdown` (and `text/x-markdown`) additionally feeds its own ATX
headings into the section model, so `--outline`, `--section` and `--for`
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
splitting, passage packing and scoring, and the cap cascade use the same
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
`final_url`, not `<base href>`; a `--for` passage before the first heading
carries the preamble's empty parent entry (`id`, `level`, `title` all
empty — unaddressable by `--section`, by design); a section ends at the
next heading of any level (no subtree selection).

**View payloads and cap composition** (the shared budget, 2026-11-28,
DECISIONS, revising the 2026-11-25/27 cap-composition pins): each URL gets
its own budget. The outline draws first, then the view's `sections`
metadata. For both arrays, an entry costs the rune count of its `id` and
`title` plus the decimal digits of its `level` and `chars`; whole trailing
entries drop. The main field — content, links or passages — takes
the remainder through the 2026-11-27 cascade unchanged within it: whole
items drop from the tail first, and when a single remaining item alone
exceeds the remainder it is cut at its finest internal boundary —
paragraphs (blank lines outside fences), then lines, then runes. A
recognized fence is atomic throughout and drops whole if it cannot fit.
The marker counts what was omitted; a section is never reduced below its
heading line, and the headingless default view is preamble-only and
rides the same cascade. Every field reports its own omissions through
the marker forms (`… M outline entries omitted (C chars)` and the
section-entry noun join them), so a partial or empty list is explicit;
`truncated: true` iff anything was dropped or cut anywhere in the
payload; the marker is never charged against the cap (the 2026-11-25
pin, a bounded overshoot). One 20000 default serves every view. Per
view:

- `--outline`: `outline` populated, `content` empty (or the marker),
  `sections` and `links` empty; the outline can use the full budget.
- `--section`: `sections` carries the matched entries in document order
  (argument order is irrelevant), `content` their markdown joined in the
  same order. An id match is exact and wins over a title collision; a
  title match is the exact plain-text heading title, first match on
  duplicates. All-or-nothing per URL: one unmatched value fails the URL
  with `no_section` naming every missing value. The cap drops whole
  matched sections from the end; a single matched section alone over the
  cap is cut within it by the cascade, never kept whole.
- `--for`: **positive only** — up to 3 passages that each carry at
  least one query term, in rank order, ties broken by document order;
  zero-score chunks are never filler (DECISIONS 2026-11-25: the model
  has no score field, so filler would look ranked). BM25 with k1=1.2,
  b=0.75, idf=ln(1+(N-df+0.5)/(df+0.5)), the length unit the rune
  count of the chunk text. Packing keeps recognized fences atomic, even
  when one exceeds the packing target. Scoring tokenizes fenced code as
  code; ordinary inline link destinations outside fences are excluded.
  `sections` carries one entry per passage —
  the parent section's
  `id`/`level`/`title` and the passage's own `chars` (duplicate parent ids
  allowed) — and `content` is the passages in rank order, each under its
  parent heading line. Every score zero — no chunk carries any query term
  — is `no_match`, never a document-order fallback. The cap drops whole
  passages from the rank tail; a single passage alone over the cap is cut
  within it by the cascade.
- `--links`: `links` in document order as `{text, url}`, no dedup;
  fragment-only hrefs, non-http(s) schemes and empty-text anchors are
  skipped; hrefs resolved absolute against the userinfo-stripped
  `final_url`, and **an href that cannot be parsed or resolved is
  emitted as written** — a malformed target is data, not a drop —
  unless classification says otherwise: ASCII tab/LF/CR are stripped
  first (browsers do the same), an http(s) scheme is kept, a
  non-http(s) scheme is skipped, and any other control byte before
  the scheme terminator marks a smuggled or corrupt target, skipped
  (DECISIONS 2026-11-25); the cap bounds the cumulative text+url chars,
  whole trailing links dropped, and a single link alone over the cap is
  cut within it by the cascade — the uniform rule's honest corner.

**Redirects stay within the named site.** A hop is followed when its hostname
shares the registrable domain (eTLD+1) of a URL the caller named in that
call; IP literals compare by exact host; `http`→`https` is allowed,
`https`→`http` never; at most 5 hops. `Referer` is sent only on same-origin
hops, built from the userinfo-stripped URL. A refused hop — outside the
named site's registrable domain, or a `Location` that cannot be used for
any reason, control bytes included (2026-11-28, DECISIONS) — is exit `5`
with `error.code: redirect_blocked` and the
target URL, so the agent can fetch it explicitly; followed hops are reported
in `final_url`. The private-address guard runs on every hop against the
§11.3 set.

**No robots.txt.** `read`'s only requests are the target URL and its
redirect hops. Read requests (the first hop and every redirect hop) are
browser-shaped at the header layer for maximum acceptance (user decision
2026-11-27, reversing §7's earlier honest-UA line): the pinned Chrome UA
`Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko)
Chrome/158.0.0.0 Safari/537.36` with `Accept:
text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`,
`Accept-Language: en-US,en;q=0.9`, `Sec-Fetch-Dest: document`,
`Sec-Fetch-Mode: navigate`, `Sec-Fetch-Site: none`, `Sec-Fetch-User: ?1`
and `Upgrade-Insecure-Requests: 1`, on a transport with HTTP/2; `Referer`
same-origin stays as ever. Instance-facing requests — search, doctor, the
instance readiness poll — keep `User-Agent: blip/<version>` and nothing
else: blip identifies itself to blip's own destination (§11).

**Single and multiple URL failures.** After argument validation, a failure
for a single URL leaves stdout empty and writes the error object to stderr,
with exit `2`, `3`, `4` or `5` as listed below. With multiple URLs, every URL
is processed even if some fail, and failed entries take the form
`{url, error: {code, message}}` in the stdout array. Exit `0` if at least one
URL produced content, or `7` if none did. `-` reads one URL per line and
cannot be combined with positional URLs. Stdin is capped at 1 MiB
(over → `invalid_flag`, 2026-11-28, DECISIONS); empty stdin is exit `2`.

**Failure taxonomy** (in `error.code`, so an agent can retry elsewhere
instead of guessing):

| code | meaning | exit |
|---|---|---|
| `http_error` | non-2xx final status | 5 |
| `unreachable` | the request failed at the transport layer (dial, TLS, refused, stalled); the message names the failure class (2026-11-28, DECISIONS — joined the closed table) | 4 |
| `paywall` | reserved — never emitted in v1 (DECISIONS 2026-11-24); a paywalled page surfaces as whatever a plain fetch yields | — |
| `too_large` | body over the internal 5 MiB cap | 5 |
| `redirect_blocked` | hop outside the named site's registrable domain | 5 |
| `needs_js` | an extracted body that is empty or a placeholder shell while the page carries scripts (2026-11-28, DECISIONS: a below-threshold body that still has content returns normally with `needs_js: true` on the URL object — the flag, not the error, is the agent's escalation hint; the error never discards content blip actually extracted) | 3 |
| `empty` | nothing extractable | 3 |
| `no_section` | a `--section` value matched no section of the page (DECISIONS 2026-11-25); per-URL, all-or-nothing per URL | 3 |
| `no_match` | a `--for` query matched no passage — every BM25 chunk scored zero (DECISIONS 2026-11-25) | 3 |
| `blocked_target` | private/refused address without `--allow-private` | 2 |
| `unsupported_type` | a media type `read` does not extract, led by `application/pdf` and covering images, video and octet-stream; the message names the media type. PDF text extraction is deferred (§13) | 5 |

## 8. `blip doctor`

```
blip doctor [--probe]
```

**Default (no engine probes):** report the resolved URL **and its source**
(`flag|env|state`) and the `instance.json` contents (§3.1), including the
installed proxy file path or single URL when configured, never the pool
contents. Reporting the source does not check proxy reachability. If the
resolved URL is usable, request `/healthz` to check reachability. On the
managed route this requires passing §9's structural validation first;
there is no extra readiness request. There is no engine traffic.

**The findings are the payload** (pinned 2026-11-25, DECISIONS): doctor
writes its single-line JSON diagnosis to stdout, including unreachable
instances, state problems and failed engines. It reports their severity
through the exit code, not through a stderr error. Argument errors still
use the stderr error object with no payload. If no URL resolves and there
is no state finding, doctor likewise emits no payload and exits `4` with
the shared `no_url` hint on stderr.

`ok` is `reachable ∧ problems empty ∧ (with --probe) every probed engine
ok`. Exit: `0` healthy; `4` if an attempted reachability check failed — it
wins over problems, and the payload carries both; `5` for problems or a
failed engine otherwise, except `runtime.unavailable` on an unverified
managed record is exit `4`; `2` for argument errors. A managed probe
checks all seven enabled engines and can exit `5` for an individual
upstream failure.

**Problems carry call-level findings, from a closed registry** (pinned
2026-11-25, DECISIONS): `state.invalid` — on the managed route, confirmed
invalid state under §9, including an orphan; return `ok:false`,
`reachable:false`, the reason and the `down` then `up` hint, exit `5`.
`runtime.unavailable` — a present managed record cannot be verified due to
missing runtime or failed runtime operations; return `ok:false`,
`reachable:false`, exit `4`. Neither makes requests even with `--probe`,
and both preserve any usable record and resolved URL/source. For flag or
env URLs, `state.invalid` remains a file-only finding (unreadable,
malformed, no URL, or unusable HTTP(S) URL); it does not gate the dial and
there is no managed-runtime finding on that route.
`config.unreadable` — with `--probe`, `/config` is not a usable
response: non-2xx, undecodable, or without `engines` as a non-null
array (the probe candidates — the M2 `results`-key precedent, pinned
2026-11-25 DECISIONS; `version`/`limiter`/`public_instance` decode as
found), and then `version`/`limiter`/`public_instance`/`engines` are
omitted; `settings.formats` — the preflight answered 403;
`search.unavailable` — the preflight failed otherwise: non-2xx, or a
body unusable as a search response under M2's `results`-key rules —
the preflight, never the per-engine probe, owns body usability. Unreachable is not a problem entry (`reachable:
false` carries it) and a failed engine is not a problem entry (`engines[].ok`
carries it) — but both flip `ok` and the exit. `problems` and `engines` are
never null: empty arrays.

**`--probe` (online, slower):** `/config` (version, limiter, public_instance,
engine list) → a `format=json` preflight (`GET /search?q=blip-doctor&format=json`;
a 403 becomes `problems:[{code:"settings.formats"}]` — it checks the
*effective* configuration, not the mounted file) → per-engine probes. A
preflight failure aborts before any engine probe (`engines: []`). Order:
`/healthz` → `/config` → preflight → probes of enabled engines only,
sequential in `/config` order. Budgets: `/healthz` dial 1 s / total 5 s;
`/config`, the preflight and each engine probe dial 1 s / total 20 s (the
constants live in `internal/search`; the caller's context is always
honoured). Every instance-facing response body caps at 8 MiB — a body
over the cap is the existing unusable-body finding for its step
(`config.unreadable` for `/config`, `search.unavailable` for the
preflight, the engine's `error` for a probe; 2026-11-28, DECISIONS).
In the JSON payload, `engines[].name` and `engines[].error` echo at most
their first 500 runes, without a truncation marker. That cap is for display
only: the full decoded name from `/config` is used for the `engines` query
value and exact matching in `unresponsive_engines`. Distinct engines can
have the same displayed name. There is no total deadline across engines:
the sequence runs on per-engine budgets.

**The per-engine probe** is one
`GET /search?q=blip-doctor&format=json&engines=<name>` — SearXNG's `engines`
request parameter selects the advertised engine. `ok` is request-level: a 2xx
with the engine absent from `unresponsive_engines`. `results` is the raw
result count, no cap, and **0 results with no unresponsive entry is data,
not a failure** — the probe query is no ground truth. `error` is the
unresponsive reason verbatim, else `http <status>` or the transport error;
`latency_ms` the whole request's wall time.

**Probe-set selection:** the targeted instance's enabled `/config` engines,
in response order, for both managed and user-managed URLs. No second
engine list or selection flags. The former `--engines` and `--all-engines`
flags are unknown flags (`2` `invalid_flag`, no HTTP).

Output JSON:
`{ok, url, source, reachable, instance, version, limiter, public_instance,
problems:[{code, message}], engines:[{name, enabled, ok, results, error,
latency_ms}]}`. `version`, `limiter`, `public_instance` and `engines` come
from `/config` and are present only with `--probe`; the payload's `limiter`
is `/config`'s `limiter.enabled` bool (upstream it is an object). `instance`
is the state record as read, or null, reported whenever the file is usable,
whatever resolved the URL; `url` and `source` are null when nothing
resolved. `version` comes from `/config` verbatim.

**Engine failures are handled statically, not with client-side bookkeeping.**
SearXNG already suspends engines it can classify; its gaps (engines retried
every query, engines returning 0 results silently) are reported by
`doctor --probe`, and the fix is to prune engines in `settings.yml`
(`use_default_settings: {engines: {remove|keep_only}}`) on an instance you
run yourself. The managed instance ships a fixed embedded engine set and is
not user-configurable. M15 keeps seven enabled engines: five core engines
(`google cse`, `google cse images`, `github`, `stackoverflow`, `mdn`) and
`duckduckgo` and `brave` for web search. The only DuckDuckGo variant is
stock `duckduckgo` (`!ddg`), using `https://html.duckduckgo.com/html/`.
DuckDuckGo and Brave stay enabled regardless of probe or search results.
`google cse images` is the only image engine. No health.json, no
`--engine-health`, no hysteresis.

## 9. `blip instance up|down`

```
blip instance up   [--image TAG] [--proxy URL] [--proxies FILE]
blip instance down
```

nerdctl is the **only managed runtime** (2026-11-27, DECISIONS):
detection is always `nerdctl` in PATH, there is no `--runtime` flag
on either command — a passed `--runtime` is an unknown flag under
§3's ordinary rules. To use another setup, point `--url` at an instance you
run yourself. M6 shipped Docker and Podman backends; M7 removed them and
kept nerdctl, the only runtime that passed live checks. Podman's socket
was off by default, and its settings bind mount was unreadable under
SELinux (see DECISIONS, 2026-11-27).

**State directory and lock.** Resolve the home of the OS account for the
UID used in `com.blip.searxng`. Do not take it from `HOME`, `XDG_STATE_HOME`,
`XDG_RUNTIME_DIR`, or `TMPDIR`, and do not fall back on account lookup failure.
The Linux managed build uses the local `/etc/passwd` account entry and
requires an absolute home; an NSS-only account without a local entry is
unresolved. There is no automatic migration or cleanup of old paths. Both lifecycle
commands create the directory at 0700 if needed and hold a nonblocking
exclusive flock on the directory itself through the last managed operation.
Open the lock target read-only without creating a file; never create a
lockfile, remove or replace the directory. Contention fails immediately with
exit `4` `runtime_error` naming the contention, empty stdout, no progress,
runtime operations or managed file writes. Other lock failures are also exit
`4`. Managed requests use the same path but do not create or lock it.

**Structural validation.** Cold creation is eligible only with no state
record and no container labelled for this UID. A present record must be
usable, match the detected backend and the recorded container's ID (allowing
nerdctl short IDs) and owner, and have no additional or mismatched labelled
containers. A record pointing to a gone or stopped container is invalid.
The running container must publish the recorded exact URL
`http://127.0.0.1:<published-port>`, with a port in 1–65535 and no other
components. Its on-disk `settings.yml` must match the settings label and be
consistent with the current embedded defaults and saved proxy source (§10).
The image label must match the saved image ref. A labelled container without a record is an
orphan, never adopted.

`up` also checks the selected ref against the record. The default is
`docker.io/searxng/searxng:latest`; `--image` accepts a nonempty exact ref
(tag or digest), and an empty value is `invalid_flag` (2). On a structurally
valid running instance, verify direct readiness and report already running,
without pull, mutation or file rewrite. Non-cancellation readiness failure
is invalid state. All confirmed invalid state fails with exit `5`
(`adopt_refused` for an orphan; otherwise `state_mismatch`), naming the
reason and telling the caller to run `blip instance down` then
`blip instance up`. No probing on structural refusal and no replacement,
pull, restart or repair on refusal. Runtime or cancellation failures are
exit `4`.

**Proxy source.** `up` accepts the §4 search inputs. No input reuses the
installed source on a healthy running instance; on cold creation it
means no proxy. For a running instance an explicitly supplied source must
match the recorded absolute, lexically cleaned file path or trimmed single
URL. A different source is `state_mismatch`, before readiness. Never read
the source pool file on reuse or during managed validation. Editing,
replacing or deleting it does not change a running instance. To apply
edits or change or clear the source, run `down` then `up` with the desired
input. `down` rejects the proxy flags and ignores proxy environment inputs.
The record adds at most one of `proxy_file` and `proxy_url`, and successful
`up` reports that same field on its single status line without listing the
pool. Without a proxy source the record and output are unchanged.

Managed `search` and `doctor` use the structural check without comparing
to a default or selected image and without an extra readiness poll.
The check runs before SearXNG HTTP, not under a lock held across HTTP.
Without a record, a read-only label lookup when available distinguishes
an orphan from a clean slate. With a present record, missing runtime or
operation failure leaves the state unverified and blocks HTTP (§§6, 8).

**Cold start.** Emit a starting line, provision settings at 0644, pull the
exact selected ref (even if cached), create a single-run container with a
fresh secret and loopback port, start it, verify readiness, save the state
record, then emit the started summary. M17's pull-on-create rule and
nerdctl's image identity and caching still apply: no digest resolution,
aliases, fallback after pull failure, or refresh check on reuse. No restart
policy or `--rm`. The deliberate refresh is `down` then `up`.

Readiness uses the egress client with the rule `{127.0.0.1}` (§11.3) and
`GET /healthz` at the canonical endpoint. Only a direct 2xx is ready;
redirects are never followed. The dial timeout is 1 s, the attempt timeout
2 s, the poll interval 200 ms, and the ceiling 30 s; honour caller
cancellation. After a failed cold start, attempt stop and removal of only
the new container, on a detached bounded cleanup context even on
cancellation; warn after the error if cleanup is incomplete.

**Teardown.** Under the same lock, stop (`-t 5`) and remove all
current-user Blip-labelled containers, running or stopped, recorded or
unrecorded. A record alone is not deletion authority: verify ownership
before mutating a recorded ID, and always attempt the label sweep even
after record or recorded-operation failure. Already gone is tolerated.
Use nerdctl's per-container `rm --volumes` for teardown and cold-start
cleanup; preserve named volumes and images, and do not force-remove, prune
or delete old orphaned volumes of unknown ownership. An anonymous-volume
cleanup warning means incomplete cleanup even if nerdctl returns zero.
Remove `instance.json`, `settings.yml`, and stale atomic-save temporaries
named `.instance-<digits>.json`; retain the directory and unrelated files.
Attempt all safe steps, including file cleanup with a missing runtime.
Report the first failure once; retain a later anonymous-volume warning
when it is not already in the error.

**Output and errors.** All normal lifecycle text is single-line status on
stdout, regardless of capture. Only cold `up` emits a starting line, which
may precede a failure; only successful `up` emits a started or already-running
summary with the ready URL, backend, container ID and image ref. No bare
URL. Successful `down` emits one outcome, including when already down;
failed `down` has empty stdout. No raw pull chatter or per-operation
notices. stderr holds one §3 JSON error on failure plus relevant warnings.
Lifecycle error registry: `no_runtime`, `pull_failed`, `start_failed`,
`runtime_error` (exit 4); `adopt_refused`, `state_mismatch`,
`settings_write` (exit 5). `settings_write` covers settings provisioning
and recording failures and names the path. Usage errors stay exit 2.

Runtime detection:

| backend | detection / notes |
|---|---|
| nerdctl CLI | `nerdctl` in PATH — see caveats below |
| none | exit `4`, suggest `--url` |

Detection dials nothing and reads no `DOCKER_HOST`: a docker or podman
socket on the machine is invisible to blip.

- nerdctl (rootless): allocate the port in Go (`net.Listen("127.0.0.1:0")`,
  close, retry on bind failure) because rootless auto-allocation is not
  implemented; no `--rm`; inject settings by read-only **file** bind mount
  (`nerdctl cp` refuses stopped containers in rootless mode).
- Mount the settings **file**, never the directory: the entrypoint chowns a
  bind-mounted config *directory*, which under rootless becomes owned by a
  subuid the user cannot write. The bind source must be 0644 before create
  (the container's `searxng` user, uid 977, must read it; it carries no secret).

## 10. Settings provisioning

SearXNG's stock `settings.yml` is ~3500 lines / 353 engines. blip embeds a
small file that merges over the defaults via `use_default_settings`, its
engine list pruned by `keep_only` and web engine enablement set by the
top-level overrides (§8):

```yaml
use_default_settings:
  engines:
    keep_only:
      - google cse
      - google cse images
      - github
      - stackoverflow
      - mdn
      - duckduckgo
      - brave

engines:
  - name: duckduckgo
    disabled: false
  - name: brave
    disabled: false

general:
  instance_name: "blip"
  # wikipedia, wikidata, openstreetmap refuse to register without this
  contact_url: "https://example.invalid/contact"

search:
  formats: [html, json]   # stock is [html] → 403 on format=json
  autocomplete: ""

server:
  limiter: false
  public_instance: false
  image_proxy: false
  base_url: false

outgoing:
  request_timeout: 3.0
  max_request_timeout: 10.0
```

`search.formats` has **no** env mapping (`-e SEARXNG_SEARCH_FORMATS=…` still
yields 403), so a file is unavoidable. `secret_key` does map: the file carries
no secret; `instance up` passes `SEARXNG_SECRET=<random>` in the container
environment at create time.

Blip provisions embedded bytes on cold creation. If a proxy is selected,
validate its input before progress, settings writes, pull, create and
readiness, and render the ordered URLs under `outgoing.proxies` for `all://`
(one list entry for a single URL). SearXNG owns round robin per outbound
engine request, not per Blip search. Ensure 0644 before create, correcting
mode alone when bytes already match. A write failure is exit 5
`settings_write`. Validation checks the actual installed bytes against the
container's SHA-256 label, and verifies the current defaults, installed
settings shape and recorded proxy source without reopening the original
pool file. Without a proxy the settings are exactly the embedded bytes.
Missing or modified installed settings require `down` then `up`. Refusal
and healthy reuse do not rewrite settings.

## 11. Egress and privacy invariants

1. **One search destination.** No provider registry, no `auto`, no keyless
   defaults, no multi-backend search. The only search host is the configured
   instance.
2. **Errors are terminal.** Unreachable or misconfigured → exit 4/5, never a
   reroute.
3. **Verifiable, not documented.** Every call gets a client from
   `internal/egress` that rejects any destination outside the rule for that
   call: the instance's host for `search`; for `read`, the hosts the caller
   named plus redirect hops within their registrable domains. Ambient proxy
   environment variables cannot add a destination. A proxied read dials its
   one explicitly selected SOCKS endpoint and enforces the destination rule
   before tunnelling (see below). `search` never follows redirects; §6
   defines how it classifies them.
   `read` refuses non-public addresses unless `--allow-private` is set
   (2026-11-28, DECISIONS: the refused set is loopback,
   RFC1918/ULA, link-local, and everything that is not global unicast or
   sits in an IANA special-purpose block — CGNAT 100.64/10 (cloud metadata
   lives inside it), benchmarking 198.18/15, 192.0.0.0/24, 192.88.99.0/24,
   240/4 with broadcast, all multicast; IPv4-mapped addresses unmapped
   before the check; `--allow-private` permits exactly that set).
4. **No telemetry, no phone-home, no update checks.**
5. **`blip doctor` names the destination** in its JSON output, so an agent
   can verify where its query went.
6. **Reads are direct by default.** `blip read` never uses SearXNG. For an
   explicit SOCKS5 route the proxy endpoint is separately authorised
   infrastructure and can itself be private. Resolve each destination
   locally (also with `socks5h://`), check the site and private-address
   rules, and pass only checked IP literals to the proxy. Keep the original
   hostname for HTTP Host and TLS verification and keep DNS and SOCKS
   negotiation within the connect and chain budgets. No cookies; `Referer`
   only on same-origin hops; no fetch outside the named sites.
7. **No query data is recorded.** Only lifecycle commands create managed
   files or directories: the account state directory, `instance.json`
   and its atomic-save temporary files, and `settings.yml`. No lockfile.

**Fingerprint** (2026-11-27, DECISIONS): read requests are Chrome-shaped
at the header layer and nothing blip-specific remains on the wire (§7);
below it the TLS and h2 fingerprints are Go's own — classifiable as a
non-browser client, never as blip. `Accept-Encoding` stays Go's own
`gzip`: advertise only what is decoded. Composite fake-browser walls exist
— discord.com, measured 2026-11-27: the honest blip UA passes (200), the
Chrome-claimed header set is refused (403, deterministic over three runs),
and uTLS does not unblock it because the tell is the h2 layer — and they
sit at the browser boundary §7 already draws: closing h2 means replacing
`net/http` (§12's explicit rejection) and still leaves cookies,
subresources and h3. No corpus site gates on the TLS ClientHello (probe:
8 sites × three request shapes — today's blip, the §7 header set over
Go's TLS, uTLS's Chrome ClientHello); mimicry is deferred (§13).

Honest ceiling: SearXNG hides *who*, not *what* — engines still receive the
query from the instance's IP. Query-level privacy needs own-index engines; a
documented trade, not a default.

## 12. Dependencies

Ground rules: stdlib first; no HTTP client library, framework, logger or
retry library (`net/http`, `log/slog`, explicit budgets); anything parsing
attacker-controlled HTML gets a mature library. Builds are `CGO_ENABLED=0`,
no `vendor/` — `go.sum` is the integrity record. Linked module floor: Go
1.26 toolchain.

Direct modules:

| module | packages imported | why |
|---|---|---|
| `golang.org/x/net` | `html`, `html/charset`, `idna`, `publicsuffix` | HTML5 parser/DOM for every read view; charset decoding; IDNA host normalisation for the allowlist; eTLD+1 for the redirect policy |
| `codeberg.org/readeck/go-readability/v2` | root | main-content extraction; `Article.Node` is the document model (the go-shiori fork is deprecated upstream) |
| `github.com/JohannesKaufmann/html-to-markdown/v2` | root, converter, plugins | HTML → markdown, incl. `ConvertNode` for section subtrees |
| `github.com/spf13/pflag` | `pflag` | flags after positionals, repeatable `--section`, `-n`/`--limit` pairs |
| `github.com/gofrs/flock` | `flock` | crash-safe managed directory lock |

Rejected, with reasons: Docker client libraries (19–21 modules incl.
OpenTelemetry for eight endpoints — and since 2026-11-27 there is no
Engine API client at all, §9's nerdctl-only decision);
cobra/kong/urfave (pflag plus ~30 lines of dispatch suffice); goquery (neither
extraction library imports it); bbolt (no cache); robotstxt (robots.txt not
consulted); yaml libraries (settings are embedded and written, never
parsed); `x/term` (stdlib `ModeCharDevice` suffices); testify (stdlib
testing).

Known dependency risks: `x/net/html` has no node limit — the 5 MiB body cap
does not bound DOM size, so hostile-page handling pre-scans with
`html.NewTokenizer` and bails on a start-tag count; `go-shiori/dom` (via
readability) is the least-maintained piece, a pure transform over
`x/net/html`, and blip avoids its chardet path by pre-decoding with
`charset.NewReader`.

## 13. Deferred

| deferred | why |
|---|---|
| `mcp serve` | cheap once the CLI contract is stable; adds a protocol dependency |
| `search --read-top N` | fan-out reads; `--urls \| blip read` covers it |
| `completion` | human convenience |
| `config set` | env + `instance.json` suffice; a fourth source is not worth it |
| page cache | the only win is a repeat `--outline`→`--section` fetch; revisit with a measured repeat-read rate |
| engine health tracking / scheduled probing | static pruning (§8) gets the win without client state |
| auto-start / idle-stop of the container | needs a long-lived owner (IPC, spawn races, adoption, timers); `instance up` is explicit instead |
| persistent browser navigation | needs an owner process; per-invocation read covers most flows |
| Windows instance management | untested there; Linux-only in v1 |
| PDF text extraction | v1 refuses `application/pdf` `unsupported_type` (§7); the fork to settle when taken: poppler `pdftotext` via os/exec (§9's nerdctl is the precedent) vs a pure-Go extractor, weaker on real papers |
| TLS ClientHello mimicry | uTLS Chrome preset for reads; deferred until a measured corpus site gates on it — none does (2026-11-27, 8-site probe); the h2 layer it does not close needs a `net/http` replacement, which §12 rejects |
