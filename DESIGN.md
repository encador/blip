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
- `search`, `read` and `doctor` are pure Go with no platform-specific
  behaviour and are expected to work on macOS/Windows without being gated.
- `instance up|down` is **Linux-only in v1**; container-runtime detection on
  Windows is untested and deferred (§13).

## 2. Process layout

```
agent ──exec──> blip (one short-lived process)
                  │
                  ├─ config: --url | BLIP_SEARXNG_URL | instance.json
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
| `internal/instance` | `up`/`down`: settings provisioning, port, readiness, labels, lock |
| `internal/config` | precedence: flag → env → state → error |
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

- `instance up` prints **only the URL line** to stdout (progress and
  warnings are text on stderr), so `SEARXNG_URL=$(blip instance up)`
  works;
- `--urls` always prints one URL per line;
- `--help`/`--version` are always text.

stdout carries only the payload. stderr carries hints, warnings and
errors — errors always as a single-line object of the shape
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

Only `instance up` and `instance down` mutate anything (the container,
`instance.json` and `settings.yml`). `search` and `read` are pure request/response: no cache, no
history, nothing to purge.

### 3.1 Names

| thing | value |
|---|---|
| state file | `$XDG_STATE_HOME/blip/instance.json` — `{url, container_id, backend, version, started_at}`; `version` is the selected image ref, also carried by `com.blip.image` |
| locks | `$XDG_RUNTIME_DIR/blip/instance.lock` (fallback `$TMPDIR/blip-$UID/`) |
| settings file | `$XDG_STATE_HOME/blip/settings.yml` — embedded bytes, written by blip, never parsed |
| container | name `blip-searxng-<uid>`; labels `com.blip.searxng=<uid>`, `com.blip.settings-sha256`, `com.blip.image` |
| env | `BLIP_SEARXNG_URL` (accepted alias: `SEARXNG_URL`) |

## 4. Configuration precedence

1. `--url` flag
2. `BLIP_SEARXNG_URL` env (alias `SEARXNG_URL`; when both are set,
   `BLIP_SEARXNG_URL` wins)
3. `instance.json` from a previous `blip instance up`
4. exit `4`, with a hint naming both fixes (set `BLIP_SEARXNG_URL`, or run
   `blip instance up`)

A `--url` that was passed — even empty — must parse as an http(s) URL with
a non-empty host; anything else (empty, hostless, port-only, scheme-less)
is exit 2 `invalid_flag`. A bad passed `--url` never falls through to env
or state: a silent destination change is the one behaviour blip must not
have. An unreadable or malformed `instance.json` is ignored for resolution
(the exit-4 hint stands); surfacing state inconsistencies is `doctor`'s
job (§8).

## 5. Exit codes

| code | meaning |
|---|---|
| 0 | success (for multi-URL `read`: at least one URL produced content) |
| 2 | bad arguments: bad flag or value, query ≥ 500 chars, blocked target, combined `read` view flags, `!!` external bang |
| 3 | no results / no extractable content (distinct from failure) |
| 4 | target unavailable: instance unreachable, no URL configured, container failed to start, fetch failed |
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
blip doctor [--probe] [--engines a,b] [--all-engines]
```

**Default (no engine probes):** report the resolved URL **and its source**
(`flag|env|state`) and the `instance.json` contents (five keys: `url`,
`container_id`, `backend`, `version`, `started_at`; no port field). If the
resolved URL is usable, request `/healthz` to check reachability. There is
no engine traffic.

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
failed engine otherwise; `2` for argument errors. M15's live acceptance
budget is ≤ 25 s for a named probe of the five core managed engines below.
A default probe still checks all seven enabled engines and can exit `5`
if DuckDuckGo or Brave fails. For comparison, M8's previous 11-engine set
took 4–9 s in its live measurements (2026-11-27, DECISIONS).

