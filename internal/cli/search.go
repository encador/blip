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

	"github.com/encador/blip/internal/proxyconfig"
	"github.com/encador/blip/internal/search"
)

const (
	exitNoResults   = 3
	exitUnreachable = 4
	exitUpstream    = 5

	maxQueryRunes      = 500
	maxQueryStdinBytes = 64 << 10
)

func runSearch(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("search", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	help := fs.Bool("help", false, "show help")
	resolveProxy := proxyFlags(fs)
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	if *help {
		fmt.Fprint(stdout, helpSearch)
		return exitOK
	}

	words := fs.Args()
	var query string
	if len(words) == 1 && words[0] == "-" {
		body, tooLarge, err := readCappedStdin(ctx, os.Stdin, maxQueryStdinBytes)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return fail(stderr, codeInvalidFlag, "interrupted while reading query from stdin")
			}
			return fail(stderr, codeInvalidFlag, "cannot read query from stdin")
		}
		if tooLarge {
			return fail(stderr, codeInvalidFlag, "query from stdin exceeds the 64 KiB cap")
		}
		query = strings.TrimSpace(string(body))
	} else {
		query = strings.Join(words, " ")
	}
	if strings.TrimSpace(query) == "" {
		return fail(stderr, codeInvalidFlag, "no query: pass query words or '-' to read stdin")
	}
	if utf8.RuneCountInString(query) > maxQueryRunes {
		return fail(stderr, codeInvalidFlag, "query exceeds the 500 rune cap")
	}
	if hasSiteOperator(query) {
		return fail(stderr, codeInvalidFlag, "search query contains a site: operator. "+searchQueryRule)
	}
	if strings.Contains(query, "\"") {
		return fail(stderr, codeInvalidFlag, "search query contains a literal double quote. "+searchQueryRule)
	}

	endpoint, err := resolveProxy()
	if err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	envelope, err := search.Do(ctx, query, endpoint)
	if err != nil {
		return failSearch(stderr, err)
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return failAs(stderr, exitUpstream, string(search.KindInvalidResponse), "could not render search results")
	}
	fmt.Fprintf(stdout, "%s\n", payload)
	if len(envelope.Results) == 0 {
		return exitNoResults
	}
	return exitOK
}

// hasSiteOperator reports whether any whitespace-delimited field of the
// query begins with "site:" case-insensitively, including after one
// leading "-" and including a bare "site:". Words and URLs that merely
// contain "site:" are not operators.
func hasSiteOperator(query string) bool {
	for _, field := range strings.Fields(query) {
		field = strings.TrimPrefix(field, "-")
		if strings.HasPrefix(strings.ToLower(field), "site:") {
			return true
		}
	}
	return false
}

// proxyFlags registers the shared flags. Resolve only after parsing and any
// help exit, so syntax is checked even if a lower-priority value is ignored.
// The winning input selects the invocation's ordered route: empty for direct,
// one entry for a single proxy, the pool's ordered selection otherwise.
func proxyFlags(fs *pflag.FlagSet) func() ([]string, error) {
	noProxy := fs.Bool("no-proxy", false, "use the host route regardless of proxy settings")
	pool := fs.String("proxies", "", "draw one SOCKS5 endpoint from a pool file")
	endpoint := fs.String("proxy", "", "use one SOCKS5 endpoint")
	return func() ([]string, error) {
		poolFlag, urlFlag := pool, endpoint
		if !fs.Changed("proxies") {
			poolFlag = nil
		}
		if !fs.Changed("proxy") {
			urlFlag = nil
		}
		return proxyconfig.Resolve(*noProxy, poolFlag, urlFlag)
	}
}

func failSearch(stderr io.Writer, err error) int {
	var se *search.Error
	if errors.As(err, &se) {
		code := string(se.Kind)
		switch se.Kind {
		case search.KindUnexpectedRedirect:
			return failAs(stderr, exitUpstream, code, fmt.Sprintf("DuckDuckGo Lite returned an unexpected redirect (HTTP %d)", se.Status))
		case search.KindHTTPError:
			return failAs(stderr, exitUpstream, code, fmt.Sprintf("DuckDuckGo Lite returned HTTP %d", se.Status))
		case search.KindTooLarge:
			return failAs(stderr, exitUpstream, code, "DuckDuckGo Lite response body exceeds the 8 MiB cap")
		case search.KindInvalidResponse:
			return failAs(stderr, exitUpstream, code, se.Reason)
		}
	}
	return failAs(stderr, exitUnreachable, string(search.KindUnreachable), "DuckDuckGo Lite request failed")
}
