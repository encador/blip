package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/instance"
	"github.com/encador/blip/internal/runtime"
)

// InstanceBackend is the runtime backend `blip instance up|down` use instead
// of detection. It is nil in production and exists so the fake-tested flows
// can inject runtime.Fake (DESIGN §2).
var InstanceBackend runtime.Backend

// instanceUpUsage is `instance up`'s help text (always text, exit 0). It names
// up's own flags, not the top-level usage.
const instanceUpUsage = `Usage:
  blip instance up [flags]

Start — or verify — the local instance and print its URL.

Flags:
      --runtime string  container runtime: auto, docker, podman or nerdctl (default auto)
      --image string    image ref (default the pinned build)
      --url string      instance URL (overrides $BLIP_SEARXNG_URL and state)
      --help            show this help
      --version         print build information
`

// instanceDownUsage is `instance down`'s help text. Down takes no --image:
// the image is the running container's, not a caller's choice.
const instanceDownUsage = `Usage:
  blip instance down [flags]

Stop and remove the local instance, delete its state and sweep leftovers.

Flags:
      --runtime string  container runtime: auto, docker, podman or nerdctl (default auto)
      --url string      instance URL (overrides $BLIP_SEARXNG_URL and state)
      --help            show this help
      --version         print build information
`

// runInstanceUp implements `blip instance up`. The command parses its own
// flagset first, so --help in either position wins over a bad --url, as
// search's does. globalURL is the --url parsed before the word and
// globalURLSet whether it was passed; the command repeats --url so it also
// works after the word, last one wins.
func runInstanceUp(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("instance up", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	runtimeName := fs.String("runtime", "auto", "container runtime: auto, docker, podman or nerdctl")
	image := fs.String("image", "", "image ref")
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help and --version are always text.
	if *help {
		fmt.Fprint(stdout, instanceUpUsage)
		return exitOK
	}
	if *version {
		return writeVersion(stdout)
	}

	// A --url passed after the command word replaces the one passed before
	// it, and either position is validated the same way.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(stderr, flagURL, flagURLSet) {
		return exitError
	}

	// pflag ends flags at "--": whatever follows it is a positional, and up
	// takes none (DECISIONS 2026-11-26).
	if positional := fs.Args(); len(positional) > 0 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("unexpected argument %q", positional[0]))
	}
	// An empty --image is a passed bad value; an absent one means the pinned
	// default, which the library picks.
	if fs.Changed("image") && *image == "" {
		return fail(stderr, codeInvalidFlag, `invalid --image "": want a non-empty image ref`)
	}

	return instance.Up(ctx, instance.UpOptions{
		Runtime: *runtimeName,
		Image:   *image,
		Backend: InstanceBackend,
	}, stdout, stderr)
}

// runInstanceDown implements `blip instance down`, symmetric to up but with
// down's flag set: --runtime and --url only, so an --image is an unknown flag.
func runInstanceDown(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("instance down", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	runtimeName := fs.String("runtime", "auto", "container runtime: auto, docker, podman or nerdctl")
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	version := fs.Bool("version", false, "print build information")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	if *help {
		fmt.Fprint(stdout, instanceDownUsage)
		return exitOK
	}
	if *version {
		return writeVersion(stdout)
	}

	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(stderr, flagURL, flagURLSet) {
		return exitError
	}

	if positional := fs.Args(); len(positional) > 0 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("unexpected argument %q", positional[0]))
	}

	return instance.Down(ctx, instance.DownOptions{
		Runtime: *runtimeName,
		Backend: InstanceBackend,
	}, stdout, stderr)
}

// runInstance dispatches a known subcommand word to its own flagset.
func runInstance(ctx context.Context, sub string, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	if sub == "up" {
		return runInstanceUp(ctx, args, globalURL, globalURLSet, stdout, stderr)
	}
	return runInstanceDown(ctx, args, globalURL, globalURLSet, stdout, stderr)
}
