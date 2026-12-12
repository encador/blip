// Package instance implements `blip instance up` (DESIGN §9–§10): the
// fail-fast managed-directory lock, the embedded settings file, the
// state/container decision table and the cold-start sequence. Down lives in
// down.go and shares the lock, the paths and the failure shape.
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
	"github.com/encador/blip/internal/proxyconfig"
	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
)

// settingsBytes is the §10 settings file, embedded verbatim and ending with
// the outgoing mapping so a managed proxy block can extend it.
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
	codeInvalidFlag   = "invalid_flag"
)

// The label, name and file shapes DESIGN §3.1 and §10 pin.
const (
	ownerLabel    = "com.blip.searxng"
	imageLabel    = "com.blip.image"
	settingsLabel = "com.blip.settings-sha256"

	// defaultImage is the official SearXNG image `up` selects when no --image
	// is given; an explicit ref overrides it on up and follows the same
	// lifecycle. `down` then `up` is the deliberate way to refresh it.
	defaultImage     = "docker.io/searxng/searxng:latest"
	containerPrefix  = "blip-searxng-"
	settingsFileName = "settings.yml"
	settingsTarget   = "/etc/searxng/settings.yml"
	secretVariable   = "SEARXNG_SECRET"
)

// The normal lifecycle status: one plain-text line each, always on stdout.
const (
	startingFormat = "Starting managed SearXNG (image %s)\n"
	startedFormat  = "Managed SearXNG is running: url=%s backend=%s container=%s image=%s%s\n"
	alreadyFormat  = "Managed SearXNG is already running: url=%s backend=%s container=%s image=%s%s\n"
	downFormat     = "Managed SearXNG is down; image cache retained\n"
)

// stopTimeout is §9's stop timeout, everywhere.
const stopTimeout = 5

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
// managed runtime (nerdctl in PATH); Image empty means the official default,
// `docker.io/searxng/searxng:latest`.
type UpOptions struct {
	Image   string
	Backend runtime.Backend
	Proxy   proxyconfig.Source
}

