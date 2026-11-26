// Package instance implements `blip instance up` (DESIGN §9–§10): the
// blocking instance lock, the embedded settings file, the state/container
// decision table and the cold-start sequence. Down lands in the next task.
package instance

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofrs/flock"

	"github.com/encador/blip/internal/egress"
	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
)

// settingsBytes is the §10 settings file, embedded verbatim: blip writes it
// and never parses it.
//
//go:embed settings.yml
var settingsBytes []byte

// The exit codes §5 gives `instance up`: 0, 2 (usage), 4 (failure), 5
// (state).
const (
	exitOK      = 0
	exitUsage   = 2
	exitFailure = 4
	exitState   = 5
)

// The closed error-code registry DECISIONS 2026-11-26 pins for the instance
// commands.
const (
	codeInvalidFlag   = "invalid_flag"
	codeNoRuntime     = "no_runtime"
	codePullFailed    = "pull_failed"
	codeStartFailed   = "start_failed"
	codeRuntimeError  = "runtime_error"
	codeAdoptRefused  = "adopt_refused"
	codeStateMismatch = "state_mismatch"
	codeSettingsWrite = "settings_write"
)

// The label, name and file shapes DESIGN §3.1 and §10 pin.
const (
	ownerLabel    = "com.blip.searxng"
	imageLabel    = "com.blip.image"
	settingsLabel = "com.blip.settings-sha256"

	defaultImage     = "docker.io/searxng/searxng:2026.11.23-a7163d091"
	containerPrefix  = "blip-searxng-"
	settingsFileName = "settings.yml"
	settingsTarget   = "/etc/searxng/settings.yml"
	secretVariable   = "SEARXNG_SECRET"
	lockFileName     = "instance.lock"
)

// stopTimeout is §9's stop timeout, everywhere.
const stopTimeout = 5

// The readiness poll of §9: dial 1 s per attempt, 200 ms interval, 30 s
// ceiling, the caller's context always honoured. The attempt total bounds one
// request, not the poll: the 30 s ceiling is the loop's deadline, so a
// hanging healthz ends its attempt early instead of adding its own water on
// top of the ceiling.
const (
	healthzDialTimeout    = 1 * time.Second
	healthzAttemptTimeout = 2 * time.Second
	healthzPollInterval   = 200 * time.Millisecond
	healthzCeiling        = 30 * time.Second
)

// UpOptions is `blip instance up`'s input. Backend nil means Detect picks one
// in §9's order; Runtime filters that detection (empty means auto). Image
// empty means the pinned default.
type UpOptions struct {
	Runtime string
	Image   string
	Backend runtime.Backend
}

// Up starts — or verifies — the local instance and returns the process exit
// code. On success it prints only the URL line to stdout; pull progress and
// one plain-text notice per mutation go to stderr.
func Up(ctx context.Context, opts UpOptions, stdout, stderr io.Writer) int {
	if !validRuntime(opts.Runtime) {
		return failAs(stderr, exitUsage, codeInvalidFlag, fmt.Sprintf("unknown runtime %q (want auto, docker, podman or nerdctl)", opts.Runtime))
	}
	image := opts.Image
	if image == "" {
		image = defaultImage
	}

	lock, err := acquireLock()
	if err != nil {
		return failAs(stderr, exitFailure, codeRuntimeError, err.Error())
	}
	defer func() { _ = lock.Unlock() }()

	backend := opts.Backend
	if backend == nil {
		backend, err = runtime.Detect(ctx, opts.Runtime)
		if err != nil {
			return failAs(stderr, exitFailure, codeNoRuntime, err.Error())
		}
	}

	statePath, err := state.DefaultPath()
	if err != nil {
		return failAs(stderr, exitFailure, codeRuntimeError, err.Error())
	}
	owner := strconv.Itoa(os.Getuid())
	f := &flow{
		ctx:          ctx,
		backend:      backend,
		image:        image,
		owner:        owner,
		statePath:    statePath,
		settingsPath: filepath.Join(filepath.Dir(statePath), settingsFileName),
		stdout:       stdout,
		stderr:       stderr,
	}
	if fail := f.run(); fail != nil {
		code := fail.render(stderr)
		if f.leftover != "" {
			// The cleanup runs before the failure is rendered, so its own
			// naming line follows the error object rather than preceding it.
			fmt.Fprintf(stderr, "blip: container %s may have been left behind: the cleanup failed; run 'blip instance down' to remove it\n", f.leftover)
		}
		return code
	}
	return exitOK
}

// flow carries one Up run's inputs through the decision table and the
// cold-start sequence.
type flow struct {
	ctx          context.Context
	backend      runtime.Backend
	image        string
	owner        string
	statePath    string
	settingsPath string
	stdout       io.Writer
	stderr       io.Writer
	// leftover names the container a failed cleanup could not remove; it is
	// rendered after the error object, once the failure is decided.
	leftover string
}

