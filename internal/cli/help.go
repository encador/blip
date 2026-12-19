package cli

import (
	"io"
	"os"
	"strings"
)

// colorEnabled reports whether menu labels may use cyan ANSI SGR: only a
// terminal stdout on Linux with NO_COLOR unset or empty.
func colorEnabled(stdout io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := stdout.(*os.File)
	return ok && isTerminalFile(f)
}

const menuLabelColumn = 14

// menuLine formats one indented command index line. Padding is computed from
// the plain label so color only wraps the label bytes.
func menuLine(label, description string, color bool) string {
	spaces := strings.Repeat(" ", menuLabelColumn-len(label))
	if color {
		return "  \x1b[36m" + label + "\x1b[0m" + spaces + description + "\n"
	}
	return "  " + label + spaces + description + "\n"
}

// helpDocument renders the compact root index shared by bare blip, --help and
// unknown-command --help.
func helpDocument(color bool) string {
	var b strings.Builder
	b.WriteString("Usage:\n")
	b.WriteString("  blip [global flags] <command> [args]\n\n")
	b.WriteString("Commands:\n")
	b.WriteString(menuLine("search", "search DuckDuckGo Lite", color))
	b.WriteString(menuLine("read", "read a document or artifact", color))
	b.WriteString(menuLine("skill", "show the agent guide and manage skill installation", color))
	b.WriteString("\nGlobal flags:\n")
	b.WriteString("  --help          show this help; on every command\n")
	b.WriteString("  --version       print build information (top-level only)\n")
	b.WriteString("\nPer-command details:\n")
	b.WriteString("  blip <command> --help prints that command's section.\n")
	b.WriteString("  blip skill show prints the agent guide.\n")
	return b.String()
}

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

Output is one JSON object on stdout with the submitted query and up to ten
organic results (title, url, snippet, truncated). Errors are one JSON object
on stderr. Proxied output adds proxy_url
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

One successful URL returns a one-element JSON array on stdout, including
array-only outline or links results and marker-only section results. For a
failed single-URL invocation, one failed URL leaves stdout empty and writes
a JSON error to stderr with its specific exit status; a single URL keeps
its own exit code (2, 3, 4 or 5), including 2 for a blocked_target, rather
than the multi-URL exits.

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
default view returns content, chars and full_chars from the full body
cascade; --outline returns only outline, the whole-entry prefix by the
existing entry weights; --section returns sections, content, chars and
full_chars, drawing only the selected section metadata first by entry
weights and giving the body cascade the remainder; --links returns only
links, the longest document-order whole-entry prefix weighed by text plus
URL runes, with no clipping and no skip-ahead. An applicable array is []
when empty, never null or absent; an unselected data key is absent.
Array-only views report omission only through truncated (true when nonempty
data was cut or none fit, false when there was nothing to omit) and emit no
marker prose. Body views (default and --section) always carry full_chars,
even when the content is marker-only or the count is zero: full_chars counts
runes in the complete selected body before the cap, with no omission
markers, metadata weights, JSON bytes or transport bytes. For a default read
of a non-HTML media type it counts the decoded pass-through body; for a
default HTML read it counts the untruncated assembled Markdown with its own
joins and final newline; for --section it counts all matched sections
deduplicated in document order, with no preamble or unselected sections.
For a default read, rerun with --max-chars set to full_chars; that cap
returns the complete, unchanged content exactly. --section needs extra
budget for metadata, so its full_chars is not the whole section-view
budget. chars counts emitted runes including markers; omission markers do
not count against the budget and can put output over it. truncated is true
exactly when selected data was cut or omitted by the cap, including a
pass-through default preview that loses original whitespace even when the
normalized preview fits.

Multi-URL semantics: multiple URLs return a JSON array on stdout in input
order, after argument validation - a bad or missing argument fails the whole
call at exit 2 before any request, with empty stdout and a JSON error on
stderr. Every URL is processed even if some fail; failed entries carry an
error object inline in the array, with code and message keys matching the
single-URL stderr error; check error.code on each failed entry. exit 0 if
any URL succeeds (at least one URL produced content), and exit 7 if all URLs
fail.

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
Referer header is sent on same-origin hops only, naming the previous URL
without userinfo or fragment (path and query kept).
final_url is the URL reached after redirects, with userinfo stripped; URL
fields retain fragments and diagnostics omit userinfo and fragment. URL credentials are sent as
Basic Authorization on their own request only and are never forwarded to
later redirect hops; a Location with its own userinfo authenticates that
hop only and survives retries. Credentials on plain HTTP are unencrypted.

Bounding output:
  Bound every read with --max-chars: it is a per-URL content budget in runes,
  not a JSON size limit, so the JSON array can be larger than the cap.

Exit codes:
  0 success · 2 bad arguments · 3 no extractable content · 4 unreachable · 5 policy error: a refused or unreadable redirect (redirect_blocked), an unsupported media type led by PDFs (unsupported_type), invalid gzip decoding (invalid_response), a non-2xx final status (http_error) or a response over the internal size or start-tag caps (too_large) · 7 no URL produced content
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
