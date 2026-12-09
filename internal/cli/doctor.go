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

	"github.com/encador/blip/internal/config"
	"github.com/encador/blip/internal/instance"
	"github.com/encador/blip/internal/search"
	"github.com/encador/blip/internal/state"
)

// doctor's problem codes, from DESIGN §8's closed registry.
const (
	codeStateInvalid       = "state.invalid"
	codeRuntimeUnavailable = "runtime.unavailable"
	codeConfigUnreadable   = "config.unreadable"
	codeSettingsFormats    = "settings.formats"
	codeSearchUnavailable  = "search.unavailable"
)

// doctorProblem is one entry of the payload's problems array; code comes from
// DESIGN §8's closed registry, message is human prose.
type doctorProblem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// doctorNameRunes caps the emitted engines[].name (DESIGN §8): the /config
// name is the engine's identity for selection, the engines query value and
// exact unresponsive matching, and only the display value is cut here. No
// marker, and duplicate display names are intentional: distinct engines can
// share a prefix.
const doctorNameRunes = 500

// doctorDisplayName returns name's first doctorNameRunes runes, or name
// itself when it fits. The cut is by rune, so the result stays valid UTF-8.
func doctorDisplayName(name string) string {
	if utf8.RuneCountInString(name) <= doctorNameRunes {
		return name
	}
	return string([]rune(name)[:doctorNameRunes])
}

// doctorEngine is one engines[] entry: the /config candidate's name (capped
// for display to doctorNameRunes) and enabled value, the probe's outcome and
// raw result count, its error (null when ok, never omitted) and the whole
// request's wall time.
type doctorEngine struct {
	Name      string  `json:"name"`
	Enabled   bool    `json:"enabled"`
	OK        bool    `json:"ok"`
	Results   int     `json:"results"`
	Error     *string `json:"error"`
	LatencyMS int     `json:"latency_ms"`
}

// doctorPayload is doctor's output object, in the frozen field order
// (DESIGN §8). The probe-only keys version, limiter and public_instance sit
// between instance and problems, engines after problems. Each is a pointer
// with omitempty: nil is omitted, a non-nil pointer always emits — so an
// empty version, a false limiter and an empty engines list still appear
// whenever /config was read, and the offline bytes are unchanged.
type doctorPayload struct {
	OK             bool            `json:"ok"`
	URL            *string         `json:"url"`
	Source         *string         `json:"source"`
	Reachable      bool            `json:"reachable"`
	Instance       *state.Instance `json:"instance"`
	Version        *string         `json:"version,omitempty"`
	Limiter        *bool           `json:"limiter,omitempty"`
	PublicInstance *bool           `json:"public_instance,omitempty"`
	Problems       []doctorProblem `json:"problems"`
	Engines        *[]doctorEngine `json:"engines,omitempty"`
}

