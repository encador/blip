package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/config"
	"github.com/encador/blip/internal/search"
)

// exitNoResults is the exit code for a successful search that produced
// nothing (DESIGN §5).
const exitNoResults = 3

// exitUpstream is the exit code for an upstream or policy refusal such as an
// html-only instance (DESIGN §5).
const exitUpstream = 5

// maxQueryRunes is the query length cap: 500 runes pass, 501 is a usage
// error (DESIGN §5, §6). maxQueryStdinBytes bounds what --query - reads;
// maxUnresponsiveWarnings bounds how many engine warnings reach stderr.
const (
	maxQueryRunes           = 500
	maxQueryStdinBytes      = 64 << 10
	maxUnresponsiveWarnings = 10
)

// maxEchoRunes bounds every error message's echo of caller input
// (DESIGN §6).
const maxEchoRunes = 200

// echoFlagValue quotes a caller-supplied flag value for an error message,
// truncating the echo at maxEchoRunes and reporting whether it cut.
func echoFlagValue(s string) (quoted string, cut bool) {
	runes := []rune(s)
	if len(runes) <= maxEchoRunes {
		return fmt.Sprintf("%q", s), false
	}
	return fmt.Sprintf("%q", string(runes[:maxEchoRunes])), true
}

// searchUsage is the search-specific help text (always text, exit 0). It
// names every flag and the query syntax the instance parses itself, including
// the refused external bangs.
const searchUsage = `Usage:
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
      --version            print build information

Query syntax:
  Engine, category and language selection are part of the query; SearXNG
  parses them itself. Common forms:
    !gh nerdctl           search GitHub
    !images red panda     search the images category
    :fr !wp Wau Holland   French results, Wikipedia
  A matched bang is stripped from the echoed query. "!!" external bangs are
  refused: they redirect to a third-party engine, which blip never follows.
`

// timeRanges is the exact set --time-range accepts.
var timeRanges = map[string]bool{
	"day":   true,
	"week":  true,
	"month": true,
	"year":  true,
}

// runSearch implements `blip search`. globalURL is the --url value parsed
// before the command word and globalURLSet whether it was passed; the command
// repeats --url so it also works after the command word.
func runSearch(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("search", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	limit := fs.IntP("limit", "n", 10, "maximum results to show")
	timeRange := fs.String("time-range", "", "restrict results to day|week|month|year")
	urls := fs.Bool("urls", false, "print one result URL per line")
	queryFlag := fs.String("query", "", "query text; only \"-\" (stdin) is accepted")
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text.
	if *help {
		fmt.Fprint(stdout, searchUsage)
		return exitOK
	}
	if *version {
		return writeVersion(stdout)
	}

	// A --url passed after the command word replaces the one passed before
	// it. Either position is validated the same way: a passed --url, even
	// empty or host-less, must name a usable instance, so a bad one in either
	// position is exit 2 invalid_flag.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(stderr, flagURL, flagURLSet) {
		return exitError
	}
	if *limit < 1 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("invalid --limit %d: want at least 1", *limit))
	}
	if fs.Changed("time-range") && !timeRanges[*timeRange] {
		echo, cut := echoFlagValue(*timeRange)
		message := fmt.Sprintf("invalid --time-range %s: want day, week, month or year", echo)
		if cut {
			message += fmt.Sprintf(" (value truncated at %d runes)", maxEchoRunes)
		}
		return fail(stderr, codeInvalidFlag, message)
	}

	// Query shape: positional words, or --query - reading stdin. The two
	// forms are exclusive, and --query takes no inline text.
	positional := fs.Args()
	queryChanged := fs.Changed("query")
	if queryChanged && *queryFlag != "-" {
		echo, cut := echoFlagValue(*queryFlag)
		message := fmt.Sprintf("invalid --query %s: only '-' (read stdin) is accepted", echo)
		if cut {
			message += fmt.Sprintf(" (value truncated at %d runes)", maxEchoRunes)
		}
		return fail(stderr, codeInvalidFlag, message)
	}
	if queryChanged && len(positional) > 0 {
		return fail(stderr, codeInvalidFlag, "invalid --query -: do not combine it with positional query words")
	}

	query := ""
	switch {
	case queryChanged:
		body, tooLarge, err := readCappedStdin(os.Stdin, maxQueryStdinBytes)
		if err != nil {
			return fail(stderr, codeInvalidFlag, fmt.Sprintf("cannot read query from stdin: %v", err))
		}
		if tooLarge {
			return fail(stderr, codeInvalidFlag, fmt.Sprintf("query from stdin exceeds the 64 KiB cap (%d bytes)", maxQueryStdinBytes))
		}
		query = strings.TrimSpace(string(body))
	default:
		query = strings.Join(positional, " ")
	}
	if query == "" {
		return fail(stderr, codeInvalidFlag, "no query: pass query words or --query -")
	}
	if utf8.RuneCountInString(query) > maxQueryRunes {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("query is %d runes, the maximum is %d", utf8.RuneCountInString(query), maxQueryRunes))
	}

	// Argument errors win over resolution: only now does an unconfigured
	// instance produce the exit-4 hint.
	if !requireInstance(stderr, flagURL) {
		return exitNoConfig
	}
	base, _, _ := config.Resolve(flagURL)

	env, err := search.Do(ctx, base, search.Params{Query: query, TimeRange: *timeRange, Limit: *limit})
	if err != nil {
		return failSearch(stderr, base, err)
	}

	warnSearch(stderr, env)

	switch {
	case *urls:
		for _, r := range env.Results {
			fmt.Fprintln(stdout, r.URL)
		}
	default:
		payload, merr := json.Marshal(env)
		if merr != nil {
			return fail(stderr, codeInvalidFlag, merr.Error())
		}
		fmt.Fprintf(stdout, "%s\n", payload)
	}

	if len(env.Results) == 0 {
		return exitNoResults
	}
	return exitOK
}