// failure is one rendered error: the exit code, the registry code and the
// message of the §3 stderr object.
type failure struct {
	exit    int
	code    string
	message string
}

// render writes f as the single-line JSON error object and returns its exit
// code.
func (f *failure) render(stderr io.Writer) int {
	return failAs(stderr, f.exit, f.code, f.message)
}

// run is §9 step 2: read the state record, list the labelled containers and
// hand both to the decision table.
func (f *flow) run() *failure {
	labelled, err := f.backend.ListByLabel(f.ctx, ownerLabel, f.owner)
	if err != nil {
		return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("list containers labelled %s=%s: %v", ownerLabel, f.owner, err)}
	}
	inst, loadErr := state.Load(f.statePath)
	if loadErr != nil {
		if errors.Is(loadErr, fs.ErrNotExist) {
			if len(labelled) > 0 {
				return &failure{exitState, codeAdoptRefused, fmt.Sprintf("container %s carries %s=%s but there is no state record; run 'blip instance down', then 'blip instance up'", strings.Join(labelled, ", "), ownerLabel, f.owner)}
			}
			return f.coldStart()
		}
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("%v (run 'blip instance down' to clear it)", loadErr)}
	}
	return f.decide(inst, labelled)
}

// decide is the state-present half of the decision table, in §9's order.
func (f *flow) decide(inst state.Instance, labelled []string) *failure {
	if inst.ContainerID == "" || inst.Backend == "" {
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("%s is incomplete: it records no container_id or backend", f.statePath)}
	}

	container, err := f.backend.Inspect(f.ctx, inst.ContainerID)
	if err != nil && !errors.Is(err, runtime.NotFound) {
		return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("inspect container %s: %v", inst.ContainerID, err)}
	}
	if errors.Is(err, runtime.NotFound) {
		if len(labelled) > 0 {
			return &failure{exitState, codeStateMismatch, fmt.Sprintf("state records container %s, which is gone, but %s still carry %s=%s; run 'blip instance down'", inst.ContainerID, strings.Join(labelled, ", "), ownerLabel, f.owner)}
		}
		// Stale state: the recorded container is gone and nothing else
		// carries the label, so a cold start is safe.
		return f.coldStart()
	}

	if container.Labels[ownerLabel] != f.owner {
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("container %s (recorded in %s) does not carry %s=%s", container.ID, f.statePath, ownerLabel, f.owner)}
	}
	port, ok := portOfURL(inst.URL)
	// The port is compared only while the container runs: a real daemon
	// reports no published port for a stopped container, and a stopped one is
	// recreated below regardless of the port its state url names.
	if container.Running && (!ok || port != container.HostPort) {
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("state url %q does not match the published port %d of container %s", inst.URL, container.HostPort, container.ID)}
	}
	for _, id := range labelled {
		if !sameContainer(id, inst.ContainerID) {
			return &failure{exitState, codeStateMismatch, fmt.Sprintf("container %s carries %s=%s but is not the recorded %s; run 'blip instance down'", id, ownerLabel, f.owner, inst.ContainerID)}
		}
	}

	// The labels are compared before the healthy short-circuit: a new binary
	// recreates, there is no --recreate flag.
	if got := container.Labels[settingsLabel]; got != settingsDigest() {
		return f.recreate(container, fmt.Sprintf("the settings digest %q is not the embedded %q", got, settingsDigest()))
	}
	if got := container.Labels[imageLabel]; got != f.image {
		return f.recreate(container, fmt.Sprintf("the image %q is not the image in effect %q", got, f.image))
	}
	if !container.Running {
		return f.recreate(container, "the container is not running")
	}
	if !waitReady(f.ctx, port) {
		return f.recreate(container, "the container never answered /healthz")
	}
	fmt.Fprintln(f.stdout, inst.URL)
	return nil
}

