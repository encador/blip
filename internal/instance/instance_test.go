package instance

// `instance up` (DESIGN §9–§10), frozen by job 0137 from architect job 0123
// task 3. The implementation does not exist yet: this file is red until the
// writer lands `Up`, the embedded settings file and the Fake's Publish hook.
//
// Every case rides runtime.Fake plus testutil's healthz server — no live
// container, no daemon, no network. The frozen Backend surface is the only
// seam: the Fake's call log is the evidence for "did this" and, far more
// often, "never did that".
//
// Measured before freezing (job 0137's scratch probe, never committed): the
// Fake numbers its created containers fake-1, fake-2…; a zero HostPort is
// held pending until Start; Create on a name another container still holds
// answers the 409 shape ("engine status 409: container name … is already in
// use"), which is case 15; Fake.Remove drops the container's recorded env;
// the testutil server records path and User-Agent of every request; and a
// cold start's own Start of the fresh container is unavoidable (Create leaves
// it stopped and only Start publishes the port), which is why case 9's pin
// reads "never starts the recorded container" — see the note there.
//
// The short-id wire (M7, job 0165): nerdctl's `ps -a --filter label=… -q`
// answers the 12-char prefix of the 64-char id a container really carries,
// and the Fake's listing is now that shape by default (the M6 ShortIDs mode
// is gone). The state record carries the id the flow recorded; the Fake's
// Inspect resolves either form by unique prefix match. The cases below
// measure the wire before the flow runs, so the abbreviated id the live
// defect came from is a measured fixture fact rather than an assumption.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofrs/flock"

	"github.com/encador/blip/internal/build"
	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
	"github.com/encador/blip/internal/testutil"
)

// The label and name shapes DESIGN §3.1 pins. They are spelled here rather
// than imported so the test states the contract itself.
const (
	testLabelOwner    = "com.blip.searxng"
	testLabelImage    = "com.blip.image"
	testLabelSettings = "com.blip.settings-sha256"
)

// The pinned image refs: §9's default, and case 8's `--image`.
const (
	testDefaultImage = "docker.io/searxng/searxng:2026.11.23-a7163d091"
	testOtherImage   = "docker.io/searxng/searxng:9.9.9"
)

// The 64-hex-char ids a daemon stores, as the closing smoke measured them, and
// the 12-char prefix `nerdctl ps -q` lists for testFullID. The two full ids
// differ from their first character, so neither is a prefix of the other and
// the short-id cases' mismatches cannot be an accidental prefix relation.
const (
	testFullID      = "3b8f0d2a4c6e7f1094b5c8d2e6f0193b8f0d2a4c6e7f1094b5c8d2e6f0193b8f"
	testOtherFullID = "9a1c5e7b3d0f2468ace13579bdf02468ace13579bdf02468ace13579bdf02468"
)

// testEmbeddedSettings is the bytes `internal/instance/settings.yml` holds —
// the pruned working set frozen from live measurement (architect job 0173
// task 7, D12/D13): a `keep_only` list of the engines that answered green on
// this machine, with `brave` kept in the list disabled because it defines the
// network `brave.images` needs. Copied verbatim from the frozen bytes, one
// trailing newline, no leading blank line. The settings file on disk, the
// settings-sha256 label and the "hand edits are overwritten" cases all
// compare against it.
var testEmbeddedSettings = []byte(`use_default_settings:
  engines:
    # pruned to the measured working set (DESIGN §8, DECISIONS
    # 2026-11-27): every enabled engine probed green live; ` + "`brave`" + `
    # stays in the list disabled - it defines the network brave.images
    # needs (upstream KeyError without it)
    keep_only:
      - google cse
      - google cse images
      - github
      - stackoverflow
      - superuser
      - askubuntu
      - mdn
      - mankier
      - brave
      - brave.images
      - pexels
      - wikicommons.images

general:
  instance_name: "blip"
  # wikipedia, wikidata, openstreetmap refuse to register without this
  contact_url: "https://example.invalid/contact"

search:
  formats: [html, json]   # stock is [html] → 403 on format=json
  autocomplete: ""

server:
  limiter: false
  public_instance: false
  image_proxy: false
  base_url: false

outgoing:
  request_timeout: 3.0
  max_request_timeout: 10.0
`)

// testInstanceEnv is the isolated environment one Up case runs in: the three XDG
// paths blip resolves (state dir, runtime dir, TMPDIR) all point inside one
// temp dir, so two cases and two Ups never share a file.
type testInstanceEnv struct {
	stateHome  string // XDG_STATE_HOME
	runtimeDir string // XDG_RUNTIME_DIR
}

// testNewInstanceEnv points XDG_STATE_HOME, XDG_RUNTIME_DIR and TMPDIR at fresh
// subdirectories of one temp dir and restores all three at cleanup.
func testNewInstanceEnv(t *testing.T) testInstanceEnv {
	t.Helper()
	base := t.TempDir()
	env := testInstanceEnv{
		stateHome:  filepath.Join(base, "state"),
		runtimeDir: filepath.Join(base, "run"),
	}
	for _, dir := range []string{env.stateHome, env.runtimeDir, filepath.Join(base, "tmp")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create %s: %v", dir, err)
		}
	}
	t.Setenv("XDG_STATE_HOME", env.stateHome)
	t.Setenv("XDG_RUNTIME_DIR", env.runtimeDir)
	t.Setenv("TMPDIR", filepath.Join(base, "tmp"))
	return env
}

// stateDir is `$XDG_STATE_HOME/blip`, the only directory up may write to.
func (e testInstanceEnv) stateDir() string { return filepath.Join(e.stateHome, "blip") }

// statePath is `$XDG_STATE_HOME/blip/instance.json`.
func (e testInstanceEnv) statePath() string { return filepath.Join(e.stateDir(), "instance.json") }

// settingsPath is `$XDG_STATE_HOME/blip/settings.yml`.
func (e testInstanceEnv) settingsPath() string { return filepath.Join(e.stateDir(), "settings.yml") }

// testUidLabel is the value of the owner label and the container name suffix:
// `os.Getuid()` in decimal.
func testUidLabel() string { return strconv.Itoa(os.Getuid()) }

// testContainerName is DESIGN §3.1's container name for this user.
func testContainerName() string { return "blip-searxng-" + testUidLabel() }

// testUrlFor is the URL line `up` prints for a published loopback port.
func testUrlFor(port int) string { return fmt.Sprintf("http://127.0.0.1:%d", port) }

// testSettingsSHA256 is the hex digest the `com.blip.settings-sha256` label
// carries: the embedded settings bytes, never the file's.
func testSettingsSHA256() string {
	sum := sha256.Sum256(testEmbeddedSettings)
	return hex.EncodeToString(sum[:])
}

// testStartHealthz starts the fake SearXNG that answers `/healthz` 200 and
// returns it; `testPortOf` reads the port the Fake must publish.
func testStartHealthz(t *testing.T) *testutil.SearXNG {
	t.Helper()
	s := testutil.Start(t)
	s.RespondHealthz(200)
	return s
}

// testPortOf is the loopback port the testutil server listens on.
func testPortOf(t *testing.T, s *testutil.SearXNG) int {
	t.Helper()
	u := strings.TrimPrefix(s.URL, "http://127.0.0.1:")
	port, err := strconv.Atoi(u)
	if err != nil {
		t.Fatalf("testutil URL %q carries no loopback port: %v", s.URL, err)
	}
	return port
}

// testSeedBlip seeds a container carrying the label set a healthy blip container
// has, with the given liveness and published port.
func testSeedBlip(t *testing.T, f *runtime.Fake, id string, running bool, port int, image, settings string) {
	t.Helper()
	f.Seed(runtime.Container{
		ID:       id,
		Name:     testContainerName(),
		Image:    image,
		Labels:   testBlipLabels(image, settings),
		Running:  running,
		HostPort: port,
	})
}

// testBlipLabels is the label set `up` verifies: the owner, the image ref it
// created from and the embedded settings' digest.
func testBlipLabels(image, settings string) map[string]string {
	return map[string]string{
		testLabelOwner:    testUidLabel(),
		testLabelImage:    image,
		testLabelSettings: settings,
	}
}

// testWriteFile writes data to path as mode, creating parent directories.
func testWriteFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// testWriteState writes a state record the way a previous `up` would have.
func testWriteState(t *testing.T, path string, inst state.Instance) {
	t.Helper()
	data, err := json.Marshal(inst)
	if err != nil {
		t.Fatalf("encode state: %v", err)
	}
	testWriteFile(t, path, data, 0o600)
}

// testAgeFile pins path's testMtime an hour into the past, so "not rewritten" and
// "rewritten" are distinguishable without depending on clock resolution.
func testAgeFile(t *testing.T, path string) time.Time {
	t.Helper()
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatalf("age %s: %v", path, err)
	}
	return old
}

// testMtime is path's modification time.
func testMtime(t *testing.T, path string) time.Time {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.ModTime()
}

// testPerm is path's permission bits.
func testPerm(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.Mode().Perm()
}

// testRunUp runs Up with a background context and returns its exit code and both
// streams.
func testRunUp(t *testing.T, opts UpOptions) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Up(context.Background(), opts, &out, &errb)
	return code, out.String(), errb.String()
}

// testWantFailure asserts a failed `up`: the exit code, nothing on stdout, and
// exactly one stderr error object carrying code. It returns the message, for
// cases that pin its wording.
func testWantFailure(t *testing.T, got int, stdout, stderr string, exit int, code string) string {
	t.Helper()
	if got != exit {
		t.Fatalf("exit %d, want %d; stdout %q; stderr %q", got, exit, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("a failed up printed to stdout: %q", stdout)
	}
	gotCode, message := testStderrError(t, stderr)
	if gotCode != code {
		t.Fatalf("error code %q, want %q; stderr %q", gotCode, code, stderr)
	}
	return message
}

// testStderrLines splits stderr into its lines, dropping the final newline only.
func testStderrLines(stderr string) []string {
	return strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
}

// testStderrError decodes stderr's error objects: every line starting with "{" is
// the single-line JSON object of DESIGN §3, and exactly one of them must be
// present. It returns that object's code and message.
func testStderrError(t *testing.T, stderr string) (code, message string) {
	t.Helper()
	found := 0
	for _, line := range testStderrLines(stderr) {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var payload struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &payload); err != nil {
			t.Fatalf("stderr error line is not single-line JSON: %q: %v", line, err)
		}
		if payload.Error.Code == "" {
			t.Fatalf("stderr error object carries no code: %q", line)
		}
		code, message = payload.Error.Code, payload.Error.Message
		found++
	}
	if found != 1 {
		t.Fatalf("stderr carries %d JSON error objects, want exactly one: %q", found, stderr)
	}
	return code, message
}

// testHasLine reports whether stderr carries want as a whole line, verbatim.
func testHasLine(stderr, want string) bool {
	for _, line := range testStderrLines(stderr) {
		if line == want {
			return true
		}
	}
	return false
}

// testOnlyLabelled asserts exactly one container carries the owner label and
// returns its id.
func testOnlyLabelled(t *testing.T, f *runtime.Fake) string {
	t.Helper()
	ids, err := f.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(ids) != 1 {
		t.Fatalf("labelled containers %v, want exactly one", ids)
	}
	return ids[0]
}

// testNoLabelled asserts no container carries the owner label.
func testNoLabelled(t *testing.T, f *runtime.Fake) {
	t.Helper()
	ids, err := f.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("labelled containers %v, want none", ids)
	}
}

// testCallLog renders the Fake's calls as "op", "op:id", "pull:<ref>" or
// "create:<name>", so an order assertion reads like the case line.
func testCallLog(calls []runtime.Call) []string {
	log := make([]string, len(calls))
	for i, call := range calls {
		entry := call.Op
		switch {
		case call.Op == "pull":
			entry += ":" + call.Image
		case call.Op == "create":
			entry += ":" + call.Spec.Name
		case call.ID != "":
			entry += ":" + call.ID
		}
		log[i] = entry
	}
	return log
}

// testIndexOf is the position of want in log, or -1.
func testIndexOf(log []string, want string) int {
	for i, entry := range log {
		if entry == want {
			return i
		}
	}
	return -1
}

// testCountOp counts the calls with op.
func testCountOp(calls []runtime.Call, op string) int {
	n := 0
	for _, call := range calls {
		if call.Op == op {
			n++
		}
	}
	return n
}

// testMutations returns the mutation operations (create, start, stop, remove) the
// Fake recorded, in order.
func testMutations(calls []runtime.Call) []string {
	var out []string
	for _, call := range calls {
		switch call.Op {
		case "create", "start", "stop", "remove":
			out = append(out, call.Op)
		}
	}
	return out
}

// testWantNoMutations asserts the flow mutated nothing: no create, start, stop or
// remove.
func testWantNoMutations(t *testing.T, f *runtime.Fake) {
	t.Helper()
	if got := testMutations(f.Calls()); len(got) != 0 {
		t.Fatalf("mutation calls %v, want none", got)
	}
}

// testWantRecreate asserts the recorded order stop(seeded), remove(seeded), then
// create — the recreate order DESIGN §9–§10 pins, with the settings write
// between the remove and the create.
func testWantRecreate(t *testing.T, f *runtime.Fake, seeded string) []string {
	t.Helper()
	log := testCallLog(f.Calls())
	stop := testIndexOf(log, "stop:"+seeded)
	remove := testIndexOf(log, "remove:"+seeded)
	create := testIndexOf(log, "create:"+testContainerName())
	if stop < 0 || remove < 0 || create < 0 {
		t.Fatalf("call log %v lacks stop(%s), remove(%s) or create", log, seeded, seeded)
	}
	if !(stop < remove && remove < create) {
		t.Fatalf("call log %v, want stop(%s) before remove(%s) before create", log, seeded, seeded)
	}
	return log
}

// testWaitFor polls cond until it holds or within elapses.
func testWaitFor(t *testing.T, what string, within time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for %s", within, what)
}

// testAwaitCode waits for one Up result.
func testAwaitCode(t *testing.T, what string, done <-chan int, within time.Duration) int {
	t.Helper()
	select {
	case code := <-done:
		return code
	case <-time.After(within):
		t.Fatalf("timed out after %v waiting for %s", within, what)
		return -1
	}
}

