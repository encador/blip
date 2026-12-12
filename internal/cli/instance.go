package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/pflag"

	"github.com/encador/blip/internal/instance"
	"github.com/encador/blip/internal/proxyconfig"
	"github.com/encador/blip/internal/runtime"
)

// InstanceBackend is the runtime backend `blip instance up|down` use instead
// of detection. It is nil in production and exists so the fake-tested flows
// can inject runtime.Fake (DESIGN §2).
var InstanceBackend runtime.Backend

// runInstanceUp implements `blip instance up`. The command parses its own
// flagset first, so --help in either position wins over a bad --url, as
// search's does. globalURL is the --url parsed before the word and
// globalURLSet whether it was passed; the command repeats --url so it also
// works after the word, last one wins.
func runInstanceUp(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("instance up", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	image := fs.String("image", "", "image ref")
	proxy := fs.String("proxy", "", "SOCKS5 proxy URL")
	proxies := fs.String("proxies", "", "SOCKS5 proxy pool file")
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help is always text. --version is top-level only, so a per-command
	// --version is pflag's unknown-flag error, exit 2 invalid_flag.
	if *help {
		fmt.Fprint(stdout, helpInstance)
		return exitOK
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

	if !fs.Changed("proxy") {
		proxy = nil
	}
	if !fs.Changed("proxies") {
		proxies = nil
	}
	source, err := proxyconfig.Select(proxies, proxy, "BLIP_SEARCH_PROXIES", "BLIP_SEARCH_PROXY")
	if err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	return instance.Up(ctx, instance.UpOptions{
		Image:   *image,
		Backend: InstanceBackend,
		Proxy:   source,
	}, stdout, stderr)
}

// runInstanceDown implements `blip instance down`, symmetric to up but with
// down's flag set: --url only, so an --image is an unknown flag.
func runInstanceDown(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("instance down", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help is always text; down prints the one merged instance section.
	// --version is top-level only (unknown flag here, exit 2).
	if *help {
		fmt.Fprint(stdout, helpInstance)
		return exitOK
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
