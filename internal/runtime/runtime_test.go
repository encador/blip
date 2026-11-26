package runtime_test

// Runtime detection (DESIGN §9's order and the dialable-candidate pin),
// frozen by job 0125 from architect job 0123 task 1. Every fixture fact
// below was measured through the real pipeline in scratch first (job 0125's
// probe): a plain `net.Listen("unix", …)` accepts a dial from the backlog
// without an `Accept` loop (10.8 µs), a socket whose listener was closed and
// its file left behind refuses the dial (34.9 µs, ECONNREFUSED), a path with
// no socket file fails at once (7.7 µs, ENOENT), and six absent-candidate
// dials cost 27 µs in total — so a whole dead chain is far under the
// roughly-one-second budget. `Detect` owns the dial timeout; these fixtures
// never set one.

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/encador/blip/internal/runtime"
)

// detectEnv is the isolated environment a detection case runs in.
type detectEnv struct {
	home string // HOME: the `~/.docker/run/docker.sock` candidate
	xdg  string // XDG_RUNTIME_DIR: the `podman/podman.sock` candidate
	bin  string // PATH: the `nerdctl` candidate
}

// isolateDetectEnv scrubs DOCKER_HOST, points HOME and XDG_RUNTIME_DIR at
// fresh empty temp dirs and PATH at a fresh empty bin dir, so every candidate
// a case does not plant is absent by construction. All four variables are
// restored exactly by t.Cleanup, including an originally unset DOCKER_HOST.
//
// /var/run/docker.sock cannot be isolated: it is fixed. It is absent on this
// machine (measured: `ls /var/run/docker.sock` -> No such file or directory),
// which is the fact the fall-through cases below assume.
func isolateDetectEnv(t *testing.T) detectEnv {
	t.Helper()
	for _, name := range []string{"DOCKER_HOST", "HOME", "XDG_RUNTIME_DIR", "PATH"} {
		value, ok := os.LookupEnv(name)
		t.Cleanup(func() {
			if ok {
				os.Setenv(name, value)
				return
			}
			os.Unsetenv(name)
		})
	}
	os.Unsetenv("DOCKER_HOST")
	env := detectEnv{home: t.TempDir(), xdg: t.TempDir(), bin: t.TempDir()}
	os.Setenv("HOME", env.home)
	os.Setenv("XDG_RUNTIME_DIR", env.xdg)
	os.Setenv("PATH", env.bin)
	return env
}

// dockerSocketPath is the home candidate `<home>/.docker/run/docker.sock`.
func dockerSocketPath(home string) string {
	return filepath.Join(home, ".docker", "run", "docker.sock")
}

// podmanSocketPath is the podman candidate
// `$XDG_RUNTIME_DIR/podman/podman.sock`.
func podmanSocketPath(xdg string) string {
	return filepath.Join(xdg, "podman", "podman.sock")
}

// listenUnix plants a live unix listener at path, creating parent dirs. No
// Accept loop is needed: the kernel completes the connect from the listen
// backlog (measured), which is all a liveness dial observes.
func listenUnix(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create socket dir for %s: %v", path, err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("listen unix %s: %v", path, err)
	}
	t.Cleanup(func() { ln.Close() })
}

// plantStaleSocket leaves a socket file at path that nothing listens on: the
// listener is closed with Go's unlink-on-close disabled (measured:
// ECONNREFUSED in 34.9 µs). This is the "path exists but is dead" shape a
// crashed runtime leaves behind.
func plantStaleSocket(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create socket dir for %s: %v", path, err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("listen unix %s: %v", path, err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	if err := ln.Close(); err != nil {
		t.Fatalf("close unix listener %s: %v", path, err)
	}
}

// plantDeadSocket creates and closes a listener at path with the default
// unlink-on-close, so the listener existed but its socket file is gone
// (measured: ENOENT on the dial).
func plantDeadSocket(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create socket dir for %s: %v", path, err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("listen unix %s: %v", path, err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close unix listener %s: %v", path, err)
	}
}

// plantNerdctl puts an executable file named nerdctl in dir; its content is
// irrelevant, exec.LookPath only needs the executable bit.
func plantNerdctl(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "nerdctl")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write nerdctl stub: %v", err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatalf("make nerdctl stub executable: %v", err)
	}
}

