package runtime_test

// Runtime detection (DESIGN §9 after M7's single-runtime reduction): the one
// managed runtime is nerdctl found in PATH. `Detect` takes no context and no
// name, never dials and ignores DOCKER_HOST and every socket path — the
// candidate machinery and the context-cancellation error class went with the
// docker/podman backends. These two cases replace the M6 chain, explicit-name
// and cancelled-context pins.

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/encador/blip/internal/runtime"
)

// detectEnv is the isolated environment a detection case runs in.
type detectEnv struct {
	bin string // PATH: the only candidate left after M7
}

// isolateDetectEnv scrubs DOCKER_HOST, points HOME and XDG_RUNTIME_DIR at
// fresh empty temp dirs and PATH at a fresh empty bin dir, so a socket-era
// machine cannot answer a case and nerdctl is absent unless a case plants it.
// All four variables are restored exactly by t.Cleanup, including an
// originally unset DOCKER_HOST.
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
	env := detectEnv{bin: t.TempDir()}
	os.Setenv("HOME", t.TempDir())
	os.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	os.Setenv("PATH", env.bin)
	return env
}

// listenUnix plants a live unix listener at path, creating parent dirs. No
// Accept loop is needed for the liveness shape: the kernel completes the
// connect from the listen backlog. The returned listener lets the case check
// that no connection ever arrived.
func listenUnix(t *testing.T, path string) *net.UnixListener {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create socket dir for %s: %v", path, err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("listen unix %s: %v", path, err)
	}
	unix := ln.(*net.UnixListener)
	t.Cleanup(func() { unix.Close() })
	return unix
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

// wantNoDial proves the planted socket was never dialed: a completed connect
// sits in the listen backlog and Accept answers it immediately; with no dial,
// Accept blocks until the deadline and reports the timeout.
func wantNoDial(t *testing.T, ln *net.UnixListener) {
	t.Helper()
	if err := ln.SetDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatalf("set listener deadline: %v", err)
	}
	conn, err := ln.Accept()
	if err == nil {
		conn.Close()
		t.Fatal("Detect dialed DOCKER_HOST; detection must look only in PATH")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("Accept on the planted socket: %v, want the deadline timeout that proves no dial", err)
	}
	if err := ln.SetDeadline(time.Time{}); err != nil {
		t.Fatalf("clear listener deadline: %v", err)
	}
}

// Case 1: with nerdctl absent from PATH, Detect is ErrNoRuntime. The message
// is the contract's: it names nerdctl and suggests --url, and the docker and
// podman names are gone with their backends. Pinned by errors.Is and
// substrings, not an exact string.
func TestDetectNoRuntime(t *testing.T) {
	isolateDetectEnv(t)

	backend, err := runtime.Detect()
	if backend != nil {
		t.Fatalf("Detect returned backend %q with nerdctl absent from PATH", backend.Name())
	}
	if !errors.Is(err, runtime.ErrNoRuntime) {
		t.Fatalf("Detect error %v, want ErrNoRuntime", err)
	}
	message := err.Error()
	if !strings.Contains(message, "nerdctl") {
		t.Fatalf("ErrNoRuntime message %q does not name nerdctl", message)
	}
	if !strings.Contains(message, "--url") {
		t.Fatalf("ErrNoRuntime message %q does not suggest --url", message)
	}
	for _, gone := range []string{"docker", "podman"} {
		if strings.Contains(message, gone) {
			t.Fatalf("ErrNoRuntime message %q still names %s; the M7 message names only nerdctl", message, gone)
		}
	}
}

// Case 2: a live DOCKER_HOST socket does not compete with nerdctl. With the
// nerdctl shim on PATH and a live unix listener named by DOCKER_HOST, Detect
// answers nerdctl and never dials the socket.
func TestDetectIgnoresDockerHost(t *testing.T) {
	env := isolateDetectEnv(t)
	plantNerdctl(t, env.bin)
	sock := filepath.Join(t.TempDir(), "docker.sock")
	listener := listenUnix(t, sock)
	t.Setenv("DOCKER_HOST", "unix://"+sock)

	backend, err := runtime.Detect()
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if backend == nil {
		t.Fatal("Detect returned a nil backend with no error")
	}
	if got := backend.Name(); got != "nerdctl" {
		t.Fatalf("backend %q, want nerdctl: detection must ignore DOCKER_HOST", got)
	}
	wantNoDial(t, listener)
}
