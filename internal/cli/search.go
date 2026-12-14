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
		body, tooLarge, err := readCappedStdin(os.Stdin, maxQueryStdinBytes)
		if err != nil {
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

	envelope, err := search.Do(ctx, query)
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
