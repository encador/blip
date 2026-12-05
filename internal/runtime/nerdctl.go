package runtime

// §9's third backend: the nerdctl CLI. nerdctl is docker-CLI compatible, so
// every operation is one `nerdctl <args>` exec with the docker argv, and a
// failing command's stderr is the reason carried into the error. The facts
// here were measured against nerdctl 2.4.2 (job 0123): `inspect --format
// '{{json .}}'` is docker-shape JSON whose `.Image` is the image sha (the ref
// lives in the com.blip.image label), a missing object exits 1 with a "no
// such object" line on stderr on inspect and a "no such container" line on
// start/stop/rm, `ps -a --filter label=<k=v> -q` prints ids one
// per line, and `stop -t <n>` takes the seconds as an int. Rootless nerdctl
// cannot auto-allocate a published port, so Create picks the loopback port in
// Go — which is also what the one allocation-shaped retry needs.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// nerdctlBackend is §9's third backend. Detection needs only exec.LookPath
// (runtime.go's scan), so the struct carries no state: every operation execs
// the binary named on PATH.
type nerdctlBackend struct{}

// Name names the backend: "nerdctl".
func (b *nerdctlBackend) Name() string { return "nerdctl" }

// ListByLabel returns the ids of the containers carrying key=value, in
// nerdctl's order. -a is required for the same reason the Engine API call
// passes all=1: an exited labelled container must stay visible to adoption and
// the down sweep.
func (b *nerdctlBackend) ListByLabel(ctx context.Context, key, value string) ([]string, error) {
	result, err := invokeNerdctl(ctx, "ps", "ps", "-a", "--filter", "label="+key+"="+value, "-q")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, 4)
	for _, line := range strings.Split(result.stdout, "\n") {
		if id := strings.TrimSpace(line); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// nerdctlInspect is the docker-shape answer of `inspect --format '{{json .}}'`
// as nerdctl 2.4.2 emits it: Name without the docker daemon's leading slash,
// .Image the image sha rather than the ref, the published port a string.
type nerdctlInspect struct {
	ID    string `json:"Id"`
	Name  string `json:"Name"`
	Image string `json:"Image"`
	State struct {
		Running bool `json:"Running"`
	} `json:"State"`
	Config struct {
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
	NetworkSettings struct {
		Ports map[string][]enginePort `json:"Ports"`
	} `json:"NetworkSettings"`
}

// Inspect returns the container's state, labels, name and published port,
// decoded from the same docker shape the Engine API answers. Image comes from
// the com.blip.image label; ImageDigest is the wire's `.Image` repository
// target — the identity the container actually runs, distinct from the
// selected ref the label records. A missing object wraps NotFound.
func (b *nerdctlBackend) Inspect(ctx context.Context, id string) (Container, error) {
	result, err := invokeNerdctl(ctx, "inspect "+id, "inspect", "--format", "{{json .}}", id)
	if err != nil {
		return Container{}, notFoundError("inspect "+id, result, err)
	}

	var wire nerdctlInspect
	if err := json.Unmarshal([]byte(result.stdout), &wire); err != nil {
		return Container{}, fmt.Errorf("runtime: nerdctl inspect %s: decode: %w", id, err)
	}

	container := Container{
		ID:          wire.ID,
		Name:        strings.TrimPrefix(wire.Name, "/"),
		Image:       wire.Config.Labels[labelImage],
		ImageDigest: wire.Image,
		Labels:      wire.Config.Labels,
		Running:     wire.State.Running,
	}
	if container.ID == "" {
		container.ID = id
	}
	if bindings := wire.NetworkSettings.Ports[searxngPort]; len(bindings) > 0 {
		// A malformed port leaves HostPort 0, which the instance flow
		// reads as "no published port".
		container.HostPort, _ = strconv.Atoi(bindings[0].HostPort)
	}
	return container, nil
}

// Pull fetches the image, forwarding nerdctl's pull output to progress
// verbatim as it arrives. Both streams reach the writer (nerdctl reports pull
// warnings on stderr) and stderr is also captured, so a failed pull carries
// the reason.
func (b *nerdctlBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	if progress == nil {
		progress = io.Discard
	}
	// exec copies stdout and stderr in separate goroutines, so the shared
	// writer needs its own lock.
	stream := &lockedWriter{w: progress}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "nerdctl", "pull", image)
	cmd.Stdout = stream
	cmd.Stderr = io.MultiWriter(stream, &stderr)
	if err := cmd.Run(); err != nil {
		return nerdctlError("pull "+image, err, stderr.String())
	}
	return nil
}

// Create makes the container and returns the id nerdctl prints: the first
// line of stdout, trimmed. The published port is chosen in Go (see
// allocateLoopbackPort) unless the spec pins one. A port/allocation-shaped
// failure gets exactly one retry with a fresh port; a second failure carries
// that run's stderr.
func (b *nerdctlBackend) Create(ctx context.Context, spec Spec) (string, error) {
	port, err := createPort(spec)
	if err != nil {
		return "", err
	}
	result, err := invokeNerdctl(ctx, "create "+spec.Name, createArgs(spec, port)...)
	if err == nil {
		return firstLine(result.stdout), nil
	}
	if !allocationShaped(result.stderr) {
		return "", err
	}

	// The first port was free when blip listened on it and taken by the
	// time nerdctl bound it: pick another, avoiding the one just used. A
	// pinned HostPort has no fresh port to offer, so the retry repeats it.
	retryPort, retryErr := createPort(spec, port)
	if retryErr != nil {
		return "", retryErr
	}
	retry, invokeErr := invokeNerdctl(ctx, "create "+spec.Name, createArgs(spec, retryPort)...)
	if invokeErr != nil {
		return "", invokeErr
	}
	return firstLine(retry.stdout), nil
}

// ResolveDigest asks the local store for the repository target digest a ref
// names, using nerdctl's native image inspect. It never reads pull's progress
// text and never the image config `.Id`: the measured 2.4.2 answer to
// `--mode=native --format '{{.Image.Target.Digest}}'` is the repository digest,
// the identity a later container inspect reports and a digest create uses.
//
// Rootless 2.4.2 prints one such line per matching local record, so after a
// `repo@digest` alias exists the same canonical digest can appear on two
// lines; hence the answer is reduced to one digest only when every nonblank
// row agrees exactly after trimming. Distinct values are ambiguous — the ref
// names no single target — and fail closed here. An empty answer is returned
// as the empty digest, leaving the canonical-shape validation to the caller.
func (b *nerdctlBackend) ResolveDigest(ctx context.Context, ref string) (string, error) {
	result, err := invokeNerdctl(ctx, "image inspect "+ref, "image", "inspect", "--mode=native", "--format", "{{.Image.Target.Digest}}", ref)
	if err != nil {
		return "", err
	}
	digest := ""
	var distinct []string
	for _, line := range strings.Split(result.stdout, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if digest == "" {
			digest = trimmed
			distinct = append(distinct, trimmed)
			continue
		}
		if trimmed != digest && !slices.Contains(distinct, trimmed) {
			distinct = append(distinct, trimmed)
		}
	}
	if len(distinct) > 1 {
		return "", fmt.Errorf("runtime: nerdctl image inspect %s: the native target lookup answered %d different repository digests (%s); the ref names no single local target", ref, len(distinct), strings.Join(distinct, ", "))
	}
	return digest, nil
}

// nerdctlImageRow is one row of `nerdctl images --no-trunc --format '{{json
// .}}'`: the measured 2.4.2 shape names the exact local reference in Name —
// including `repo@sha256:…` for a digest alias — and its repository target in
// Digest.
type nerdctlImageRow struct {
	Name   string `json:"Name"`
	Digest string `json:"Digest"`
}

// VerifyAlias checks the exact local alias a digest create names. nerdctl's
// native `image inspect repo@sha256:…` cannot answer this: the runner measured
// it reporting the dated tag's target while the alias watched by the tag named
// another. The `images --no-trunc --format '{{json .}}'` rows are keyed by the
// exact full name, so the alias is present only when a row's Name equals it
// exactly, unambiguous (one such row), well-formed, and names the expected
// digest. Absent, ambiguous, malformed and mismatched rows are all errors.
func (b *nerdctlBackend) VerifyAlias(ctx context.Context, alias, digest string) error {
	result, err := invokeNerdctl(ctx, "images "+alias, "images", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return err
	}
	var found []string
	for i, line := range strings.Split(result.stdout, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		var row nerdctlImageRow
		if err := json.Unmarshal([]byte(trimmed), &row); err != nil {
			return fmt.Errorf("runtime: nerdctl images: row %d is not a JSON image row: %w", i+1, err)
		}
		if row.Name != alias {
			continue
		}
		if row.Digest == "" {
			return fmt.Errorf("runtime: nerdctl images: the row naming %s carries no digest", alias)
		}
		found = append(found, row.Digest)
	}
	switch len(found) {
	case 0:
		return fmt.Errorf("runtime: nerdctl images: no row names %s", alias)
	case 1:
		if found[0] != digest {
			return fmt.Errorf("runtime: nerdctl images: the row naming %s resolves to %s, not %s", alias, found[0], digest)
		}
		return nil
	default:
		return fmt.Errorf("runtime: nerdctl images: %d rows name %s", len(found), alias)
	}
}

// Tag registers target as a local alias of source. A digest create with
// --pull never needs exactly this alias: inspecting repo@sha256:… succeeds
// without it, but the create answers `image not available`.
func (b *nerdctlBackend) Tag(ctx context.Context, source, target string) error {
	_, err := invokeNerdctl(ctx, "tag "+source+" "+target, "tag", source, target)
	return err
}

// Start starts the container. A missing container wraps NotFound, as docker's
// 404 does.
func (b *nerdctlBackend) Start(ctx context.Context, id string) error {
	result, err := invokeNerdctl(ctx, "start "+id, "start", id)
	return notFoundError("start "+id, result, err)
}

// Stop stops the container, waiting up to seconds for it to exit. A missing
// container wraps NotFound.
func (b *nerdctlBackend) Stop(ctx context.Context, id string, seconds int) error {
	result, err := invokeNerdctl(ctx, "stop "+id, "stop", "-t", strconv.Itoa(seconds), id)
	return notFoundError("stop "+id, result, err)
}

// Remove deletes the container. A missing container wraps NotFound, so the
// caller's already-gone-tolerance is errors.Is(NotFound) rather than string
// matching; the caller decides whether that is success for `down`.
func (b *nerdctlBackend) Remove(ctx context.Context, id string) error {
	result, err := invokeNerdctl(ctx, "rm "+id, "rm", id)
	return notFoundError("rm "+id, result, err)
}

// nerdctlResult is one invocation's captured answer. exitCode is -1 when the
// command never produced an exit status (it could not be started, or the
// context ended it).
type nerdctlResult struct {
	stdout   string
	stderr   string
	exitCode int
}

// invokeNerdctl runs `nerdctl <args>` for op with both streams captured. The
// result is filled even when the error is non-nil, so a caller can classify
// the failure from its exit code and stderr. A failure's error carries the
// trimmed stderr, nerdctl's only statement of the reason.
func invokeNerdctl(ctx context.Context, op string, args ...string) (nerdctlResult, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "nerdctl", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	result := nerdctlResult{stdout: stdout.String(), stderr: stderr.String()}
	if runErr == nil {
		return result, nil
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		result.exitCode = exitErr.ExitCode()
	} else {
		result.exitCode = -1
	}
	return result, nerdctlError(op, runErr, result.stderr)
}

// notFoundShaped reports whether a failed invocation's stderr is nerdctl
// saying the object does not exist. Measured on nerdctl 2.4.2: inspect exits 1
// with `level=fatal msg="1 errors: [no such object <id>]"`, while start, stop
// and rm exit 1 with `level=fatal msg="1 errors:\nno such container: <id>"` —
// the docker-CLI phrase. Both are matched case-insensitively; a non-1 exit
// (a command that never ran, or was killed) is never a missing object.
func notFoundShaped(result nerdctlResult) bool {
	if result.exitCode != 1 {
		return false
	}
	lower := strings.ToLower(result.stderr)
	return strings.Contains(lower, "no such object") || strings.Contains(lower, "no such container")
}

// notFoundError maps nerdctl's missing-object answer to the NotFound sentinel
// in the same `runtime: nerdctl <op>: %w: <stderr>` idiom for every operation,
// so callers use errors.Is rather than parsing nerdctl's wording. Any other
// failure, and any success, is returned unchanged.
func notFoundError(op string, result nerdctlResult, err error) error {
	if err == nil || !notFoundShaped(result) {
		return err
	}
	return fmt.Errorf("runtime: nerdctl %s: %w: %s", op, NotFound, strings.TrimSpace(result.stderr))
}

// nerdctlError renders a failed invocation, carrying the stderr text
// verbatim (trimmed to drop nerdctl's trailing newline).
func nerdctlError(op string, err error, stderr string) error {
	if detail := strings.TrimSpace(stderr); detail != "" {
		return fmt.Errorf("runtime: nerdctl %s: %w: %s", op, err, detail)
	}
	return fmt.Errorf("runtime: nerdctl %s: %w", op, err)
}

// createArgs renders the docker-CLI argv for one create: the pinned order of
// --name, -p, one -e per env pair, one -l per label, the read-only bind, then
// --pull never for a resolved immutable image, then the image. There is
// deliberately no --rm and no restart flag: blip's containers are single-run,
// so `down` removes them and a dead one is recreated rather than restarted.
// Maps are rendered key-sorted so one spec always produces one argv.
func createArgs(spec Spec, port int) []string {
	containerPort := strings.TrimSuffix(searxngPort, "/tcp")
	args := []string{
		"create",
		"--name", spec.Name,
		"-p", "127.0.0.1:" + strconv.Itoa(port) + ":" + containerPort,
	}
	for _, key := range sortedKeys(spec.Env) {
		args = append(args, "-e", key+"="+spec.Env[key])
	}
	for _, key := range sortedKeys(spec.Labels) {
		args = append(args, "-l", key+"="+spec.Labels[key])
	}
	if spec.BindSource != "" && spec.BindTarget != "" {
		args = append(args, "-v", spec.BindSource+":"+spec.BindTarget+":ro")
	}
	// A resolved image is immutable and its selected ref label differs from
	// it: the flow already pulled and registered the exact local alias, so
	// create must not re-resolve the mutable tag. An explicitly selected
	// immutable ref keeps its old argv; the label equals the image then.
	if strings.Contains(spec.Image, "@sha256:") && spec.Labels[labelImage] != spec.Image {
		args = append(args, "--pull", "never")
	}
	return append(args, spec.Image)
}

// createPort is the host port a create publishes: the spec's pinned HostPort
// when nonzero, otherwise a freshly allocated loopback port. avoid, when
// nonzero, is the port the previous attempt used.
func createPort(spec Spec, avoid ...int) (int, error) {
	if spec.HostPort != 0 {
		return spec.HostPort, nil
	}
	avoidPort := 0
	if len(avoid) > 0 {
		avoidPort = avoid[0]
	}
	return allocateLoopbackPort(avoidPort)
}

// allocateLoopbackPort picks a free loopback port by listening on
// 127.0.0.1:0 and closing the listener, so nerdctl can bind it next. avoid,
// when nonzero, is a port already used this call and whose reuse would make
// the retry pointless; the kernel can hand the same ephemeral port back
// immediately, so a repeat is skipped rather than trusted.
func allocateLoopbackPort(avoid int) (int, error) {
	for attempt := 0; attempt < 8; attempt++ {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return 0, fmt.Errorf("runtime: nerdctl: allocate loopback port: %w", err)
		}
		addr, ok := listener.Addr().(*net.TCPAddr)
		if !ok {
			listener.Close()
			return 0, fmt.Errorf("runtime: nerdctl: allocate loopback port: unexpected address type %T", listener.Addr())
		}
		port := addr.Port
		listener.Close()
		if port != avoid {
			return port, nil
		}
	}
	return 0, fmt.Errorf("runtime: nerdctl: allocate loopback port: the kernel kept returning %d", avoid)
}

// allocationShaped reports whether a failed create's stderr names a port
// bind/allocation problem — the failures a different port can fix — rather
// than, say, a missing image or a name clash.
func allocationShaped(stderr string) bool {
	lower := strings.ToLower(stderr)
	for _, marker := range []string{
		"address already in use",
		"port is already allocated",
		"port allocation",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// firstLine is the first line of nerdctl's stdout, trimmed: create's id.
func firstLine(stdout string) string {
	line, _, _ := strings.Cut(stdout, "\n")
	return strings.TrimSpace(line)
}

// sortedKeys returns a map's keys in ascending order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// lockedWriter serialises writes from exec's stdout and stderr copiers onto
// one writer.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

// Write forwards p to the wrapped writer under the lock.
func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}
