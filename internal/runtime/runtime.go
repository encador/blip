// Package runtime is blip's container layer (DESIGN §2, §9): the Backend
// interface `instance up|down` drives, the Docker Engine API client docker
// and podman share (docker.go), §9's detection order, and an in-memory Fake
// for the instance tests (fake.go).
package runtime

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Backend is one container runtime. docker and podman are the same Engine
// API client differing only in Name; nerdctl is the CLI backend.
type Backend interface {
	Name() string
	ListByLabel(ctx context.Context, key, value string) ([]string, error)
	Inspect(ctx context.Context, id string) (Container, error)
	Pull(ctx context.Context, image string, progress io.Writer) error
	Create(ctx context.Context, spec Spec) (id string, err error)
	Start(ctx context.Context, id string) error
	Stop(ctx context.Context, id string, seconds int) error
	Remove(ctx context.Context, id string) error
}

// Container is the container shape the instance flow reads back from a
// runtime: identity, the labels blip verifies, liveness and the published
// loopback port. Image is the ref from the com.blip.image label, not the
// runtime's own image field (nerdctl's inspect .Image is a sha).
type Container struct {
	ID       string
	Name     string
	Image    string
	Labels   map[string]string
	Running  bool
	HostPort int
}

// Spec is one container to create. HostPort 0 means the daemon picks the
// port (read back via Inspect after Start); a nonzero HostPort is the
// nerdctl mode, where blip allocates the loopback port in Go and passes it
// in. BindSource is mounted read-only at BindTarget.
type Spec struct {
	Name       string
	Image      string
	HostPort   int
	Env        map[string]string
	Labels     map[string]string
	BindSource string
	BindTarget string
}

// NotFound is the sentinel for a container or image a runtime does not
// have: Engine API 404s and nerdctl's no-such-object stderr wrap it, so
// callers treat "already gone" as a case, not a failure.
var NotFound = errors.New("runtime: not found")

// ErrNoRuntime is the sentinel for detection finding no backend. Its
// message suggests --url, the escape hatch to a user-run instance.
var ErrNoRuntime = errors.New("runtime: no container runtime detected (start docker, podman or nerdctl, or pass --url to use an existing instance)")

// candidate is one entry in §9's detection order. An empty socket is the
// nerdctl candidate, which counts when exec.LookPath finds the binary.
type candidate struct {
	name   string
	socket string
}

// Detect finds a runtime in §9's order: DOCKER_HOST, /var/run/docker.sock
// and ~/.docker/run/docker.sock (all docker), then
// $XDG_RUNTIME_DIR/podman/podman.sock (podman), then nerdctl in PATH. A
// candidate counts when its socket dials; an undialable one falls through.
// name empty or "auto" runs the whole chain; "docker", "podman" and
// "nerdctl" filter to that candidate, and a named-but-missing one is
// ErrNoRuntime naming it. Any other name is an error naming it.
func Detect(ctx context.Context, name string) (Backend, error) {
	switch name {
	case "", "auto":
		backend, err := scan(ctx, allCandidates())
		if err != nil {
			return nil, err
		}
		if backend != nil {
			return backend, nil
		}
		return nil, ErrNoRuntime
	case "docker", "podman", "nerdctl":
		backend, err := scan(ctx, namedCandidates(name))
		if err != nil {
			return nil, err
		}
		if backend != nil {
			return backend, nil
		}
		return nil, fmt.Errorf("%w: %s not detected", ErrNoRuntime, name)
	default:
		return nil, fmt.Errorf("runtime: unknown runtime %q (want auto, docker, podman or nerdctl)", name)
	}
}

// scan returns the first candidate that answers, or nil when none does. The
// caller passes the candidates already filtered to the requested backend.
// A cancelled or expired caller context is an error, never "no candidate
// answered": otherwise every dial fails and Detect reports ErrNoRuntime for
// a runtime that is there.
func scan(ctx context.Context, candidates []candidate) (Backend, error) {
	for _, c := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("runtime: detect: %w", err)
		}
		if c.socket == "" {
			if _, err := exec.LookPath("nerdctl"); err == nil {
				return &nerdctlBackend{}, nil
			}
			continue
		}
		found, err := dialable(ctx, c.socket)
		if err != nil {
			return nil, err
		}
		if found {
			return newEngineClient(c.name, c.socket), nil
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("runtime: detect: %w", err)
	}
	return nil, nil
}

