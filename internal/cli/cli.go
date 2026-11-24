package cli

import (
	"context"
	"io"
)

// Run executes the blip CLI with the given arguments, writing the payload to
// stdout and diagnostics (hints, warnings, errors) to stderr, and returns the
// process exit code.
//
// Stub: compile-time interface only; the task implementation replaces this.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return 0
}