// Up verifies the recorded managed instance or creates one from a clean
// state, returning the process exit code. Normal lifecycle status goes to
// stdout; stderr carries only one JSON error plus relevant warnings.
func Up(ctx context.Context, opts UpOptions, stdout, stderr io.Writer) int {
	image := opts.Image
	if image == "" {
		image = defaultImage
	}

	statePath, err := state.DefaultPath()
	if err != nil {
		return failAs(stderr, exitFailure, codeRuntimeError, err.Error())
	}
	lock, err := acquireLock(filepath.Dir(statePath))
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

	f := &flow{
		ctx:          ctx,
		backend:      backend,
		image:        image,
		proxy:        opts.Proxy,
		owner:        strconv.Itoa(os.Getuid()),
		statePath:    statePath,
		settingsPath: filepath.Join(filepath.Dir(statePath), settingsFileName),
		stdout:       stdout,
	}
	if fail := f.run(); fail != nil {
		code := fail.render(stderr)
		if f.volumeWarning != "" {
			fmt.Fprintf(stderr, "blip: %s\n", f.volumeWarning)
		}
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
	proxy        proxyconfig.Source
	owner        string
	statePath    string
	settingsPath string
	stdout       io.Writer
	// leftover names the container a failed cleanup could not remove; it is
	// rendered after the error object, once the failure is decided.
	leftover string
	// volumeWarning carries a successful container removal whose anonymous
	// volumes nerdctl could not delete; it is rendered after the error object.
	volumeWarning string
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

// invalid is a confirmed unusable state: exit 5 state_mismatch with the
// deliberate refresh instruction.
func (f *flow) invalid(format string, args ...any) *failure {
	return &failure{
		exit:    exitState,
		code:    codeStateMismatch,
		message: fmt.Sprintf(format, args...) + "; run 'blip instance down', then 'blip instance up'",
	}
}

// CheckFailure carries the classification and diagnostic of a managed
// client refusal; search and doctor render it in their own formats.
type CheckFailure struct {
	ExitCode int
	Code     string
	Message  string
}

// CheckManaged verifies recorded state without taking a lock, writing files,
// or sending HTTP. A nil record and nil failure mean no configured endpoint.
// On a failed backend check, a readable record is still returned for doctor.
func CheckManaged(ctx context.Context, backend runtime.Backend) (*state.Instance, *CheckFailure) {
	inst, fail := checkManaged(ctx, backend)
	if fail == nil {
		return inst, nil
	}
	return inst, &CheckFailure{fail.exit, fail.code, fail.message}
}

func checkManaged(ctx context.Context, backend runtime.Backend) (*state.Instance, *failure) {
	path, err := state.DefaultPath()
	if err != nil {
		// No locatable record and no override: keep the unconfigured hint.
		// Do not guess an alternate state directory.
		return nil, nil
	}
	f := flow{ctx: ctx, backend: backend, owner: strconv.Itoa(os.Getuid()), statePath: path,
		settingsPath: filepath.Join(filepath.Dir(path), settingsFileName)}
	inst, err := loadManagedRecord(path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return nil, f.invalid("%v", err)
	}
	if f.backend == nil {
		f.backend, err = runtime.Detect()
		if err != nil {
			if missing {
				return nil, nil
			}
			return &inst, &failure{exitFailure, codeNoRuntime, err.Error()}
		}
	}
	labelled, fail := f.listLabelled()
	if missing {
		if fail == nil && len(labelled) > 0 {
			return nil, f.invalid("%s", f.orphanReason(labelled))
		}
		return nil, nil
	}
	if fail != nil {
		return &inst, fail
	}
	_, fail = f.validate(inst, labelled)
	return &inst, fail
}

func (f *flow) listLabelled() ([]string, *failure) {
	labelled, err := f.backend.ListByLabel(f.ctx, ownerLabel, f.owner)
	if err != nil {
		return nil, &failure{exitFailure, codeRuntimeError, fmt.Sprintf("list containers labelled %s=%s: %v", ownerLabel, f.owner, err)}
	}
	return labelled, nil
}

func (f *flow) orphanReason(labelled []string) string {
	return fmt.Sprintf("container %s carries %s=%s but there is no state record", strings.Join(labelled, ", "), ownerLabel, f.owner)
}

// run is §9 step 2: list the labelled containers and read the state record,
// then start on a clean slate or verify the recorded instance.
func (f *flow) run() *failure {
	labelled, fail := f.listLabelled()
	if fail != nil {
		return fail
	}
	inst, loadErr := loadManagedRecord(f.statePath)
	if loadErr != nil {
		if errors.Is(loadErr, fs.ErrNotExist) {
			if len(labelled) > 0 {
				fail := f.invalid("%s", f.orphanReason(labelled))
				fail.code = codeAdoptRefused
				return fail
			}
			return f.coldStart()
		}
		return f.invalid("%v", loadErr)
	}
	canonical, fail := f.validate(inst, labelled)
	if fail != nil {
		return fail
	}
	if f.proxy != (proxyconfig.Source{}) && (f.proxy.File != inst.ProxyFile || f.proxy.URL != inst.ProxyURL) {
		return f.invalid("selected proxy source differs from the installed proxy source")
	}
	if !waitReady(f.ctx, inst.URL) {
		if err := f.ctx.Err(); err != nil {
			return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("readiness check for %s was interrupted: %v", inst.URL, err)}
		}
		return f.invalid("container %s never answered %s/healthz", canonical, inst.URL)
	}
	fmt.Fprintf(f.stdout, alreadyFormat, inst.URL, f.backend.Name(), canonical, statusRef(f.image), proxyStatus(inst))
	return nil
}

// loadManagedRecord distinguishes absent state from a present non-record
// (including a dangling link) and never opens a special file as a record.
func loadManagedRecord(path string) (state.Instance, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return state.Instance{}, err
	}
	if !info.Mode().IsRegular() {
		return state.Instance{}, fmt.Errorf("state record %s is not a regular file", path)
	}
	return state.Load(path)
}

