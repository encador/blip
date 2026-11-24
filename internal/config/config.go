package config

// Resolve returns the effective SearXNG instance URL and its source.
//
// Precedence: flag > env > state. source is "flag", "env" or "state";
// ok is false when nothing is configured.
//
// Stub: compile-time interface only; the task implementation replaces this.
func Resolve(flagURL string) (baseURL, source string, ok bool) {
	panic("config: not implemented")
}
