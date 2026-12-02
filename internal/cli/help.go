package cli

import "strings"

// This file is the one place every help text lives (DESIGN §3): the header,
// the five section constants and the compose function. A section is the only
// source of its own text — the command's --help branch prints it — and the
// complete document is assembled from the constants at print time, so no text
// is maintained twice and nothing can drift.
//
// Every text ends with exactly one newline, so each section's --help output
// appears byte-for-byte inside the document (helpDocument joins with one
// blank line) and no surface emits a trailing blank line.

// helpHeader is the top-level text: the usage line, the command index, the
// global flags (--url and --help on every command, --version top-level only)
// and the pointer stub the cross-cutting rules' content will replace.
// `blip --help` prints this followed by every section.
const helpHeader = `Usage:
  blip [global flags] <command> [args]

Commands:
  search          search the instance
  read            read a document or artifact
  doctor          diagnose the local setup
  instance up     start the local instance
  instance down   stop the local instance

Global flags:
  --url string    instance URL (overrides $BLIP_SEARXNG_URL and state); on every command
  --help          show this help; on every command
  --version       print build information (top level only)

Cross-cutting rules (bounding, streams, exit codes): each command's section
below carries its own.
`

// helpSearch is search's section: its usage forms, its flags, and the query
// syntax the instance parses itself, including the refused external bangs.
const helpSearch = `Usage:
  blip search [flags] <query…>
  blip search --query - [flags]

Search the SearXNG instance and print the envelope, or one URL per line
with --urls.

Flags:
  -n, --limit int          maximum results to show (default 10)
      --time-range string  restrict results to day|week|month|year
      --urls               print one result URL per line instead of the envelope
      --query string       query text; only "-" (read stdin) is accepted
      --url string         instance URL (overrides $BLIP_SEARXNG_URL and state)
      --help               show this help

Query syntax:
  Engine, category and language selection are part of the query; SearXNG
  parses them itself. Common forms:
    !gh nerdctl           search GitHub
    !images red panda     search the images category
    :fr !wp Wau Holland   French results, Wikipedia
  A matched bang is stripped from the echoed query. "!!" external bangs are
  refused: they redirect to a third-party engine, which blip never follows.
`

// helpRead is read's section: its own usage block, the read flags and the
// view-exclusion and cap-composition prose (DESIGN §7).
const helpRead = `Usage:
  blip read [flags] <url…>

Read flags:
  --max-chars int         output cap in characters (default 20000; 0 means the default)
  --outline               only the heading outline
  --section <id|heading>  one section by id or heading text; repeatable
  --for <query>           rank passages against the query
  --links                 main-content links only
  --allow-private         permit loopback, private, link-local and other non-public targets (shared-address, benchmarking, reserved and multicast ranges)

The view flags --outline, --section, --for and --links are mutually
exclusive: any two truthy views in one call is exit 2, an explicitly
false --outline or --links selecting nothing. --max-chars composes with
each.
`

// helpDoctor is doctor's section: the probe flags and the exit codes. The
// Commands: index is the header's alone, so it is not repeated here.
const helpDoctor = `Usage:
  blip doctor [flags]

Diagnose the local setup: the resolved instance URL and its source, the
instance record, and /healthz reachability. Offline and fast by default,
with no engine traffic.

Flags:
      --probe          also read /config and probe engines (online, slower)
      --engines a,b    engines to probe (requires --probe)
      --all-engines    probe every engine in /config (requires --probe)
      --url string     instance URL (overrides $BLIP_SEARXNG_URL and state)
      --help           show this help

Exit codes:
  0 healthy · 2 bad arguments · 4 unreachable or unconfigured · 5 problems found
`

// helpInstance is the one merged instance section covering up and down: up's
// usage and text, then down's sentence, then the flags the two share.
// `instance --help`, `instance up --help` and `instance down --help` all
// print it.
const helpInstance = `Usage:
  blip instance up [flags]
  blip instance down [flags]

Start — or verify — the local instance and print its URL.
Stop and remove the local instance, delete its state and sweep leftovers.

Flags:
      --image string    image ref (default the pinned build)
      --url string      instance URL (validated, not used by this command)
      --help            show this help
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
