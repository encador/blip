package config_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/encador/blip/internal/config"
	"github.com/encador/blip/internal/state"
)

// isolateEnv clears both instance-URL environment variables and returns a
// disposable account-home fixture's fixed managed directory. XDG_STATE_HOME
// points elsewhere, so an environment-selected path cannot satisfy a case.
func isolateEnv(t *testing.T) string {
	t.Helper()
	t.Setenv("BLIP_SEARXNG_URL", "")
	t.Setenv("SEARXNG_URL", "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	home := t.TempDir()
	old := state.LookupAccountHome
	state.LookupAccountHome = func(uid string) (string, error) {
		if uid != strconv.Itoa(os.Getuid()) {
			return "", os.ErrInvalid
		}
		return home, nil
	}
	t.Cleanup(func() { state.LookupAccountHome = old })
	return filepath.Join(home, ".local", "state", "blip")
}

// writeState writes an instance.json with the given JSON body into the
// managed directory.
func writeState(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "instance.json")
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

// The managed path comes from the account home for the current UID, never
// from HOME, XDG_STATE_HOME or another environment variable. The fixture's
// file is the one Resolve reads even when every environment path names a
// different state record.
func TestAccountHomeNotEnvironment(t *testing.T) {
	dir := isolateEnv(t)
	writeState(t, dir, `{"url":"http://account.example"}`)
	other := t.TempDir()
	for _, name := range []string{"HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR", "TMPDIR"} {
		t.Setenv(name, other)
	}
	// A decoy record at the environment path must not win.
	testWriteEnvState := filepath.Join(other, "blip", "instance.json")
	if err := os.MkdirAll(filepath.Dir(testWriteEnvState), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(testWriteEnvState, []byte(`{"url":"http://environment.example"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	url, source, ok := config.Resolve("")
	if !ok || url != "http://account.example" || source != "state" {
		t.Fatalf("got (%q, %q, %v), want (http://account.example, state, true)", url, source, ok)
	}
}
