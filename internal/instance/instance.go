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
	exitFailure = 4
	exitState   = 5
)

// The closed error-code registry DECISIONS 2026-11-26 pins for the instance
// commands.
const (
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

	defaultImage     = "docker.io/searxng/searxng:latest"
	defaultRepo      = "docker.io/searxng/searxng"
	containerPrefix  = "blip-searxng-"
	settingsFileName = "settings.yml"
	settingsTarget   = "/etc/searxng/settings.yml"
	secretVariable   = "SEARXNG_SECRET"
	lockFileName     = "instance.lock"
)

// stopTimeout is §9's stop timeout, everywhere.
const stopTimeout = 5

// lockRetryInterval is how often a parked command retries the instance flock.
// The wait itself has no deadline: it ends when the lock frees or the caller's
// context does.
const lockRetryInterval = 100 * time.Millisecond

// cleanupDeadline bounds the detached post-failure cleanup: §9's 5 s stop
// budget plus a remove margin, so a wedged engine call cannot park a failed
// `up` forever. It is a variable so the frozen deadline case can shorten it.
var cleanupDeadline = 15 * time.Second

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

// UpOptions is `blip instance up`'s input. Backend nil means Detect finds the
// managed runtime (nerdctl in PATH); Image empty means the default image,
// `docker.io/searxng/searxng:latest`, which is refreshed on every eligible run.
type UpOptions struct {
	Image   string
	Backend runtime.Backend
}

// Up starts — or verifies — the local instance and returns the process exit
// code. On success it prints only the URL line to stdout; pull progress and
// one plain-text notice per mutation go to stderr.
func Up(ctx context.Context, opts UpOptions, stdout, stderr io.Writer) int {
	image := opts.Image
	if image == "" {
		image = defaultImage
	}

	lock, err := acquireLock(ctx)
	if err != nil {
		return failAs(stderr, exitFailure, codeRuntimeError, err.Error())
	}
	defer func() { _ = lock.Unlock() }()

	backend := opts.Backend
	if backend == nil {
		backend, err = runtime.Detect()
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
		refresh:      image == defaultImage,
		owner:        owner,
		statePath:    statePath,
		settingsPath: filepath.Join(filepath.Dir(statePath), settingsFileName),
		stdout:       stdout,
		stderr:       stderr,
	}
	if fail := f.run(); fail != nil {
		if f.recordedGone {
			f.deleteState()
		}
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
	// refresh marks the default `:latest` run that pulls once after the guards
	// and creates from the local target digest the pull resolved.
	refresh bool
	// digest is the local target digest the refresh resolved; empty before the
	// pull, or for a non-refresh run.
	digest string
	// pinned reports that the exact `tag <latest> <repo>@<digest>` alias has
	// been registered and verified, so a later create needs no second tag.
	pinned bool
	// leftover names the container a failed cleanup could not remove; it is
	// rendered after the error object, once the failure is decided.
	leftover string
	// recordedGone reports that the flow confirmed the recorded container is
	// gone (it removed it, or found it already gone with no labelled
	// leftovers and committed to the cold start). A failure after that point
	// deletes the state record: no record outlives its container.
	recordedGone bool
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
	// The recorded backend is compared with the runtime in effect before the
	// container is resolved: a record written by another runtime describes a
	// container this one cannot verify or safely recreate.
	if got := f.backend.Name(); inst.Backend != got {
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("state records backend %q but the runtime in effect is %q; run 'blip instance down' to clear it", inst.Backend, got)}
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
		// carries the label, so a cold start is safe. From here on a failure
		// must not leave the record naming the gone container behind.
		f.recordedGone = true
		return f.coldStart()
	}

	if container.Labels[ownerLabel] != f.owner {
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("container %s (recorded in %s) does not carry %s=%s", container.ID, f.statePath, ownerLabel, f.owner)}
	}
	port := container.HostPort
	// The endpoint is compared only while the container runs: a real daemon
	// reports no published port for a stopped container, and a stopped one is
	// recreated below regardless of the url its state record names. A running
	// record must name the exact managed endpoint — scheme, loopback host and
	// published port, no other component — because that is the one address
	// readiness verifies and success returns; the comparison comes before any
	// probe, pull or mutation, so a disagreement changes nothing.
	if container.Running && (inst.URL != managedURL(port) || !validPort(port)) {
		if validPort(port) {
			return &failure{exitState, codeStateMismatch, fmt.Sprintf("state url %q does not agree with the managed endpoint %q of container %s; run 'blip instance down' to clear it", inst.URL, managedURL(port), container.ID)}
		}
		return &failure{exitState, codeStateMismatch, fmt.Sprintf("state url %q does not agree with a managed endpoint: container %s publishes no valid port %d; run 'blip instance down' to clear it", inst.URL, container.ID, port)}
	}
	for _, id := range labelled {
		if !sameContainer(id, inst.ContainerID) {
			return &failure{exitState, codeStateMismatch, fmt.Sprintf("container %s carries %s=%s but is not the recorded %s; run 'blip instance down'", id, ownerLabel, f.owner, inst.ContainerID)}
		}
	}

	// The M16 refresh follows every ownership, state and running-URL guard:
	// one pull and one local target resolution happen before any healthy
	// readiness check or reuse. A failure here changes nothing.
	if err := f.refreshImage(); err != nil {
		return err
	}

	// The labels are compared before the healthy short-circuit: a new binary
	// recreates, there is no --recreate flag.
	if got := container.Labels[settingsLabel]; got != settingsDigest() {
		return f.recreate(container, fmt.Sprintf("the settings digest %q is not the embedded %q", got, settingsDigest()))
	}
	if got := container.Labels[imageLabel]; got != f.image {
		return f.recreate(container, fmt.Sprintf("the image %q is not the image in effect %q", got, f.image))
	}
	// The selected label and the image the container actually runs are
	// separate facts: a tag can move while the label still names it. Only a
	// refresh has a pulled target to compare; an explicit ref keeps its
	// pre-M16 label-and-settings contract. The actual identity is the one the
	// Inspect above already reported, never a second inspect.
	if f.refresh && container.ImageDigest != f.digest {
		return f.recreate(container, fmt.Sprintf("the running image digest %q is not the pulled %q", container.ImageDigest, f.digest))
	}
	if !container.Running {
		return f.recreate(container, "the container is not running")
	}
	if !waitReady(f.ctx, managedURL(port)) {
		// A default refresh that is cut short by the caller's cancellation is
		// not a failed readiness: the caller already has the one pull this
		// run performs, so it gets the previous canceled-refresh shape —
		// exit 4 pull_failed — and the recorded container is left untouched.
		// An explicit ref has no refresh to preserve and keeps its recreate
		// path, whose own pull carries the caller's cancellation.
		if f.refresh {
			if err := f.ctx.Err(); err != nil {
				return &failure{exitFailure, codePullFailed, fmt.Sprintf("refresh %s was interrupted: %v", f.image, err)}
			}
		}
		return f.recreate(container, "the container never answered /healthz")
	}
	fmt.Fprintln(f.stdout, inst.URL)
	return nil
}