// validate is the read-only, structural half of the decision table, in §9's
// order. Only up sets f.image, to also enforce its selected ref.
func (f *flow) validate(inst state.Instance, labelled []string) (string, *failure) {
	if inst.ContainerID == "" || inst.Backend == "" {
		return "", f.invalid("%s is incomplete: it records no container_id or backend", f.statePath)
	}
	// The recorded backend is compared with the runtime in effect before the
	// container is resolved: a record written by another runtime describes a
	// container this one cannot verify.
	if got := f.backend.Name(); inst.Backend != got {
		return "", f.invalid("state records backend %q but the runtime in effect is %q", inst.Backend, got)
	}

	container, err := f.backend.Inspect(f.ctx, inst.ContainerID)
	if err != nil {
		if errors.Is(err, runtime.NotFound) {
			if len(labelled) > 0 {
				return "", f.invalid("state records container %s, which is gone, but %s still carry %s=%s", inst.ContainerID, strings.Join(labelled, ", "), ownerLabel, f.owner)
			}
			return "", f.invalid("state records container %s, which is gone", inst.ContainerID)
		}
		return "", &failure{exitFailure, codeRuntimeError, fmt.Sprintf("inspect container %s: %v", inst.ContainerID, err)}
	}
	canonical := container.ID
	// Both the record and every listed id are compared with the inspected
	// canonical id, never with each other: two unrelated short ids can share
	// a prefix, while both legitimately abbreviate the one full id.
	if !sameContainer(inst.ContainerID, canonical) {
		return "", f.invalid("state records container %s but the runtime resolved it to %s", inst.ContainerID, canonical)
	}
	if container.Labels[ownerLabel] != f.owner {
		return "", f.invalid("container %s (recorded in %s) does not carry the owner label %s=%s", canonical, f.statePath, ownerLabel, f.owner)
	}
	if fail := f.checkSettingsFile(canonical, container.Labels[settingsLabel], inst); fail != nil {
		return "", fail
	}
	if got := container.Labels[imageLabel]; got != inst.Version {
		return "", f.invalid("container %s image label %q disagrees with the recorded image %q", canonical, got, inst.Version)
	}
	if got := container.Labels[imageLabel]; f.image != "" && got != f.image {
		return "", f.invalid("selected image %q differs from the running container's image %q", f.image, got)
	}
	if inst.Version == "" {
		return "", f.invalid("state records no image ref for container %s", canonical)
	}
	for _, id := range labelled {
		if !sameContainer(id, canonical) {
			return "", f.invalid("container %s carries %s=%s but is not the recorded %s", id, ownerLabel, f.owner, canonical)
		}
	}
	if !container.Running {
		return "", f.invalid("container %s is not running", canonical)
	}
	port := container.HostPort
	if !validPort(port) {
		return "", f.invalid("container %s publishes no valid port %d", canonical, port)
	}
	if inst.URL != managedURL(port) {
		return "", f.invalid("state url %q does not agree with the managed endpoint %q of container %s", inst.URL, managedURL(port), canonical)
	}
	return canonical, nil
}

// checkSettingsFile checks the digest and canonical settings shape without
// opening any source pool. The no-proxy record is also the legacy format.
func (f *flow) checkSettingsFile(id, digest string, inst state.Instance) *failure {
	key, _ := proxyRecordSource(inst)
	if key == "" && digest != settingsDigest(settingsBytes) {
		return f.invalid("container %s settings digest %q is not the embedded %q", id, digest, settingsDigest(settingsBytes))
	}
	disk, err := os.ReadFile(f.settingsPath)
	if err != nil {
		return f.invalid("container %s settings file %s is unreadable: %v", id, f.settingsPath, err)
	}
	if key == "" {
		if !bytes.Equal(disk, settingsBytes) {
			return f.invalid("container %s settings file %s does not match the embedded bytes", id, f.settingsPath)
		}
		return nil
	}
	if digest != settingsDigest(disk) {
		return f.invalid("container %s settings digest does not match the installed bytes", id)
	}
	if !validProxySettings(disk, inst) {
		return f.invalid("container %s settings file %s does not match the embedded defaults and recorded proxy source", id, f.settingsPath)
	}
	return nil
}

const proxySettingsKey = "  proxies:\n    'all://': "

func proxyRecordSource(inst state.Instance) (key, value string) {
	if inst.ProxyFile != "" {
		return "proxy_file", inst.ProxyFile
	}
	if inst.ProxyURL != "" {
		return "proxy_url", inst.ProxyURL
	}
	return "", ""
}

