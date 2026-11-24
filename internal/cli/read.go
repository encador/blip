// The read command (DESIGN §7): multi-URL fetch, extraction and the
// array-always payload.
//
// This file is the compile-time stub for the frozen tests of job 0059
// (M3 task 3); the task's writer replaces the command body wholesale.
// The flag parsing and the M1 pins (--help, --version, --url validation,
// unknown flags) are the real behaviour and stay.
package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/pflag"
)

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

	_ = *maxChars
	_ = *allowPrivate
	return fail(stderr, codeNotImplemented, "read is job 0059")
}