// failSearch maps a search failure to the JSON error object (failAs) and the
// per-kind exit code, with the pinned message.
func failSearch(stderr io.Writer, base string, err error) int {
	var se *search.Error
	if !errors.As(err, &se) {
		return failAs(stderr, exitNoConfig, "unreachable", fmt.Sprintf("instance %s unreachable", base))
	}
	switch se.Kind {
	case search.KindExternalBang:
		message := fmt.Sprintf("external bang redirect to %s not followed", se.Target)
		if se.Target == "" {
			message = fmt.Sprintf("external bang redirect (status %d) not followed", se.Status)
		}
		return failAs(stderr, exitError, string(se.Kind), message)
	case search.KindUnexpectedRedirect:
		message := fmt.Sprintf("unexpected redirect (status %d) not followed", se.Status)
		if se.Target != "" {
			message = fmt.Sprintf("unexpected redirect to %s (status %d) not followed", se.Target, se.Status)
		}
		return failAs(stderr, exitNoConfig, string(se.Kind), message)
	case search.KindUnreachable:
		return failAs(stderr, exitNoConfig, string(se.Kind), fmt.Sprintf("instance %s unreachable", base))
	case search.KindInvalidResponse:
		reason := se.Reason
		if reason == "" {
			reason = "body is not a usable search response"
		}
		return failAs(stderr, exitUpstream, string(se.Kind), fmt.Sprintf("instance %s returned an unusable search response: %s", base, reason))
	case search.KindTooLarge:
		return failAs(stderr, exitUpstream, string(se.Kind), fmt.Sprintf("instance %s returned a response body over the 8 MiB cap (%d bytes)", base, 8<<20))
	case search.KindHTTPError:
		return failAs(stderr, exitNoConfig, string(se.Kind), fmt.Sprintf("instance %s returned HTTP %d", base, se.Status))
	case search.KindFormatRefused:
		return failAs(stderr, exitUpstream, string(se.Kind), fmt.Sprintf("instance %s returned HTTP 403; if format=json is disabled, enable search.formats: [html, json] in settings.yml", base))
	default:
		return failAs(stderr, exitNoConfig, string(se.Kind), fmt.Sprintf("instance %s unreachable", base))
	}
}

// readCappedStdin reads at most cap bytes plus one, so a caller can refuse an
// over-cap stdin without buffering it whole. tooLarge reports that the extra
// byte was reached.
func readCappedStdin(r io.Reader, cap int) (body []byte, tooLarge bool, err error) {
	body, err = io.ReadAll(io.LimitReader(r, int64(cap)+1))
	if err != nil {
		return nil, false, err
	}
	return body, len(body) > cap, nil
}

// warnSearch writes the warnings to stderr as plain text; stderr's JSON object
// shape is reserved for errors. Unknown bangs and unresponsive engines both
// always warn.
func warnSearch(stderr io.Writer, env *search.Envelope) {
	for _, bang := range env.UnknownBangs {
		fmt.Fprintf(stderr, "blip: unknown bang %q searched as text\n", bang)
	}
	total, shown, suppressed := 0, 0, 0
	for _, entry := range env.UnresponsiveEngines {
		if len(entry) == 0 {
			continue
		}
		total++
		if shown == maxUnresponsiveWarnings {
			suppressed++
			continue
		}
		fmt.Fprintf(stderr, "blip: unresponsive engine %s: %s\n", entry[0], strings.Join(entry[1:], ": "))
		shown++
	}
	if suppressed > 0 {
		fmt.Fprintf(stderr, "blip: %d unresponsive engines: %d warnings shown, %d suppressed\n", total, shown, suppressed)
	}
}