**Problems carry call-level findings, from a closed registry** (pinned
2026-11-25, DECISIONS): `state.invalid` — the state file exists but
is unusable (unreadable, malformed, no url, or a url that is not a usable
http(s) URL — v1's whole definition; container-vs-state checks are M6's);
the state url's usability is a finding, never a dial gate: the dial
answers the resolved base whenever that base is usable, and with the
state url itself as the resolved base an unusable one records no request
(pinned 2026-11-25, DECISIONS);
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
`/healthz` → `/config` → `--engines` name validation → preflight → probes,
sequential in `/config` order. Budgets: `/healthz` dial 1 s / total 5 s;
`/config`, the preflight and each engine probe dial 1 s / total 20 s (the
constants live in `internal/search`; the caller's context is always
honoured). Every instance-facing response body caps at 8 MiB — a body
over the cap is the existing unusable-body finding for its step
(`config.unreadable` for `/config`, `search.unavailable` for the
preflight, the engine's `error` for a probe; 2026-11-28, DECISIONS).
In the JSON payload, `engines[].name` and `engines[].error` echo at most
their first 500 runes, without a truncation marker. That cap is for display
only: the full decoded name from `/config` is used for selection, the
`engines` query value, and exact matching in `unresponsive_engines`.
Distinct engines can have the same displayed name; the display value is
not necessarily a valid `--engines` value. There is no total deadline
across engines: the sequence runs on per-engine budgets, and
`--all-engines` against a stock instance runs as long as its engine list
takes — §8's wall-time line describes the managed set only.

**The per-engine probe** is one
`GET /search?q=blip-doctor&format=json&engines=<name>` — SearXNG's `engines`
request parameter selects exactly those engines (verified in source,
`searx/webadapter.py:181-199`; upstream drops unknown names silently, so
blip validates names against `/config` itself). ok is request-level: a 2xx
with the engine absent from `unresponsive_engines`. `results` is the raw
result count, no cap, and **0 results with no unresponsive entry is data,
not a failure** — the probe query is no ground truth. `error` is the
unresponsive reason verbatim, else `http <status>` or the transport error;
`latency_ms` the whole request's wall time.

**Probe-set selection** (pinned 2026-11-25, DECISIONS): candidates are the
`/config` engine list in order; the default probe set is the enabled ones;
`--all-engines` probes all; `--engines` selects from the **full** list
regardless of enabled — the user naming an engine outranks its default. A
name unknown to `/config` → exit `2` `invalid_flag` naming it, checked
after `/config` and before any probe request. `--engines`/`--all-engines`
without `--probe` → exit `2`; both together allowed, the named set wins;
`--engines` values are trimmed and a blank-after-trim value is
`invalid_flag`. The trimmed value must match the full decoded name,
not a displayed prefix.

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
blip instance up   [--image TAG]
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

`up` is synchronous and single-run. It reuses a healthy instance when the
selected image and settings have not changed.

1. `flock` `instance.lock`.
2. Detect the runtime (below), read `instance.json`, resolve the container:
   - no state file, no labelled container → cold start;
   - no state file but a labelled container exists → exit `5`: `up` never
     adopts a container whose provenance it cannot verify (run `down`, which
     sweeps the label, then `up`);
   - state and container disagree (the recorded backend is not the
     runtime in effect — 2026-11-28, DECISIONS; recorded backend cannot inspect the
     recorded id; id resolves to a container without our label; a labelled
     container is not the recorded id) → exit `5`;
   - for a **running** recorded container, the recorded URL must exactly
     equal `http://127.0.0.1:<published-port>` with a valid port (1–65535)
     and no other components. A disagreement → exit `5` `state_mismatch`
     identifying the URL disagreement, with empty stdout and no probe,
     pull, settings change, state repair, or container mutation. A stopped
     container may report no port; skip the URL comparison and recreate
     under the same backend, owner and label rules;
   - state present, container gone, no labelled container → cold start;
   - after the state and ownership checks, pull and resolve the default
     image before deciding whether to reuse the recorded container, even
     when it is healthy; compare the pulled repository digest with the
     container's actual image identity, not its tag or image config ID;
   - labels `com.blip.settings-sha256` or `com.blip.image` differ from the
     embedded settings or selected ref, the refreshed default digest
     differs, or the container is not running or fails readiness → pull
     first if not already pulled, stop, remove, then continue cold start
     without pulling again. There is no `--recreate`. A failed `up` that
     has already removed the recorded container deletes `instance.json`;
   - labels and, for the default, digest match and the canonical endpoint
     returns a direct `/healthz` 2xx → exit `0` and print that canonical URL
     without rewriting state or settings. A different explicit ref is
     not pulled on healthy reuse.
3. Cold start: choose an ephemeral loopback port; provision the embedded
   settings file at 0644 before create (§10); if not already pulled,
   pull the image (progress to stderr), and for the default resolve the
   pulled digest. Create from that immutable image for the default,
   without re-resolving the tag or pulling again; otherwise create from
   the selected ref. Create with a fresh `SEARXNG_SECRET`, start, and wait
   for a direct `/healthz` 2xx on the published loopback endpoint. Only
   then write `instance.json` and print the canonical URL.

Pull or default digest resolution failure is exit `4` `pull_failed`:
no URL, no fallback to a cached image, and no mutation of an existing
container, its settings or its state record. The previous dated default
is replaced on a successful default `up` without a manual `down`.

Containers are **single-run**: no restart policy, no `--rm`/AutoRemove
(nerdctl rootless rejects `-d --rm` anyway). A stopped container is finished;
it is removed and recreated. Errors are the runtime's own, in the foreground.

`down`: stop (`-t 5`), remove, delete `instance.json`, and always sweep
labelled containers left by a crashed run; "already gone" is success.
Down is **best-effort end to end**: every step is attempted, the first
failure reported once after everything has been tried — one backend
hiccup never strands the state record or a leftover behind it.
Exit `0`; `4` no runtime / backend failure.

**Error codes, outputs and pins** (added 2026-11-26, DECISIONS;
`no_runtime` narrowed 2026-11-27): the
instance commands speak the §3 stderr object with a closed registry —
`no_runtime` (exit 4: detection found no nerdctl in PATH; the message
names nerdctl and suggests `--url`), `pull_failed` (4),
`start_failed` (4: create or start error, or the readiness ceiling),
`runtime_error` (4: a backend operation failing mid-flow — list,
inspect, stop, remove), `adopt_refused` (5), `state_mismatch` (5: every
state/container disagreement, plus an unreadable, malformed or incomplete
state file on `up` — blip never silently overwrites a state file it
cannot read; `down` ignores state readability, deletes the file and
sweeps by label regardless), `settings_write` (5) — covering any state-home write failure, the
settings file **or** `instance.json` itself; the message names the
path. Exit map per §5:
`up` 0/2/4/5, `down` 0/2/4. stdout on success: `up` prints **only the
URL line**, `down` prints nothing; stderr: pull progress forwarded
verbatim, one plain-text line per mutation action, errors the
single-line JSON object as ever.

Pins, same date (the runtime-flag pins withdrawn 2026-11-27; the lock
pin revised 2026-11-28): the
lock is a **blocking** `flock` held by both commands for the whole flow,
acquired context-aware — no timeout, flock releases on process death, so
no stale-lock case exists, and a parked `up`/`down` exits promptly when the
caller's context is cancelled (SIGINT/SIGTERM included; 2026-11-28,
DECISIONS) — so a second `up` serialises and then
re-runs the decision table; `--image` takes any non-empty ref and
an empty one is `invalid_flag` 2. The default is the official
`docker.io/searxng/searxng:latest`; selecting that exact ref explicitly
also refreshes it. The `com.blip.image` label and state `version` retain
that selected ref, not the resolved digest. The stop timeout is
5 s everywhere (recreate and `down`); the readiness poll goes through
the egress client with the rule `{127.0.0.1}` (§11.3 — it is a blip
call) and issues `GET /healthz` at the canonical loopback endpoint.
Only a direct 2xx is ready; redirects are never followed (even on the
same origin) and count as failed attempts, not terminal errors.
The dial timeout is 1 s, the attempt timeout 2 s, the poll interval
200 ms, and the ceiling 30 s; the caller's context is always honoured.
On readiness failure after create the new container is stopped and
removed: a failed start leaves no new container —
best-effort: the reported failure still wins, the stop/remove is
attempted even on a wedged path, and a cleanup that itself fails names
the leftover on stderr after the error object; the detached cleanup
carries its own deadline (2026-11-28, DECISIONS).
Doctor is unchanged: container-vs-state checks are `up`'s decision
table (DECISIONS 2026-11-25 stands).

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
no secret and stays byte-identical across installs; `instance up` passes
`SEARXNG_SECRET=<random>` in the container environment at create time.

