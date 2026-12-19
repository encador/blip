package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/build"
)

const (
	exitOK    = 0
	exitError = 2

	codeUnknownCommand = "unknown_command"
	codeInvalidFlag    = "invalid_flag"
	codeUsage          = "usage"
)

// errorPayload is the single-line JSON error object written to stderr.
type errorPayload struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func fail(stderr io.Writer, code, message string) int {
	return failAs(stderr, exitError, code, message)
}

func failAs(stderr io.Writer, exitCode int, code, message string) int {
	payload, err := json.Marshal(errorPayload{Error: errorBody{Code: code, Message: message}})
	if err != nil {
		// A struct of two strings always marshals, but keep the error shape
		// even if the payload changes to allow unsupported values.
		fmt.Fprintf(stderr, `{"error":{"code":%q,"message":"blip internal: error rendering failed"}}`+"\n", code)
		return exitCode
	}
	fmt.Fprintf(stderr, "%s\n", payload)
	return exitCode
}

// Run executes the CLI and returns its process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SetInterspersed(false) // Stop at the command word.
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	if *help || len(args) == 0 {
		fmt.Fprint(stdout, helpDocument(colorEnabled(stdout)))
		return exitOK
	}
	if *version {
		info, _ := debug.ReadBuildInfo()
		resolvedVersion, resolvedCommit, resolvedDate := build.Resolve(info)
		fmt.Fprintf(stdout, "blip %s\ncommit %s\ndate %s\n", resolvedVersion, resolvedCommit, resolvedDate)
		return exitOK
	}

	positional := fs.Args()
	if len(positional) == 0 {
		return fail(stderr, codeUsage, "no command given: run 'blip --help'")
	}
	switch positional[0] {
	case "search":
		return runSearch(ctx, positional[1:], stdout, stderr)
	case "read":
		return runRead(ctx, positional[1:], stdout, stderr)
	case "skill":
		return runSkill(positional[1:], stdout, stderr)
	default:
		return runUnknownCommand(positional, stdout, stderr)
	}
}

func runUnknownCommand(args []string, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	help := fs.Bool("help", false, "show help")
	if err := fs.Parse(args[1:]); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	if *help {
		fmt.Fprint(stdout, helpDocument(colorEnabled(stdout)))
		return exitOK
	}
	name := args[0]
	if words := fs.Args(); len(words) > 0 {
		name = strings.Join([]string{name, words[0]}, " ")
	}
	return fail(stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q: run 'blip --help'", name))
}

// readCappedStdin reads at most cap bytes plus one so either command can
// detect overflow without buffering the entire input. The read runs in one
// goroutine with a single buffered result handoff: cancellation stops the wait
// without closing or polling the reader, and the result send never blocks
// even after the caller returns. A read that completed wins over cancellation
// so already collected input follows the normal validation and request path.
func readCappedStdin(ctx context.Context, r io.Reader, cap int) (body []byte, tooLarge bool, err error) {
	type result struct {
		body     []byte
		tooLarge bool
		err      error
	}
	done := make(chan result, 1)
	go func() {
		body, err := io.ReadAll(io.LimitReader(r, int64(cap)+1))
		if err != nil {
			done <- result{err: err}
			return
		}
		done <- result{body: body, tooLarge: len(body) > cap}
	}()

	select {
	case out := <-done:
		return out.body, out.tooLarge, out.err
	case <-ctx.Done():
		select {
		case out := <-done:
			return out.body, out.tooLarge, out.err
		default:
			return nil, false, ctx.Err()
		}
	}
}