// Case 1: cold start end-to-end.
func TestUpColdStart(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}

	// stdout is exactly the URL line.
	want := testUrlFor(port)
	if stdout != want+"\n" {
		t.Fatalf("stdout %q, want %q", stdout, want+"\n")
	}

	// The created container: exactly one, running, published on the healthz
	// port, carrying the three labels and a fresh secret.
	created := testOnlyLabelled(t, fake)
	container, err := fake.Inspect(context.Background(), created)
	if err != nil {
		t.Fatalf("inspect created container: %v", err)
	}
	if !container.Running {
		t.Fatalf("created container %s is not running", created)
	}
	if container.HostPort != port {
		t.Fatalf("created container publishes port %d, want the healthz port %d", container.HostPort, port)
	}
	if container.Name != testContainerName() {
		t.Fatalf("created container name %q, want %q", container.Name, testContainerName())
	}
	if got := container.Labels[testLabelImage]; got != testDefaultImage {
		t.Fatalf("image label %q, want the pinned default %q", got, testDefaultImage)
	}
	if got := container.Labels[testLabelSettings]; got != testSettingsSHA256() {
		t.Fatalf("settings label %q, want the embedded bytes' sha256 %q", got, testSettingsSHA256())
	}
	if got := container.Labels[testLabelOwner]; got != testUidLabel() {
		t.Fatalf("owner label %q, want %q", got, testUidLabel())
	}
	secret := fake.Env(created)["SEARXNG_SECRET"]
	if secret == "" {
		t.Fatalf("created env carries no SEARXNG_SECRET: %v", fake.Env(created))
	}

	// The state record: five keys, url == the printed line, version == the
	// image ref, backend == the Fake's name.
	inst, err := state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if inst.URL != want {
		t.Fatalf("state url %q, want the printed %q", inst.URL, want)
	}
	if inst.ContainerID != created {
		t.Fatalf("state container_id %q, want the created %q", inst.ContainerID, created)
	}
	if inst.Backend != "fake" {
		t.Fatalf("state backend %q, want %q", inst.Backend, "fake")
	}
	if inst.Version != testDefaultImage {
		t.Fatalf("state version %q, want the image ref %q", inst.Version, testDefaultImage)
	}
	if got := testPerm(t, env.statePath()); got != 0o600 {
		t.Fatalf("state file mode %o, want 0600", got)
	}

	// The state dir holds the record and the settings file, nothing else (no
	// temp residue from an atomic write).
	entries, err := os.ReadDir(env.stateDir())
	if err != nil {
		t.Fatalf("read %s: %v", env.stateDir(), err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if strings.Join(names, ",") != "instance.json,settings.yml" {
		t.Fatalf("state dir entries %v, want [instance.json settings.yml]", names)
	}

	// The settings file: the embedded bytes, 0644.
	settings, err := os.ReadFile(env.settingsPath())
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !bytes.Equal(settings, testEmbeddedSettings) {
		t.Fatalf("settings file %q, want the embedded bytes %q", settings, testEmbeddedSettings)
	}
	if got := testPerm(t, env.settingsPath()); got != 0o644 {
		t.Fatalf("settings file mode %o, want 0644", got)
	}

	// The secret is env-only: never in the state file, never in the settings.
	stateBytes, err := os.ReadFile(env.statePath())
	if err != nil {
		t.Fatalf("read state: %v", err)
	}
	if bytes.Contains(stateBytes, []byte(secret)) {
		t.Fatalf("state file carries the SEARXNG_SECRET value")
	}
	if bytes.Contains(settings, []byte(secret)) {
		t.Fatalf("settings file carries the SEARXNG_SECRET value")
	}

	// Pull progress is forwarded verbatim: the Fake writes "Pulling <ref>".
	if !testHasLine(stderr, "Pulling "+testDefaultImage) {
		t.Fatalf("stderr lacks the pull progress line; got %q", stderr)
	}
	if pulled := fake.Pulled(); len(pulled) != 1 || pulled[0] != testDefaultImage {
		t.Fatalf("pulled %v, want [%s]", pulled, testDefaultImage)
	}

	// The readiness poll recorded a blip request, and it is the only kind of
	// dial this flow makes: the testutil server on 127.0.0.1 answered it.
	requests := s.Requests()
	if len(requests) == 0 {
		t.Fatal("the healthz server recorded no request")
	}
	healthz := 0
	for _, request := range requests {
		if !strings.HasSuffix(request.Path, "/healthz") {
			t.Fatalf("recorded a non-healthz request %q", request.Path)
		}
		if request.UserAgent != "blip/"+build.Version {
			t.Fatalf("healthz User-Agent %q, want %q", request.UserAgent, "blip/"+build.Version)
		}
		healthz++
	}
	if healthz == 0 {
		t.Fatal("the poll recorded no /healthz request")
	}
}

// Case 2: the secret is fresh at every create.
func TestUpFreshSecrets(t *testing.T) {
	testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	if code, _, stderr := testRunUp(t, UpOptions{Backend: fake}); code != 0 {
		t.Fatalf("first up: exit %d, want 0; stderr %q", code, stderr)
	}
	first := testOnlyLabelled(t, fake)
	firstSecret := fake.Env(first)["SEARXNG_SECRET"]
	if firstSecret == "" {
		t.Fatalf("first container carries no SEARXNG_SECRET")
	}

	// A new Fake with the first container removed: state present, container
	// gone, no labelled container -> cold start again.
	if err := fake.Remove(context.Background(), first); err != nil {
		t.Fatalf("remove first container: %v", err)
	}
	fake.Publish(port)

	if code, _, stderr := testRunUp(t, UpOptions{Backend: fake}); code != 0 {
		t.Fatalf("second up: exit %d, want 0; stderr %q", code, stderr)
	}
	second := testOnlyLabelled(t, fake)
	if second == first {
		t.Fatalf("the second cold start reused container %s", first)
	}
	secondSecret := fake.Env(second)["SEARXNG_SECRET"]
	if secondSecret == "" {
		t.Fatalf("second container carries no SEARXNG_SECRET")
	}
	if firstSecret == secondSecret {
		t.Fatalf("both cold starts used the same SEARXNG_SECRET %q", firstSecret)
	}
}

// Case 3: a healthy, agreeing container is left alone.
func TestUpIdempotent(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	old := testAgeFile(t, env.settingsPath())

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}

	// Zero mutation calls: list and inspect only.
	testWantNoMutations(t, fake)
	for _, call := range fake.Calls() {
		if call.Op != "list" && call.Op != "inspect" {
			t.Fatalf("call log %v carries a non-read operation", testCallLog(fake.Calls()))
		}
	}

	// And the settings file was not touched.
	if got := testMtime(t, env.settingsPath()); !got.Equal(old) {
		t.Fatalf("settings testMtime moved to %v, want the untouched %v", got, old)
	}
}

// Case 5 (job 0165): the closing smoke's idempotence defect, now the Fake's
// default mode — a healthy recorded container whose id the wire lists
// abbreviated. nerdctl's `ps -a --filter label=… -q` answers the 12-char
// prefix of the 64-char id the state record carries, and decide's labelled
// loop compares the two prefix-equal. The case pins exit 0, the URL line,
// zero mutation calls and an untouched settings file with no ShortIDs call.
func TestUpIdempotentShortListedID(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, testFullID, true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: testFullID,
		Backend:     "fake",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	old := testAgeFile(t, env.settingsPath())

	// The fixture's wire fact, measured before the flow runs: the default
	// listing answers the 12-char prefix of the stored 64-char id. A healthy
	// run is one exit code away only because of that difference.
	listed, err := fake.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("listed containers %v, want exactly one", listed)
	}
	if got := listed[0]; len(got) != 12 || got != testFullID[:12] {
		t.Fatalf("listed id %q, want the 12-char prefix %q of the stored %q", got, testFullID[:12], testFullID)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}

	// Zero mutation calls: the labelled id is the same container, abbreviated.
	testWantNoMutations(t, fake)
	if got := testMtime(t, env.settingsPath()); !got.Equal(old) {
		t.Fatalf("settings mtime moved to %v, want the untouched %v", got, old)
	}
}

// Case 6 (job 0165): the state records the 12-char prefix of a stored
// 64-char id. The Fake resolves that abbreviation to the stored container by
// prefix, so the labelled comparison sees the same container. Inspect's
// either-direction prefix resolution stays unconditional under M7's default
// short listing. The case pins exit 0, the URL line and zero mutation calls.
func TestUpIdempotentShortRecordedID(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, testFullID, true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: testFullID[:12],
		Backend:     "fake",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	old := testAgeFile(t, env.settingsPath())

	// The fixture's facts, measured before the flow runs: the stored id is the
	// 64-char id, the state records its 12-char prefix, and Inspect resolves
	// that prefix to the stored container. The listing's own form is the
	// Fake's default (short after M7); this case pins the recorded short form.
	listed, err := fake.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("listed containers %v, want exactly one", listed)
	}
	if len(testFullID) != 64 {
		t.Fatalf("stored id %q is %d chars, want the 64-char id the case names", testFullID, len(testFullID))
	}
	container, err := fake.Inspect(context.Background(), testFullID[:12])
	if err != nil {
		t.Fatalf("inspect the recorded short id %q: %v", testFullID[:12], err)
	}
	if container.ID != testFullID {
		t.Fatalf("the recorded short id resolved to %q, want the stored %q", container.ID, testFullID)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}

	// Zero mutation calls: the short recorded id is the same container.
	testWantNoMutations(t, fake)
	if got := testMtime(t, env.settingsPath()); !got.Equal(old) {
		t.Fatalf("settings mtime moved to %v, want the untouched %v", got, old)
	}
}

// Case 4: a labelled container without state is never adopted.
func TestUpAdoptRefused(t *testing.T) {
	testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "orphan-1", true, 41000, testDefaultImage, testSettingsSHA256())

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	message := testWantFailure(t, code, stdout, stderr, 5, "adopt_refused")
	if !strings.Contains(message, "blip instance down") {
		t.Fatalf("adopt_refused message %q does not name `blip instance down`", message)
	}
	testWantNoMutations(t, fake)
}

// Case 5: every state/container disagreement is exit 5 state_mismatch with no
// mutation.
func TestUpStateMismatch(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int)
		// wantMessage, when set, must appear in the state_mismatch message. It
		// is the row's reason: a row that fails on a different disagreement
		// than the one it names is caught here instead of passing by accident.
		wantMessage string
	}{
		{
			// The recorded id resolves to a container without our label.
			name: "unlabelled recorded id",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				fake.Seed(runtime.Container{ID: "unlabelled-1", Name: "someone-elses", Running: true, HostPort: port})
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(port),
					ContainerID: "unlabelled-1",
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			},
		},
		{
			// Case 7 (job 0165): with the Fake's default short listing, the
			// recorded container's abbreviated id agrees with the record, but a
			// second labelled container's short id shares no prefix relation
			// with it, so the labelled comparison still disagrees. A
			// prefix-equal comparison must not swallow a different container.
			name: "short id that is not a prefix of the recorded",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, testFullID, true, port, testDefaultImage, testSettingsSHA256())
				testSeedBlip(t, fake, testOtherFullID, true, port+1, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(port),
					ContainerID: testFullID[:12],
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			},
			wantMessage: "is not the recorded",
		},
		{
			// Labels agree, container runs, but the state url's port is not
			// the published one.
			name: "state url port differs",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(port + 1),
					ContainerID: "seeded-1",
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			},
		},
		{
			// The recorded container is there, plus a labelled leftover that
			// is not it.
			name: "leftover labelled container",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
				testSeedBlip(t, fake, "leftover-2", true, port+1, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(port),
					ContainerID: "seeded-1",
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			},
		},
		{
			// A malformed state file is refused, never overwritten.
			name: "malformed state file",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testWriteFile(t, env.statePath(), []byte("{"), 0o600)
			},
		},
		{
			// A readable record without container_id/backend cannot be
			// verified.
			name: "incomplete state record",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testWriteFile(t, env.statePath(), []byte(`{"url":"`+testUrlFor(port)+`"}`), 0o600)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			tc.setup(t, env, fake, port)

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			message := testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
			if tc.wantMessage != "" && !strings.Contains(message, tc.wantMessage) {
				t.Fatalf("state_mismatch message %q does not carry the row's reason %q", message, tc.wantMessage)
			}
			testWantNoMutations(t, fake)
		})
	}
}

// Case 6: state present, container gone, no labelled container -> cold start.
func TestUpStaleStateColdStarts(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port + 1),
		ContainerID: "gone",
		Backend:     "fake",
		Version:     testDefaultImage,
	})

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	if creates := testCountOp(fake.Calls(), "create"); creates != 1 {
		t.Fatalf("%d creates, want one: %v", creates, testCallLog(fake.Calls()))
	}

	// The stale record is overwritten with the new id.
	inst, err := state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	created := testOnlyLabelled(t, fake)
	if inst.ContainerID != created {
		t.Fatalf("state container_id %q, want the recreated %q", inst.ContainerID, created)
	}
	if inst.ContainerID == "gone" {
		t.Fatal("the stale container_id survived the cold start")
	}
}

// Case 7: a settings-sha256 label mismatch recreates, writing the settings
// file after the remove.
func TestUpSettingsLabelMismatchRecreates(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, strings.Repeat("0", 64))
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	// Hand-edited settings: differing bytes, so a rewrite is observable.
	testWriteFile(t, env.settingsPath(), []byte("use_default_settings: false\n"), 0o644)
	testAgeFile(t, env.settingsPath())
	fake.Publish(port)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	testWantRecreate(t, fake, "seeded-1")

	// The settings file now carries the embedded bytes, 0644.
	settings, err := os.ReadFile(env.settingsPath())
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !bytes.Equal(settings, testEmbeddedSettings) {
		t.Fatalf("settings file %q, want the embedded bytes", settings)
	}
	if got := testPerm(t, env.settingsPath()); got != 0o644 {
		t.Fatalf("settings file mode %o, want 0644", got)
	}

	// The recreated container carries the correct sha label.
	recreated := testOnlyLabelled(t, fake)
	if recreated == "seeded-1" {
		t.Fatalf("the seeded container survived, want a recreate")
	}
	container, err := fake.Inspect(context.Background(), recreated)
	if err != nil {
		t.Fatalf("inspect recreated container: %v", err)
	}
	if got := container.Labels[testLabelSettings]; got != testSettingsSHA256() {
		t.Fatalf("recreated settings label %q, want %q", got, testSettingsSHA256())
	}
}

// Case 8: an image label mismatch with a different --image recreates from the
// passed ref (the container carries the pinned default, `--image` names
// docker.io/searxng/searxng:9.9.9).
func TestUpImageMismatchRecreates(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	fake.Publish(port)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake, Image: testOtherImage})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	testWantRecreate(t, fake, "seeded-1")

	recreated := testOnlyLabelled(t, fake)
	container, err := fake.Inspect(context.Background(), recreated)
	if err != nil {
		t.Fatalf("inspect recreated container: %v", err)
	}
	if got := container.Labels[testLabelImage]; got != testOtherImage {
		t.Fatalf("recreated image label %q, want the passed ref %q", got, testOtherImage)
	}
	inst, err := state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if inst.Version != testOtherImage {
		t.Fatalf("state version %q, want the passed ref %q", inst.Version, testOtherImage)
	}
}

// Case 9: labels match but the container is stopped -> stop, remove, cold
// start, and the recorded container is never started.
//
// The case line's parenthetical ("the calls contain no start op at all")
// cannot hold against the Fake: Create adds a stopped container and only
// Start publishes its port, so a cold start must start the *fresh* container
// (measured, job 0137's scratch probe). What is pinned here is the pin's
// subject: a single-run container is never restarted, so the recorded one is
// stopped and removed, never started.
func TestUpStoppedContainerRecreates(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", false, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	fake.Publish(port)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	testWantRecreate(t, fake, "seeded-1")
	for _, call := range fake.Calls() {
		if call.Op == "start" && call.ID == "seeded-1" {
			t.Fatalf("the flow started the recorded stopped container: %v", testCallLog(fake.Calls()))
		}
	}
	// The cold start's own container is the one that was started.
	recreated := testOnlyLabelled(t, fake)
	if recreated == "seeded-1" {
		t.Fatalf("the stopped container survived, want a recreate")
	}
	if testCountOp(fake.Calls(), "start") != 1 {
		t.Fatalf("start calls %v, want exactly one (the fresh container)", testCallLog(fake.Calls()))
	}
}

// Pin 1 (job 0162, re-measured for M7 job 0165): the recreate path under the
// default short listing. A stopped recorded container is listed by nerdctl's
// `ps -q` shape — after M7 that is the 12-char prefix of the 64-char stored
// id — and the recreate's stop and remove ids come from Inspect, which
// answers the full stored id, never the listed short one. The case pins exit
// 0, the URL line, the stop/remove/create order and the full id on both
// mutation calls.
func TestUpStoppedShortListedIDRecreateUsesFullID(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, testFullID, false, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: testFullID,
		Backend:     "fake",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	fake.Publish(port)

	// The fixture's facts, measured before the flow runs: the seeded container
	// is stored under the full id and the listed form resolves to it —
	// stopped, labels and port agreeing — so the only disagreement the run can
	// act on is the stopped state.
	listed, err := fake.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("listed containers %v, want exactly one", listed)
	}
	container, err := fake.Inspect(context.Background(), listed[0])
	if err != nil {
		t.Fatalf("inspect the listed id %q: %v", listed[0], err)
	}
	if container.ID != testFullID {
		t.Fatalf("the listed id resolved to %q, want the stored full id %q", container.ID, testFullID)
	}
	if container.Running {
		t.Fatal("the seeded container runs, want the stopped state the recreate path acts on")
	}
	if container.HostPort != port {
		t.Fatalf("seeded container publishes port %d, want %d", container.HostPort, port)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}

	// The recreate order, and both mutation calls carry the full id Inspect
	// answered — not the 12-char id the list handed out.
	testWantRecreate(t, fake, testFullID)
	for _, call := range fake.Calls() {
		if call.Op != "stop" && call.Op != "remove" {
			continue
		}
		if call.ID == testFullID[:12] {
			t.Fatalf("the %s carried the listed 12-char id %q: %v", call.Op, call.ID, testCallLog(fake.Calls()))
		}
		if call.ID != testFullID {
			t.Fatalf("the %s carried id %q, want the recorded full id %q", call.Op, call.ID, testFullID)
		}
	}

	// The recorded container is stopped and removed, never started.
	for _, call := range fake.Calls() {
		if call.Op == "start" && (call.ID == testFullID || call.ID == testFullID[:12]) {
			t.Fatalf("the flow started the recorded container: %v", testCallLog(fake.Calls()))
		}
	}
}