// sameContainer reports whether two ids name the same container: they are
// equal, or either is a prefix of the other. The wire fact behind it is the
// 2026-11-26 closing smoke: `nerdctl ps -a --filter label=… -q` lists
// 12-character short ids while the state record carries the full 64-character
// one, and the docker and nerdctl CLIs accept either form for the same
// container. An empty id is a prefix of everything, so it matches only itself:
// a genuinely different container — short or long — still mismatches.
func sameContainer(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

// recreate is §9's mutation path: stop, remove, then the cold-start sequence.
func (f *flow) recreate(container runtime.Container, reason string) *failure {
	fmt.Fprintf(f.stderr, "blip: recreating container %s: %s\n", container.ID, reason)
	if fail := f.stopAndRemove(container.ID); fail != nil {
		return fail
	}
	return f.coldStart()
}

// stopAndRemove stops with §9's 5 s timeout and removes the container. An
// already-gone container is not a failure.
func (f *flow) stopAndRemove(id string) *failure {
	if err := f.backend.Stop(f.ctx, id, stopTimeout); err != nil {
		if !errors.Is(err, runtime.NotFound) {
			return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("stop container %s: %v", id, err)}
		}
	} else {
		fmt.Fprintf(f.stderr, "blip: stopped container %s\n", id)
	}
	if err := f.backend.Remove(f.ctx, id); err != nil {
		if !errors.Is(err, runtime.NotFound) {
			return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("remove container %s: %v", id, err)}
		}
	} else {
		fmt.Fprintf(f.stderr, "blip: removed container %s\n", id)
	}
	return nil
}

// coldStart is §9 step 3: settings, pull, create, start, wait, state, URL.
func (f *flow) coldStart() *failure {
	if err := f.writeSettings(); err != nil {
		return &failure{exitState, codeSettingsWrite, fmt.Sprintf("write %s: %v", f.settingsPath, err)}
	}
	secret, err := newSecret()
	if err != nil {
		return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("generate %s: %v", secretVariable, err)}
	}
	if err := f.backend.Pull(f.ctx, f.image, f.stderr); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("pull %s: %v", f.image, err)}
	}

	spec := runtime.Spec{
		Name:     containerPrefix + f.owner,
		Image:    f.image,
		HostPort: 0, // the daemon picks, read back via inspect after start
		Env:      map[string]string{secretVariable: secret},
		Labels: map[string]string{
			ownerLabel:    f.owner,
			imageLabel:    f.image,
			settingsLabel: settingsDigest(),
		},
		BindSource: f.settingsPath,
		BindTarget: settingsTarget,
	}
	fmt.Fprintf(f.stderr, "blip: creating container %s\n", spec.Name)
	id, err := f.backend.Create(f.ctx, spec)
	if err != nil {
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("create container %s: %v", spec.Name, err)}
	}
	fmt.Fprintf(f.stderr, "blip: starting container %s\n", id)
	if err := f.backend.Start(f.ctx, id); err != nil {
		// A container a failed start may have left running is stopped before
		// it is removed, or a real daemon answers the remove with a 409 and
		// the labelled container is left behind unnamed. A stop of a
		// never-started container is harmless.
		f.cleanup(id)
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("start container %s: %v", id, err)}
	}

	container, err := f.backend.Inspect(f.ctx, id)
	if err != nil {
		// Start already succeeded, so the container runs: it must be stopped
		// before it is removed or a real daemon answers the remove with a 409.
		f.cleanup(id)
		return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("inspect container %s: %v", id, err)}
	}
	if container.HostPort <= 0 {
		f.cleanup(id)
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("container %s published no loopback port", id)}
	}
	if !waitReady(f.ctx, container.HostPort) {
		// A failed up leaves no container.
		f.cleanup(id)
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("container %s never answered http://127.0.0.1:%d/healthz", id, container.HostPort)}
	}

	inst := state.Instance{
		URL:         fmt.Sprintf("http://127.0.0.1:%d", container.HostPort),
		ContainerID: id,
		Backend:     f.backend.Name(),
		Version:     f.image,
		StartedAt:   time.Now().UTC(),
	}
	if err := state.Save(f.statePath, inst); err != nil {
		f.cleanup(id)
		return &failure{exitState, codeSettingsWrite, fmt.Sprintf("write %s: %v", f.statePath, err)}
	}
	fmt.Fprintln(f.stdout, inst.URL)
	return nil
}

// cleanupCtx is the context a post-failure cleanup runs on: the flow's own,
// with the caller's cancellation detached. The cleanup runs after the flow has
// already given up — typically because the caller's context ended — so a
// ctx-honouring backend would otherwise fail every operation and leave the
// container behind.
func (f *flow) cleanupCtx() context.Context {
	return context.WithoutCancel(f.ctx)
}

// cleanup stops and removes a container the flow already created, on a
// cancellation-proof context. It runs only where another failure is reported
// and is best-effort: a failed stop must not skip the remove, which would
// leave a labelled container the next up refuses as adopt_refused. A stop of a
// never-started container is harmless.
//
// The remove decides whether anything is left behind, so a leftover is named
// only when that remove fails for a reason other than NotFound: a remove that
// succeeded, or that found the container already gone, means none survived,
// whatever the stop did.
func (f *flow) cleanup(id string) {
	ctx := f.cleanupCtx()
	if err := f.backend.Stop(ctx, id, stopTimeout); err == nil {
		fmt.Fprintf(f.stderr, "blip: stopped container %s\n", id)
	}
	if err := f.backend.Remove(ctx, id); err != nil {
		if !errors.Is(err, runtime.NotFound) {
			f.leftover = id
		}
		return
	}
	fmt.Fprintf(f.stderr, "blip: removed container %s\n", id)
	f.leftover = ""
}

