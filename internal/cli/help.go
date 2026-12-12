package cli

import "strings"

// This file is the one place every help text lives (DESIGN §3): the header,
// the five section constants and the compose function. A section is the only
// source of its own text — the command's --help branch prints it — and the
// complete document is assembled from the constants at print time, so no text
// is maintained twice and nothing can drift.
//
// Inside the document one fact lives in one place: the header carries the
// cross-cutting rules (what blip is, bounding, streams, the exit-code table,
// configuration) and the global flags; a section carries only its own flags
// and the rules that apply to its command.
//
// Every text ends with exactly one newline, so each section's --help output
// appears byte-for-byte inside the document (helpDocument joins with one
// blank line) and no surface emits a trailing blank line.

// helpHeader is the top-level text: what blip is, the usage line, the command
// index, the global flags (--url and --help on every command, --version
// top-level only), configuration precedence, the bounding and stream rules,
// the §5 exit-code table, and the pointer to the per-command sections.
// `blip --help` prints this followed by every section.
const helpHeader = `Usage:
  blip [global flags] <command> [args]

Commands:
  search          search the instance
  read            read a document or artifact
  doctor          diagnose the local setup
  instance up     start the local instance
  instance down   stop the local instance

blip gives agents web access: search a SearXNG instance (configured by URL,
or started with blip instance up) and read web pages as markdown. Every call
is one short-lived process, and stdout carries the JSON payload.

Global flags:
  --url string    instance URL (overrides $BLIP_SEARXNG_URL and instance.json); on every command
  --help          show this help; on every command
  --version       print build information (top-level only)

Configuration (highest first):
  the --url flag > $BLIP_SEARXNG_URL (alias SEARXNG_URL) > instance.json from
  blip instance up. Nothing configured is exit 4, with a hint naming both
  fixes: pass --url, or run blip instance up.
  Flag and environment URLs are user-managed, even when they match the
  recorded URL. Without an override, search and doctor verify managed state
  before sending requests.

Bounding output:
  Bound work with the tool's own flags — search --limit or search --urls, and
  read --max-chars — never with a pipeline: one envelope is the whole output,
  and piping blip through head or wc reports the last stage's exit code, not
  blip's.

Streams:
  stdout carries command payloads or plain-text lifecycle status. stderr carries
  warnings as plain text lines and errors as a single-line JSON object of the shape
  {"error":{"code":"…","message":"…"}}.

Exit codes:
  0  success
  2  bad arguments: bad flag or value, blocked target, combined read views
  3  no results or no extractable content
  4  target unavailable: unreachable, nothing configured, fetch failed
  5  upstream or policy error: refused format, unsupported media type, too large, blocked redirect
  7  multi-URL read in which no URL produced content

Per-command details:
  blip <command> --help prints that command's section.
`

// helpSearch is search's section: its usage forms, its flags, the query
// syntax the instance parses itself (including the refused external bangs),
// search's own bounding line and its exit codes.
const helpSearch = `Usage:
  blip search [flags] <query…>
  blip search --query - [flags]

Search the SearXNG instance and print the envelope. --urls prints one result
URL per line instead. Invalid managed state is refused before HTTP (exit 5).
A URL supplied by flag or environment is user-managed and skips that check.

Flags:
  -n, --limit int          maximum results to show (default 10; applied client-side)
      --time-range string  restrict results to day|week|month|year
      --urls               print one result URL per line instead of the envelope
      --query string       query text; only "-" (read stdin) is accepted

Query syntax:
  Engine, category and language selection are part of the query; SearXNG
  parses them itself. Common forms:
    !gh nerdctl           search GitHub
    !images red panda     search the images category
    :de !st string formatting  German results, Stack Overflow
  A matched bang is stripped from the echoed query. A token with a "!" or ":"
  prefix that the instance did not consume was searched as literal text; it
  is reported on stderr as a warning and listed in unknown_bangs. "!!"
  external bangs are not refused up front: the request is made, SearXNG
  answers with a 302 whose Location points at a third-party engine, and blip
  refuses to follow it — exit 2 external_bang naming the target — because
  following one would make blip talk to that engine directly.

Bounding output:
  Keep the envelope small with --limit (and --urls); never pipe blip through
  head or wc: one envelope is the whole output, and a pipeline reports the
  last stage's exit code, not blip's.

Exit codes:
  0 success · 2 bad arguments · 3 no results · 4 unreachable or unconfigured · 5 upstream or policy error (a 403 from an html-only instance: format_refused; an unusable 2xx body: invalid_response; a body over the 8 MiB cap: too_large)
`

// helpRead is read's section: its usage forms, the output shape, the read
// flags with the per-URL character budget (shared by content and the view's
// arrays; omission notices sit outside it), the view-exclusion prose, the
// multi-URL semantics, the redirect rule, read's own bounding line and its
// exit codes.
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
  --for <query>           rank passages against the query
  --links                 main-content links only
  --proxy URL             use one SOCKS5 endpoint
  --proxies FILE          draw one SOCKS5 endpoint from a pool file
  --allow-private         permit loopback, private, link-local and other non-public targets (shared-address, benchmarking, reserved and multicast ranges)

The view flags --outline, --section, --for and --links are mutually
exclusive: any two truthy views in one call is exit 2. --max-chars composes
with each of them. The budget is shared by content and the view's arrays
(outline entries, section metadata and links, as applicable). Omission notices
do not count against the budget and can put output over it.