func proxyStatus(inst state.Instance) string {
	key, value := proxyRecordSource(inst)
	if key == "" {
		return ""
	}
	quoted := strconv.QuoteToASCII(value)
	if quoted[1:len(quoted)-1] != value || strings.ContainsRune(value, ' ') {
		value = quoted
	}
	return " " + key + "=" + value
}

func renderSettings(inst state.Instance, endpoints []string) []byte {
	if len(endpoints) == 0 {
		return settingsBytes
	}
	// JSON strings and arrays are valid YAML flow syntax. The provenance
	// comment uses an ASCII quoted string so it cannot introduce a new line.
	list, _ := json.Marshal(endpoints) // []string is always encodable
	key, value := proxyRecordSource(inst)
	return fmt.Appendf(bytes.Clone(settingsBytes), "%s%s\n# blip %s=%s\n", proxySettingsKey, list, key, strconv.QuoteToASCII(value))
}

func validProxySettings(disk []byte, inst state.Instance) bool {
	if inst.ProxyFile != "" && (inst.ProxyURL != "" || !filepath.IsAbs(inst.ProxyFile) || filepath.Clean(inst.ProxyFile) != inst.ProxyFile || strings.ContainsRune(inst.ProxyFile, 0)) {
		return false
	}
	suffix, ok := bytes.CutPrefix(disk, settingsBytes)
	if !ok {
		return false
	}
	suffix, ok = bytes.CutPrefix(suffix, []byte(proxySettingsKey))
	if !ok {
		return false
	}
	list, _, ok := bytes.Cut(suffix, []byte("\n"))
	if !ok {
		return false
	}
	var endpoints []string
	if json.Unmarshal(list, &endpoints) != nil || len(endpoints) == 0 {
		return false
	}
	if inst.ProxyURL != "" && (len(endpoints) != 1 || endpoints[0] != inst.ProxyURL) {
		return false
	}
	for _, endpoint := range endpoints {
		if !proxyconfig.ValidEndpoint(endpoint) {
			return false
		}
	}
	return bytes.Equal(disk, renderSettings(inst, endpoints))
}

// sameContainer reports whether two ids name the same container: they are
// equal, or either is a prefix of the other. The wire fact behind it is the
// 2026-11-26 closing smoke: `nerdctl ps -a --filter label=… -q` lists
// 12-character short ids while the state record carries the full 64-character
// one, and nerdctl's CLI accepts either form for the same container. An empty
// id is a prefix of everything, so it matches only itself.
func sameContainer(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

// statusRef escapes line breaks for display only; the exact ref still goes
// to the runtime, which is responsible for rejecting an invalid image ref.
func statusRef(ref string) string {
	ref = strings.ReplaceAll(ref, "\n", `\n`)
	return strings.ReplaceAll(ref, "\r", `\r`)
}

// coldStart validates the selected source before progress or settings writes.
func (f *flow) coldStart() *failure {
	endpoints, err := f.proxy.Endpoints()
	if err != nil {
		return &failure{2, codeInvalidFlag, err.Error()}
	}
	inst := state.Instance{ProxyFile: f.proxy.File, ProxyURL: f.proxy.URL}
	applied := renderSettings(inst, endpoints)
	fmt.Fprintf(f.stdout, startingFormat, statusRef(f.image))
	if err := f.writeSettings(applied); err != nil {
		return &failure{exitState, codeSettingsWrite, fmt.Sprintf("write %s: %v", f.settingsPath, err)}
	}
	if fail := f.pull(); fail != nil {
		return fail
	}
	return f.createStartWait(inst, settingsDigest(applied))
}

// pull fetches the selected ref, once per run. Its chatter is discarded:
// stdout carries lifecycle status and stderr only errors and warnings. A
// failure — including a backend that answers nil after the caller's context
// ended — is exit 4 pull_failed and happens before any mutation.
func (f *flow) pull() *failure {
	if err := f.backend.Pull(f.ctx, f.image, io.Discard); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("pull %s: %v", f.image, err)}
	}
	if err := f.ctx.Err(); err != nil {
		return &failure{exitFailure, codePullFailed, fmt.Sprintf("pull %s was interrupted: %v", f.image, err)}
	}
	return nil
}