// writeSettings writes the embedded bytes to the settings path only when the
// file differs; the directory is 0700 and the file 0644. The caller has
// already stopped and removed any running container.
func (f *flow) writeSettings() error {
	disk, err := os.ReadFile(f.settingsPath)
	if err == nil && bytes.Equal(disk, settingsBytes) {
		return nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.settingsPath), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(f.settingsPath, settingsBytes, 0o644); err != nil {
		return err
	}
	// WriteFile's mode applies only at create, so a pre-existing file keeps
	// its own; §10's 0644 is enforced on the file that is there.
	return os.Chmod(f.settingsPath, 0o644)
}

// waitReady polls http://127.0.0.1:<port>/healthz through the egress client
// (dial 1 s, 2 s per attempt, 200 ms interval, 30 s ceiling, 2xx = ready)
// until it answers, the ceiling passes or the caller's context ends.
func waitReady(ctx context.Context, port int) bool {
	client := egress.NewWithTimeout(healthzDialTimeout, healthzAttemptTimeout, "127.0.0.1")
	rawURL := fmt.Sprintf("http://127.0.0.1:%d/healthz", port)
	deadline := time.Now().Add(healthzCeiling)
	for {
		if ctx.Err() != nil {
			return false
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		// Each attempt is bounded by the earlier of its own budget and what
		// is left of the ceiling, so an attempt begun at 29.9 s cannot run
		// the poll 2 s past its 30 s deadline. The caller's context is the
		// parent, so its cancellation still ends the attempt.
		attemptTimeout := healthzAttemptTimeout
		if remaining < attemptTimeout {
			attemptTimeout = remaining
		}
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		ready := false
		req, err := egress.NewRequest(attemptCtx, http.MethodGet, rawURL)
		if err == nil {
			resp, err := client.Do(req)
			if err == nil {
				resp.Body.Close()
				ready = resp.StatusCode >= 200 && resp.StatusCode < 300
			}
		}
		cancel()
		if ready {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(healthzPollInterval):
		}
	}
}

// settingsDigest is the hex sha256 of the embedded settings bytes, the value
// of the com.blip.settings-sha256 label.
func settingsDigest() string {
	sum := sha256.Sum256(settingsBytes)
	return hex.EncodeToString(sum[:])
}

// newSecret is a fresh SEARXNG_SECRET: 32 crypto/rand bytes, hex-encoded. It
// lives only in the container's environment.
func newSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// validRuntime reports whether name is one of §9's runtime values.
func validRuntime(name string) bool {
	switch name {
	case "", "auto", "docker", "podman", "nerdctl":
		return true
	default:
		return false
	}
}

// portOfURL is the loopback port a state url names.
func portOfURL(raw string) (int, bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return 0, false
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return 0, false
	}
	return port, true
}

// acquireLock takes the blocking instance lock: $XDG_RUNTIME_DIR/blip/ then
// $TMPDIR/blip-<uid>/ then /tmp/blip-<uid>/, holding it until the returned
// lock is unlocked. There is no timeout — flock releases on process death, so
// no stale-lock case exists.
func acquireLock() (*flock.Flock, error) {
	uid := strconv.Itoa(os.Getuid())
	var dirs []string
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		dirs = append(dirs, filepath.Join(dir, "blip"))
	}
	if dir := os.Getenv("TMPDIR"); dir != "" {
		dirs = append(dirs, filepath.Join(dir, "blip-"+uid))
	}
	dirs = append(dirs, filepath.Join("/tmp", "blip-"+uid))

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			continue
		}
		lock := flock.New(filepath.Join(dir, lockFileName))
		if err := lock.Lock(); err != nil {
			continue
		}
		return lock, nil
	}
	return nil, fmt.Errorf("instance: cannot acquire %s under any of %s", lockFileName, strings.Join(dirs, ", "))
}

// errorPayload is the §3 stderr object: {"error":{"code":"…","message":"…"}}.
type errorPayload struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// failAs renders the error on stderr as the single-line JSON error object and
// returns exitCode.
func failAs(stderr io.Writer, exitCode int, code, message string) int {
	payload, err := json.Marshal(errorPayload{Error: errorBody{Code: code, Message: message}})
	if err != nil {
		fmt.Fprintf(stderr, `{"error":{"code":%q,"message":"blip internal: error rendering failed"}}`+"\n", code)
		return exitCode
	}
	fmt.Fprintf(stderr, "%s\n", payload)
	return exitCode
}
