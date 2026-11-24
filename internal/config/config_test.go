package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/encador/blip/internal/config"
)

// isolateEnv clears both instance-URL environment variables and points
// XDG_STATE_HOME at a per-test directory.
func isolateEnv(t *testing.T) string {
	t.Helper()
	t.Setenv("BLIP_SEARXNG_URL", "")
	t.Setenv("SEARXNG_URL", "")
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	return dir
}

// writeState writes an instance.json with the given JSON body under the
// isolated XDG_STATE_HOME.
func writeState(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "blip"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "blip", "instance.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFlagBeatsEnvAndState(t *testing.T) {
	dir := isolateEnv(t)
	t.Setenv("BLIP_SEARXNG_URL", "http://env.example")
	writeState(t, dir, `{"url":"http://state.example"}`)

	url, source, ok := config.Resolve("http://flag.example")
	if !ok || url != "http://flag.example" || source != "flag" {
		t.Fatalf("got (%q, %q, %v), want (http://flag.example, flag, true)", url, source, ok)
	}
}

func TestEnvBeatsState(t *testing.T) {
	dir := isolateEnv(t)
	t.Setenv("BLIP_SEARXNG_URL", "http://env.example")
	writeState(t, dir, `{"url":"http://state.example"}`)

	url, source, ok := config.Resolve("")
	if !ok || url != "http://env.example" || source != "env" {
		t.Fatalf("got (%q, %q, %v), want (http://env.example, env, true)", url, source, ok)
	}
}

func TestEnvAlias(t *testing.T) {
	isolateEnv(t)
	t.Setenv("SEARXNG_URL", "http://alias.example")

	url, source, ok := config.Resolve("")
	if !ok || url != "http://alias.example" || source != "env" {
		t.Fatalf("got (%q, %q, %v), want (http://alias.example, env, true)", url, source, ok)
	}
}

func TestEnvAliasLosesToPrimary(t *testing.T) {
	isolateEnv(t)
	t.Setenv("BLIP_SEARXNG_URL", "http://primary.example")
	t.Setenv("SEARXNG_URL", "http://alias.example")

	url, _, ok := config.Resolve("")
	if !ok || url != "http://primary.example" {
		t.Fatalf("got (%q, %v), want (http://primary.example, true)", url, ok)
	}
}

func TestStateWhenNoFlagOrEnv(t *testing.T) {
	dir := isolateEnv(t)
	writeState(t, dir, `{"url":"http://state.example"}`)

	url, source, ok := config.Resolve("")
	if !ok || url != "http://state.example" || source != "state" {
		t.Fatalf("got (%q, %q, %v), want (http://state.example, state, true)", url, source, ok)
	}
}

func TestMalformedStateIgnored(t *testing.T) {
	dir := isolateEnv(t)
	writeState(t, dir, "not json at all")

	_, _, ok := config.Resolve("")
	if ok {
		t.Fatal("malformed instance.json must resolve to not-configured")
	}
}

func TestNothingConfigured(t *testing.T) {
	isolateEnv(t)

	_, _, ok := config.Resolve("")
	if ok {
		t.Fatal("no flag, env or state must resolve to not-configured")
	}
}

// Pinned by review 0005: the ~/.local/state fallback when XDG_STATE_HOME is
// unset (empty).
func TestHomeFallbackWhenXDGUnset(t *testing.T) {
	t.Setenv("BLIP_SEARXNG_URL", "")
	t.Setenv("SEARXNG_URL", "")
	home := t.TempDir()
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "state", "blip")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "instance.json"), []byte(`{"url":"http://home.example"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	url, source, ok := config.Resolve("")
	if !ok || url != "http://home.example" || source != "state" {
		t.Fatalf("got (%q, %q, %v), want (http://home.example, state, true)", url, source, ok)
	}
}