// Case 10: the settings file is written only when its bytes differ.
func TestUpSettingsCompare(t *testing.T) {
	cases := []struct {
		name      string
		disk      []byte
		wantWrite bool
	}{
		{name: "equal bytes are left alone", disk: testEmbeddedSettings, wantWrite: false},
		{name: "differing bytes are overwritten", disk: []byte("use_default_settings: false\n"), wantWrite: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)
			testWriteFile(t, env.settingsPath(), tc.disk, 0o644)
			old := testAgeFile(t, env.settingsPath())

			code, _, stderr := testRunUp(t, UpOptions{Backend: fake})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			settings, err := os.ReadFile(env.settingsPath())
			if err != nil {
				t.Fatalf("read settings: %v", err)
			}
			if !bytes.Equal(settings, testEmbeddedSettings) {
				t.Fatalf("settings file %q, want the embedded bytes", settings)
			}
			if got := testPerm(t, env.settingsPath()); got != 0o644 {
				t.Fatalf("settings file mode %o, want 0644", got)
			}
			moved := !testMtime(t, env.settingsPath()).Equal(old)
			if moved != tc.wantWrite {
				t.Fatalf("settings rewritten = %v, want %v (testMtime %v, was %v)", moved, tc.wantWrite, testMtime(t, env.settingsPath()), old)
			}
		})
	}
}

// testLeadingSpaces is the indentation width of a settings line: the frozen
// file uses spaces only, so a tab counts as zero here and fails the exact
// depth checks below.
func testLeadingSpaces(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

// testKeepOnlyEntries returns the engine names under the
// `use_default_settings > engines > keep_only` block of the given settings
// bytes, in file order. It is deliberately depth-exact rather than
// indentation-blind: `use_default_settings:` must be a top-level mapping key at
// column 0, `engines:` exactly two spaces under it, `keep_only:` exactly four
// spaces under that, and each `- name` entry exactly six spaces. SearXNG
// silently ignores a `keep_only` at any other depth and loads every engine, so
// a wrongly nested list is an error, not a list.
func testKeepOnlyEntries(settings []byte) ([]string, error) {
	lines := strings.Split(string(settings), "\n")

	useLine := -1
	for i, line := range lines {
		if line == "use_default_settings:" {
			useLine = i
			break
		}
	}
	if useLine < 0 {
		return nil, fmt.Errorf("no `use_default_settings:` mapping key at column 0")
	}

	enginesLine := -1
	for i := useLine + 1; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == "engines:" {
			if want := 2; testLeadingSpaces(line) != want {
				return nil, fmt.Errorf("`engines:` is indented %d spaces (line %d), want exactly %d under `use_default_settings:`", testLeadingSpaces(line), i+1, want)
			}
			enginesLine = i
			break
		}
		if testLeadingSpaces(line) == 0 {
			break // another top-level key ends the use_default_settings block
		}
	}
	if enginesLine < 0 {
		return nil, fmt.Errorf("no `engines:` line two spaces under `use_default_settings:`")
	}

	keepLine := -1
	for i := enginesLine + 1; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == "keep_only:" {
			if want := 4; testLeadingSpaces(line) != want {
				return nil, fmt.Errorf("`keep_only:` is indented %d spaces (line %d), want exactly %d under `engines:`", testLeadingSpaces(line), i+1, want)
			}
			keepLine = i
			break
		}
		if testLeadingSpaces(line) <= 2 {
			break // another key at the engines level or above ends its block
		}
	}
	if keepLine < 0 {
		return nil, fmt.Errorf("no `keep_only:` line four spaces under `engines:`")
	}

	var entries []string
	for i := keepLine + 1; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			break // the block has no gaps in the frozen file
		}
		if !strings.HasPrefix(trimmed, "- ") {
			break // the next key closes the block
		}
		if want := 6; testLeadingSpaces(line) != want {
			return nil, fmt.Errorf("keep_only entry %q is indented %d spaces (line %d), want exactly %d", trimmed, testLeadingSpaces(line), i+1, want)
		}
		entries = append(entries, strings.TrimPrefix(line, "      - "))
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("`keep_only:` carries no six-space `- name` entries")
	}
	return entries, nil
}

// testMutateSettings builds a wrong-depth variant of the embedded bytes,
// failing loudly if the anchor is absent so a variant cannot silently become a
// copy of the real file.
func testMutateSettings(t *testing.T, src []byte, old, new string) []byte {
	t.Helper()
	if !bytes.Contains(src, []byte(old)) {
		t.Fatalf("fixture anchor %q is absent; cannot build the wrong-depth variant", old)
	}
	return bytes.Replace(src, []byte(old), []byte(new), 1)
}

// Case (architect job 0173 task 7, D12/D13): the embedded settings bytes carry
// the frozen keep_only working set — all 12 engines measured green live — and
// `use_default_settings` is no longer the bare `true` that loads every engine.
func TestEmbeddedSettingsKeepOnly(t *testing.T) {
	const bareDefault = "use_default_settings: true"
	if bytes.Contains(settingsBytes, []byte(bareDefault)) {
		t.Fatalf("the embedded settings still carry %q; the engines must be pruned through use_default_settings.engines.keep_only", bareDefault)
	}
	if !bytes.Contains(settingsBytes, []byte("keep_only:")) {
		t.Fatal("the embedded settings carry no keep_only list")
	}

	want := []string{
		"google cse",
		"google cse images",
		"github",
		"stackoverflow",
		"superuser",
		"askubuntu",
		"mdn",
		"mankier",
		"brave",
		"brave.images",
		"pexels",
		"wikicommons.images",
	}
	got, err := testKeepOnlyEntries(settingsBytes)
	if err != nil {
		t.Fatalf("the embedded settings put keep_only at the wrong depth: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("keep_only carries %d engines %v, want the measured %d %v", len(got), got, len(want), want)
	}
	carried := make(map[string]bool, len(got))
	for _, name := range got {
		carried[name] = true
	}
	measured := make(map[string]bool, len(want))
	for _, name := range want {
		measured[name] = true
		if !carried[name] {
			t.Fatalf("keep_only omits the measured engine %q (carries %v)", name, got)
		}
	}
	for _, name := range got {
		if !measured[name] {
			t.Fatalf("keep_only carries %q, which is not in the measured working set %v", name, want)
		}
	}

	// The same assertion must reject the list at any other depth: SearXNG
	// ignores a wrongly nested keep_only and loads every engine again.
	wrongDepth := []struct {
		name     string
		settings []byte
	}{
		{
			name:     "keep_only at top level",
			settings: testMutateSettings(t, settingsBytes, "\n    keep_only:\n", "\nkeep_only:\n"),
		},
		{
			name: "keep_only directly under use_default_settings with no engines level",
			settings: testMutateSettings(t,
				testMutateSettings(t, settingsBytes, "\n  engines:\n", "\n"),
				"\n    keep_only:\n", "\n  keep_only:\n"),
		},
		{
			name:     "engines at top level",
			settings: testMutateSettings(t, settingsBytes, "\n  engines:\n", "\nengines:\n"),
		},
		{
			name:     "keep_only only two spaces deep under engines",
			settings: testMutateSettings(t, settingsBytes, "\n    keep_only:\n", "\n  keep_only:\n"),
		},
		{
			name:     "entries one level short at four spaces",
			settings: testMutateSettings(t, settingsBytes, "\n      - google cse\n", "\n    - google cse\n"),
		},
	}
	for _, tc := range wrongDepth {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := testKeepOnlyEntries(tc.settings); err == nil {
				t.Fatalf("wrong-depth settings were accepted: %s yielded %v, want a nesting error", tc.name, got)
			}
		})
	}
}

// Case 11: two 500s then a 200 still exit 0.
func TestUpHealthzFlakyThenReady(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	port := testPortOf(t, s)
	var attempts int32
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&attempts, 1) <= 2 {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
	})
	fake := &runtime.Fake{}
	fake.Publish(port)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	if got := atomic.LoadInt32(&attempts); got < 3 {
		t.Fatalf("healthz saw %d requests, want at least the two failures and the success", got)
	}
}

// Case 12: the readiness ceiling is the caller's context too.
func TestUpReadinessTimeout(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	testWantFailure(t, code, out.String(), errb.String(), 4, "start_failed")

	// A failed up leaves no container.
	testNoLabelled(t, fake)
}

// Case 13: a pull failure is exit 4 pull_failed with nothing created.
func TestUpPullFailure(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("pull", errors.New("registry unreachable"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "pull_failed")
	if creates := testCountOp(fake.Calls(), "create"); creates != 0 {
		t.Fatalf("%d creates after a failed pull, want none: %v", creates, testCallLog(fake.Calls()))
	}
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists after a failed pull (stat err %v)", env.statePath(), err)
	}
}

// Case 14: a create failure is exit 4 start_failed with no state.
func TestUpCreateFailure(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("create", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "start_failed")
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists after a failed create (stat err %v)", env.statePath(), err)
	}
}

// Case 15: the Fake's 409-shaped name conflict is the cold start's create
// failure (task 1 pinned Create's conflict; this is the flow's answer).
func TestUpNameConflict(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	// An unlabelled container already holds the flow's name.
	fake.Seed(runtime.Container{ID: "squatter", Name: testContainerName(), Running: true, HostPort: 0})

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "start_failed")
	if creates := testCountOp(fake.Calls(), "create"); creates != 1 {
		t.Fatalf("%d create attempts, want exactly the one that hit the conflict: %v", creates, testCallLog(fake.Calls()))
	}
	// Nothing the flow created survives.
	testNoLabelled(t, fake)
	if _, err := fake.Inspect(context.Background(), "squatter"); err != nil {
		t.Fatalf("the squatter container is gone: %v", err)
	}
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists after a name conflict (stat err %v)", env.statePath(), err)
	}
}

// Case 16: the lock is blocking — a second up serialises after the first and
// then finds the container healthy, creating nothing.
func TestUpLockSerialises(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	port := testPortOf(t, s)
	gate := make(chan struct{})
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		<-gate
		w.WriteHeader(200)
	})
	fake := &runtime.Fake{}
	fake.Publish(port)

	var firstOut, firstErr bytes.Buffer
	firstDone := make(chan int, 1)
	go func() {
		firstDone <- Up(context.Background(), UpOptions{Backend: fake}, &firstOut, &firstErr)
	}()

	// Wait until the first up is inside its poll, holding the lock.
	testWaitFor(t, "the first up's healthz request", 10*time.Second, func() bool {
		return len(s.Requests()) >= 1
	})

	var secondOut, secondErr bytes.Buffer
	secondDone := make(chan int, 1)
	go func() {
		secondDone <- Up(context.Background(), UpOptions{Backend: fake}, &secondOut, &secondErr)
	}()

	// The second up cannot finish while the first holds the lock.
	select {
	case code := <-secondDone:
		t.Fatalf("the second up returned %d while the first held the lock; stderr %q", code, secondErr.String())
	case <-time.After(300 * time.Millisecond):
	}

	close(gate)
	if code := testAwaitCode(t, "the first up", firstDone, 30*time.Second); code != 0 {
		t.Fatalf("first up exit %d, want 0; stderr %q", code, firstErr.String())
	}
	if code := testAwaitCode(t, "the second up", secondDone, 30*time.Second); code != 0 {
		t.Fatalf("second up exit %d, want 0; stderr %q", code, secondErr.String())
	}
	if firstOut.String() != testUrlFor(port)+"\n" {
		t.Fatalf("first up stdout %q, want the URL line", firstOut.String())
	}
	if secondOut.String() != testUrlFor(port)+"\n" {
		t.Fatalf("second up stdout %q, want the URL line", secondOut.String())
	}

	// One container for both: the second run only inspected.
	calls := fake.Calls()
	if creates := testCountOp(calls, "create"); creates != 1 {
		t.Fatalf("%d creates across both runs, want one: %v", creates, testCallLog(calls))
	}
	for _, call := range calls {
		if call.Op == "stop" || call.Op == "remove" {
			t.Fatalf("a mutation the second run should not need: %v", testCallLog(calls))
		}
	}
}

// Case 17: a running but unhealthy container is recreated, and when the fresh
// one also fails the poll the flow ends 4 start_failed with no container left.
func TestUpUnhealthyRecreates(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	fake.Publish(port)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	testWantFailure(t, code, out.String(), errb.String(), 4, "start_failed")

	// The unhealthy container went first, then the fresh one was created and
	// also removed: nothing is left under the label.
	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:seeded-1")
	remove := testIndexOf(log, "remove:seeded-1")
	create := testIndexOf(log, "create:"+testContainerName())
	if stop < 0 || remove < 0 || create < 0 || !(stop < remove && remove < create) {
		t.Fatalf("call log %v, want stop/remove of the seeded container before the create", log)
	}
	testNoLabelled(t, fake)
}

// The stderr shape pin: whatever fails, the error is the single-line JSON
// object of DESIGN §3, and the text around it (pull progress) stays text.
func TestUpErrorsAreJSONObjects(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T) (code int, stdout, stderr string)
		code string
	}{
		{
			name: "pull progress then a create failure",
			run: func(t *testing.T) (int, string, string) {
				testNewInstanceEnv(t)
				s := testStartHealthz(t)
				port := testPortOf(t, s)
				fake := &runtime.Fake{}
				fake.Publish(port)
				fake.Fail("create", errors.New("engine said no"))
				return testRunUp(t, UpOptions{Backend: fake})
			},
			code: "start_failed",
		},
		{
			name: "adoption refused",
			run: func(t *testing.T) (int, string, string) {
				testNewInstanceEnv(t)
				fake := &runtime.Fake{}
				testSeedBlip(t, fake, "orphan-1", true, 41000, testDefaultImage, testSettingsSHA256())
				return testRunUp(t, UpOptions{Backend: fake})
			},
			code: "adopt_refused",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := tc.run(t)
			if code == 0 {
				t.Fatalf("exit 0, want a failure carrying %q", tc.code)
			}
			gotCode, message := testStderrError(t, stderr)
			if gotCode != tc.code {
				t.Fatalf("error code %q, want %q; stderr %q", gotCode, tc.code, stderr)
			}
			if message == "" {
				t.Fatalf("error object %q carries no message", stderr)
			}
			// Nothing but the error object's line may look like JSON, and the
			// object is the last line.
			lines := testStderrLines(stderr)
			for _, line := range lines[:len(lines)-1] {
				if strings.HasPrefix(line, "{") {
					t.Fatalf("a non-final stderr line is JSON: %q", line)
				}
			}
			if !strings.HasPrefix(lines[len(lines)-1], "{") {
				t.Fatalf("the error object is not stderr's last line: %q", stderr)
			}
		})
	}
}

// Pin 1 (job 0140): cleanup is best-effort. The readiness-failure cleanup's
// stop failing must not skip the remove: a stop that returns before the
// remove leaves a labelled container with no state record, and the next up
// refuses it as adopt_refused.
func TestUpCleanupBestEffort(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("stop", errors.New("engine said no"))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	testWantFailure(t, code, out.String(), errb.String(), 4, "start_failed")

	// The stop was attempted and is the one the injection failed; the remove
	// must happen anyway.
	calls := fake.Calls()
	if stops := testCountOp(calls, "stop"); stops != 1 {
		t.Fatalf("%d stop calls, want the cleanup's single one: %v", stops, testCallLog(calls))
	}
	// A failed up leaves no container.
	testNoLabelled(t, fake)
}

// testCtxGuardBackend is a runtime.Backend that answers an already-cancelled
// or expired context before the call for the two cleanup ops, the way a real
// engine client does, and forwards every other op to the Fake untouched. The
// Fake ignores ctx, so the guard is the only way the suite can express a
// backend that honours it.
type testCtxGuardBackend struct {
	backend runtime.Backend
}

func (b testCtxGuardBackend) Name() string { return b.backend.Name() }

func (b testCtxGuardBackend) ListByLabel(ctx context.Context, key, value string) ([]string, error) {
	return b.backend.ListByLabel(ctx, key, value)
}

func (b testCtxGuardBackend) Inspect(ctx context.Context, id string) (runtime.Container, error) {
	return b.backend.Inspect(ctx, id)
}

func (b testCtxGuardBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	return b.backend.Pull(ctx, image, progress)
}

func (b testCtxGuardBackend) Create(ctx context.Context, spec runtime.Spec) (string, error) {
	return b.backend.Create(ctx, spec)
}

func (b testCtxGuardBackend) Start(ctx context.Context, id string) error {
	return b.backend.Start(ctx, id)
}

