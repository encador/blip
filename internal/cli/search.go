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

// exitNoResults is the exit code for a search that returned zero results
// (DESIGN §5: distinct from failure).
const exitNoResults = 3

// exitUnavailable is the exit code for an instance that cannot be used:
// unreachable, or answering something other than a search response.
const exitUnavailable = 4

// exitRefused is the exit code for an upstream refusal: an html-only
// instance that has format=json disabled.
const exitRefused = 5

// maxQueryRunes caps a query (DESIGN §5); it counts runes, not bytes.
const maxQueryRunes = 500

// defaultLimit is the result count when --limit is not given.
const defaultLimit = 10

// validTimeRanges are the only accepted --time-range values.
var validTimeRanges = map[string]bool{"day": true, "week": true, "month": true, "year": true}

// searchUsageText is `blip search --help`; it is always text, never JSON.
const searchUsageText = `Usage:
  blip search [flags] <query…>
  blip search --query - [flags]     read the query from stdin

Flags:
  -n, --limit int         result count (default 10)
      --time-range string  day|week|month|year
      --urls               print one result URL per line
      --query string       - reads the query from stdin
      --url string         instance URL (overrides $BLIP_SEARXNG_URL and state)
      --help               show this help
      --version            print build information

Query syntax (SearXNG parses bangs itself):
  !gh nerdctl            an engine bang
  !images red panda      a category bang
  :fr !wp Wau Holland    a language bang and an engine bang

!! external bangs are refused: blip never follows the redirect to a
third-party engine; the call exits 2 with the target named.
`

// runSearch executes `blip search`. globalURL is the --url parsed before the
// command word (already validated), and globalURLSet says whether it was
// passed; args are the words after "search".
func runSearch(ctx context.Context, m mode, stdout, stderr io.Writer, globalURL string, globalURLSet bool, args []string) int {
	fs := pflag.NewFlagSet("blip search", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false

	limit := fs.IntP("limit", "n", defaultLimit, "result count")
	timeRange := fs.String("time-range", "", "day|week|month|year")
	urls := fs.Bool("urls", false, "print one result URL per line")
	queryFlag := fs.String("query", "", "read the query from stdin with -")
	// The globals are repeated so they also work after the command word.
	urlFlag := globalURL
	fs.StringVar(&urlFlag, "url", globalURL, "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")

	if err := fs.Parse(args); err != nil {
		return fail(m, stderr, codeInvalidFlag, err.Error())
	}

	// Help and version are always text, in either mode, and win over every
	// other check, as they do before the command word.
	if *help {
		fmt.Fprint(stdout, searchUsageText)
		return exitOK
	}
	if *version {
		fmt.Fprintf(stdout, "blip %s\ncommit %s\ndate %s\n", build.Version, build.Commit, build.Date)
		return exitOK
	}

	// Flag-level validation, in the order the contract pins: --url, --limit,
	// --time-range, then the query rules.
	if (globalURLSet || fs.Changed("url")) && !usableHTTPURL(urlFlag) {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --url %q: want an http or https URL", urlFlag))
	}
	if fs.Changed("limit") && *limit < 1 {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --limit %d: want a positive integer", *limit))
	}
	if fs.Changed("time-range") && !validTimeRanges[*timeRange] {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --time-range %q: want day, week, month or year", *timeRange))
	}

	positional := fs.Args()
	var query string
	switch {
	case fs.Changed("query"):
		// --query carries the stdin marker only; the text form would make
		// the query invisible to shell history pipes and is refused.
		if *queryFlag != "-" {
			return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --query %q: only --query - (stdin) is supported", *queryFlag))
		}
		if len(positional) > 0 {
			return fail(m, stderr, codeInvalidFlag, "cannot combine --query - with positional query words")
		}
		body, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("read query from stdin: %v", err))
		}
		query = strings.TrimSpace(string(body))
		if query == "" {
			return fail(m, stderr, codeInvalidFlag, "no query given: stdin is empty")
		}
	case len(positional) > 0:
		query = strings.Join(positional, " ")
	default:
		// A missing query is an argument error even when no instance is
		// configured: validation order puts arguments before resolution.
		return fail(m, stderr, codeInvalidFlag, "no query given")
	}

	if n := utf8.RuneCountInString(query); n > maxQueryRunes {
		return fail(m, stderr, codeInvalidFlag, fmt.Sprintf("query is %d runes, the maximum is %d", n, maxQueryRunes))
	}

	// Only now resolve the instance: argument errors win over exit 4.
	base, _, ok := config.Resolve(urlFlag)
	if !ok {
		failAs(m, stderr, exitNoConfig, codeNoURL, msgNoURL)
		return exitNoConfig
	}

	env, err := search.Do(ctx, base, search.Params{Query: query, TimeRange: *timeRange, Limit: *limit})
	if err != nil {
		return searchFailed(m, stderr, base, err)
	}

	warnSearch(m, stderr, env)

	// --urls overrides both encodings: URLs only, nothing else on stdout.
	switch {
	case *urls:
		for _, r := range env.Results {
			fmt.Fprintln(stdout, r.URL)
		}
	case m == modeJSON:
		// The envelope is decoded JSON values, so marshalling cannot fail;
		// one line, trailing newline included.
		blob, _ := json.Marshal(env)
		fmt.Fprintf(stdout, "%s\n", blob)
	default:
		renderHuman(stdout, env)
	}

	if len(env.Results) == 0 {
		return exitNoResults
	}
	return exitOK
}

