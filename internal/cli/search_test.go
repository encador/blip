package cli_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// stdinOf replaces process stdin for a search query or read URL list.
func stdinOf(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		f.Close()
	})
}

func TestSearchInvalidQueryBeforeHTTP(t *testing.T) {
	var hits atomic.Int64
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer trap.Close()
	t.Setenv("BLIP_SEARXNG_URL", trap.URL)
	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
		want  string
	}{
		{"missing", nil, "", "no query"},
		{"blank positional", []string{" \t", "　"}, "", "no query"},
		{"blank stdin", []string{"-"}, "", "no query"},
		{"padded empty stdin", []string{"-"}, " \r\n\t 　", "no query"},
		{"oversized stdin", []string{"-"}, strings.Repeat(" ", 64<<10) + "x", "64 KiB"},
		{"over 500 runes", []string{strings.Repeat("é", 501)}, "", "500"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdinOf(t, tc.stdin)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, append([]string{"search"}, tc.args...)...)
			if code != 2 || out.Len() != 0 {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &errb)
			}
			kind, msg := decodeErr(t, errb.String())
			if kind != "invalid_flag" || !strings.Contains(msg, tc.want) {
				t.Fatalf("error (%q, %q), want invalid_flag containing %q", kind, msg, tc.want)
			}
		})
	}
	if hits.Load() != 0 {
		t.Fatalf("trap saw %d requests", hits.Load())
	}
}