// Stop and Remove are the cleanup ops the guard covers: a dead caller context
// fails them before the Fake ever sees them.
func (b testCtxGuardBackend) Stop(ctx context.Context, id string, seconds int) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("fake: stop %s: %w", id, err)
	}
	return b.backend.Stop(ctx, id, seconds)
}

func (b testCtxGuardBackend) Remove(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("fake: remove %s: %w", id, err)
	}
	return b.backend.Remove(ctx, id)
}

// Pin 2 (job 0140): the readiness-failure cleanup survives a cancelled caller
// context. The cleanup runs on the caller's ctx, which is dead by the time the
// poll gives up, so a backend that honours ctx fails both the stop and the
// remove and the started container is left labelled. The flow must clean up on
// a context the cancellation does not reach (context.WithoutCancel-shaped).
func TestUpCleanupSurvivesCancelledContext(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: testCtxGuardBackend{backend: fake}}, &out, &errb)
	testWantFailure(t, code, out.String(), errb.String(), 4, "start_failed")

	// The caller's context is dead, so the Fake saw neither stop nor remove:
	// nothing but a cancellation-free cleanup context can reach them.
	if err := ctx.Err(); err == nil {
		t.Fatal("the failed up returned with the caller's context still live")
	}
	// A failed up leaves no container, even for a backend that honours ctx.
	testNoLabelled(t, fake)
}

// Pin 3 (job 0140): the settings file's 0644 is enforced on rewrite, not only
// at create. os.WriteFile's mode applies only when the file is created, so a
// pre-existing 0600 file rewritten on a byte difference would stay 0600.
func TestUpSettingsModeOnRewrite(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	// Differing bytes at 0600: the cold start rewrites the file.
	testWriteFile(t, env.settingsPath(), []byte("use_default_settings: false\n"), 0o600)
	if got := testPerm(t, env.settingsPath()); got != 0o600 {
		t.Fatalf("seeded settings mode %o, want 0600", got)
	}

	code, _, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	settings, err := os.ReadFile(env.settingsPath())
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !bytes.Equal(settings, testEmbeddedSettings) {
		t.Fatalf("settings file %q, want the embedded bytes", settings)
	}
	// The mode the rewrite owes the file, not the mode create-time handed out.
	if got := testPerm(t, env.settingsPath()); got != 0o644 {
		t.Fatalf("settings file mode %o, want 0644", got)
	}
}

// Pin 4 (job 0140): a stopped container's vanished port is a recreate, not a
// state mismatch. A real daemon reports no HostPort for a stopped container,
// so comparing the state url port before the Running check would answer exit 5
// where §9 pins stop/remove/cold start.
func TestUpStoppedVanishedPortRecreates(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	// A stopped container whose port reads 0, labels matching, and a state
	// record that still names the port it published while it ran.
	testSeedBlip(t, fake, "seeded-1", false, 0, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	fake.Publish(port)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	testWantRecreate(t, fake, "seeded-1")
	recreated := testOnlyLabelled(t, fake)
	if recreated == "seeded-1" {
		t.Fatal("the stopped container survived, want a recreate")
	}
}

// Pin 5 (job 0140): the registered settings_write code, at a cold start whose
// settings path cannot be written. A directory where settings.yml belongs
// makes the read fail with something other than ErrNotExist, so the write is
// refused before the pull and the create.
func TestUpSettingsWriteFails(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	if err := os.MkdirAll(env.settingsPath(), 0o755); err != nil {
		t.Fatalf("create %s as a directory: %v", env.settingsPath(), err)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 5, "settings_write")
	if pulls := testCountOp(fake.Calls(), "pull"); pulls != 0 {
		t.Fatalf("%d pulls, want none: the settings write precedes them: %v", pulls, testCallLog(fake.Calls()))
	}
	if creates := testCountOp(fake.Calls(), "create"); creates != 0 {
		t.Fatalf("%d creates, want none: the settings write precedes them: %v", creates, testCallLog(fake.Calls()))
	}
}

// Pin 1 (job 0144): a post-start inspect failure cleans up the container it
// already started. Start succeeds and the read-back Inspect fails; the
// started container must be stopped before it is removed, because a real
// daemon answers the remove of a running container with a 409 and the
// container would then leak to the next up as adopt_refused.
func TestUpPostStartInspectFailureCleansUp(t *testing.T) {
	testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("inspect", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "runtime_error")

	// The container the flow created and started, from the Fake's own log:
	// Start is the only call that carries its generated id.
	calls := fake.Calls()
	log := testCallLog(calls)
	started := ""
	starts := 0
	for _, call := range calls {
		if call.Op == "start" {
			started, starts = call.ID, starts+1
		}
	}
	if starts != 1 {
		t.Fatalf("%d start calls, want the cold start's single one: %v", starts, log)
	}

	// The started container was stopped and then removed, in that order.
	stop := testIndexOf(log, "stop:"+started)
	remove := testIndexOf(log, "remove:"+started)
	if stop < 0 || remove < 0 {
		t.Fatalf("call log %v, want a stop and a remove of the started container %s", log, started)
	}
	if stop > remove {
		t.Fatalf("call log %v, want the stop of %s before its remove", log, started)
	}

	// A failed up leaves no container.
	testNoLabelled(t, fake)
}

// Pin 2 (job 0144): an unparseable state url behind the Running gate. A
// running container whose labels agree and whose state url names no port is
// exit 5 state_mismatch with no mutation; the same container stopped with the
// port a real daemon reports (0) is a recreate, not a mismatch.
func TestUpUnparseableStateURL(t *testing.T) {
	cases := []struct {
		name     string
		running  bool
		hostPort int
	}{
		{name: "running container", running: true, hostPort: 41000},
		{name: "stopped container with no published port", running: false, hostPort: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "seeded-1", tc.running, tc.hostPort, testDefaultImage, testSettingsSHA256())
			testWriteState(t, env.statePath(), state.Instance{
				URL:         "not-a-url",
				ContainerID: "seeded-1",
				Backend:     "fake",
				Version:     testDefaultImage,
			})
			fake.Publish(port)

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			if tc.running {
				// No port can be read from the state url, so a running
				// container cannot be verified.
				testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
				testWantNoMutations(t, fake)
				return
			}

			// Stopped: the state url's port is not compared, so the flow
			// recreates instead of refusing the record.
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			if stdout != testUrlFor(port)+"\n" {
				t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
			}
			testWantRecreate(t, fake, "seeded-1")
		})
	}
}

// Pin 3 (job 0144): a cleanup whose stop and remove both fail is not silent.
// The only JSON object on stderr is the start_failed error, every other line
// is plain text, and a plain-text line after that object names the labelled
// container the failed up left behind. That line must come from the failed
// cleanup itself, not from the earlier "starting container" notice, so a line
// before the error object does not satisfy the pin — against the current tree
// (silent cleanup) this case is red.
func TestUpCleanupFailureNamesLeftover(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("stop", errors.New("engine said no"))
	fake.Fail("remove", errors.New("engine said no"))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	stderr := errb.String()
	testWantFailure(t, code, out.String(), stderr, 4, "start_failed")

	// Decode every stderr line: exactly one is a JSON object, the rest are
	// plain text. Remember where the object sits: cleanup's own line comes
	// after it, and the earlier pull/starting notices do not count.
	lines := testStderrLines(stderr)
	objects := 0
	objectAt := -1
	for i, line := range lines {
		var object map[string]any
		if err := json.Unmarshal([]byte(line), &object); err == nil {
			objects++
			objectAt = i
		}
	}
	if objects != 1 {
		t.Fatalf("stderr carries %d JSON objects, want exactly one: %q", objects, stderr)
	}

	// Both cleanup ops failed, so the created container is still there, and
	// a plain-text line after the error object must name it.
	leftover := testOnlyLabelled(t, fake)
	named := false
	for _, line := range lines[objectAt+1:] {
		if strings.Contains(line, leftover) {
			named = true
		}
	}
	if !named {
		t.Fatalf("no plain-text stderr line after the error object names the leftover container %s; stderr %q", leftover, stderr)
	}
}

// testAfterObjectLines splits stderr into its lines and returns those after
// the single-line JSON error object, which must be present exactly once. It is
// the "after the object" shape pins 1–3 of job 0147 assert on: a plain-text
// line there comes from the failed cleanup, not from the flow's earlier pull,
// create and start notices.
func testAfterObjectLines(t *testing.T, stderr string) []string {
	t.Helper()
	lines := testStderrLines(stderr)
	objects := 0
	objectAt := -1
	for i, line := range lines {
		var object map[string]any
		if err := json.Unmarshal([]byte(line), &object); err == nil {
			objects++
			objectAt = i
		}
	}
	if objects != 1 {
		t.Fatalf("stderr carries %d JSON objects, want exactly one: %q", objects, stderr)
	}
	return lines[objectAt+1:]
}

// testCreatedID returns the id of the container the flow created and started,
// from the Fake's own log: Start is the only call the flow makes that carries
// the generated id.
func testCreatedID(t *testing.T, f *runtime.Fake) string {
	t.Helper()
	calls := f.Calls()
	created := ""
	for _, call := range calls {
		if call.Op == "start" {
			created = call.ID
		}
	}
	if created == "" {
		t.Fatalf("call log %v carries no start of the created container", testCallLog(calls))
	}
	return created
}

// Pin 1 (job 0147): a cold start whose Start fails names the container its
// refused removal left behind. Start answers an error, so that path removes
// the created container quietly, with no stop; when the removal is refused
// too, a labelled container survives with no state record and the next up
// answers adopt_refused with no hint of it. The failure is the single
// start_failed object, and a plain-text line after it names the leftover —
// the same after-the-object shape pin 3 of job 0144 pins for the cleanup
// path. Against the current tree (removeQuietly, silent) this case is red.
func TestUpStartFailureNamesLeftover(t *testing.T) {
	testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("start", errors.New("engine said no"))
	fake.Fail("remove", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "start_failed")

	// The created container is still there under the label: the refused
	// remove left it, and it is the container the flow started.
	created := testCreatedID(t, fake)
	if leftover := testOnlyLabelled(t, fake); leftover != created {
		t.Fatalf("labelled container %s, want the created %s", leftover, created)
	}

	// A plain-text line after the error object names it, so the next up's
	// adopt_refused is traceable to this failure.
	named := false
	for _, line := range testAfterObjectLines(t, stderr) {
		if strings.Contains(line, created) {
			named = true
		}
	}
	if !named {
		t.Fatalf("no plain-text stderr line after the error object names the leftover container %s; stderr %q", created, stderr)
	}
}

// Pin 2 (job 0147): the leftover line is truthful. The flow records a
// leftover on any non-NotFound cleanup error and never clears it, so a
// cleanup whose remove did remove the container still claims it "may have
// been left behind". Rows 2a and 2b pin one cleanup composition's stderr
// shape each: exit 4 with the row's code, nothing left under the label, and no
// line after the error object naming the created container — a container the
// remove did remove is not a leftover.
//
// Row 2c is already-gone tolerance: the stop and the remove both answer
// NotFound, so neither reports a notice and nothing is named as a leftover.
// The injected errors fire before the Fake mutates its state, so the created
// container stays labelled as a fixture artefact; the row asserts the stderr
// silence, not the label.
func TestUpCleanupLeftoverIsTruthful(t *testing.T) {
	cases := []struct {
		name       string
		healthz    int
		fail       map[string]error
		code       string
		wantNotice []string // cleanup notices, %s the created id
		// skipLabel drops the labelled-container assertion for a row whose
		// fixture cannot produce the case's container state through the Fake.
		skipLabel bool
		// forbidAfter, when set, replaces the created-id check: no line after
		// the error object may carry any of these cleanup words.
		forbidAfter []string
	}{
		{
			// The poll gives up, the stop fails and the remove succeeds:
			// the container is gone, so no leftover line may follow.
			name:    "stop fails, remove succeeds",
			healthz: 500,
			fail:    map[string]error{"stop": errors.New("engine said no")},
			code:    "start_failed",
		},
		{
			// Post-start inspect fails and both cleanup ops succeed: the
			// stopped and removed notices are the whole cleanup report.
			name:       "post-start inspect fails, stop and remove succeed",
			healthz:    200,
			fail:       map[string]error{"inspect": errors.New("engine said no")},
			code:       "runtime_error",
			wantNotice: []string{"blip: stopped container %s", "blip: removed container %s"},
		},
		{
			// The poll gives up and both cleanup ops answer NotFound: the
			// container is already gone, so no stopped, removed or leftover
			// line may follow the error object.
			name:    "stop and remove answer NotFound",
			healthz: 500,
			fail: map[string]error{
				"stop":   fmt.Errorf("fake: stop: %w", runtime.NotFound),
				"remove": fmt.Errorf("fake: remove: %w", runtime.NotFound),
			},
			code:        "start_failed",
			skipLabel:   true,
			forbidAfter: []string{"stopped", "removed", "left behind"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testNewInstanceEnv(t)
			s := testutil.Start(t)
			s.RespondHealthz(tc.healthz)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)
			for op, err := range tc.fail {
				fake.Fail(op, err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			var out, errb bytes.Buffer
			code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
			stderr := errb.String()
			testWantFailure(t, code, out.String(), stderr, 4, tc.code)

			created := testCreatedID(t, fake)
			for _, format := range tc.wantNotice {
				if want := fmt.Sprintf(format, created); !testHasLine(stderr, want) {
					t.Fatalf("stderr %q lacks the notice %q", stderr, want)
				}
			}

			// No plain-text line after the error object names the container:
			// whatever the cleanup did, it did not leave one behind. A row
			// with forbidAfter asserts the words directly instead, since its
			// fixture never removes the container.
			for _, line := range testAfterObjectLines(t, stderr) {
				if len(tc.forbidAfter) > 0 {
					for _, word := range tc.forbidAfter {
						if strings.Contains(line, word) {
							t.Fatalf("a plain-text line after the error object reports %q: %q; stderr %q", word, line, stderr)
						}
					}
					continue
				}
				if strings.Contains(line, created) {
					t.Fatalf("a plain-text line after the error object names container %s: %q; stderr %q", created, line, stderr)
				}
			}

			// And nothing carries the label afterwards.
			if !tc.skipLabel {
				testNoLabelled(t, fake)
			}
		})
	}
}

// Pin (follow-up to review 0149): the post-start inspect-failure site names
// the container its refused removal left behind, the way the readiness-poll
// and Start-failure sites do. Start succeeds, the read-back Inspect fails, the
// stop succeeds and the remove is refused: the failure is the single
// runtime_error object, the created container survives under the label, and a
// plain-text line after the error object names it.
func TestUpInspectFailureNamesLeftover(t *testing.T) {
	testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("inspect", errors.New("engine said no"))
	fake.Fail("remove", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "runtime_error")

	// The refused remove left the created container behind under the label.
	created := testCreatedID(t, fake)
	if leftover := testOnlyLabelled(t, fake); leftover != created {
		t.Fatalf("labelled container %s, want the created %s", leftover, created)
	}

	// A plain-text line after the error object names it, so the next up's
	// adopt_refused is traceable to this failure.
	named := false
	for _, line := range testAfterObjectLines(t, stderr) {
		if strings.Contains(line, created) {
			named = true
		}
	}
	if !named {
		t.Fatalf("no plain-text stderr line after the error object names the leftover container %s; stderr %q", created, stderr)
	}
}

// Pin 3 (job 0147): a healthz that accepts the connection and never answers
// is bounded by the caller's deadline, not by the 2 s attempt budget. The
// attempt clamp takes the earlier of its own budget and the remaining
// ceiling, and the caller's context is the attempt's parent, so a ~1 s
// deadline ends the poll at ~1 s; the cleanup then stops and removes the
// container it already started.
func TestUpHangingHealthzHonoursCallerDeadline(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	// The handler parks and never answers. It is released at cleanup, before
	// the server's own Close, which waits for every handler to return.
	gate := make(chan struct{})
	t.Cleanup(func() { close(gate) })
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		<-gate
	})
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	began := time.Now()
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	elapsed := time.Since(began)
	testWantFailure(t, code, out.String(), errb.String(), 4, "start_failed")

	if elapsed > 1500*time.Millisecond {
		t.Fatalf("up took %v with a 1s caller deadline, want under 1.5s: the hanging attempt is not bounded by the caller", elapsed)
	}

	// The started container was stopped and then removed afterwards.
	created := testCreatedID(t, fake)
	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:"+created)
	remove := testIndexOf(log, "remove:"+created)
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of %s before its remove", log, created)
	}
	testNoLabelled(t, fake)
}