// sameContainer reports whether two ids name the same container: they are
// equal, or either is a prefix of the other. The wire fact behind it is the
// 2026-11-26 closing smoke: `nerdctl ps -a --filter label=… -q` lists
// 12-character short ids while the state record carries the full 64-character
// one, and nerdctl's CLI accepts either form for the same container. An empty
// id is a prefix of everything, so it matches only itself: a genuinely
// different container — short or long — still mismatches.
func sameContainer(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

// recreate is §9's mutation path. The pull comes first, whatever the reason:
// it is the one step that can fail outside the machine, so it may never follow
// the stop and remove that destroy a healthy container. A failed pull leaves
// the container and its state record exactly as they were. Every local step
// runs on the caller's context: a caller that cancels during the destructive
// half leaves the old container un-replaced rather than half-replaced.
func (f *flow) recreate(container runtime.Container, reason string) *failure {
	fmt.Fprintf(f.stderr, "blip: recreating container %s: %s\n", container.ID, reason)
	if fail := f.pull(); fail != nil {
		return fail
	}
	// A resolved digest needs its exact local alias before anything is
	// destroyed: the alias is the form the digest create will use.
	if fail := f.pin(); fail != nil {
		return fail
	}
	if fail := f.stopAndRemove(container.ID); fail != nil {
		return fail
	}
	// The recorded container is gone from here on: a failure below must not
	// leave a state record naming it.
	f.recordedGone = true
	return f.coldStartAfterPull()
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
	if fail := f.writeSettingsOrFail(); fail != nil {
		return fail
	}
	if fail := f.pull(); fail != nil {
		return fail
	}
	return f.createStartWait()
}

// coldStartAfterPull is the rest of the cold start when the image has already
// been pulled in this run: the recreate path pulls before it destroys
// anything, so the image is verified and must not be pulled twice.
func (f *flow) coldStartAfterPull() *failure {
	if fail := f.writeSettingsOrFail(); fail != nil {
		return fail
	}
	return f.createStartWait()
}

// writeSettingsOrFail writes the embedded settings, mapping a write error to
// §9's settings_write exit 5.
func (f *flow) writeSettingsOrFail() *failure {
	if err := f.writeSettings(); err != nil {
		return &failure{exitState, codeSettingsWrite, fmt.Sprintf("write %s: %v", f.settingsPath, err)}
	}
	return nil
}

// pull refreshes the default image or verifies an explicit ref is present,
// forwarding progress to stderr. A refresh pulls once per run and resolves the
// local target digest; a second call in the same run is a no-op. A failure is
// exit 4 pull_failed and happens before any mutation.
func (f *flow) pull() *failure {
	if f.refresh {
		return f.refreshImage()
	}
	if err := f.backend.Pull(f.ctx, f.image, f.stderr); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("pull %s: %v", f.image, err)}
	}
	return nil
}