// runDoctor implements `blip doctor`'s offline flow (DESIGN §8). globalURL is
// the --url value parsed before the command word and globalURLSet whether it
// was passed; the command repeats --url so it also works after the command
// word. The caller's ctx is threaded through to search.Healthz.
func runDoctor(ctx context.Context, args []string, globalURL string, globalURLSet bool, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("doctor", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SortFlags = false
	probe := fs.Bool("probe", false, "also read /config and probe engines")
	engines := fs.StringSlice("engines", nil, "engines to probe")
	allEngines := fs.Bool("all-engines", false, "probe every engine in /config")
	url := fs.String("url", "", "instance URL")
	help := fs.Bool("help", false, "show help")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}

	// --help is always text, and wins over any --url. --version is
	// top-level only, so a per-command --version is pflag's unknown-flag
	// error, exit 2 invalid_flag.
	if *help {
		fmt.Fprint(stdout, helpDoctor)
		return exitOK
	}

	// A post-word --url takes the same precedence as search's: it replaces
	// the one parsed before the command word. A passed --url, even empty or
	// host-less, must name a usable instance.
	flagURL, flagURLSet := globalURL, globalURLSet
	if fs.Changed("url") {
		flagURL, flagURLSet = *url, true
	}
	if !checkURLFlag(stderr, flagURL, flagURLSet) {
		return exitError
	}

	// Probe-set arguments: --engines and --all-engines only mean something
	// with --probe. `--engines ""` yields zero values from pflag's CSV
	// split, so a changed-but-empty list is rejected as its own rule; the
	// remaining values are trimmed and a blank after trimming is refused.
	enginesChanged := fs.Changed("engines")
	if enginesChanged && len(*engines) == 0 {
		return fail(stderr, codeInvalidFlag, "invalid --engines: no engine names given")
	}
	for _, name := range *engines {
		if strings.TrimSpace(name) == "" {
			return fail(stderr, codeInvalidFlag, "invalid --engines: a blank engine name")
		}
	}
	if (enginesChanged || fs.Changed("all-engines") || *allEngines) && !*probe {
		return fail(stderr, codeInvalidFlag, "--engines and --all-engines require --probe")
	}

	if len(fs.Args()) > 0 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("doctor takes no positional arguments: %q", fs.Args()[0]))
	}

	base, source, resolved := config.ResolveOverride(flagURL)
	var record *state.Instance
	var check *instance.CheckFailure
	problems := []doctorProblem{}
	if resolved {
		// File findings ride the diagnosis, but never gate a user-managed dial.
		record, problems = readDoctorState()
	} else {
		record, check = instance.CheckManaged(ctx, InstanceBackend)
		if record != nil && usableHTTPURL(record.URL) {
			base, source, resolved = record.URL, "state", true
		} else {
			record = nil
		}
		if check != nil {
			code := codeStateInvalid
			if check.ExitCode == exitNoConfig {
				code = codeRuntimeUnavailable
			}
			problems = append(problems, doctorProblem{Code: code, Message: check.Message})
		}
	}

	reachable, dialled := false, false
	if check == nil && resolved && usableHTTPURL(base) {
		dialled = true
		reachable = search.Healthz(ctx, base)
	}

	// Nothing configured and no state finding at all: the shared
	// instance-command hint, no payload.
	if !resolved && len(problems) == 0 {
		failAs(stderr, exitNoConfig, codeNoURL, msgNoURL)
		return exitNoConfig
	}

	var urlOut, sourceOut *string
	if resolved {
		urlOut, sourceOut = &base, &source
	}
	payload := doctorPayload{
		URL:       urlOut,
		Source:    sourceOut,
		Reachable: reachable,
		Instance:  record,
	}

	// The probe path runs after the shared state read, the resolution and the
	// /healthz dial, so the offline problems ride the probe payload. An
	// unreachable instance (or nothing usable dialled) ends the diagnosis
	// before /config: the payload stays offline-shaped and the exit is 4.
	probing := *probe && dialled && reachable
	enginesOK := true
	if probing {
		cfg, cfgErr := search.Config(ctx, base)
		if cfgErr != nil {
			problems = append(problems, doctorProblem{Code: codeConfigUnreadable, Message: cfgErr.Error()})
		} else {
			payload.Version = &cfg.Version
			payload.Limiter = &cfg.Limiter
			payload.PublicInstance = &cfg.PublicInstance

			selected, unknown := doctorProbeSet(cfg, *engines, enginesChanged, *allEngines)
			if unknown != "" {
				return fail(stderr, codeInvalidFlag, fmt.Sprintf("invalid --engines: unknown engine %q", unknown))
			}

			entries := []doctorEngine{}
			if preflightErr := search.Preflight(ctx, base); preflightErr != nil {
				problemCode := codeSearchUnavailable
				var searchErr *search.Error
				if errors.As(preflightErr, &searchErr) && searchErr.Kind == search.KindFormatRefused {
					problemCode = codeSettingsFormats
				}
				problems = append(problems, doctorProblem{Code: problemCode, Message: preflightErr.Error()})
			} else {
				for _, candidate := range selected {
					// Identity is the full /config name, for the request and for
					// exact matching; only the emitted name is capped.
					res := search.Probe(ctx, base, candidate.Name)
					entry := doctorEngine{
						Name:      doctorDisplayName(candidate.Name),
						Enabled:   candidate.Enabled,
						OK:        res.OK,
						Results:   res.Results,
						LatencyMS: res.LatencyMS,
					}
					if !res.OK {
						reason := res.Error
						entry.Error = &reason
						enginesOK = false
					}
					entries = append(entries, entry)
				}
			}
			payload.Engines = &entries
		}
	}

	payload.OK = reachable && len(problems) == 0 && enginesOK
	payload.Problems = problems

	rendered, err := json.Marshal(payload)
	if err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	fmt.Fprintf(stdout, "%s\n", rendered)

	// The findings are the payload; the exit code carries the severity, and
	// the rules are the same with and without --probe. A dialled, unreachable
	// instance is exit 4 and wins over the problems the payload carries;
	// otherwise a problem or a failed engine (which only exists under --probe)
	// is exit 5. With no dial, a state finding is exit 5, and anything else is
	// exit 4.
	switch {
	case check != nil:
		return check.ExitCode
	case payload.OK:
		return exitOK
	case dialled && !reachable:
		return exitNoConfig
	case len(problems) > 0 || !enginesOK:
		return exitUpstream
	default:
		return exitNoConfig
	}
}