// testRunDown runs Down with a background context and returns its exit code
// and both streams.
func testRunDown(t *testing.T, opts DownOptions) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Down(context.Background(), opts, &out, &errb)
	return code, out.String(), errb.String()
}

// testWantDownFailure asserts a failed `down`: the exit code, nothing on
// stdout, and exactly one stderr error object carrying code.
func testWantDownFailure(t *testing.T, got int, stdout, stderr string, exit int, code string) string {
	t.Helper()
	if got != exit {
		t.Fatalf("exit %d, want %d; stdout %q; stderr %q", got, exit, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("a failed down printed to stdout: %q", stdout)
	}
	gotCode, message := testStderrError(t, stderr)
	if gotCode != code {
		t.Fatalf("error code %q, want %q; stderr %q", gotCode, code, stderr)
	}
	return message
}

// testWantPlainMutationLine asserts stderr carries a plain-text line naming id
// and the mutation verb. It does not pin the wording beyond that: the case
// requires a plain-text mutation line, not one exact sentence.
func testWantPlainMutationLine(t *testing.T, stderr, id, verb string) {
	t.Helper()
	for _, line := range testStderrLines(stderr) {
		if strings.HasPrefix(line, "{") {
			continue
		}
		if strings.Contains(line, id) && strings.Contains(strings.ToLower(line), verb) {
			return
		}
	}
	t.Fatalf("stderr %q carries no plain-text line naming container %s and %q", stderr, id, verb)
}

// testWantNoJSONOnStderr asserts a successful command wrote no error object.
func testWantNoJSONOnStderr(t *testing.T, stderr string) {
	t.Helper()
	for _, line := range testStderrLines(stderr) {
		if strings.HasPrefix(line, "{") {
			t.Fatalf("a successful command wrote a JSON line to stderr: %q", stderr)
		}
	}
}

// testStopSeconds is the Seconds argument of the stop call for id.
func testStopSeconds(t *testing.T, f *runtime.Fake, id string) int {
	t.Helper()
	for _, call := range f.Calls() {
		if call.Op == "stop" && call.ID == id {
			return call.Seconds
		}
	}
	t.Fatalf("no stop call for %s in %v", id, testCallLog(f.Calls()))
	return 0
}

// testDownSeeded is the common down fixture: one seeded blip container plus
// the state record that names it.
func testDownSeeded(t *testing.T, env testInstanceEnv, f *runtime.Fake, id string, port int) {
	t.Helper()
	testSeedBlip(t, f, id, true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: id,
		Backend:     "fake",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
}

// Case 1: a seeded container and its state record -> stop with -t 5, remove,
// delete the state file, exit 0, empty stdout, plain-text mutation lines.
func TestDownStopsRemovesAndDeletesState(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testDownSeeded(t, env, fake, "seeded-1", 41000)

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout %q, want empty", stdout)
	}

	// stop(seeded-1) before remove(seeded-1).
	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:seeded-1")
	remove := testIndexOf(log, "remove:seeded-1")
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of seeded-1 before its remove", log)
	}
	if got := testStopSeconds(t, fake, "seeded-1"); got != 5 {
		t.Fatalf("stop timeout %d, want 5", got)
	}

	// The state file is gone and nothing carries the label.
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists (stat err %v)", env.statePath(), err)
	}
	testNoLabelled(t, fake)

	// The mutation report is plain text, one line per action.
	testWantNoJSONOnStderr(t, stderr)
	testWantPlainMutationLine(t, stderr, "seeded-1", "stop")
	testWantPlainMutationLine(t, stderr, "seeded-1", "remove")
}

// Case 2: a second labelled leftover from a crashed run is swept too.
func TestDownSweepsLeftoverContainers(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testDownSeeded(t, env, fake, "seeded-1", 41000)
	testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout %q, want empty", stdout)
	}

	log := testCallLog(fake.Calls())
	for _, id := range []string{"seeded-1", "leftover-2"} {
		stop := testIndexOf(log, "stop:"+id)
		remove := testIndexOf(log, "remove:"+id)
		if stop < 0 || remove < 0 || stop > remove {
			t.Fatalf("call log %v, want a stop of %s before its remove", log, id)
		}
		if got := testStopSeconds(t, fake, id); got != 5 {
			t.Fatalf("stop timeout for %s is %d, want 5", id, got)
		}
	}
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists (stat err %v)", env.statePath(), err)
	}
	testNoLabelled(t, fake)
	testWantNoJSONOnStderr(t, stderr)
}

// Review (work/0169) uncovered case: down with no state record and one
// labelled container seeded under the 64-char id a daemon stores. The sweep's
// only source of ids is the label list, which answers the 12-char prefix
// `nerdctl ps -q` lists, and the sweep hands that id straight to Stop and
// Remove. A real nerdctl resolves the abbreviation for every operation, the way
// the Fake's Inspect already does, so the container is stopped, removed, named
// in both mutation lines and gone afterwards.
//
// The case is red against a Fake whose Stop and Remove look up the exact key
// only: both answer NotFound, down swallows it as "already gone", and the
// container survives with exit 0 and no line. The pin is the observable
// outcome — exit 0, both mutation lines, container gone — not Fake internals.
func TestDownSweepsLabelledShortListedID(t *testing.T) {
	testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, testFullID, true, 41000, testDefaultImage, testSettingsSHA256())

	// The fixture's facts, measured before the flow runs: the stored id is the
	// 64-char id, running and labelled, and the sweep's list answers its 12-char
	// prefix — the abbreviation the mutations carry.
	if len(testFullID) != 64 {
		t.Fatalf("stored id %q is %d chars, want the 64-char id the case names", testFullID, len(testFullID))
	}
	listed, err := fake.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(listed) != 1 || listed[0] != testFullID[:12] {
		t.Fatalf("listed containers %v, want the single 12-char prefix %q of the seeded %q", listed, testFullID[:12], testFullID)
	}
	seeded, err := fake.Inspect(context.Background(), testFullID)
	if err != nil {
		t.Fatalf("inspect the seeded full id %q: %v", testFullID, err)
	}
	if seeded.ID != testFullID || !seeded.Running {
		t.Fatalf("seeded container %+v, want the stored %q running", seeded, testFullID)
	}

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout %q, want empty", stdout)
	}

	// The flow carries the listed id into both mutations, stop before remove,
	// with down's 5 s stop timeout.
	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:"+testFullID[:12])
	remove := testIndexOf(log, "remove:"+testFullID[:12])
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of the listed id %q before its remove", log, testFullID[:12])
	}
	if got := testStopSeconds(t, fake, testFullID[:12]); got != 5 {
		t.Fatalf("stop timeout %d, want 5", got)
	}

	// One plain-text line per mutation, naming the id the mutation carried.
	testWantNoJSONOnStderr(t, stderr)
	for _, want := range []string{"stopped container " + testFullID[:12], "removed container " + testFullID[:12]} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr %q does not carry %q", stderr, want)
		}
	}

	// The abbreviation resolved to the stored container: it is gone from the
	// Fake under its full id, and nothing carries the label.
	if _, err := fake.Inspect(context.Background(), testFullID); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("inspect the seeded full id %q after down: err %v, want NotFound (the container should be gone)", testFullID, err)
	}
	testNoLabelled(t, fake)
}

// Case 3: NotFound is tolerated at every step.
func TestDownToleratesNotFound(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, env testInstanceEnv, fake *runtime.Fake)
	}{
		{
			// The state names an id the backend does not know.
			name: "recorded id unknown to the backend",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake) {
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(41000),
					ContainerID: "gone-1",
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			},
		},
		{
			// Inspect answers NotFound; the record's container is treated as
			// already gone.
			name: "inspect answers NotFound",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake) {
				testDownSeeded(t, env, fake, "seeded-1", 41000)
				fake.Fail("inspect", fmt.Errorf("fake: inspect: %w", runtime.NotFound))
			},
		},
		{
			// Stopping and removing the recorded container both answer
			// NotFound.
			name: "stop and remove answer NotFound",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake) {
				testDownSeeded(t, env, fake, "seeded-1", 41000)
				fake.Fail("stop", fmt.Errorf("fake: stop: %w", runtime.NotFound))
				fake.Fail("remove", fmt.Errorf("fake: remove: %w", runtime.NotFound))
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			fake := &runtime.Fake{}
			tc.setup(t, env, fake)

			code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			if stdout != "" {
				t.Fatalf("stdout %q, want empty", stdout)
			}
			testWantNoJSONOnStderr(t, stderr)
			if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("state file %s still exists (stat err %v)", env.statePath(), err)
			}
		})
	}
}

// Case 4: no state and no containers is success.
func TestDownNothingToDo(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout %q, want empty", stdout)
	}
	testWantNoJSONOnStderr(t, stderr)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists (stat err %v)", env.statePath(), err)
	}
	testNoLabelled(t, fake)
	for _, call := range fake.Calls() {
		switch call.Op {
		case "create", "start", "stop", "remove":
			t.Fatalf("an empty down mutated: %v", testCallLog(fake.Calls()))
		}
	}
}

// Case 5: a malformed state file is deleted and does not stop the label sweep.
func TestDownMalformedStateStillSweeps(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())
	testWriteFile(t, env.statePath(), []byte("{"), 0o600)

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout %q, want empty", stdout)
	}
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("malformed state file %s still exists (stat err %v)", env.statePath(), err)
	}

	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:leftover-1")
	remove := testIndexOf(log, "remove:leftover-1")
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want the labelled leftover stopped and removed", log)
	}
	testNoLabelled(t, fake)
	testWantNoJSONOnStderr(t, stderr)
}

// Case 6: a backend operation failing mid-sweep is exit 4 runtime_error.
func TestDownBackendFailureIsRuntimeError(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testDownSeeded(t, env, fake, "seeded-1", 41000)
	fake.Fail("remove", errors.New("engine said no"))

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	testWantDownFailure(t, code, stdout, stderr, 4, "runtime_error")
}

// Review case 1: two labelled containers and no state record. A stop failure
// on the first must not stop the cleaner: both containers are stopped and
// removed (four mutation calls), and the run still reports the first failure
// exactly once. NotFound tolerance is unchanged (TestDownToleratesNotFound).
func TestDownSweepBestEffortAcrossContainers(t *testing.T) {
	testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())
	testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())
	fake.Fail("stop", errors.New("engine said no"))

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	message := testWantDownFailure(t, code, stdout, stderr, 4, "runtime_error")
	if !strings.Contains(message, "leftover-1") {
		t.Fatalf("error message %q does not report the first failure (leftover-1's stop)", message)
	}

	// Both containers are attempted: a stop and a remove each, in that order.
	calls := fake.Calls()
	if got := testCountOp(calls, "stop"); got != 2 {
		t.Fatalf("stop calls %d, want 2 for two labelled containers; calls %v", got, testCallLog(calls))
	}
	if got := testCountOp(calls, "remove"); got != 2 {
		t.Fatalf("remove calls %d, want 2 for two labelled containers; calls %v", got, testCallLog(calls))
	}
	log := testCallLog(calls)
	for _, id := range []string{"leftover-1", "leftover-2"} {
		stop := testIndexOf(log, "stop:"+id)
		remove := testIndexOf(log, "remove:"+id)
		if stop < 0 || remove < 0 || stop > remove {
			t.Fatalf("call log %v, want a stop of %s before its remove", log, id)
		}
	}
}

// Review case 2: a recorded container whose stop fails still gets the record
// deleted and the label sweep run. The leftover's own failing stop is
// attempted, and the first failure is the one reported.
func TestDownRecordedFailureStillCleans(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testDownSeeded(t, env, fake, "seeded-1", 41000)
	testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())
	fake.Fail("stop", errors.New("engine said no"))

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	testWantDownFailure(t, code, stdout, stderr, 4, "runtime_error")

	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists after a failed stop (stat err %v)", env.statePath(), err)
	}
	log := testCallLog(fake.Calls())
	recorded := testIndexOf(log, "stop:seeded-1")
	leftover := testIndexOf(log, "stop:leftover-2")
	if recorded < 0 || leftover < 0 || recorded > leftover {
		t.Fatalf("call log %v, want the recorded container's stop before the leftover's attempted stop", log)
	}
}

// Review case 1: the state path is a non-empty directory, so the record cannot
// be read (no container is named) and cannot be deleted either. The read
// failure is ignored, the label sweep still stops and removes the labelled
// container, and the delete failure is what the run reports: exit 4
// runtime_error naming the state path, one JSON object, empty stdout.
func TestDownStateRemoveFailureStillSweeps(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())

	// instance.json is a directory holding one file: state.Load reads nothing
	// usable, and os.Remove answers ENOTEMPTY.
	if err := os.MkdirAll(env.statePath(), 0o700); err != nil {
		t.Fatalf("create %s as a directory: %v", env.statePath(), err)
	}
	testWriteFile(t, filepath.Join(env.statePath(), "keep.json"), []byte("{}\n"), 0o600)

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	message := testWantDownFailure(t, code, stdout, stderr, 4, "runtime_error")
	if want := "remove " + env.statePath(); !strings.Contains(message, want) {
		t.Fatalf("error message %q does not carry %q", message, want)
	}

	// The unreadable record did not stop the sweep.
	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:leftover-1")
	remove := testIndexOf(log, "remove:leftover-1")
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want the labelled leftover stopped and removed", log)
	}
	testNoLabelled(t, fake)
}

// Review cases 3 and 5 composed: the recorded container and a labelled
// leftover are both present and every stop fails. The first failure (the
// recorded container's stop) is the one reported, but the sweep still runs:
// the leftover's stop is attempted, its remove succeeds, the state file is
// deleted, and the run is exit 4 runtime_error with one JSON object and empty
// stdout.
func TestDownFirstFailureWinsAndSweepContinues(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testDownSeeded(t, env, fake, "seeded-1", 41000)
	testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())
	fake.Fail("stop", errors.New("engine said no"))

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	message := testWantDownFailure(t, code, stdout, stderr, 4, "runtime_error")
	if want := "stop container seeded-1"; !strings.Contains(message, want) {
		t.Fatalf("error message %q does not report the first failure as %q", message, want)
	}

	// The record is deleted even though its container was not stopped.
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists after a failed stop (stat err %v)", env.statePath(), err)
	}

	// Both containers are attempted, stop before remove each, and both removes
	// succeed — the leftover's stop failing does not skip its remove.
	calls := fake.Calls()
	if got := testCountOp(calls, "stop"); got != 2 {
		t.Fatalf("stop calls %d, want 2 for the recorded container and the leftover; calls %v", got, testCallLog(calls))
	}
	if got := testCountOp(calls, "remove"); got != 2 {
		t.Fatalf("remove calls %d, want 2 for the recorded container and the leftover; calls %v", got, testCallLog(calls))
	}
	log := testCallLog(calls)
	for _, id := range []string{"seeded-1", "leftover-2"} {
		stop := testIndexOf(log, "stop:"+id)
		remove := testIndexOf(log, "remove:"+id)
		if stop < 0 || remove < 0 || stop > remove {
			t.Fatalf("call log %v, want a stop of %s before its remove", log, id)
		}
	}
	testNoLabelled(t, fake)
}

// Case 7: the lock is blocking — a second down serialises behind a first and
// then completes.
func TestDownLockSerialises(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testDownSeeded(t, env, fake, "seeded-1", 41000)
	gated := &testFirstCallGateBackend{
		Backend: fake,
		entered: make(chan struct{}),
		gate:    make(chan struct{}),
	}

	var firstOut, firstErr bytes.Buffer
	firstDone := make(chan int, 1)
	go func() {
		firstDone <- Down(context.Background(), DownOptions{Backend: gated}, &firstOut, &firstErr)
	}()

	// Wait until the first down is inside its first backend call, holding the
	// lock.
	select {
	case <-gated.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the first down never reached its backend")
	}

	var secondOut, secondErr bytes.Buffer
	secondDone := make(chan int, 1)
	go func() {
		secondDone <- Down(context.Background(), DownOptions{Backend: gated}, &secondOut, &secondErr)
	}()

	// The second down cannot finish while the first holds the lock.
	select {
	case code := <-secondDone:
		t.Fatalf("the second down returned %d while the first held the lock; stderr %q", code, secondErr.String())
	case <-time.After(300 * time.Millisecond):
	}

	close(gated.gate)
	if code := testAwaitCode(t, "the first down", firstDone, 30*time.Second); code != 0 {
		t.Fatalf("first down exit %d, want 0; stderr %q", code, firstErr.String())
	}
	if code := testAwaitCode(t, "the second down", secondDone, 30*time.Second); code != 0 {
		t.Fatalf("second down exit %d, want 0; stderr %q", code, secondErr.String())
	}
	if firstOut.String() != "" {
		t.Fatalf("first down stdout %q, want empty", firstOut.String())
	}
	if secondOut.String() != "" {
		t.Fatalf("second down stdout %q, want empty", secondOut.String())
	}

	// The first run cleaned everything; the second found nothing to do.
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists (stat err %v)", env.statePath(), err)
	}
	testNoLabelled(t, fake)
}