// warnSearch writes the plain-text warning lines: one per unknown bang in
// both encodings, then (human mode only) one per unresponsive engine, which
// the JSON envelope already carries. stderr's JSON object shape stays
// reserved for errors.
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

// renderHuman writes the pinned human layout: a header line, then for each
// result the title, the URL and (when non-empty) the content, four spaces
// indented, with … appended directly to truncated content.
func renderHuman(stdout io.Writer, env *search.Envelope) {
	noun := "results"
	if len(env.Results) == 1 {
		noun = "result"
	}
	fmt.Fprintf(stdout, "%s — %d %s\n", env.Query, len(env.Results), noun)
	for i, r := range env.Results {
		fmt.Fprintf(stdout, "%d. %s\n", i+1, r.Title)
		fmt.Fprintf(stdout, "    %s\n", r.URL)
		if r.Content == "" {
			continue
		}
		content := r.Content
		if r.Truncated {
			content += "…"
		}
		fmt.Fprintf(stdout, "    %s\n", content)
	}
}

// searchFailed maps the client's typed failure onto the JSON error object
// (or human text) and the contract's exit code.
func searchFailed(m mode, stderr io.Writer, base string, err error) int {
	var se *search.Error
	if !errors.As(err, &se) {
		return failAs(m, stderr, exitUnavailable, string(search.KindUnreachable), fmt.Sprintf("instance %s unreachable", base))
	}
	switch se.Kind {
	case search.KindExternalBang:
		if se.Target != "" {
			return fail(m, stderr, string(se.Kind), fmt.Sprintf("external bang redirect to %s not followed", se.Target))
		}
		return fail(m, stderr, string(se.Kind), fmt.Sprintf("external bang redirect (status %d) not followed", se.Status))
	case search.KindFormatRefused:
		return failAs(m, stderr, exitRefused, string(se.Kind), fmt.Sprintf("instance %s refused format=json: enable search.formats: [html, json] in settings.yml", base))
	case search.KindHTTPError:
		return failAs(m, stderr, exitUnavailable, string(se.Kind), fmt.Sprintf("instance %s returned HTTP %d", base, se.Status))
	default:
		return failAs(m, stderr, exitUnavailable, string(se.Kind), fmt.Sprintf("instance %s unreachable", base))
	}
}
