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

	"github.com/encador/blip/internal/build"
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
// error (DESIGN §5, §6).
const maxQueryRunes = 500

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
func runSearch(ctx context.Context, args []string, globalURL string, globalURLSet bool, m mode, stdout, stderr io.Writer) int {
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
		return fail(m, stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text, in either mode.
	if *help {
		fmt.Fprint(stdout, searchUsage)
		return exitOK
	}
	if *version {
		fmt.Fprintf(stdout, "blip %s\ncommit %s\ndate %s\n", build.Version, build.Commit, build.Date)
		return exitOK
	}

	// The post-command --url wins over the pre-command one; a flag that was
	// passed, even empty, must still name a usable instance.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if flagURLSet && !usableHTTPURL(flagURL) {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --url %q: want an http or https URL", flagURL))
	}
	if *limit < 1 {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --limit %d: want at least 1", *limit))
	}
	if fs.Changed("time-range") && !timeRanges[*timeRange] {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --time-range %q: want day, week, month or year", *timeRange))
	}

	// Query shape: positional words, or --query - reading stdin. The two
	// forms are exclusive, and --query takes no inline text.
	positional := fs.Args()
	queryChanged := fs.Changed("query")
	if queryChanged && *queryFlag != "-" {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --query %q: only '-' (read stdin) is accepted", *queryFlag))
	}
	if queryChanged && len(positional) > 0 {
		return fail(m, stderr, codeInvalidFlag, "invalid --query -: do not combine it with positional query words")
	}

	query := ""
	switch {
	case queryChanged:
		body, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("cannot read query from stdin: %v", err))
		}
		query = strings.TrimSpace(string(body))
	default:
		query = strings.Join(positional, " ")
	}
	if query == "" {
		return fail(m, stderr, codeInvalidFlag, "no query: pass query words or --query -")
	}
	if utf8.RuneCountInString(query) > maxQueryRunes {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("query is %d runes, the maximum is %d", utf8.RuneCountInString(query), maxQueryRunes))
	}

	// Argument errors win over resolution: only now does an unconfigured
	// instance produce the exit-4 hint.
	if !requireInstance(m, stderr, flagURL) {
		return exitNoConfig
	}
	base, _, _ := config.Resolve(flagURL)

	env, err := search.Do(ctx, base, search.Params{Query: query, TimeRange: *timeRange, Limit: *limit})
	if err != nil {
		return failSearch(m, stderr, base, err)
	}

	warnSearch(m, stderr, env)

	switch {
	case *urls:
		for _, r := range env.Results {
			fmt.Fprintln(stdout, r.URL)
		}
	case m == modeJSON:
		payload, merr := json.Marshal(env)
		if merr != nil {
			return fail(m, stderr, codeInvalidFlag, merr.Error())
		}
		fmt.Fprintf(stdout, "%s\n", payload)
	default:
		writeHumanSearch(stdout, env)
	}

	if len(env.Results) == 0 {
		return exitNoResults
	}
	return exitOK
}

// failSearch maps a search failure to the JSON error object (failAs) and the
// per-kind exit code, with the pinned message.
func failSearch(m mode, stderr io.Writer, base string, err error) int {
	var se *search.Error
	if !errors.As(err, &se) {
		return failAs(m, stderr, exitNoConfig, "unreachable", fmt.Sprintf("instance %s unreachable", base))
	}
	switch se.Kind {
	case search.KindExternalBang:
		message := fmt.Sprintf("external bang redirect to %s not followed", se.Target)
		if se.Target == "" {
			message = fmt.Sprintf("external bang redirect (status %d) not followed", se.Status)
		}
		return failAs(m, stderr, exitError, string(se.Kind), message)
	case search.KindUnreachable:
		return failAs(m, stderr, exitNoConfig, string(se.Kind), fmt.Sprintf("instance %s unreachable", base))
	case search.KindHTTPError:
		return failAs(m, stderr, exitNoConfig, string(se.Kind), fmt.Sprintf("instance %s returned HTTP %d", base, se.Status))
	case search.KindFormatRefused:
		return failAs(m, stderr, exitUpstream, string(se.Kind), fmt.Sprintf("instance %s refused format=json: enable search.formats: [html, json] in settings.yml", base))
	default:
		return failAs(m, stderr, exitNoConfig, string(se.Kind), fmt.Sprintf("instance %s unreachable", base))
	}
}

// warnSearch writes the warnings to stderr as plain text in both modes;
// stderr's JSON object shape is reserved for errors. Unknown bangs warn in
// both modes; unresponsive engines are human-mode only and travel in the
// enveloped verbatim otherwise.
func warnSearch(m mode, stderr io.Writer, env *search.Envelope) {
	for _, bang := range env.UnknownBangs {
		fmt.Fprintf(stderr, "blip: unknown bang %q searched as text\n", bang)
	}
	if m != modeHuman {
		return
	}
	for _, entry := range env.UnresponsiveEngines {
		if len(entry) == 0 {
			continue
		}
		fmt.Fprintf(stderr, "blip: unresponsive engine %s: %s\n", entry[0], strings.Join(entry[1:], ": "))
	}
}

// writeHumanSearch renders the pinned human layout: the echoed query and the
// result count, then title, URL and content per result with a four-space
// indent. A truncated content gets an ellipsis; empty content gets no line.
func writeHumanSearch(w io.Writer, env *search.Envelope) {
	count := len(env.Results)
	plural := "results"
	if count == 1 {
		plural = "result"
	}
	fmt.Fprintf(w, "%s — %d %s\n", env.Query, count, plural)
	for i, r := range env.Results {
		fmt.Fprintf(w, "%d. %s\n", i+1, r.Title)
		fmt.Fprintf(w, "    %s\n", r.URL)
		if r.Content == "" {
			continue
		}
		ellipsis := ""
		if r.Truncated {
			ellipsis = "…"
		}
		fmt.Fprintf(w, "    %s%s\n", r.Content, ellipsis)
	}
}