// testFirstCallGateBackend blocks the first backend call until gate closes and
// forwards every call to the embedded backend. It is the down lock test's way
// of holding the flock inside a real flow, whatever operation the flow starts
// with.
type testFirstCallGateBackend struct {
	runtime.Backend
	once    sync.Once
	entered chan struct{}
	gate    chan struct{}
}

func (b *testFirstCallGateBackend) wait() {
	b.once.Do(func() {
		close(b.entered)
		<-b.gate
	})
}

func (b *testFirstCallGateBackend) Name() string {
	b.wait()
	return b.Backend.Name()
}

func (b *testFirstCallGateBackend) ListByLabel(ctx context.Context, key, value string) ([]string, error) {
	b.wait()
	return b.Backend.ListByLabel(ctx, key, value)
}

func (b *testFirstCallGateBackend) Inspect(ctx context.Context, id string) (runtime.Container, error) {
	b.wait()
	return b.Backend.Inspect(ctx, id)
}

func (b *testFirstCallGateBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	b.wait()
	return b.Backend.Pull(ctx, image, progress)
}

func (b *testFirstCallGateBackend) Create(ctx context.Context, spec runtime.Spec) (string, error) {
	b.wait()
	return b.Backend.Create(ctx, spec)
}

func (b *testFirstCallGateBackend) Start(ctx context.Context, id string) error {
	b.wait()
	return b.Backend.Start(ctx, id)
}

func (b *testFirstCallGateBackend) Stop(ctx context.Context, id string, seconds int) error {
	b.wait()
	return b.Backend.Stop(ctx, id, seconds)
}

func (b *testFirstCallGateBackend) Remove(ctx context.Context, id string) error {
	b.wait()
	return b.Backend.Remove(ctx, id)
}

// ---------------------------------------------------------------------------
// Task 8 of architect job 0221 (DESIGN §9, revised 2026-11-28): the recreate
// order, the state-deletion rule, the backend comparison, the context-aware
// lock and the cleanup deadline. The cases below are the frozen contract; the
// tree they run against is red where the behaviour is missing.
// ---------------------------------------------------------------------------

// Case 1: a recreate whose pull fails leaves the recorded container running
// and its state record in place — the destructive step never precedes the step
// that can fail outside the machine. The fixture is the image-label row: the
// recorded container is healthy, its labels agree with the build it was
// created from, and the passed --image differs, so up recreates.
func TestUpRecreatePullFailureKeepsContainer(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	fake.Fail("pull", errors.New("registry unreachable"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake, Image: testOtherImage})
	testWantFailure(t, code, stdout, stderr, 4, "pull_failed")

	// Nothing destroyed: no stop and no remove in the call log.
	if got := testCountOp(fake.Calls(), "stop"); got != 0 {
		t.Fatalf("%d stop calls after a failed recreate pull, want none: %v", got, testCallLog(fake.Calls()))
	}
	if got := testCountOp(fake.Calls(), "remove"); got != 0 {
		t.Fatalf("%d remove calls after a failed recreate pull, want none: %v", got, testCallLog(fake.Calls()))
	}

	// The recorded container is still there, still running.
	container, err := fake.Inspect(context.Background(), "seeded-1")
	if err != nil {
		t.Fatalf("inspect the recorded container after the failed pull: %v", err)
	}
	if !container.Running {
		t.Fatalf("the recorded container %s is stopped, want it still running", container.ID)
	}

	// The state record still names it.
	inst, err := state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load the state record after the failed pull: %v", err)
	}
	if inst.ContainerID != "seeded-1" {
		t.Fatalf("state container_id %q, want the recorded %q", inst.ContainerID, "seeded-1")
	}
}

// Case 2: a failed up whose recorded container is already gone deletes
// instance.json — no state record outlives its container. The fixture is a
// record naming an id the backend does not know, no labelled container at all
// (so the flow takes the cold-start path) and a failing pull.
func TestUpFailedPullDeletesStateOfGoneContainer(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(41000),
		ContainerID: "gone-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	fake.Fail("pull", errors.New("registry unreachable"))

	// The fixture's facts, measured before the flow runs: the recorded id is
	// unknown to the backend and nothing carries the owner label, so the
	// record names a container that no longer exists.
	if _, err := fake.Inspect(context.Background(), "gone-1"); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("inspect the recorded id: err %v, want runtime.NotFound", err)
	}
	testNoLabelled(t, fake)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "pull_failed")

	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s survives a failed up whose recorded container is gone (stat err %v); no state record may outlive its container", env.statePath(), err)
	}
}

// Case 3: the recorded backend is compared with the runtime in effect. A
// record saying podman against the Fake, whose Name is "fake", is exit 5
// state_mismatch with the down hint: zero mutation calls and the record left
// exactly as it was (a state_mismatch refusal never touches the record).
func TestUpBackendMismatchRefused(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "podman",
		Version:     testDefaultImage,
	})
	before, err := os.ReadFile(env.statePath())
	if err != nil {
		t.Fatalf("read the state record: %v", err)
	}
	if fake.Name() == "podman" {
		t.Fatalf("the fixture's runtime is %q, so the record's backend would agree", fake.Name())
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	message := testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
	if !strings.Contains(message, "blip instance down") {
		t.Fatalf("state_mismatch message %q does not name the `blip instance down` hint", message)
	}
	testWantNoMutations(t, fake)

	after, err := os.ReadFile(env.statePath())
	if err != nil {
		t.Fatalf("the refused up removed the state record: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("the refused up rewrote the state record: %q, want the untouched %q", after, before)
	}
}

// testHoldInstanceLock takes the instance flock the flow takes, at the path
// acquireLock resolves under the isolated XDG_RUNTIME_DIR, and keeps it until
// the case ends. It is the helper of the interruptible-lock cases: a second
// command on the same file parks on it.
func testHoldInstanceLock(t *testing.T, env testInstanceEnv) *flock.Flock {
	t.Helper()
	path := filepath.Join(env.runtimeDir, "blip", lockFileName)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(path), err)
	}
	held := flock.New(path)
	if err := held.Lock(); err != nil {
		t.Fatalf("hold %s: %v", path, err)
	}
	t.Cleanup(func() { _ = held.Unlock() })
	return held
}

// testWantInterruptedLockMessage asserts the runtime_error message names the
// interrupted lock wait: it names the lock file and says the wait was cut
// short. The exact sentence is the writer's; the interruption word is not.
func testWantInterruptedLockMessage(t *testing.T, command, message string) {
	t.Helper()
	lowered := strings.ToLower(message)
	if !strings.Contains(lowered, lockFileName) {
		t.Fatalf("%s: message %q does not name the lock (%s) its wait was interrupted on", command, message, lockFileName)
	}
	interrupted := false
	for _, word := range []string{"interrupt", "cancel", "context"} {
		if strings.Contains(lowered, word) {
			interrupted = true
			break
		}
	}
	if !interrupted {
		t.Fatalf("%s: message %q does not say the lock wait was interrupted for the caller", command, message)
	}
}

// Case 4: lock acquisition honours the caller's context. A helper holds the
// flock; the command parks on it; the caller's context is cancelled and the
// command returns within 1 s with exit 4 runtime_error, the message naming the
// interrupted lock wait, without ever reaching the backend.
func TestLockWaitHonoursCallerCancellation(t *testing.T) {
	cases := []struct {
		name string
		run  func(ctx context.Context, backend runtime.Backend, stdout, stderr io.Writer) int
	}{
		{
			name: "up",
			run: func(ctx context.Context, backend runtime.Backend, stdout, stderr io.Writer) int {
				return Up(ctx, UpOptions{Backend: backend}, stdout, stderr)
			},
		},
		{
			name: "down",
			run: func(ctx context.Context, backend runtime.Backend, stdout, stderr io.Writer) int {
				return Down(ctx, DownOptions{Backend: backend}, stdout, stderr)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			testHoldInstanceLock(t, env)
			fake := &runtime.Fake{}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var out, errb bytes.Buffer
			done := make(chan int, 1)
			go func() { done <- tc.run(ctx, fake, &out, &errb) }()

			// The command parks on the helper's lock: it does not return and
			// the backend is never reached.
			select {
			case code := <-done:
				t.Fatalf("instance %s returned %d while the lock was still held; stderr %q", tc.name, code, errb.String())
			case <-time.After(300 * time.Millisecond):
			}
			if calls := fake.Calls(); len(calls) != 0 {
				t.Fatalf("instance %s reached the backend while parked on the lock: %v", tc.name, testCallLog(calls))
			}

			cancel()
			var code int
			select {
			case code = <-done:
			case <-time.After(1 * time.Second):
				t.Fatalf("instance %s did not return within 1 s of the caller's context ending: the lock wait is not context-aware", tc.name)
			}

			message := testWantFailure(t, code, out.String(), errb.String(), 4, "runtime_error")
			testWantInterruptedLockMessage(t, tc.name, message)

			// Nothing was reached and nothing was written.
			if calls := fake.Calls(); len(calls) != 0 {
				t.Fatalf("instance %s called the backend after the interrupted lock wait: %v", tc.name, testCallLog(calls))
			}
			if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("instance %s wrote the state record %s despite the interrupted lock wait (stat err %v)", tc.name, env.statePath(), err)
			}
		})
	}
}

// testWedgedStopBackend is the wedged daemon the detached cleanup's deadline
// exists for. Stop blocks until its context is done and then fails; Remove
// honours its context the same way. ListByLabel, Inspect, Pull, Create and
// Start are the Fake's, so the flow reaches the cleanup through a real cold
// start.
type testWedgedStopBackend struct {
	backend runtime.Backend
	stopped chan struct{} // closed the first time Stop is entered
}

func newTestWedgedStopBackend(backend runtime.Backend) *testWedgedStopBackend {
	return &testWedgedStopBackend{backend: backend, stopped: make(chan struct{})}
}

func (b *testWedgedStopBackend) Name() string { return b.backend.Name() }

func (b *testWedgedStopBackend) ListByLabel(ctx context.Context, key, value string) ([]string, error) {
	return b.backend.ListByLabel(ctx, key, value)
}

func (b *testWedgedStopBackend) Inspect(ctx context.Context, id string) (runtime.Container, error) {
	return b.backend.Inspect(ctx, id)
}

func (b *testWedgedStopBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	return b.backend.Pull(ctx, image, progress)
}

func (b *testWedgedStopBackend) Create(ctx context.Context, spec runtime.Spec) (string, error) {
	return b.backend.Create(ctx, spec)
}

func (b *testWedgedStopBackend) Start(ctx context.Context, id string) error {
	return b.backend.Start(ctx, id)
}

func (b *testWedgedStopBackend) Stop(ctx context.Context, id string, seconds int) error {
	select {
	case <-b.stopped:
	default:
		close(b.stopped)
	}
	<-ctx.Done()
	return fmt.Errorf("fake: stop %s: %w", id, ctx.Err())
}

func (b *testWedgedStopBackend) Remove(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("fake: remove %s: %w", id, err)
	}
	return b.backend.Remove(ctx, id)
}

// Case 5: the detached cleanup carries its own deadline. The caller's 1 s
// deadline bounds the cold start's readiness poll (healthz 500), and only then
// does the cleanup run: its stop blocks until its context ends, so the
// cleanup's own deadline is the only thing that ends the cleanup — 300 ms
// after the caller's deadline, not the 15 s default. Up returns at that point
// with exit 4 start_failed, and the container the failed cleanup left behind
// is still labelled and named on stderr after the error object.
//
// The run is bounded by two deadlines, so the 5 s select is a hang guard, not
// a measurement: the case's elapsed assertion is what pins the cleanup.
//
// The test overrides the package-level cleanupDeadline the writer must add —
// `var cleanupDeadline = 15 * time.Second` — so the case pins the 15 s
// default and runs the deadline in ~300 ms.
func TestUpCleanupWedgedStopEndsAtDeadline(t *testing.T) {
	testNewInstanceEnv(t)
	if cleanupDeadline != 15*time.Second {
		t.Fatalf("cleanupDeadline %v, want the pinned 15s", cleanupDeadline)
	}
	t.Cleanup(func() { cleanupDeadline = 15 * time.Second })
	cleanupDeadline = 300 * time.Millisecond

	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	backend := newTestWedgedStopBackend(fake)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	done := make(chan int, 1)
	start := time.Now()
	go func() { done <- Up(ctx, UpOptions{Backend: backend}, &out, &errb) }()

	var code int
	select {
	case code = <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("up did not return within 5 s: neither the caller's deadline nor the cleanup's deadline ended the run")
	}
	elapsed := time.Since(start)
	if elapsed >= 2*time.Second {
		t.Fatalf("up returned after %v, want the cleanup deadline %v (well under 2 s)", elapsed, cleanupDeadline)
	}

	stderr := errb.String()
	testWantFailure(t, code, out.String(), stderr, 4, "start_failed")

	// The leftover is still under the label, and a plain-text line after the
	// error object names it.
	leftover := testOnlyLabelled(t, fake)
	named := false
	for _, line := range testAfterObjectLines(t, stderr) {
		if strings.Contains(line, leftover) {
			named = true
		}
	}
	if !named {
		t.Fatalf("no plain-text stderr line after the error object names the leftover container %s; stderr %q", leftover, stderr)
	}
}

// ---------------------------------------------------------------------------
// Job 0286 (the review of task 8): the edges of the landed change the review
// found uncovered. These are green pins — the behaviour exists and the cases
// freeze it — so a red measurement here is a defect in the landed change, not
// a contract for a future writer.
// ---------------------------------------------------------------------------