// createStartWait is the cold start's mutation half: a fresh secret, create,
// start, the read-back inspect, readiness, the state record and the started
// summary.
func (f *flow) createStartWait(inst state.Instance, digest string) *failure {
	secret, err := newSecret()
	if err != nil {
		return &failure{exitFailure, codeRuntimeError, fmt.Sprintf("generate %s: %v", secretVariable, err)}
	}

	spec := runtime.Spec{
		Name:     containerPrefix + f.owner,
		Image:    f.image,
		HostPort: 0, // the daemon picks, read back via inspect after start
		Env:      map[string]string{secretVariable: secret},
		Labels: map[string]string{
			ownerLabel:    f.owner,
			imageLabel:    f.image,
			settingsLabel: digest,
		},
		BindSource: f.settingsPath,
		BindTarget: settingsTarget,
	}
	id, err := f.backend.Create(f.ctx, spec)
	if err != nil {
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("create container %s: %v", spec.Name, err)}
	}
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
		f.cleanup(id)
		if err := f.ctx.Err(); err != nil {
			return &failure{exitFailure, codeStartFailed, fmt.Sprintf("readiness check for %s was interrupted: %v", baseURL, err)}
		}
		return &failure{exitFailure, codeStartFailed, fmt.Sprintf("container %s never answered %s/healthz", id, baseURL)}
	}

	inst.URL = baseURL
	inst.ContainerID = id
	inst.Backend = f.backend.Name()
	inst.Version = f.image
	inst.StartedAt = time.Now().UTC()
	if err := state.Save(f.statePath, inst); err != nil {
		f.cleanup(id)
		return &failure{exitState, codeSettingsWrite, fmt.Sprintf("write %s: %v", f.statePath, err)}
	}
	fmt.Fprintf(f.stdout, startedFormat, inst.URL, inst.Backend, inst.ContainerID, statusRef(inst.Version), proxyStatus(inst))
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
// The remove decides whether anything is left behind. A zero-exit
// anonymous-volume warning means the container itself is gone but cleanup was
// incomplete, so it is reported as its own warning rather than as a leftover.
func (f *flow) cleanup(id string) {
	ctx, cancel := f.cleanupCtx()
	defer cancel()
	_ = f.backend.Stop(ctx, id, stopTimeout)
	err := f.backend.Remove(ctx, id)
	if err == nil {
		return
	}
	var warning *runtime.VolumeWarningError
	if errors.As(err, &warning) {
		f.volumeWarning = fmt.Sprintf("container %s was removed but its anonymous volumes were not: %s", id, warning.Detail)
		f.leftover = ""
		return
	}
	if !errors.Is(err, runtime.NotFound) {
		f.leftover = id
	}
}

// writeSettings writes the applied bytes only when the file differs; the
// directory is 0700 and the file 0644. It runs only on the cold-start path.
func (f *flow) writeSettings(applied []byte) error {
	disk, err := os.ReadFile(f.settingsPath)
	if err == nil && bytes.Equal(disk, applied) {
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
	if err := os.WriteFile(f.settingsPath, applied, 0o644); err != nil {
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

// settingsDigest is the hex sha256 of the installed settings bytes, the
// value of the com.blip.settings-sha256 label.
func settingsDigest(data []byte) string {
	sum := sha256.Sum256(data)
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

// acquireLock creates the managed state directory at 0700 if needed and takes
// one nonblocking exclusive lock on the directory itself, opened read-only
// with no create flag. The directory is the lock target: no instance.lock file
// is ever created. A held lock returns immediately; there is no polling or
// waiting. The caller holds the directory in place and unlocks after its last
// managed operation.
func acquireLock(dir string) (*flock.Flock, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("instance: create managed state directory %s: %w", dir, err)
	}
	lock := flock.New(dir, flock.SetFlag(os.O_RDONLY))
	ok, err := lock.TryLock()
	if err != nil {
		_ = lock.Close()
		return nil, fmt.Errorf("instance: lock managed state directory %s: %w", dir, err)
	}
	if !ok {
		_ = lock.Close()
		return nil, fmt.Errorf("instance: managed state directory %s is locked by another blip instance command; nothing was changed", dir)
	}
	return lock, nil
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
