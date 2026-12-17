package cli

import "strings"

// Top-level help composes these strings. Each command prints its own section
// verbatim, including its final newline (DESIGN §3).
const helpHeader = `Usage:
  blip [global flags] <command> [args]

Commands:
  search          search DuckDuckGo Lite
  read            read a document or artifact

blip gives agents web access: search with no setup and read named resources
as Markdown or verbatim text. Each invocation is one short-lived process.

Global flags:
  --help          show this help; on every command
  --version       print build information (top-level only)

Proxy environment (search and read):
  BLIP_PROXIES    SOCKS5 pool file
  BLIP_PROXY      one SOCKS5 URL

Bounding output:
  Search returns up to ten results. Bound read content with --max-chars.
  Piping blip through head or wc can mask blip's exit status.

Streams:
  stdout carries a single-line JSON payload, or text for help and version.
  stderr carries errors as single-line JSON: {"error":{"code":"…","message":"…"}}.

Exit codes:
  0  success
  2  bad arguments: bad flag or value, blocked target, combined read views
  3  no results or no extractable content
  4  target unavailable: transport failure
  5  upstream or policy error: unexpected response, unsupported media type, too large, blocked redirect
  7  multi-URL read in which no URL produced content

Per-command details:
  blip <command> --help prints that command's section.
`

const searchQueryRule = "Do not use site: or literal double quotes in search queries."

const helpSearch = `Usage:
  blip search [flags] <query…>
  blip search [flags] -

Search DuckDuckGo Lite with one request and no setup. Words are joined
with spaces and sent literally. A lone "-" reads stdin (64 KiB cap) and
trims surrounding whitespace. The query must be 1–500 runes.
` + searchQueryRule + `
Shell quoting is fine: blip search "two words" passes one argument without
quote characters. blip search '"two words"' passes literal quotes and is
rejected. In scripts, pass the query text as an argument, not its JSON encoding.

Search flags:
` + proxyFlagsHelp + `
` + proxyRulesHelp + `
Routing: a winning pool draws one initial endpoint plus up to three
distinct alternates for the whole invocation. Detected external errors —
a failure reaching the proxy or moving the request through it, an HTTP
error status including 202 challenges, an unexpected redirect, or an
unusable search page — retry the same request through pool alternates;
local policy refusals and oversized bodies do not. A single --proxy and
direct make one attempt, and no mode falls back to direct. Target names
are resolved locally even with socks5h://; only checked IP literals are
sent to the proxy.

Output is one JSON object with the submitted query and up to ten organic
results (title, url, snippet, truncated). Proxied output adds proxy_url
naming the endpoint whose attempt completed the response; every payload
carries proxy_rotations counting pool advances during the request
(0 = none). No redirect following, no result paging, no fetching of
result links or page assets.

Exit codes:
  0 success · 2 bad arguments · 3 no results (results: []) · 4 unreachable · 5 upstream or policy error (unexpected_redirect, http_error, invalid_response, too_large)
`