// Pin 1 (job 0286): a recreate whose pull succeeds but whose stop or remove
// fails destroys nothing beyond what it did, and leaves the state record
// alone. The fixture is a healthy running recorded container whose
// settings-sha256 label is not the embedded digest, so up takes the recreate
// path and pulls before it mutates anything.
//
// Row 1 fails the stop: the recorded container is still running, no remove and
// no create was called, and instance.json is byte-identical — the recorded
// container still exists, so the state-deletion rule must not fire. Row 2
// fails the remove after a successful stop: the stopped-container notice is on
// stderr, the recorded container is stopped but still present under the owner
// label, no create ran, and the record is still there because the flow never
// removed it.
func TestUpRecreateStopOrRemoveFailure(t *testing.T) {
	cases := []struct {
		name   string
		failOp string
		// check asserts what the row's failed mutation left behind.
		check func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, before []byte, stderr string)
	}{
		{
			name:   "stop fails after the pull",
			failOp: "stop",
			check: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, before []byte, stderr string) {
				// The failed stop left the recorded container running.
				container, err := fake.Inspect(context.Background(), "seeded-1")
				if err != nil {
					t.Fatalf("inspect the recorded container after the failed stop: %v", err)
				}
				if !container.Running {
					t.Fatalf("the recorded container %s is stopped, want it still running", container.ID)
				}
				// It still exists, so the state-deletion rule must not fire: the
				// record is untouched, byte for byte.
				after, err := os.ReadFile(env.statePath())
				if err != nil {
					t.Fatalf("read the state record after the failed stop: %v", err)
				}
				if !bytes.Equal(before, after) {
					t.Fatalf("state record after the failed stop %q, want the untouched %q", after, before)
				}
			},
		},
		{
			name:   "remove fails after the stop",
			failOp: "remove",
			check: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, before []byte, stderr string) {
				// The stop succeeded before the remove failed, so its plain-text
				// notice is on stderr.
				if want := "blip: stopped container seeded-1"; !testHasLine(stderr, want) {
					t.Fatalf("stderr %q lacks the stopped-container line %q", stderr, want)
				}
				// Stopped, but still present under the owner label.
				container, err := fake.Inspect(context.Background(), "seeded-1")
				if err != nil {
					t.Fatalf("inspect the recorded container after the failed remove: %v", err)
				}
				if container.Running {
					t.Fatalf("the recorded container %s is running, want the stop to have taken effect", container.ID)
				}
				if got := testOnlyLabelled(t, fake); got != "seeded-1" {
					t.Fatalf("labelled container %q, want the recorded seeded-1", got)
				}
				// The flow never removed the record: it is still there, still
				// naming the recorded container.
				inst, err := state.Load(env.statePath())
				if err != nil {
					t.Fatalf("load the state record after the failed remove: %v", err)
				}
				if inst.ContainerID != "seeded-1" {
					t.Fatalf("state container_id %q, want the recorded %q", inst.ContainerID, "seeded-1")
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, strings.Repeat("0", 64))
			testWriteState(t, env.statePath(), state.Instance{
				URL:         testUrlFor(port),
				ContainerID: "seeded-1",
				Backend:     "fake",
				Version:     testDefaultImage,
			})
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)

			// The fixture's facts, measured before the flow runs: the recorded
			// container runs, its image label agrees with the runtime in effect,
			// and only the settings digest disagrees — the recreate reason.
			seeded, err := fake.Inspect(context.Background(), "seeded-1")
			if err != nil {
				t.Fatalf("inspect the seeded container: %v", err)
			}
			if !seeded.Running {
				t.Fatal("the seeded container is stopped, want the healthy running fixture")
			}
			if got := seeded.Labels[testLabelImage]; got != testDefaultImage {
				t.Fatalf("seeded image label %q, want %q", got, testDefaultImage)
			}
			if got := seeded.Labels[testLabelSettings]; got == testSettingsSHA256() {
				t.Fatalf("seeded settings label %q is the embedded digest, so nothing would recreate", got)
			}
			before, err := os.ReadFile(env.statePath())
			if err != nil {
				t.Fatalf("read the state record: %v", err)
			}

			fake.Fail(tc.failOp, errors.New("engine said no"))

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
			if !strings.Contains(message, tc.failOp) {
				t.Fatalf("runtime_error message %q does not name the %s that failed", message, tc.failOp)
			}
			if !strings.Contains(message, "seeded-1") {
				t.Fatalf("runtime_error message %q does not name the recorded container seeded-1", message)
			}

			// The recreate's pull-first order: the successful pull precedes the
			// stop, so the step that can fail outside the machine never follows
			// the destructive one.
			log := testCallLog(fake.Calls())
			pull := testIndexOf(log, "pull:"+testDefaultImage)
			stop := testIndexOf(log, "stop:seeded-1")
			if pull < 0 || stop < 0 || pull > stop {
				t.Fatalf("call log %v, want the pull of %s before the stop of seeded-1", log, testDefaultImage)
			}
			// Nothing was created: the recreate never reached its cold start.
			if creates := testCountOp(fake.Calls(), "create"); creates != 0 {
				t.Fatalf("%d create calls, want none: %v", creates, log)
			}
			if tc.failOp == "stop" {
				if removes := testCountOp(fake.Calls(), "remove"); removes != 0 {
					t.Fatalf("%d remove calls after a failed stop, want none: %v", removes, log)
				}
			}

			tc.check(t, env, fake, before, stderr)
		})
	}
}

// Pin 2 (job 0286): the backend comparison precedes the stale-record cold
// start. The record says podman, the runtime in effect is the Fake, the
// recorded id is unknown to the backend and nothing carries the owner label —
// so the stale-record path would otherwise cold-start safely. The refusal wins:
// exit 5 state_mismatch with the `blip instance down` hint, zero mutation
// calls, and the record left exactly as it was.
func TestUpBackendMismatchBeforeStaleColdStart(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(41000),
		ContainerID: "gone-1",
		Backend:     "podman",
		Version:     testDefaultImage,
	})
	before, err := os.ReadFile(env.statePath())
	if err != nil {
		t.Fatalf("read the state record: %v", err)
	}

	// The fixture's facts, measured before the flow runs: the recorded id is
	// unknown to the backend, nothing carries the owner label, and the runtime
	// in effect is not the one the record names.
	if _, err := fake.Inspect(context.Background(), "gone-1"); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("inspect the recorded id: err %v, want runtime.NotFound", err)
	}
	testNoLabelled(t, fake)
	if fake.Name() == "podman" {
		t.Fatalf("the fixture's runtime is %q, so the record's backend would agree", fake.Name())
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	message := testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
	if !strings.Contains(message, "blip instance down") {
		t.Fatalf("state_mismatch message %q does not name the `blip instance down` hint", message)
	}
	testWantNoMutations(t, fake)

	after, err := os.ReadFile(env.statePath())
	if err != nil {
		t.Fatalf("the refused up removed the state record: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("the refused up rewrote the state record: %q, want the untouched %q", after, before)
	}
}

// Pin 3 (job 0286): a record the flow cannot use is refused and kept. A
// malformed record (`{`) and a well-formed one naming no container_id are both
// exit 5 state_mismatch with zero mutation calls, and the record's bytes are
// unchanged — a refusal never deletes. Each row seeds a healthy labelled
// container, so the run cannot fall into the no-state (adopt_refused) branch
// its absence would open.
func TestUpMalformedOrIncompleteRecordKept(t *testing.T) {
	cases := []struct {
		name  string
		build func(port int) []byte
	}{
		{
			name:  "malformed state file",
			build: func(int) []byte { return []byte("{") },
		},
		{
			name:  "incomplete state record",
			build: func(port int) []byte { return []byte(`{"url":"` + testUrlFor(port) + `"}`) },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
			record := tc.build(port)
			testWriteFile(t, env.statePath(), record, 0o600)

			// The fixture's facts, measured before the flow runs: one healthy
			// labelled container exists, and the record on disk is the unusable
			// bytes this row wrote — either unparseable, or naming no
			// container_id the flow could resolve.
			if got := testOnlyLabelled(t, fake); got != "seeded-1" {
				t.Fatalf("labelled container %q, want the seeded seeded-1", got)
			}
			before, err := os.ReadFile(env.statePath())
			if err != nil {
				t.Fatalf("read the state record: %v", err)
			}
			if !bytes.Equal(before, record) {
				t.Fatalf("state record on disk %q, want the written %q", before, record)
			}
			if inst, err := state.Load(env.statePath()); err == nil && inst.ContainerID != "" {
				t.Fatalf("the fixture's record names container_id %q, want a record the flow cannot resolve", inst.ContainerID)
			}

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
			testWantNoMutations(t, fake)

			after, err := os.ReadFile(env.statePath())
			if err != nil {
				t.Fatalf("the refused up removed the state record: %v", err)
			}
			if !bytes.Equal(before, after) {
				t.Fatalf("the refused up rewrote the state record: %q, want the untouched %q", after, before)
			}
		})
	}
}

// The M13 fixtures record method and path themselves, because the testutil
// server keeps neither method nor a guarantee against other requests.

// testTrace is the method and path of every request a handler answered.
type testTrace struct {
	mu      sync.Mutex
	entries []string
}

// record appends one request's method and path.
func (tr *testTrace) record(r *http.Request) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.entries = append(tr.entries, r.Method+" "+r.URL.Path)
}

// snapshot returns the recorded requests, in order.
func (tr *testTrace) snapshot() []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return append([]string(nil), tr.entries...)
}

// healthzAttempts counts the GET /healthz requests recorded so far.
func (tr *testTrace) healthzAttempts() int {
	n := 0
	for _, entry := range tr.snapshot() {
		if entry == http.MethodGet+" /healthz" {
			n++
		}
	}
	return n
}

// testWantTrace asserts the fixture handler answered exactly want, in order.
func testWantTrace(t *testing.T, tr *testTrace, want ...string) {
	t.Helper()
	got := tr.snapshot()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("healthz server recorded %v, want exactly %v", got, want)
	}
}

// testRespondDirect installs the direct readiness fixture: GET /healthz answers
// 204, everything else 404, and every request is recorded.
func testRespondDirect(s *testutil.SearXNG, tr *testTrace) {
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		tr.record(r)
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// testRespondTransientHealthz installs the transient redirect fixture: the
// first /healthz answers 302 to /landing, later ones 204, and /landing 200.
// Every request is recorded; onDirect runs before the direct 204 is written.
func testRespondTransientHealthz(s *testutil.SearXNG, tr *testTrace, onDirect func()) {
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		tr.record(r)
		switch r.URL.Path {
		case "/healthz":
			if tr.healthzAttempts() == 1 {
				w.Header().Set("Location", "/landing")
				w.WriteHeader(http.StatusFound)
				return
			}
			if onDirect != nil {
				onDirect()
			}
			w.WriteHeader(http.StatusNoContent)
		case "/landing":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	})
}

// testWantReadOnly asserts the run only listed and inspected: no pull and no
// create, start, stop or remove.
func testWantReadOnly(t *testing.T, f *runtime.Fake) {
	t.Helper()
	for _, call := range f.Calls() {
		if call.Op != "list" && call.Op != "inspect" {
			t.Fatalf("call log %v carries a %s call, want only list and inspect", testCallLog(f.Calls()), call.Op)
		}
	}
}

// testWantOrder asserts log carries entries in this order, each after the last.
func testWantOrder(t *testing.T, log []string, entries ...string) {
	t.Helper()
	last := -1
	for _, entry := range entries {
		at := testIndexOf(log, entry)
		if at < 0 {
			t.Fatalf("call log %v lacks %q", log, entry)
		}
		if at <= last {
			t.Fatalf("call log %v, want %v in order", log, entries)
		}
		last = at
	}
}

// testFile is a path, its FileInfo (identity and mtime) and the bytes held.
type testFile struct {
	path string
	info os.FileInfo
	data []byte
}

// testCaptureFile stats and reads path.
func testCaptureFile(t *testing.T, path string) testFile {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return testFile{path: path, info: info, data: data}
}

// testWantSameFile asserts got is still before (identity, bytes, aged mtime) at wantMode.
func testWantSameFile(t *testing.T, what string, got, before testFile, wantMode os.FileMode) {
	t.Helper()
	if got.info == nil {
		t.Fatalf("the %s at %s is missing, want the untouched file", what, got.path)
	}
	if !os.SameFile(before.info, got.info) {
		t.Fatalf("the %s at %s was replaced, want the same file", what, got.path)
	}
	if !bytes.Equal(got.data, before.data) {
		t.Fatalf("%s bytes %q, want the unchanged %q", what, got.data, before.data)
	}
	if !got.info.ModTime().Equal(before.info.ModTime()) {
		t.Fatalf("%s mtime moved to %v, want the untouched %v", what, got.info.ModTime(), before.info.ModTime())
	}
	if mode := got.info.Mode().Perm(); mode != wantMode {
		t.Fatalf("%s mode %o, want %o", what, mode, wantMode)
	}
}

// testWantExactMode asserts got's complete mode, including Linux special bits,
// is want. Perm() alone hides setuid, setgid and sticky.
func testWantExactMode(t *testing.T, what string, got testFile, want os.FileMode) {
	t.Helper()
	if got.info == nil {
		t.Fatalf("the %s at %s is missing, want mode %v", what, got.path, want)
	}
	if mode := got.info.Mode(); mode != want {
		t.Fatalf("%s mode %v (%#o), want exactly %v (%#o) including special bits", what, mode, uint32(mode), want, uint32(want))
	}
}

// testFileObservation is one backend call and the settings file it saw.
type testFileObservation struct {
	op   string
	file testFile
}

// testObserveBackend wraps the Fake and records the settings bind source at
// pull, create, stop and remove: at create the Spec's BindSource, the file the
// container actually mounts; elsewhere the state-dir settings path.
type testObserveBackend struct {
	runtime.Backend
	settingsPath string
	mu           sync.Mutex
	seen         []testFileObservation
}

// observe records the file at path for op; a missing file gets nil info.
func (b *testObserveBackend) observe(op, path string) {
	observed := testFile{path: path}
	if info, err := os.Stat(path); err == nil {
		observed.info = info
		observed.data, _ = os.ReadFile(path)
	}
	b.mu.Lock()
	b.seen = append(b.seen, testFileObservation{op: op, file: observed})
	b.mu.Unlock()
}

func (b *testObserveBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	b.observe("pull", b.settingsPath)
	return b.Backend.Pull(ctx, image, progress)
}

func (b *testObserveBackend) Create(ctx context.Context, spec runtime.Spec) (string, error) {
	b.observe("create", spec.BindSource)
	return b.Backend.Create(ctx, spec)
}

func (b *testObserveBackend) Stop(ctx context.Context, id string, seconds int) error {
	b.observe("stop", b.settingsPath)
	return b.Backend.Stop(ctx, id, seconds)
}

func (b *testObserveBackend) Remove(ctx context.Context, id string) error {
	b.observe("remove", b.settingsPath)
	return b.Backend.Remove(ctx, id)
}

// settingsAt returns the settings file the first observation of op saw.
func (b *testObserveBackend) settingsAt(t *testing.T, op string) testFile {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, observed := range b.seen {
		if observed.op == op {
			return observed.file
		}
	}
	t.Fatalf("the backend observed no %s call", op)
	return testFile{}
}

// Case (M13 task 1): a matching running record with a direct 204 is served
// from the canonical URL. The run prints exactly that line, probes once, and
// leaves the state record and the equal-bytes settings file (0600, aged)
// untouched — the same files, not merely the same bytes.
func TestUpIdempotentDirect204KeepsStateAndSettings(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	var trace testTrace
	testRespondDirect(s, &trace)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o600)
	testAgeFile(t, env.statePath())
	testAgeFile(t, env.settingsPath())
	beforeState := testCaptureFile(t, env.statePath())
	beforeSettings := testCaptureFile(t, env.settingsPath())
	if got := beforeSettings.info.Mode().Perm(); got != 0o600 {
		t.Fatalf("seeded settings mode %o, want the case's 0600", got)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
	}
	testWantTrace(t, &trace, "GET /healthz")
	testWantReadOnly(t, fake)
	testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
	testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o600)
}

// Case (M13 task 1): a running record whose url names the matching published
// port but is not the exact canonical http://127.0.0.1:<port> is a URL
// disagreement. Each variant is exit 5 state_mismatch with empty stdout, zero
// HTTP requests, no pull or other runtime call, an untouched settings file and
// an untouched state record, and the message names both the recorded url and
// the expected endpoint. The existing wrong-port and malformed-url cases stay
// the controls.
func TestUpRecordedURLDisagreement(t *testing.T) {
	cases := []struct {
		name string
		url  func(port int) string
	}{
		{
			name: "foreign host",
			url:  func(port int) string { return fmt.Sprintf("http://example.invalid:%d", port) },
		},
		{
			name: "localhost instead of 127.0.0.1",
			url:  func(port int) string { return fmt.Sprintf("http://localhost:%d", port) },
		},
		{
			name: "https scheme",
			url:  func(port int) string { return fmt.Sprintf("https://127.0.0.1:%d", port) },
		},
		{
			name: "path added",
			url:  func(port int) string { return testUrlFor(port) + "/searxng" },
		},
		{
			name: "query added",
			url:  func(port int) string { return testUrlFor(port) + "/?q=1" },
		},
		{
			name: "fragment added",
			url:  func(port int) string { return testUrlFor(port) + "/#top" },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testutil.Start(t)
			var trace testTrace
			testRespondDirect(s, &trace)
			port := testPortOf(t, s)
			recorded := tc.url(port)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
			testWriteState(t, env.statePath(), state.Instance{
				URL:         recorded,
				ContainerID: "seeded-1",
				Backend:     "fake",
				Version:     testDefaultImage,
			})
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			testAgeFile(t, env.statePath())
			testAgeFile(t, env.settingsPath())
			beforeState := testCaptureFile(t, env.statePath())
			beforeSettings := testCaptureFile(t, env.settingsPath())

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			message := testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")

			if !strings.Contains(message, recorded) {
				t.Fatalf("state_mismatch message %q names no recorded url %q", message, recorded)
			}
			if !strings.Contains(message, testUrlFor(port)) {
				t.Fatalf("state_mismatch message %q names no expected endpoint %q", message, testUrlFor(port))
			}
			testWantTrace(t, &trace) // no probe on either address
			testWantReadOnly(t, fake)
			testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
			testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
		})
	}
}

