// The read command (DESIGN §7): multi-URL fetch, extraction and the
// array-always payload.
//
// read is direct egress: it names its own targets, never resolves an
// instance URL and never looks at config. The global --url flag is
// validated like every command's and then ignored.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/read"
)

// Exit codes specific to read (DESIGN §7): a fetch or extraction failure
// exits by its taxonomy code, and a multi-URL run whose entries all failed
// reports one aggregate instead.
const (
	exitReadNoContent   = 3 // needs_js, empty, no_section or no_match: nothing extractable
	exitReadUnreachable = 4 // the target could not be reached
	exitReadUpstream    = 5 // http_error, too_large, redirect_blocked or unsupported_type
	exitReadAllFailed   = 7 // every URL failed: no entry produced content

	// maxReadStdinBytes bounds a `read -` URL list (DESIGN §7): one byte
	// past it is enough to refuse the call without buffering stdin whole.
	maxReadStdinBytes = 1 << 20
)

// readUsageText is read's --help output: the global command surface plus
// read's own flags, their mutual exclusion and cap composition (DESIGN §7).
// It is always text.
const readUsageText = usageText + `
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

// readFailure is the payload entry of a failed URL in a multi-URL run: the
// named URL and the error object, with no content keys.
type readFailure struct {
	URL   string    `json:"url"`
	Error errorBody `json:"error"`
}

// runRead is the read command. Global flags may appear before or after
// the command word; read never resolves an instance URL (direct
// egress).
func runRead(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("read", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	url := fs.String("url", "", "instance URL (unused by read; validated only)")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	maxChars := fs.Int("max-chars", 20000, "output cap in characters")
	allowPrivate := fs.Bool("allow-private", false, "permit loopback, private, link-local and other non-public targets (shared-address, benchmarking, reserved and multicast ranges)")
	outline := fs.Bool("outline", false, "only the heading outline")
	sections := fs.StringArray("section", nil, "one section by id or heading text; repeatable")
	forQuery := fs.String("for", "", "rank passages against the query")
	links := fs.Bool("links", false, "main-content links only")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text and win over a bad --url.
	if *help {
		fmt.Fprint(stdout, readUsageText)
		return exitOK
	}
	if *version {
		return writeVersion(stdout)
	}

	// A post-word --url replaces the one parsed before the command word.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(stderr, flagURL, flagURLSet) {
		return exitError
	}

	// 0 is the package default (Extract's own 20000); a negative cap has
	// no meaning and is a usage error rather than a reach-through.
	if *maxChars < 0 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("invalid --max-chars %d: want a non-negative number of characters", *maxChars))
	}

	// The four view flags are mutually exclusive (DESIGN §7), and an empty
	// --for query or --section value names nothing to select.
	view, viewMsg := readView(fs, *outline, *sections, *forQuery, *links)
	if viewMsg != "" {
		return fail(stderr, codeInvalidFlag, viewMsg)
	}

	urls, usageMsg := readNamedURLs(fs.Args())
	if usageMsg != "" {
		return fail(stderr, codeInvalidFlag, usageMsg)
	}

	// One fetcher per invocation, built from every named URL: the call's
	// site rule is the set of sites it was asked for.
	fetcher, err := read.NewFetcher(*allowPrivate, urls...)
	if err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// A single URL keeps the single-object error contract on stderr and the
	// one-element array on stdout; several URLs are always one array in
	// input order, and every URL is processed even when some fail.
	single := len(urls) == 1
	entries := make([]any, 0, len(urls))
	produced := 0
	for _, raw := range urls {
		// One credential-free name feeds the fetch, the extraction and the
		// payload (DESIGN §7): the stripped URL is what the caller named,
		// and no userinfo reaches stdout, stderr or the Referer.
		named := read.StripUserinfo(raw)
		doc, rerr := readOne(ctx, fetcher, named, view, *maxChars)
		if rerr != nil {
			if single {
				return failAs(stderr, readExitCode(rerr.Code), rerr.Code, rerr.Message)
			}
			entries = append(entries, readFailure{
				URL:   named,
				Error: errorBody{Code: rerr.Code, Message: rerr.Message},
			})
			continue
		}
		produced++
		entries = append(entries, doc)
	}

	payload, merr := json.Marshal(entries)
	if merr != nil {
		return fail(stderr, codeInvalidFlag, merr.Error())
	}
	fmt.Fprintf(stdout, "%s\n", payload)

	if !single && produced == 0 {
		return exitReadAllFailed
	}
	return exitOK
}

// readView selects the invocation's view from the four flags and reports a
// usage message for the shapes that are refused: any two view flags at once,
// an empty --section value, and an empty --for query. The bool flags select
// on their value, so an explicitly false --outline or --links selects
// nothing; --section and --for select on being passed, because their empty
// value is refused below. The flags' fixed order is the reporting order.
func readView(fs *pflag.FlagSet, outline bool, sections []string, forQuery string, links bool) (read.View, string) {
	selected := map[string]bool{
		"outline": outline,
		"section": fs.Changed("section"),
		"for":     fs.Changed("for"),
		"links":   links,
	}
	set := make([]string, 0, 4)
	for _, name := range []string{"outline", "section", "for", "links"} {
		if selected[name] {
			set = append(set, "--"+name)
		}
	}
	if len(set) > 1 {
		return read.View{}, fmt.Sprintf("the view flags %s and %s cannot be combined", set[0], set[1])
	}
	// Shell padding is not part of a value (the M3 URL rule), so the
	// refusal and the selection both use the trimmed form.
	trimmed := make([]string, 0, len(sections))
	for _, section := range sections {
		section = strings.TrimSpace(section)
		if section == "" {
			return read.View{}, "invalid --section: want a non-empty section id or heading"
		}
		trimmed = append(trimmed, section)
	}
	forQuery = strings.TrimSpace(forQuery)
	if fs.Changed("for") && forQuery == "" {
		return read.View{}, "invalid --for: want a non-empty query"
	}
	switch {
	case outline:
		return read.View{Kind: read.ViewOutline}, ""
	case len(trimmed) > 0:
		return read.View{Kind: read.ViewSection, Sections: trimmed}, ""
	case fs.Changed("for"):
		return read.View{Kind: read.ViewFor, ForQuery: forQuery}, ""
	case links:
		return read.View{Kind: read.ViewLinks}, ""
	}
	return read.View{Kind: read.ViewDefault}, ""
}

// readNamedURLs returns the URLs one read invocation names: the positional
// arguments, or one URL per stdin line when the only argument is "-". A
// non-empty usageMsg reports the shapes that are refused.
func readNamedURLs(args []string) (urls []string, usageMsg string) {
	if len(args) == 1 && args[0] == "-" {
		body, tooLarge, err := readCappedStdin(os.Stdin, maxReadStdinBytes)
		if err != nil {
			return nil, fmt.Sprintf("cannot read URLs from stdin: %v", err)
		}
		if tooLarge {
			return nil, fmt.Sprintf("URL list from stdin exceeds the 1 MiB cap (%d bytes)", maxReadStdinBytes)
		}
		for _, line := range strings.Split(string(body), "\n") {
			if line = strings.TrimSpace(line); line != "" {
				urls = append(urls, line)
			}
		}
		if len(urls) == 0 {
			return nil, "no URL: stdin carries no URL lines"
		}
		return urls, ""
	}
	for _, arg := range args {
		if arg == "-" {
			return nil, "invalid -: do not combine it with positional URLs"
		}
	}
	if len(args) == 0 {
		return nil, "no URL: pass a URL or -"
	}
	// Positional URLs trim like stdin lines: shell padding around a URL is
	// not part of it. Trimming never rescues a malformed URL, so a padded
	// "not a url" is still refused.
	urls = make([]string, 0, len(args))
	for _, arg := range args {
		urls = append(urls, strings.TrimSpace(arg))
	}
	return urls, ""
}

// readOne fetches one URL and extracts it under the invocation's view; the
// failure is the read library's taxonomy error, or an unreachable one for an
// error outside it.
func readOne(ctx context.Context, fetcher *read.Fetcher, named string, view read.View, maxChars int) (*read.Document, *read.Error) {
	fr, err := fetcher.Fetch(ctx, named)
	if err != nil {
		return nil, readError(err)
	}
	doc, err := read.ExtractView(named, fr, view, maxChars)
	if err != nil {
		return nil, readError(err)
	}
	return doc, nil
}

// readError renders a fetch or extraction failure as the read taxonomy
// error the payload and the exit code are built from.
func readError(err error) *read.Error {
	var rerr *read.Error
	if errors.As(err, &rerr) {
		return rerr
	}
	return &read.Error{Code: read.CodeUnreachable, Message: "the URL could not be read"}
}

// readExitCode maps a read taxonomy code to its exit code (DESIGN §7).
func readExitCode(code string) int {
	switch code {
	case read.CodeBlockedTarget:
		return exitError
	case read.CodeNeedsJS, read.CodeEmpty, read.CodeNoSection, read.CodeNoMatch:
		return exitReadNoContent
	case read.CodeUnreachable:
		return exitReadUnreachable
	case read.CodeHTTPError, read.CodeTooLarge, read.CodeRedirectBlocked, read.CodeUnsupportedType:
		return exitReadUpstream
	default:
		return exitReadUnreachable
	}
}
