package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/build"
)

// exitOK is a successful run.
const exitOK = 0

// exitError is the exit code for every failure this task can produce: usage
// errors, unknown commands and the not-implemented stubs.
const exitError = 2

// error codes reported in the JSON error object.
const (
	codeUnknownCommand = "unknown_command"
	codeInvalidFlag    = "invalid_flag"
	codeUsage          = "usage"
	codeNotImplemented = "not_implemented"
)

const usageText = `Usage:
  blip [global flags] <command> [args]

Commands:
  search          search the instance
  read            read a document or artifact
  doctor          diagnose the local setup
  instance up     start the local instance
  instance down   stop the local instance

Global flags:
  --url string    instance URL (parsed and carried, unused for now)
  --help          show this help
  --version       print build information
`

// mode is the output encoding selected from stdout.
type mode int

const (
	// modeHuman renders human-readable text.
	modeHuman mode = iota
	// modeJSON renders one JSON object per line.
	modeJSON
)

// errorPayload is the JSON error object written to stderr in JSON mode:
// {"error":{"code":"…","message":"…"}}.
type errorPayload struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// detectMode decides the output encoding from stdout: a character device is an
// interactive terminal, everything else (pipes, regular files, buffers) is
// JSON.
func detectMode(stdout io.Writer) mode {
	type statter interface {
		Stat() (os.FileInfo, error)
	}
	f, ok := stdout.(statter)
	if !ok {
		return modeJSON
	}
	info, err := f.Stat()
	if err != nil {
		return modeJSON
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return modeHuman
	}
	return modeJSON
}

// fail renders an error on stderr in the mode selected by stdout and returns
// the failure exit code.
func fail(m mode, stderr io.Writer, code, message string) int {
	if m == modeJSON {
		payload, err := json.Marshal(errorPayload{Error: errorBody{Code: code, Message: message}})
		if err == nil {
			fmt.Fprintf(stderr, "%s\n", payload)
			return exitError
		}
	}
	fmt.Fprintf(stderr, "blip: %s\n", message)
	return exitError
}

// Run executes the blip CLI with the given arguments, writing the payload to
// stdout and diagnostics (hints, warnings, errors) to stderr, and returns the
// process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	// ctx is threaded through for cancellation; nothing here blocks yet.
	_ = ctx

	m := detectMode(stdout)

	fs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(m, stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text, in either mode.
	if *help {
		fmt.Fprint(stdout, usageText)
		return exitOK
	}
	if *version {
		fmt.Fprintf(stdout, "blip %s\ncommit %s\ndate %s\n", build.Version, build.Commit, build.Date)
		return exitOK
	}

	// --url is parsed and carried but unused in this task.
	_ = url

	positional := fs.Args()
	if len(positional) == 0 {
		return fail(m, stderr, codeUsage, "no command given\n"+usageText)
	}

	switch positional[0] {
	case "search", "read", "doctor":
		return notImplemented(m, stderr, positional[0])
	case "instance":
		if len(positional) >= 2 {
			if positional[1] == "up" || positional[1] == "down" {
				return notImplemented(m, stderr, "instance "+positional[1])
			}
		}
		return fail(m, stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q", joinCommand(positional)))
	default:
		return fail(m, stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q", positional[0]))
	}
}

// notImplemented is the transitional body of every command in this task.
func notImplemented(m mode, stderr io.Writer, command string) int {
	return fail(m, stderr, codeNotImplemented, command+" is not implemented yet")
}

// joinCommand renders the leading positional arguments as one command name.
func joinCommand(positional []string) string {
	if len(positional) > 2 {
		positional = positional[:2]
	}
	name := ""
	for i, arg := range positional {
		if i > 0 {
			name += " "
		}
		name += arg
	}
	return name
}
