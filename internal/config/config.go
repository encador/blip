package config

import (
	"os"

	"github.com/encador/blip/internal/state"
)

// Resolve returns the effective SearXNG instance URL and its source.
//
// Precedence: flag > env > state. source is "flag", "env" or "state";
// ok is false when nothing is configured.
//
// Resolution is a pure lookup: it never errors. A missing, unreadable,
// malformed or url-less instance record is treated as absent and falls
// through to not-configured.
func Resolve(flagURL string) (baseURL, source string, ok bool) {
	if base, source, ok := ResolveOverride(flagURL); ok {
		return base, source, true
	}
	path, err := state.DefaultPath()
	if err != nil {
		return "", "", false
	}
	inst, err := state.Load(path)
	if err != nil {
		return "", "", false
	}
	return inst.URL, "state", true
}

// ResolveOverride finds a user-managed URL without consulting local state.
func ResolveOverride(flagURL string) (baseURL, source string, ok bool) {
	if flagURL != "" {
		return flagURL, "flag", true
	}
	// BLIP_SEARXNG_URL wins over the SEARXNG_URL alias when both are set.
	if env := os.Getenv("BLIP_SEARXNG_URL"); env != "" {
		return env, "env", true
	}
	if env := os.Getenv("SEARXNG_URL"); env != "" {
		return env, "env", true
	}
	return "", "", false
}
