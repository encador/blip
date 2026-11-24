package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/build"
	"github.com/encador/blip/internal/config"
)

// exitOK is a successful run.
const exitOK = 0

// exitError is the exit code for usage errors, unknown commands and the
// not-implemented stubs.
const exitError = 2

// exitNoConfig is the exit code for a command that needs an instance when
// nothing is configured: set the env var or run `blip instance up`.
const exitNoConfig = 4

// error codes reported in the JSON error object.
const (
	codeUnknownCommand = "unknown_command"
	codeInvalidFlag    = "invalid_flag"
	codeUsage          = "usage"
	codeNotImplemented = "not_implemented"
	codeNoURL          = "no_url"
)

// msgNoURL is the not-configured hint; it names both fixes.
const msgNoURL = "no SearXNG instance configured: set BLIP_SEARXNG_URL or run 'blip instance up'"

const usageText = `Usage:
  blip [global flags] <command> [args]

Commands:
  search          search the instance
  read            read a document or artifact
  doctor          diagnose the local setup
  instance up     start the local instance
  instance down   stop the local instance

Global flags:
  --url string    instance URL (overrides $BLIP_SEARXNG_URL and state)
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
// the generic failure exit code.
func fail(m mode, stderr io.Writer, code, message string) int {
	return failAs(m, stderr, exitError, code, message)
}

// failAs renders an error on stderr in the mode selected by stdout and returns
// exitCode.
func failAs(m mode, stderr io.Writer, exitCode int, code, message string) int {
	if m == modeJSON {
		payload, err := json.Marshal(errorPayload{Error: errorBody{Code: code, Message: message}})
		if err == nil {
			fmt.Fprintf(stderr, "%s\n", payload)
			return exitCode
		}
	}
	fmt.Fprintf(stderr, "blip: %s\n", message)
	return exitCode
}

// Run executes the blip CLI with the given arguments, writing the payload to
// stdout and diagnostics (hints, warnings, errors) to stderr, and returns the
// process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	// ctx is threaded through to the search client for cancellation.

	m := detectMode(stdout)

	fs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	// Stop at the command word so the command's own flags (and the globals
	// repeated after it) are left in Args for the command to parse.
	fs.SetInterspersed(false)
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
		return writeVersion(stdout)
	}

	positional := fs.Args()
	if len(positional) == 0 {
		// M1's order: a bad --url is reported before the missing command.
		if !checkURLFlag(m, stderr, *url, fs.Changed("url")) {
			return exitError
		}
		return fail(m, stderr, codeUsage, "no command given\n"+usageText)
	}

	switch positional[0] {
	case "search":
		// The --url validation is deferred to the command: search parses its
		// own flagset first, so --help in either position wins over a bad
		// --url (M1's order).
		return runSearch(ctx, positional[1:], *url, fs.Changed("url"), m, stdout, stderr)
	case "doctor":
		// Commands that talk to an instance resolve the URL first; read is
		// direct egress and instance is a later milestone, so neither does.
		return runStubCommand(positional[0], positional[1:], *url, fs.Changed("url"), true, m, stdout, stderr)
	case "read":
		return runStubCommand(positional[0], positional[1:], *url, fs.Changed("url"), false, m, stdout, stderr)
	case "instance":
		// A global flag may sit between "instance" and its subcommand: parse
		// the rest with the globals-only interspersed flagset first (as M1's
		// top-level parse did), then dispatch on the first remaining word.
		ifs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
		ifs.SetOutput(io.Discard)
		ifs.SortFlags = false
		iflags := ifs.String("url", "", "instance URL")
		ihelp := ifs.Bool("help", false, "show help")
		iversion := ifs.Bool("version", false, "print build information")
		if err := ifs.Parse(positional[1:]); err != nil {
			return fail(m, stderr, codeInvalidFlag, err.Error())
		}

		// --help and --version are always text, and win over any --url.
		if *ihelp {
			fmt.Fprint(stdout, usageText)
			return exitOK
		}
		if *iversion {
			return writeVersion(stdout)
		}

		// A post-word --url takes the same precedence as search's: it
		// replaces the one parsed before the command word.
		flagURL, flagURLSet := *url, fs.Changed("url")
		if ifs.Changed("url") {
			flagURL, flagURLSet = *iflags, true
		}
		if !checkURLFlag(m, stderr, flagURL, flagURLSet) {
			return exitError
		}

		words := ifs.Args()
		if len(words) > 0 && (words[0] == "up" || words[0] == "down") {
			return runStubCommand("instance "+words[0], words[1:], flagURL, flagURLSet, false, m, stdout, stderr)
		}
		name := joinCommand(append([]string{"instance"}, words...))
		return fail(m, stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q", name))
	default:
		return runUnknownCommand(positional[:1], positional[1:], *url, fs.Changed("url"), m, stdout, stderr)
	}
}

// runUnknownCommand reports an unknown command with M1's handling of the
// global flags: the arguments after the command word are parsed by a
// globals-only interspersed flagset, so --help, --version, --url and an
// unknown flag behave the same in either position. Help and version win over
// URL validation; a bad URL wins over the unknown command, as M1's top-level
// parse did. The error names the command words only, never the flags.
func runUnknownCommand(command []string, args []string, globalURL string, globalURLSet bool, m mode, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(m, stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text, and win over any --url.
	if *help {
		fmt.Fprint(stdout, usageText)
		return exitOK
	}
	if *version {
		return writeVersion(stdout)
	}

	// A post-word --url takes the same precedence as search's: it replaces
	// the one parsed before the command word.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(m, stderr, flagURL, flagURLSet) {
		return exitError
	}
	name := joinCommand(append(append([]string{}, command...), fs.Args()...))
	return fail(m, stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q", name))
}

// runStubCommand runs a command with no flags of its own (read, doctor,
// instance up|down) with M1's handling of the global flags: the arguments
// after the command word are parsed by a globals-only flagset, interspersed
// as the top-level one was in M1, so --help, --version, --url and an unknown
// flag behave the same in either position. needsInstance selects the M1 flow
// for commands that talk to an instance: resolve first, then the stub.
func runStubCommand(name string, args []string, globalURL string, globalURLSet, needsInstance bool, m mode, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("blip", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(m, stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text, and win over any --url.
	if *help {
		fmt.Fprint(stdout, usageText)
		return exitOK
	}
	if *version {
		return writeVersion(stdout)
	}

	// A post-word --url takes the same precedence as search's: it replaces
	// the one parsed before the command word.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(m, stderr, flagURL, flagURLSet) {
		return exitError
	}
	if needsInstance && !requireInstance(m, stderr, flagURL) {
		return exitNoConfig
	}
	return notImplemented(m, stderr, name)
}

// writeVersion prints the --version payload, which is always text.
func writeVersion(stdout io.Writer) int {
	fmt.Fprintf(stdout, "blip %s\ncommit %s\ndate %s\n", build.Version, build.Commit, build.Date)
	return exitOK
}

// checkURLFlag validates a --url that was passed, in either position. An
// absent flag is not validated and falls through to env/state resolution; a
// passed one, even empty or host-less, must name a usable instance and is a
// usage error otherwise. It writes the error and reports false when bad.
func checkURLFlag(m mode, stderr io.Writer, raw string, changed bool) bool {
	if !changed || usableHTTPURL(raw) {
		return true
	}
	fail(m, stderr, codeInvalidFlag, fmt.Sprintf("invalid --url %q: want an http or https URL", raw))
	return false
}

// requireInstance resolves the instance URL for a command that needs one,
// writing the exit-4 hint and returning false when nothing is configured.
func requireInstance(m mode, stderr io.Writer, flagURL string) bool {
	if _, _, ok := config.Resolve(flagURL); ok {
		return true
	}
	failAs(m, stderr, exitNoConfig, codeNoURL, msgNoURL)
	return false
}

// usableHTTPURL reports whether raw parses and carries an http or https
// scheme and a non-empty host, i.e. whether it can name an instance.
func usableHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Hostname() != ""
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