const helpRead = `Usage:
  blip read [flags] <url…>
  blip read [flags] -

Read URLs are positional and repeatable; "-" reads the URL list from stdin,
one URL per line.

Output is one JSON array, one object per URL, in input order — whatever the
count.

Read flags:
  --max-chars int         character budget per URL (default 20000; 0 means the default)
  --outline               only the heading outline
  --section <id|heading>  one section by id or heading text; repeatable
  --links                 main-content links only
` + proxyFlagsHelp + `  --allow-private         permit loopback, private, link-local and other non-public targets (shared-address, benchmarking, reserved and multicast ranges)

The three view flags --outline, --section and --links are mutually
exclusive: any two truthy views in one call is exit 2, and explicitly false
boolean flags select nothing. --max-chars composes with each of them as a
per-URL rune budget (not a JSON size limit), 20000 by default and 0 selecting
the default.

Each view carries the common metadata and only its selected data keys: the
default view returns content and chars from the full body cascade; --outline
returns only outline, the whole-entry prefix by the existing entry weights;
--section returns sections, content and chars, drawing only the selected
section metadata first by entry weights and giving the body cascade the
remainder; --links returns only links, the longest document-order whole-entry
prefix weighed by text plus URL runes, with no clipping and no skip-ahead. An
applicable array is [] when empty, never null or absent; an unselected data
key is absent. Array-only views report omission only through truncated (true
when nonempty data was cut or none fit, false when there was nothing to omit)
and emit no marker prose. Body views count chars as the runes in emitted
content, including markers; omission markers do not count against the budget
and can put output over it. truncated is true exactly when selected data was
cut or omitted by the cap.

Multi-URL semantics: every URL is processed even if some fail. A failed URL
is an entry pairing its url with an error object whose code and message keys
mirror the stderr error; check error.code per entry. At least one URL that
produced content is exit 0, none at all is exit 7. A single URL keeps its
own 3/4/5.

` + proxyRulesHelp + `
A winning pool draws one initial endpoint plus up to three distinct
alternates shared by every URL of the invocation. Detected external
errors — a failure reaching the proxy or moving the request through it,
or an HTTP error status — retry only the failed hop through pool
alternates; local policy refusals, oversized bodies, unsupported media
types and extraction outcomes do not. Later URLs share the remaining
alternates; once spent they run on the last selected endpoint. A single
--proxy and direct make one attempt, and no mode falls back to direct.
Read resolves target names locally even with socks5h:// and applies the
same destination checks as direct reads. Proxied stdout entries
(including errors) add proxy_url naming the endpoint selected when that
entry completed, and every entry carries proxy_rotations counting pool
advances during its own fetch, so the invocation total is the sum across
entries. Direct entries omit proxy_url. Both fields are debug routing,
not an exit IP or proof of a connection.

Redirects follow cross-site HTTP(S) targets, with one flat limit of five
redirects per URL across retries. Every destination is validated by the
address guard (non-public targets are refused unless --allow-private); a
private-address refusal is error.code blocked_target. A hop is refused
before any request as error.code redirect_blocked when its Location is
invalid or unusable, its target is non-HTTP(S), it downgrades HTTPS to
HTTP, or it would be the sixth hop; the refused target is named when it
can be rendered. A redirect status without a Location is http_error. HTTPS
upgrades are allowed, with normal TLS verification and no bypass. The
Referer header is sent on same-origin hops only, without userinfo.
final_url is the URL reached after redirects, with userinfo stripped; URL
fields and diagnostics also omit userinfo. URL credentials are sent as
Basic Authorization on their own request only and are never forwarded to
later redirect hops; a Location with its own userinfo authenticates that
hop only and survives retries. Credentials on plain HTTP are unencrypted.

Bounding output:
  Bound every call with --max-chars; never pipe blip through head or wc: one
  array is the whole output, and a pipeline reports the last stage's exit
  code, not blip's.

Exit codes:
  0 success · 2 bad arguments · 3 no extractable content · 4 unreachable · 5 policy error: a refused or unreadable redirect (redirect_blocked), an unsupported media type led by PDFs (unsupported_type), a non-2xx final status (http_error) or a response over the internal size or start-tag caps (too_large) · 7 no URL produced content
`

const proxyFlagsHelp = `  --no-proxy              use the host route regardless of proxy settings
  --proxies FILE          draw one SOCKS5 endpoint from a pool file
  --proxy URL             use one SOCKS5 endpoint
`

const proxyRulesHelp = `Proxy precedence: --no-proxy > --proxies FILE > --proxy URL >
BLIP_PROXIES > BLIP_PROXY > direct. Only the winning input is validated;
blank env values are unset. --no-proxy skips proxy validation and pool
reads; --no-proxy=false leaves normal precedence. Direct uses the host
route, including any VPN. Use unauthenticated socks5:// or socks5h:// URLs
with a host and port, without paths, queries or fragments. A pool is a
regular text file up to 1 MiB with one endpoint per line, ignoring blank
lines and surrounding whitespace.
`

func helpDocument() string {
	return strings.Join([]string{helpHeader, helpSearch, helpRead}, "\n")
}
