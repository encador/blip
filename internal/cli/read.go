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
	exitReadNoContent   = 3 // needs_js or empty: nothing extractable
	exitReadUnreachable = 4 // the target could not be reached
	exitReadUpstream    = 5 // http_error, too_large or redirect_blocked
	exitReadAllFailed   = 7 // every URL failed: no entry produced content
)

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
	allowPrivate := fs.Bool("allow-private", false, "permit loopback/private/link-local targets")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text and win over a bad --url.
	if *help {
		fmt.Fprint(stdout, usageText)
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
	for _, named := range urls {
		doc, rerr := readOne(ctx, fetcher, named, *maxChars)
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

// readNamedURLs returns the URLs one read invocation names: the positional
// arguments, or one URL per stdin line when the only argument is "-". A
// non-empty usageMsg reports the shapes that are refused.
func readNamedURLs(args []string) (urls []string, usageMsg string) {
	if len(args) == 1 && args[0] == "-" {
		body, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Sprintf("cannot read URLs from stdin: %v", err)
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

// readOne fetches and extracts one URL; the failure is the read library's
// taxonomy error, or an unreachable one for an error outside it.
func readOne(ctx context.Context, fetcher *read.Fetcher, named string, maxChars int) (*read.Document, *read.Error) {
	fr, err := fetcher.Fetch(ctx, named)
	if err != nil {
		return nil, readError(err)
	}
	doc, err := read.Extract(named, fr, maxChars)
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
	case read.CodeNeedsJS, read.CodeEmpty:
		return exitReadNoContent
	case read.CodeUnreachable:
		return exitReadUnreachable
	case read.CodeHTTPError, read.CodeTooLarge, read.CodeRedirectBlocked:
		return exitReadUpstream
	default:
		return exitReadUnreachable
	}
}