// Case (M13 task 1): a stopped recorded container with no published port and a
// noncanonical url still recreates. The run pulls first, then stops and
// removes the old container, creates and starts a fresh one, probes once
// directly, and saves and prints the newly verified canonical URL.
func TestUpStoppedNoncanonicalURLRecreates(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	var trace testTrace
	testRespondDirect(s, &trace)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", false, 0, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         "https://example.invalid:41000/old?q=1#top",
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	fake.Publish(port)

	// The fixture's facts, measured before the flow runs: the recorded
	// container is stopped and publishes no port, so only the recreate path
	// can produce a running instance.
	container, err := fake.Inspect(context.Background(), "seeded-1")
	if err != nil {
		t.Fatalf("inspect the seeded container: %v", err)
	}
	if container.Running {
		t.Fatal("the seeded container runs, want the stopped state the recreate path acts on")
	}
	if container.HostPort != 0 {
		t.Fatalf("seeded container publishes port %d, want none", container.HostPort)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testUrlFor(port)+"\n" {
		t.Fatalf("stdout %q, want the new canonical URL line %q", stdout, testUrlFor(port)+"\n")
	}

	recreated := testOnlyLabelled(t, fake)
	testWantOrder(t, testCallLog(fake.Calls()),
		"pull:"+testDefaultImage,
		"stop:seeded-1",
		"remove:seeded-1",
		"create:"+testContainerName(),
		"start:"+recreated,
	)
	testWantTrace(t, &trace, "GET /healthz")

	inst, err := state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load the saved state: %v", err)
	}
	if inst.URL != testUrlFor(port) {
		t.Fatalf("saved state url %q, want the new canonical %q", inst.URL, testUrlFor(port))
	}
	if inst.ContainerID != recreated {
		t.Fatalf("saved state container_id %q, want the recreated %q", inst.ContainerID, recreated)
	}
}

// Case (M13 task 1): a first /healthz that answers 302 to /landing, then a
// direct 204, is not ready on the redirect. The poll must issue a second
// /healthz and never request /landing. Running leaves the container and its
// files alone; cold start saves the state record only after the direct 204.
func TestUpTransientRedirectThenDirect204(t *testing.T) {
	cases := []struct {
		name string
		cold bool
	}{
		{name: "running"},
		{name: "cold", cold: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testutil.Start(t)
			var trace testTrace
			var stateAtDirect chan error
			var onDirect func()
			if tc.cold {
				stateAtDirect = make(chan error, 1)
				onDirect = func() {
					_, err := os.Stat(env.statePath())
					// A regression that answers the first redirect and keeps
					// retrying calls this more than once; the capture must not
					// block the handler while the flow is still being measured.
					select {
					case stateAtDirect <- err:
					default:
					}
				}
			}
			testRespondTransientHealthz(s, &trace, onDirect)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			var beforeState, beforeSettings testFile
			if !tc.cold {
				testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(port),
					ContainerID: "seeded-1",
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			}
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			fake.Publish(port)
			if !tc.cold {
				testAgeFile(t, env.statePath())
				testAgeFile(t, env.settingsPath())
				beforeState = testCaptureFile(t, env.statePath())
				beforeSettings = testCaptureFile(t, env.settingsPath())
			}

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			if stdout != testUrlFor(port)+"\n" {
				t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
			}
			testWantTrace(t, &trace, "GET /healthz", "GET /healthz")

			if tc.cold {
				if err := <-stateAtDirect; !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("state record stat while the direct 204 was served: %v, want %v", err, os.ErrNotExist)
				}
				inst, err := state.Load(env.statePath())
				if err != nil {
					t.Fatalf("load the saved state after success: %v", err)
				}
				if inst.URL != testUrlFor(port) {
					t.Fatalf("saved state url %q, want the canonical %q", inst.URL, testUrlFor(port))
				}
				return
			}
			testWantReadOnly(t, fake)
			testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
			testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
		})
	}
}

// Case (M13 task 1): a cold start whose /healthz always redirects to a 200
// /landing never follows it. The poll keeps retrying GET /healthz — never
// /landing or anything else — until the caller's deadline, then the run is
// exit 4 start_failed with empty stdout, the new container stopped and
// removed, and no state record.
func TestUpPersistentRedirectColdFailsAtCallerDeadline(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	var trace testTrace
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		trace.record(r)
		switch r.URL.Path {
		case "/healthz":
			w.Header().Set("Location", "/landing")
			w.WriteHeader(http.StatusFound)
		case "/landing":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	})
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	// A public caller deadline, far longer than one poll interval and far
	// shorter than the production readiness ceiling: the run must retry the
	// redirect and fail because that deadline passes, not on the first 302.
	const callerDeadline = time.Second
	ctx, cancel := context.WithTimeout(context.Background(), callerDeadline)
	defer cancel()
	var out, errb bytes.Buffer
	began := time.Now()
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	elapsed := time.Since(began)
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("caller context ended with %v, want the deadline to have passed", ctx.Err())
	}

	got := trace.snapshot()
	if len(got) < 2 {
		t.Fatalf("healthz server recorded %v, want repeated GET /healthz attempts", got)
	}
	for _, entry := range got {
		if entry != "GET /healthz" {
			t.Fatalf("healthz server recorded %v, want only GET /healthz requests", got)
		}
	}
	testWantFailure(t, code, out.String(), errb.String(), 4, "start_failed")
	if elapsed < callerDeadline-250*time.Millisecond {
		t.Fatalf("up gave up after %v with a %v caller deadline: the redirect was not retried until the deadline", elapsed, callerDeadline)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("up took %v with a %v caller deadline", elapsed, callerDeadline)
	}

	created := testCreatedID(t, fake)
	log := testCallLog(fake.Calls())
	stop := testIndexOf(log, "stop:"+created)
	remove := testIndexOf(log, "remove:"+created)
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of %s before its remove", log, created)
	}
	testNoLabelled(t, fake)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists after a failed cold start (stat err %v)", env.statePath(), err)
	}
}

// Case (M13 task 1): equal embedded settings at 0600 are corrected to 0644 at
// the bind source before create without rewriting or replacing the file: same
// identity, bytes and aged mtime, on a cold start and on a stale-label
// recreate. The recreate pulls before it stops and removes the old container,
// and the old settings are still 0600 at those calls. Already-0644 equal bytes
// stay untouched.
func TestUpSettingsEqualBytesMode(t *testing.T) {
	cases := []struct {
		name     string
		seeded   os.FileMode
		recreate bool
		sticky   bool
	}{
		{name: "cold", seeded: 0o600},
		{name: "stale settings label recreate", seeded: 0o600, recreate: true},
		{name: "already 0644 stays unchanged", seeded: 0o644},
		{name: "sticky special bit cleared", seeded: os.ModeSticky | 0o644, sticky: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testutil.Start(t)
			var trace testTrace
			testRespondDirect(s, &trace)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			if tc.recreate {
				testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, strings.Repeat("0", 64))
				testWriteState(t, env.statePath(), state.Instance{
					URL:         testUrlFor(port),
					ContainerID: "seeded-1",
					Backend:     "fake",
					Version:     testDefaultImage,
				})
			}
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, tc.seeded)
			if tc.sticky {
				if err := os.Chmod(env.settingsPath(), tc.seeded); err != nil {
					t.Fatalf("chmod the sticky fixture %s: %v", env.settingsPath(), err)
				}
				info, err := os.Stat(env.settingsPath())
				if err != nil {
					t.Fatalf("stat the sticky fixture %s: %v", env.settingsPath(), err)
				}
				if info.Mode()&os.ModeSticky == 0 {
					t.Fatalf("fixture mode %v carries no sticky bit, want %v", info.Mode(), tc.seeded)
				}
				if info.Mode().Perm() != 0o644 {
					t.Fatalf("fixture mode %v has permissions %o, want 0644", info.Mode(), info.Mode().Perm())
				}
			}
			testAgeFile(t, env.settingsPath())
			before := testCaptureFile(t, env.settingsPath())
			fake.Publish(port)
			backend := &testObserveBackend{Backend: fake, settingsPath: env.settingsPath()}

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: backend})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			if stdout != testUrlFor(port)+"\n" {
				t.Fatalf("stdout %q, want the URL line %q", stdout, testUrlFor(port)+"\n")
			}
			testWantTrace(t, &trace, "GET /healthz")
			atCreate := backend.settingsAt(t, "create")
			testWantSameFile(t, "settings bind source at create", atCreate, before, 0o644)
			if tc.sticky {
				testWantExactMode(t, "settings bind source at create", atCreate, 0o644)
			}
			if tc.recreate {
				testWantOrder(t, testCallLog(fake.Calls()),
					"pull:"+testDefaultImage,
					"stop:seeded-1",
					"remove:seeded-1",
					"create:"+testContainerName(),
				)
				for _, op := range []string{"pull", "stop", "remove"} {
					testWantSameFile(t, "settings file at "+op, backend.settingsAt(t, op), before, tc.seeded)
				}
			}
			after := testCaptureFile(t, env.settingsPath())
			testWantSameFile(t, "settings file after success", after, before, 0o644)
			if tc.sticky {
				testWantExactMode(t, "settings file after success", after, 0o644)
			}
		})
	}
}

// Case (M13 review pin): a running record whose published port is outside the
// managed range is refused even when the state url spells the same invalid
// endpoint. Published 0 and 70000 are both exit 5 state_mismatch with empty
// stdout, no HTTP request, no pull or mutation, and both files untouched.
func TestUpRunningInvalidPublishedPortDisagrees(t *testing.T) {
	cases := []struct {
		name string
		port int
	}{
		{name: "zero", port: 0},
		{name: "above range", port: 70000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testutil.Start(t)
			var trace testTrace
			testRespondDirect(s, &trace)
			recorded := testUrlFor(tc.port)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "seeded-1", true, tc.port, testDefaultImage, testSettingsSHA256())
			testWriteState(t, env.statePath(), state.Instance{
				URL:         recorded,
				ContainerID: "seeded-1",
				Backend:     "fake",
				Version:     testDefaultImage,
			})
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			testAgeFile(t, env.statePath())
			testAgeFile(t, env.settingsPath())
			beforeState := testCaptureFile(t, env.statePath())
			beforeSettings := testCaptureFile(t, env.settingsPath())

			// The fixture's facts, measured before the flow runs: the seeded
			// container runs while publishing the invalid port the row names.
			container, err := fake.Inspect(context.Background(), "seeded-1")
			if err != nil {
				t.Fatalf("inspect the seeded container: %v", err)
			}
			if !container.Running {
				t.Fatal("the seeded container is stopped, want the running state the URL gate acts on")
			}
			if container.HostPort != tc.port {
				t.Fatalf("seeded container publishes port %d, want %d", container.HostPort, tc.port)
			}

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			message := testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
			if !strings.Contains(message, recorded) {
				t.Fatalf("state_mismatch message %q names no recorded url %q", message, recorded)
			}
			if !strings.Contains(message, strconv.Itoa(tc.port)) {
				t.Fatalf("state_mismatch message %q names no published port %d", message, tc.port)
			}
			testWantTrace(t, &trace) // no probe of the invalid endpoint
			testWantReadOnly(t, fake)
			testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
			testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
		})
	}
}

// Case (M13 review pin): a cold start whose Fake publishes 70000 creates and
// starts the container, then refuses the invalid read-back port. The failure
// is exit 4 start_failed with empty stdout, the created container is stopped
// before it is removed, and no state record is written.
func TestUpColdInvalidPublishedPortFailsStart(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	fake.Publish(70000)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 4, "start_failed")

	created := testCreatedID(t, fake)
	testWantOrder(t, testCallLog(fake.Calls()),
		"create:"+testContainerName(),
		"start:"+created,
		"stop:"+created,
		"remove:"+created,
	)
	testNoLabelled(t, fake)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists after a failed cold start (stat err %v)", env.statePath(), err)
	}
}

// testPullContextBackend wraps the Fake and records the context its Pull saw.
// A recreate whose readiness wait ends on the caller's deadline calls Pull
// with that canceled context; the wrapper returns the context's error instead
// of letting the Fake pull, so the composition is observable.
type testPullContextBackend struct {
	runtime.Backend
	mu       sync.Mutex
	observed error
}

func (b *testPullContextBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	err := ctx.Err()
	b.mu.Lock()
	b.observed = err
	b.mu.Unlock()
	if err != nil {
		return fmt.Errorf("test: pull %s: %w", image, err)
	}
	return b.Backend.Pull(ctx, image, progress)
}

func (b *testPullContextBackend) contextErr() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.observed
}

// Case (M13 review pin): one representative running persistent redirect under
// a caller deadline. The healthz poll retries only GET /healthz until the
// deadline, then the existing recreate path calls Pull, whose wrapper sees the
// canceled context and returns its error: the run is exit 4 pull_failed with
// no stop, remove or mutation and both files untouched. The cold-start error
// is the separate cold case's contract, not this one's.
func TestUpRunningPersistentRedirectPullFailsAtCallerDeadline(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	var trace testTrace
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		trace.record(r)
		switch r.URL.Path {
		case "/healthz":
			w.Header().Set("Location", "/landing")
			w.WriteHeader(http.StatusFound)
		case "/landing":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	})
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "seeded-1",
		Backend:     "fake",
		Version:     testDefaultImage,
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	testAgeFile(t, env.statePath())
	testAgeFile(t, env.settingsPath())
	beforeState := testCaptureFile(t, env.statePath())
	beforeSettings := testCaptureFile(t, env.settingsPath())
	backend := &testPullContextBackend{Backend: fake}

	const callerDeadline = time.Second
	ctx, cancel := context.WithTimeout(context.Background(), callerDeadline)
	defer cancel()
	var out, errb bytes.Buffer
	began := time.Now()
	code := Up(ctx, UpOptions{Backend: backend}, &out, &errb)
	elapsed := time.Since(began)

	got := trace.snapshot()
	if len(got) < 2 {
		t.Fatalf("healthz server recorded %v, want repeated GET /healthz attempts", got)
	}
	for _, entry := range got {
		if entry != "GET /healthz" {
			t.Fatalf("healthz server recorded %v, want only GET /healthz requests", got)
		}
	}
	testWantFailure(t, code, out.String(), errb.String(), 4, "pull_failed")
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("caller context ended with %v, want the deadline to have passed", ctx.Err())
	}
	if observed := backend.contextErr(); !errors.Is(observed, context.DeadlineExceeded) {
		t.Fatalf("Pull observed context %v, want %v", observed, context.DeadlineExceeded)
	}
	if elapsed < callerDeadline-250*time.Millisecond {
		t.Fatalf("up gave up after %v with a %v caller deadline: the redirect was not retried until the deadline", elapsed, callerDeadline)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("up took %v with a %v caller deadline", elapsed, callerDeadline)
	}

	testWantNoMutations(t, fake)
	testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
	testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
	container, err := fake.Inspect(context.Background(), "seeded-1")
	if err != nil {
		t.Fatalf("inspect the seeded container after the failure: %v", err)
	}
	if !container.Running {
		t.Fatal("the seeded container is stopped after a failed pull, want it untouched")
	}
	if labelled := testOnlyLabelled(t, fake); labelled != "seeded-1" {
		t.Fatalf("labelled container %q, want the untouched seeded-1", labelled)
	}
}

// Case (M13 review pin): equal embedded settings at 0000 are unreadable under
// this process's effective UID, so the cold start refuses with exit 5
// settings_write before any pull or create and writes no state record. A
// process with root or another read override can read the fixture; that run
// skips rather than asserting a refusal it cannot produce.
func TestUpSettingsUnreadableEqualBytesFails(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o000)
	if err := os.Chmod(env.settingsPath(), 0o000); err != nil {
		t.Fatalf("chmod the 0000 settings fixture: %v", err)
	}
	before, err := os.Stat(env.settingsPath())
	if err != nil {
		t.Fatalf("stat the 0000 settings fixture: %v", err)
	}
	if before.Mode().Perm() != 0o000 {
		t.Fatalf("settings fixture mode %v, want 0000", before.Mode())
	}
	if _, err := os.ReadFile(env.settingsPath()); err == nil {
		t.Skip("the 0000 settings fixture is readable by this process (root or read override); the refusal cannot be observed")
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantFailure(t, code, stdout, stderr, 5, "settings_write")
	if pulls := testCountOp(fake.Calls(), "pull"); pulls != 0 {
		t.Fatalf("%d pulls, want none: the settings read precedes the pull: %v", pulls, testCallLog(fake.Calls()))
	}
	testWantNoMutations(t, fake)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s exists after a failed settings write (stat err %v)", env.statePath(), err)
	}
	after, err := os.Stat(env.settingsPath())
	if err != nil {
		t.Fatalf("stat the settings file after the failure: %v", err)
	}
	if !os.SameFile(before, after) {
		t.Fatalf("the refused up replaced the settings file at %s", env.settingsPath())
	}
	if after.Mode() != 0o000 {
		t.Fatalf("settings file mode %v after the refusal, want the untouched 0000", after.Mode())
	}
}