// refreshImage performs the default run's one pull and validates the canonical
// local target digest it resolves. An already-resolved run does nothing, so a
// recreate's pull-first step never fetches a second time.
func (f *flow) refreshImage() *failure {
	if !f.refresh || f.digest != "" {
		return nil
	}
	if err := f.backend.Pull(f.ctx, f.image, f.stderr); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("pull %s: %v", f.image, err)}
	}
	images, ok := f.backend.(runtime.ImageBackend)
	if !ok {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("resolve the local target of %s: the runtime cannot report image digests", f.image)}
	}
	digest, err := images.ResolveDigest(f.ctx, f.image)
	if err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("resolve the local target of %s: %v", f.image, err)}
	}
	if !validImageDigest(digest) {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("resolve the local target of %s: %q is not a canonical sha256 digest", f.image, digest)}
	}
	f.digest = digest
	return nil
}

// pin registers the exact local alias a digest create needs — `tag <selected
// latest> <repo>@<digest>` — and validates that alias by its exact full name in
// the `images --no-trunc --format '{{json .}}'` rows. Native `image inspect`
// of the alias is not the check: it can report the tag's own target instead of
// the alias's. It runs only on a refresh that is about to create or recreate,
// and only once per run.
func (f *flow) pin() *failure {
	if !f.refresh || f.pinned {
		return nil
	}
	target := f.createImage()
	images, ok := f.backend.(runtime.ImageBackend)
	if !ok {
		return &failure{exitFailure, codeRuntimeError, "the runtime cannot register a local image alias"}
	}
	if err := images.Tag(f.ctx, f.image, target); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("register image alias %s: %v", target, err)}
	}
	if err := images.VerifyAlias(f.ctx, target, f.digest); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("verify image alias %s: %v", target, err)}
	}
	f.pinned = true
	return nil
}

// createImage is the image a create names: the resolved repository digest for
// a refresh, the selected ref for every explicit --image.
func (f *flow) createImage() string {
	if f.refresh && f.digest != "" {
		return defaultRepo + "@" + f.digest
	}
	return f.image
}

// createStartWait is the cold start's mutation half: a fresh secret, create,
// start, the read-back inspect, readiness, the state record and the URL line.
func (f *flow) createStartWait() *failure {
	secret, err := newSecret()
	if err != nil {
		return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("generate %s: %v", secretVariable, err)}
	}

	spec := runtime.Spec{
		Name:     containerPrefix + f.owner,
		Image:    f.createImage(),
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
	if fail := f.pin(); fail != nil {
		return fail
	}
	fmt.Fprintf(f.stderr, "blip: creating container %s\n", spec.Name)
	id, err := f.backend.Create(f.ctx, spec)
	if err != nil {
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("create container %s: %v", spec.Name, err)}
	}
	// A default refresh creates from an immutable alias it verified, so the
	// container the create actually made must run that same target. The check
	// happens before Start: a wrong container is never started. An explicit
	// ref keeps its pre-M16 post-start contract.
	if f.refresh {
		created, err := f.backend.Inspect(f.ctx, id)
		if err != nil {
			f.cleanup(id)
			return &failure{exitFailure, codeStartFailed, fmt.Sprintf("inspect created container %s: %v", id, err)}
		}
		if created.ImageDigest != f.digest {
			f.cleanup(id)
			return &failure{exitFailure, codeStartFailed, fmt.Sprintf("created container %s runs image digest %q, not the pulled %q", id, created.ImageDigest, f.digest)}
		}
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
	if !validPort(container.HostPort) {
		f.cleanup(id)
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("container %s published no loopback port", id)}
	}
	baseURL := managedURL(container.HostPort)
	if !waitReady(f.ctx, baseURL) {
		// A failed up leaves no container.
		f.cleanup(id)
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("container %s never answered %s/healthz", id, baseURL)}
	}

	inst := state.Instance{
		URL:         baseURL,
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
// with the caller's cancellation detached and its own deadline. The cleanup
// runs after the flow has already given up — typically because the caller's
// context ended — so a ctx-honouring backend would otherwise fail every
// operation and leave the container behind. The deadline keeps a wedged engine
// call from parking the failed up forever. The returned cancel must be called
// by the caller once the cleanup is done.
func (f *flow) cleanupCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(f.ctx), cleanupDeadline)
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
	ctx, cancel := f.cleanupCtx()
	defer cancel()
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
		// The bytes are right but the bind source must be readable by the
		// container's own user, so the mode is corrected on the file that is
		// there: no rewrite, no replacement, no mtime change.
		return f.enforceSettingsMode()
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