// allCandidates is §9's whole order, docker first, podman, then nerdctl.
func allCandidates() []candidate {
	candidates := dockerCandidates()
	candidates = append(candidates, podmanCandidates()...)
	return append(candidates, candidate{name: "nerdctl"})
}

// namedCandidates filters the order to one named backend.
func namedCandidates(name string) []candidate {
	switch name {
	case "docker":
		return dockerCandidates()
	case "podman":
		return podmanCandidates()
	default:
		return []candidate{{name: "nerdctl"}}
	}
}

// dockerCandidates is the docker half of the order: DOCKER_HOST when it
// names a unix socket, then the two well-known socket paths.
func dockerCandidates() []candidate {
	var candidates []candidate
	if socket := dockerHostSocket(os.Getenv("DOCKER_HOST")); socket != "" {
		candidates = append(candidates, candidate{name: "docker", socket: socket})
	}
	candidates = append(candidates, candidate{name: "docker", socket: "/var/run/docker.sock"})
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, candidate{name: "docker", socket: filepath.Join(home, ".docker", "run", "docker.sock")})
	}
	return candidates
}

// podmanCandidates is the podman half: the rootless service socket under
// XDG_RUNTIME_DIR. Without XDG_RUNTIME_DIR there is no candidate.
func podmanCandidates() []candidate {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		return nil
	}
	return []candidate{{name: "podman", socket: filepath.Join(dir, "podman", "podman.sock")}}
}

// dockerHostSocket returns the unix socket DOCKER_HOST names. A bare
// absolute path and unix://<path> are candidates; an empty value or any
// other scheme (tcp://, npipe://, ssh://) is not.
func dockerHostSocket(value string) string {
	if value == "" {
		return ""
	}
	if path, ok := strings.CutPrefix(value, "unix://"); ok {
		if filepath.IsAbs(path) {
			return path
		}
		return ""
	}
	if strings.Contains(value, "://") {
		return ""
	}
	if filepath.IsAbs(value) {
		return value
	}
	return ""
}

// detectDialTimeout bounds one candidate's liveness dial. A dead socket
// refuses in ~35 µs and an absent one fails in ~8 µs (measured); the
// timeout is only a ceiling for a socket that holds the connection open.
const detectDialTimeout = 250 * time.Millisecond

// dialable reports whether a connection to the unix socket at path is
// accepted. §9's pin: a candidate counts when its socket dials, so a stale,
// absent or non-socket path simply falls through to the next one. A failure
// caused by the caller's context being cancelled or expired is an error, not
// an absent candidate; the dial timeout's own expiry is still just absent.
func dialable(ctx context.Context, path string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("runtime: detect: %w", err)
	}
	dialCtx, cancel := context.WithTimeout(ctx, detectDialTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(dialCtx, "unix", path)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return false, fmt.Errorf("runtime: detect: %w", ctxErr)
		}
		return false, nil
	}
	conn.Close()
	return true, nil
}

// nerdctlBackend is §9's third backend, the nerdctl CLI. Detection needs
// only its name; the exec implementation is job 0123 task 2's
// (nerdctl.go), so every operation reports the gap instead of pretending
// to run nerdctl.
type nerdctlBackend struct{}

var errNerdctlUnwired = errors.New("runtime: the nerdctl backend is not implemented yet")

func (b *nerdctlBackend) Name() string { return "nerdctl" }

func (b *nerdctlBackend) ListByLabel(context.Context, string, string) ([]string, error) {
	return nil, errNerdctlUnwired
}

func (b *nerdctlBackend) Inspect(context.Context, string) (Container, error) {
	return Container{}, errNerdctlUnwired
}

func (b *nerdctlBackend) Pull(context.Context, string, io.Writer) error {
	return errNerdctlUnwired
}

func (b *nerdctlBackend) Create(context.Context, Spec) (string, error) {
	return "", errNerdctlUnwired
}

func (b *nerdctlBackend) Start(context.Context, string) error { return errNerdctlUnwired }

func (b *nerdctlBackend) Stop(context.Context, string, int) error { return errNerdctlUnwired }

func (b *nerdctlBackend) Remove(context.Context, string) error { return errNerdctlUnwired }