The file is owned by blip: written from the embedded bytes when absent or
when the bytes differ from disk, hand edits overwritten on the next create,
never parsed by blip (`doctor --probe` checks `format=json` by request, not
by reading the file). Provision mode 0644 before create even if the bytes
already match. For matching bytes, change only the mode if needed, without
rewriting or replacing the file or changing its mtime. Provisioning failure
is exit 5 `settings_write`, before create. The hash of the embedded bytes is
stored in the container label `com.blip.settings-sha256`, which `instance up`
compares **before** the healthy short-circuit. A healthy idempotent `up`
leaves settings alone; on recreate the order is pull → stop/remove →
provision → create, so no settings change occurs under the running container.

## 11. Egress and privacy invariants

1. **One search destination.** No provider registry, no `auto`, no keyless
   defaults, no multi-backend search. The only search host is the configured
   instance.
2. **Errors are terminal.** Unreachable or misconfigured → exit 4/5, never a
   reroute.
3. **Verifiable, not documented.** Every call gets a client from
   `internal/egress` whose `DialContext` rejects any host outside the rule
   for that call: the instance's host for `search`; for `read`, the hosts the
   caller named plus redirect hops within their registrable domains. The
   transport is built with `Proxy: nil` — the proxy environment must not add
   an egress destination. A test asserts no request dials outside its rule.
   `search` never follows redirects; §6 defines how it classifies them.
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
6. **Reads are direct.** `blip read` connects to the target site from the
   user's machine, no instance in front of it; no cookies; `Referer` only on
   same-origin hops; nothing fetched that the caller did not name, save an
   in-domain redirect hop.
7. **Nothing is recorded.** The only files blip creates are `instance.json`,
   `settings.yml` and the lock file
   `$XDG_RUNTIME_DIR/blip/instance.lock` (plus its directory; 2026-11-28,
   DECISIONS) — the first two only via `instance up`, none holding query
   data.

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
| `github.com/gofrs/flock` | `flock` | crash-safe `instance.lock`, Unix and Windows |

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