// enforceSettingsMode brings an already-correct settings file to §10's 0644
// without touching its contents: the mode is skipped when it is already right,
// and a chmod keeps the inode, the bytes and the mtime.
func (f *flow) enforceSettingsMode() error {
	info, err := os.Stat(f.settingsPath)
	if err != nil {
		return err
	}
	// Perm() drops the setuid, setgid and sticky bits, so an equal-bytes file
	// at 01644, 02644 or 04644 would otherwise skip the chmod and reach the
	// container as something other than §10's exact 0644. The whole mode is
	// compared, special bits included.
	if info.Mode()&(os.ModePerm|os.ModeSetuid|os.ModeSetgid|os.ModeSticky) == 0o644 {
		return nil
	}
	return os.Chmod(f.settingsPath, 0o644)
}

// waitReady polls the managed endpoint's /healthz through the egress client
// (dial 1 s, 2 s per attempt, 200 ms interval, 30 s ceiling, 2xx = ready)
// until it answers, the ceiling passes or the caller's context ends. Only a
// direct 2xx is ready: this client refuses to follow redirects, so a 3xx is a
// failed attempt the poll retries like any other non-2xx answer.
func waitReady(ctx context.Context, baseURL string) bool {
	client := egress.NewWithTimeout(healthzDialTimeout, healthzAttemptTimeout, "127.0.0.1")
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	rawURL := baseURL + "/healthz"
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

// managedURL is the one endpoint blip manages an instance at: the exact
// loopback base URL for a published port, with no path, query or fragment.
func managedURL(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

// validPort reports whether port is one a container can publish.
func validPort(port int) bool { return port >= 1 && port <= 65535 }

// validImageDigest reports whether digest is the canonical local identity the
// refresh accepts: the `sha256:` prefix and exactly 64 lowercase hex digits.
func validImageDigest(digest string) bool {
	const prefix = "sha256:"
	if !strings.HasPrefix(digest, prefix) || len(digest) != len(prefix)+64 {
		return false
	}
	for _, c := range digest[len(prefix):] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// acquireLock takes the instance lock: $XDG_RUNTIME_DIR/blip/ then
// $TMPDIR/blip-<uid>/ then /tmp/blip-<uid>/, holding it until the returned
// lock is unlocked. There is no timeout — flock releases on process death, so
// no stale-lock case exists — but the wait honours the caller's context: a
// parked command retries every lockRetryInterval and returns as soon as that
// context ends, so SIGINT/SIGTERM interrupts it.
func acquireLock(ctx context.Context) (*flock.Flock, error) {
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
		ok, err := lock.TryLockContext(ctx, lockRetryInterval)
		if err != nil {
			// A dead caller context ends the whole acquisition: there is no
			// point in trying the next directory.
			if ctx.Err() != nil {
				return nil, fmt.Errorf("instance: waiting for %s at %s was interrupted: %v; nothing was changed", lockFileName, lock.Path(), ctx.Err())
			}
			continue
		}
		if ok {
			return lock, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("instance: waiting for %s was interrupted: %v; nothing was changed", lockFileName, err)
	}
	return nil, fmt.Errorf("instance: cannot acquire %s under any of %s", lockFileName, strings.Join(dirs, ", "))
}

// deleteState removes a state record whose container the flow confirmed gone.
// It is best-effort: the flow is already returning a failure, and that failure
// — not a record cleanup — is the message the caller needs.
func (f *flow) deleteState() {
	_ = os.Remove(f.statePath)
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