// doctorProbeSet selects the engines to probe from the full /config candidate
// list, in /config order (DESIGN §8). A named set (`--engines`, trimmed) wins
// over `--all-engines`, and selects names from the full list regardless of
// enabled; `--all-engines` takes every candidate; the default takes the
// enabled ones. An unknown name is returned so the caller can report it as
// an argument error before any probe request.
func doctorProbeSet(cfg *search.InstanceConfig, named []string, namedSet, all bool) ([]search.InstanceEngine, string) {
	selected := make([]search.InstanceEngine, 0, len(cfg.Engines))

	if namedSet {
		wanted := make(map[string]bool, len(named))
		for _, name := range named {
			wanted[strings.TrimSpace(name)] = true
		}
		known := make(map[string]bool, len(cfg.Engines))
		for _, engine := range cfg.Engines {
			known[engine.Name] = true
		}
		for _, name := range named {
			trimmed := strings.TrimSpace(name)
			if !known[trimmed] {
				return nil, trimmed
			}
		}
		for _, engine := range cfg.Engines {
			if wanted[engine.Name] {
				selected = append(selected, engine)
			}
		}
		return selected, ""
	}

	for _, engine := range cfg.Engines {
		if all || engine.Enabled {
			selected = append(selected, engine)
		}
	}
	return selected, ""
}

// readDoctorState is the file-only diagnosis for user-managed URLs. It
// distinguishes absence from unusability without consulting the runtime.
func readDoctorState() (*state.Instance, []doctorProblem) {
	problems := []doctorProblem{}

	path, err := state.DefaultPath()
	if err != nil {
		// No locatable state path is the same as no state file: not a
		// finding about a file that does not exist.
		return nil, problems
	}
	if _, statErr := os.Stat(path); statErr != nil && os.IsNotExist(statErr) {
		return nil, problems
	}

	inst, loadErr := state.Load(path)
	switch {
	case loadErr != nil:
		// Unreadable, malformed, or without a url.
		problems = append(problems, doctorProblem{Code: codeStateInvalid, Message: loadErr.Error()})
		return nil, problems
	case !usableHTTPURL(inst.URL):
		problems = append(problems, doctorProblem{
			Code:    codeStateInvalid,
			Message: fmt.Sprintf("state: %s records a url that is not a usable http(s) URL: %q", path, inst.URL),
		})
		return nil, problems
	default:
		return &inst, problems
	}
}
