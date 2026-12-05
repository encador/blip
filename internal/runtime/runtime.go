// Package runtime is blip's container layer (DESIGN §2, §9): the Backend
// interface `instance up|down` drives, the one managed backend nerdctl
// (nerdctl.go), PATH detection, and an in-memory Fake for the instance tests
// (fake.go). M7 (2026-11-27) reduced blip to nerdctl alone: there is no
// Engine API client, and detection is exec.LookPath finding the binary.
package runtime

import (
	"context"
	"errors"
	"io"
	"os/exec"
)

// Backend is one container runtime. nerdctl is the only managed one (DESIGN
// §9); the Fake implements the same interface for the instance tests.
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

// The container-side wire names nerdctl's own CLI and inspect JSON use: the
// port SearXNG listens on in `port/proto` form, and the label carrying the
// image ref (nerdctl's `.Image` is a sha).
const (
	searxngPort = "8080/tcp"
	labelImage  = "com.blip.image"
)

// enginePort is one published-port binding as nerdctl's docker-shape inspect
// JSON renders it: the host address and the host port as strings.
type enginePort struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}

// Container is the container shape the instance flow reads back from a
// runtime: identity, the labels blip verifies, liveness and the published
// loopback port. Image is the ref from the com.blip.image label; ImageDigest
// is the runtime's own repository target digest for the image the container
// actually runs, read from the same docker-shape inspect that answers the rest
// of the shape: nerdctl's `.Image`, the Fake's stored identity.
//
// Backends that can also refresh a mutable tag implement ImageBackend.
type Container struct {
	ID          string
	Name        string
	Image       string
	ImageDigest string
	Labels      map[string]string
	Running     bool
	HostPort    int
}

// ImageBackend is the optional surface the M16 default-image refresh needs:
// resolving a mutable ref to its local repository target digest, registering
// the exact local alias a digest create needs, and verifying that alias by its
// exact full name. The container's actual image identity is not here: every
// backend answers it in Container.ImageDigest from the one Inspect the flow
// already makes. Explicit-ref flows keep the smaller Backend.
type ImageBackend interface {
	ResolveDigest(ctx context.Context, ref string) (digest string, err error)
	Tag(ctx context.Context, source, target string) error
	VerifyAlias(ctx context.Context, alias, digest string) error
}

// Spec is one container to create. HostPort 0 means the runtime picks the
// port (read back via Inspect after Start) — the Fake's test seam; a nonzero
// HostPort is how blip drives nerdctl, allocating the loopback port in Go and
// passing it in. BindSource is mounted read-only at BindTarget. An immutable
// Image (repo@sha256:…) whose com.blip.image label names a different selected
// ref is created with --pull never: the flow resolved it and registered the
// local alias itself.
type Spec struct {
	Name       string
	Image      string
	HostPort   int
	Env        map[string]string
	Labels     map[string]string
	BindSource string
	BindTarget string
}

// NotFound is the sentinel for a container or image a runtime does not have:
// nerdctl's no-such-object stderr wraps it, so callers treat "already gone" as
// a case, not a failure.
var NotFound = errors.New("runtime: not found")

// ErrNoRuntime is the sentinel for detection finding no nerdctl in PATH. Its
// message suggests --url, the escape hatch to a user-run instance.
var ErrNoRuntime = errors.New("runtime: no nerdctl in PATH (install nerdctl, or pass --url to use an existing instance)")

// Detect returns the managed backend: nerdctl when exec.LookPath finds it in
// PATH, ErrNoRuntime when it does not. Detection is that lookup and nothing
// else — no context, no name, no dial — so a docker or podman socket on the
// machine is invisible to blip (DESIGN §9, 2026-11-27).
func Detect() (Backend, error) {
	if _, err := exec.LookPath("nerdctl"); err != nil {
		return nil, ErrNoRuntime
	}
	return &nerdctlBackend{}, nil
}