Multi-URL semantics: every URL is processed even if some fail. A failed URL
is an entry pairing its url with an error object whose code and message keys
mirror the stderr error; check error.code per entry. At least one URL that
produced content is exit 0, none at all is exit 7. A single URL keeps its
own 3/4/5.

Proxy precedence: --proxies FILE > --proxy URL > BLIP_READ_PROXIES >
BLIP_READ_PROXY > direct. Only the winning input is validated; blank env
values are unset. Use unauthenticated socks5:// or socks5h:// URLs with a host
and port, without paths, queries or fragments. A pool is a regular text file
up to 1 MiB with one endpoint per line, ignoring blank lines and surrounding
whitespace. One randomly selected entry serves every URL and redirect, with
no proxy switching or direct fallback. Read resolves target names locally
even with socks5h:// and applies the same destination checks as direct reads.
Proxied stdout entries (including errors) add proxy_url naming the selected
endpoint, not an exit IP or proof of connection. Direct reads omit it.

Redirects are followed only within the named site's registrable domain, at
most 5 hops; a refused hop is error.code redirect_blocked naming the target,
so no silent destination change ever happens.

Bounding output:
  Bound every call with --max-chars; never pipe blip through head or wc: one
  array is the whole output, and a pipeline reports the last stage's exit
  code, not blip's.

Exit codes:
  0 success · 2 bad arguments · 3 no extractable content · 4 unreachable · 5 policy error: a refused or unreadable redirect (redirect_blocked), an unsupported media type led by PDFs (unsupported_type), a non-2xx final status (http_error) or a response over the internal size or start-tag caps (too_large) · 7 no URL produced content
`

// helpDoctor is doctor's section: the folded diagnosis text, the
// findings-are-the-payload rule and the exit codes. The Commands: index is
// the header's alone, so it is not repeated here.
const helpDoctor = `Usage:
  blip doctor [flags]

Diagnose the local setup: the resolved instance URL and its source, the
instance record, and /healthz reachability. Offline and fast by default,
with no engine traffic. Invalid managed state is reported before HTTP (exit
5). A URL supplied by flag or environment is user-managed: doctor reports
local record findings but does not verify the managed container.

Flags:
      --probe          also read /config and probe enabled engines (online, slower)

Findings are the payload: doctor writes its single-line JSON to stdout on
every diagnosis, including failing ones, so the findings and the exit code
carry the severity; stderr carries no diagnosis.

Exit codes:
  0 healthy · 4 unreachable or unconfigured · 5 problems found
`

// helpInstance is the one merged instance section covering up and down: the
// usage forms, the explicit lifecycle, the fixed managed directory and
// directory lock, down's scoped best-effort cleanup, the flags and the exit
// codes. `instance --help`, `instance up --help` and `instance down --help`
// all print it.
const helpInstance = `Usage:
  blip instance up [flags]
  blip instance down [flags]

Start the managed SearXNG instance or report it already running, and print
lifecycle status on stdout. up creates only from a clean instance state and
never replaces a running container; refresh deliberately with down then up.
Errors and warnings go to stderr; no bare URL is printed.

Stop and remove the managed instance's owned containers, generated state and
settings, and their anonymous volumes. down is best-effort: every safe step
is attempted, the first failure is reported once, and nothing is printed on
stdout when it fails. The image cache and the state directory are retained.

Managed files live in ~/.local/state/blip/, resolved from the account of the
UID in the ownership label; the directory is the lock and is never replaced.
up and down fail immediately with exit 4 when it is locked.

Flags:
      --image string    image ref for up; down rejects the flag. Overrides the
                        default docker.io/searxng/searxng:latest, the official
                        SearXNG image. up reuses a healthy running instance and
                        never replaces it; refresh deliberately with down then
                        up.
      --proxy URL       one unauthenticated socks5:// or socks5h:// endpoint
      --proxies FILE    a pool of those endpoints, in file order

Proxy input for up (precedence, highest first):
  --proxies FILE > --proxy URL > $BLIP_SEARCH_PROXIES > $BLIP_SEARCH_PROXY.
  Blank environment values are unset. A pool is a regular text file up to
  1 MiB, one endpoint per line with an explicit port (1–65535). Use ASCII
  DNS names or IP literals. Surrounding whitespace and blank lines are
  ignored; no comments, sections or stdin.
  No input on cold creation means direct. SearXNG rotates the installed pool
  per outbound engine request. up reports the installed source, not pool
  contents. No input or the same source reuses it without rereading the file.
  To apply file edits, switch sources or clear the proxy, run down then up.
  down rejects the proxy flags and ignores the proxy environment settings.

The global --url flag is validated here and not used: the destination comes
from the instance state.

Exit codes:
  up 0 success · 2 invalid flags or proxy input · 4 no runtime, pull, start or backend failure · 5 adopt_refused, state_mismatch, settings_write
  down 0 success · 4 runtime or backend failure (best-effort; never 5)
`

// helpDocument is the complete document `blip --help` prints: the header and
// the five sections in command-list order, assembled from the constants at
// print time. The join adds one blank line between texts; every text ends
// with exactly one newline, so each section's exact --help output bytes
// appear verbatim inside the document.
func helpDocument() string {
	return strings.Join([]string{
		helpHeader,
		helpSearch,
		helpRead,
		helpDoctor,
		helpInstance,
	}, "\n")
}