// TestDetectChain pins cases 1-6 plus the runner-directed fall-through pin:
// `Detect(ctx, "")` walking §9's whole chain,
// DOCKER_HOST -> /var/run/docker.sock -> ~/.docker/run/docker.sock (docker) ->
// $XDG_RUNTIME_DIR/podman/podman.sock (podman) -> nerdctl in PATH.
//
// An empty `want` means detection finds nothing: ErrNoRuntime and a message
// suggesting --url.
func TestDetectChain(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, env detectEnv)
		want  string
	}{
		{
			name: "DOCKER_HOST live -> docker",
			setup: func(t *testing.T, env detectEnv) {
				sock := filepath.Join(t.TempDir(), "docker.sock")
				listenUnix(t, sock)
				t.Setenv("DOCKER_HOST", "unix://"+sock)
			},
			want: "docker",
		},
		{
			name: "DOCKER_HOST dead -> falls through",
			setup: func(t *testing.T, env detectEnv) {
				sock := filepath.Join(t.TempDir(), "docker.sock")
				plantDeadSocket(t, sock)
				t.Setenv("DOCKER_HOST", "unix://"+sock)
			},
		},
		{
			name: "dead DOCKER_HOST falls through to nerdctl",
			setup: func(t *testing.T, env detectEnv) {
				sock := filepath.Join(t.TempDir(), "docker.sock")
				plantDeadSocket(t, sock)
				t.Setenv("DOCKER_HOST", "unix://"+sock)
				plantNerdctl(t, env.bin)
			},
			want: "nerdctl",
		},
		{
			name: "HOME socket live -> docker",
			setup: func(t *testing.T, env detectEnv) {
				listenUnix(t, dockerSocketPath(env.home))
			},
			want: "docker",
		},
		{
			name: "HOME dead, podman live",
			setup: func(t *testing.T, env detectEnv) {
				plantStaleSocket(t, dockerSocketPath(env.home))
				listenUnix(t, podmanSocketPath(env.xdg))
			},
			want: "podman",
		},
		{
			name: "podman dead, nerdctl present",
			setup: func(t *testing.T, env detectEnv) {
				plantStaleSocket(t, podmanSocketPath(env.xdg))
				plantNerdctl(t, env.bin)
			},
			want: "nerdctl",
		},
		{
			name:  "everything absent",
			setup: func(t *testing.T, env detectEnv) {},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := isolateDetectEnv(t)
			tc.setup(t, env)

			backend, err := runtime.Detect(context.Background(), "")
			if tc.want == "" {
				if !errors.Is(err, runtime.ErrNoRuntime) {
					t.Fatalf("Detect error %v, want ErrNoRuntime", err)
				}
				if !strings.Contains(err.Error(), "--url") {
					t.Fatalf("ErrNoRuntime message %q does not suggest --url", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if backend == nil {
				t.Fatal("Detect returned a nil backend with no error")
			}
			if got := backend.Name(); got != tc.want {
				t.Fatalf("backend %q, want %q", got, tc.want)
			}
		})
	}
}

// Runner-directed 0127 pin — Detect honours a cancelled context: even with a
// live DOCKER_HOST socket present, an already-cancelled ctx is reported as an
// error wrapping context.Canceled, not as ErrNoRuntime.
func TestDetectContextCancelled(t *testing.T) {
	isolateDetectEnv(t)
	sock := filepath.Join(t.TempDir(), "docker.sock")
	listenUnix(t, sock)
	t.Setenv("DOCKER_HOST", "unix://"+sock)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := runtime.Detect(ctx, "")
	if err == nil {
		t.Fatal("Detect with an already-cancelled context returned no error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Detect error %v does not wrap context.Canceled", err)
	}
	if errors.Is(err, runtime.ErrNoRuntime) {
		t.Fatalf("Detect error %v wraps ErrNoRuntime; cancellation must be reported, not 'no runtime'", err)
	}
}

// TestDetectExplicit pins cases 7-10: an explicit name filters detection to
// that one candidate, skipping the ones before it. A named-but-missing
// backend is ErrNoRuntime naming it (the `no_runtime` shape §9 pins); an
// unknown name is an error naming the value given.
func TestDetectExplicit(t *testing.T) {
	cases := []struct {
		name          string
		runtimeName   string
		setup         func(t *testing.T, env detectEnv)
		want          string
		wantErr       string // substring the error must carry; empty means success
		wantNoRuntime bool
	}{
		{
			name:        "explicit docker with a live DOCKER_HOST",
			runtimeName: "docker",
			setup: func(t *testing.T, env detectEnv) {
				sock := filepath.Join(t.TempDir(), "docker.sock")
				listenUnix(t, sock)
				t.Setenv("DOCKER_HOST", "unix://"+sock)
			},
			want: "docker",
		},
		{
			name:        "explicit docker falls through a dead DOCKER_HOST to the live HOME socket",
			runtimeName: "docker",
			setup: func(t *testing.T, env detectEnv) {
				sock := filepath.Join(t.TempDir(), "docker.sock")
				plantDeadSocket(t, sock)
				t.Setenv("DOCKER_HOST", "unix://"+sock)
				listenUnix(t, dockerSocketPath(env.home))
			},
			want: "docker",
		},
		{
			name:          "explicit podman without a socket",
			runtimeName:   "podman",
			setup:         func(t *testing.T, env detectEnv) {},
			wantErr:       "podman",
			wantNoRuntime: true,
		},
		{
			name:        "explicit nerdctl in PATH despite a live docker socket",
			runtimeName: "nerdctl",
			setup: func(t *testing.T, env detectEnv) {
				sock := filepath.Join(t.TempDir(), "docker.sock")
				listenUnix(t, sock)
				t.Setenv("DOCKER_HOST", "unix://"+sock)
				plantNerdctl(t, env.bin)
			},
			want: "nerdctl",
		},
		{
			name:        "unknown name",
			runtimeName: "kubernetes",
			setup:       func(t *testing.T, env detectEnv) {},
			wantErr:     "kubernetes",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := isolateDetectEnv(t)
			tc.setup(t, env)

			backend, err := runtime.Detect(context.Background(), tc.runtimeName)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("Detect(%q) returned no error, want one naming %q", tc.runtimeName, tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error %q does not name %q", err, tc.wantErr)
				}
				if tc.wantNoRuntime && !errors.Is(err, runtime.ErrNoRuntime) {
					t.Fatalf("error %v does not wrap ErrNoRuntime", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Detect(%q): %v", tc.runtimeName, err)
			}
			if backend == nil {
				t.Fatal("Detect returned a nil backend with no error")
			}
			if got := backend.Name(); got != tc.want {
				t.Fatalf("backend %q, want %q", got, tc.want)
			}
		})
	}
}
