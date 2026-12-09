package instance

// `instance up` and `instance down` under M21 (architect job 0399 task 1):
// the fixed account-home state directory and fail-fast directory lock, cold
// creation or verified reuse without replacement, and truthful one-line
// lifecycle output. The suite rides runtime.Fake plus testutil's loopback
// SearXNG — no live runtime, daemon or network.
//
// Isolation is the forthcoming state.LookupAccountHome seam: every case points
// the account home at a disposable fixture and restores the package variable
// with t.Cleanup. The cases are deliberately not parallel; HOME, XDG_STATE_HOME,
// XDG_RUNTIME_DIR and TMPDIR are pointed at unrelated directories so an
// environment-selected path cannot pass.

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

const (
	testDefaultImage   = "docker.io/searxng/searxng:latest"
	testOtherImage     = "docker.io/searxng/searxng:9.9.9"
	testDatedImage     = "docker.io/searxng/searxng:2026.11.23-a7163d091"
	testImmutable      = "docker.io/searxng/searxng@sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a"
	testImmutableImage = testImmutable
)

// The lifecycle output pins. Normal lifecycle status is plain text on stdout
// regardless of capture; these are the whole status lines.
const (
	testStartingFormat = "Starting managed SearXNG (image %s)\n"
	testStartedFormat  = "Managed SearXNG is running: url=%s backend=%s container=%s image=%s\n"
	testAlreadyFormat  = "Managed SearXNG is already running: url=%s backend=%s container=%s image=%s\n"
	testDownLine       = "Managed SearXNG is down; image cache retained\n"
)

const (
	testFullID      = "3b8f0d2a4c6e7f1094b5c8d2e6f0193b8f0d2a4c6e7f1094b5c8d2e6f0193b8f"
	testOtherFullID = "9a1c5e7b3d0f2468ace13579bdf02468ace13579bdf02468ace13579bdf02468"
)

var testEmbeddedSettings = []byte(`use_default_settings:
  engines:
    keep_only:
      - google cse
      - google cse images
      - github
      - stackoverflow
      - mdn
      - duckduckgo
      - brave

engines:
  - name: duckduckgo
    disabled: false
  - name: brave
    disabled: false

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

// testInstanceEnv is one case's disposable account home. The managed directory
// is <home>/.local/state/blip, independent of every environment variable.
type testInstanceEnv struct {
	home string
}

// testNewInstanceEnv installs the account-home seam and points every
// environment-selected path at a different directory, so a fallback would be
// observable. The seam is restored at cleanup; no test in this file is
// parallel while it is installed.
func testNewInstanceEnv(t *testing.T) testInstanceEnv {
	t.Helper()
	home := t.TempDir()
	base := t.TempDir()
	for name, dir := range map[string]string{
		"HOME":            filepath.Join(base, "env-home"),
		"XDG_STATE_HOME":  filepath.Join(base, "env-state"),
		"XDG_RUNTIME_DIR": filepath.Join(base, "env-run"),
		"TMPDIR":          filepath.Join(base, "env-tmp"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create %s fixture: %v", name, err)
		}
		t.Setenv(name, dir)
	}
	testUseAccountHome(t, home)
	return testInstanceEnv{home: home}
}

// testUseAccountHome replaces state.LookupAccountHome for one case and restores
// the previous value with t.Cleanup.
func testUseAccountHome(t *testing.T, home string) {
	t.Helper()
	old := state.LookupAccountHome
	state.LookupAccountHome = func(uid string) (string, error) {
		if uid != testUidLabel() {
			return "", fmt.Errorf("test: account lookup asked for uid %q, want %q", uid, testUidLabel())
		}
		return home, nil
	}
	t.Cleanup(func() { state.LookupAccountHome = old })
}

func (e testInstanceEnv) stateDir() string {
	return filepath.Join(e.home, ".local", "state", "blip")
}

func (e testInstanceEnv) statePath() string {
	return filepath.Join(e.stateDir(), "instance.json")
}

func (e testInstanceEnv) settingsPath() string {
	return filepath.Join(e.stateDir(), "settings.yml")
}

func testUidLabel() string { return strconv.Itoa(os.Getuid()) }

func testContainerName() string { return "blip-searxng-" + testUidLabel() }

func testUrlFor(port int) string { return fmt.Sprintf("http://127.0.0.1:%d", port) }

func testSettingsSHA256() string {
	sum := sha256.Sum256(testEmbeddedSettings)
	return hex.EncodeToString(sum[:])
}

func testStartHealthz(t *testing.T) *testutil.SearXNG {
	t.Helper()
	s := testutil.Start(t)
	s.RespondHealthz(200)
	return s
}

func testPortOf(t *testing.T, s *testutil.SearXNG) int {
	t.Helper()
	u := strings.TrimPrefix(s.URL, "http://127.0.0.1:")
	port, err := strconv.Atoi(u)
	if err != nil {
		t.Fatalf("testutil URL %q carries no loopback port: %v", s.URL, err)
	}
	return port
}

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

func testBlipLabels(image, settings string) map[string]string {
	return map[string]string{
		testLabelOwner:    testUidLabel(),
		testLabelImage:    image,
		testLabelSettings: settings,
	}
}

func testWriteFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func testWriteState(t *testing.T, path string, inst state.Instance) {
	t.Helper()
	data, err := json.Marshal(inst)
	if err != nil {
		t.Fatalf("encode state: %v", err)
	}
	testWriteFile(t, path, data, 0o600)
}

func testAgeFile(t *testing.T, path string) time.Time {
	t.Helper()
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatalf("age %s: %v", path, err)
	}
	return old
}

func testMtime(t *testing.T, path string) time.Time {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.ModTime()
}

func testPerm(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.Mode().Perm()
}

func testRunUp(t *testing.T, opts UpOptions) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Up(context.Background(), opts, &out, &errb)
	return code, out.String(), errb.String()
}

func testRunDown(t *testing.T, opts DownOptions) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Down(context.Background(), opts, &out, &errb)
	return code, out.String(), errb.String()
}

func testStarting(image string) string {
	return fmt.Sprintf(testStartingFormat, image)
}

func testStarted(url, backend, id, image string) string {
	return fmt.Sprintf(testStartedFormat, url, backend, id, image)
}

func testAlready(url, backend, id, image string) string {
	return fmt.Sprintf(testAlreadyFormat, url, backend, id, image)
}

func testStderrLines(stderr string) []string {
	return strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
}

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

func testWantFailure(t *testing.T, got int, stdout, stderr string, exit int, code string) string {
	t.Helper()
	if got != exit {
		t.Fatalf("exit %d, want %d; stdout %q; stderr %q", got, exit, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("a failed command printed to stdout: %q", stdout)
	}
	gotCode, message := testStderrError(t, stderr)
	if gotCode != code {
		t.Fatalf("error code %q, want %q; stderr %q", gotCode, code, stderr)
	}
	return message
}

// testWantColdFailure asserts a failed cold start: the starting line is the
// only stdout, and the single error object carries code.
func testWantColdFailure(t *testing.T, got int, stdout, stderr string, exit int, code, image string) string {
	t.Helper()
	if got != exit {
		t.Fatalf("exit %d, want %d; stdout %q; stderr %q", got, exit, stdout, stderr)
	}
	if want := testStarting(image); stdout != want {
		t.Fatalf("cold-failure stdout %q, want only the starting line %q", stdout, want)
	}
	gotCode, message := testStderrError(t, stderr)
	if gotCode != code {
		t.Fatalf("error code %q, want %q; stderr %q", gotCode, code, stderr)
	}
	return message
}

func testWantRefreshHint(t *testing.T, message string) {
	t.Helper()
	down := strings.Index(message, "blip instance down")
	up := strings.Index(message, "blip instance up")
	if down < 0 || up < 0 || down > up {
		t.Fatalf("message %q does not tell the caller to run `blip instance down` then `blip instance up`", message)
	}
}

func testWantNoPull(t *testing.T, f *runtime.Fake) {
	t.Helper()
	if pulls := testCountOp(f.Calls(), "pull"); pulls != 0 {
		t.Fatalf("%d pull attempts in %v, want none", pulls, testCallLog(f.Calls()))
	}
}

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

func testIndexOf(log []string, want string) int {
	for i, entry := range log {
		if entry == want {
			return i
		}
	}
	return -1
}

func testCountOp(calls []runtime.Call, op string) int {
	n := 0
	for _, call := range calls {
		if call.Op == op {
			n++
		}
	}
	return n
}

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

func testWantNoMutations(t *testing.T, f *runtime.Fake) {
	t.Helper()
	if got := testMutations(f.Calls()); len(got) != 0 {
		t.Fatalf("mutation calls %v, want none", got)
	}
}

func testWantReadOnly(t *testing.T, f *runtime.Fake) {
	t.Helper()
	for _, call := range f.Calls() {
		if call.Op != "list" && call.Op != "inspect" {
			t.Fatalf("call log %v carries a %s call, want only list and inspect", testCallLog(f.Calls()), call.Op)
		}
	}
}

func testWantNoHTTP(t *testing.T, s *testutil.SearXNG) {
	t.Helper()
	if requests := s.Requests(); len(requests) != 0 {
		t.Fatalf("the healthz server recorded %d requests, want none: %+v", len(requests), requests)
	}
}

func testWantNoLockfile(t *testing.T, env testInstanceEnv) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(env.stateDir(), "instance.lock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state dir carries an instance.lock (stat err %v); the directory itself is the lock", err)
	}
}

func testWantStateDir(t *testing.T, env testInstanceEnv, wantMode os.FileMode) {
	t.Helper()
	info, err := os.Stat(env.stateDir())
	if err != nil {
		t.Fatalf("stat managed directory %s: %v", env.stateDir(), err)
	}
	if got := info.Mode().Perm(); got != wantMode {
		t.Fatalf("managed directory mode %o, want %o", got, wantMode)
	}
	testWantNoLockfile(t, env)
}

func testWantNoStateArtifacts(t *testing.T, env testInstanceEnv) {
	t.Helper()
	for _, name := range []string{"instance.json", "settings.yml"} {
		if _, err := os.Stat(filepath.Join(env.stateDir(), name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s survives down (stat err %v)", name, err)
		}
	}
}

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

// testWantCreatedBy asserts exactly one create and that it named ref.
func testWantCreatedBy(t *testing.T, f *runtime.Fake, ref string) {
	t.Helper()
	var creates []runtime.Call
	for _, call := range f.Calls() {
		if call.Op == "create" {
			creates = append(creates, call)
		}
	}
	if len(creates) != 1 {
		t.Fatalf("%d create calls, want one: %v", len(creates), testCallLog(f.Calls()))
	}
	if got := creates[0].Spec.Image; got != ref {
		t.Fatalf("create image %q, want the selected ref %q", got, ref)
	}
}

func testWantNoImageOperations(t *testing.T, f *runtime.Fake) {
	t.Helper()
	for _, call := range f.Calls() {
		switch call.Op {
		case "list", "inspect", "pull", "create", "start", "stop", "remove":
		default:
			t.Fatalf("call log %v carries the image-management op %q", testCallLog(f.Calls()), call.Op)
		}
	}
}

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

type testFile struct {
	path string
	info os.FileInfo
	data []byte
}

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

func testDenyPull(t *testing.T, f *runtime.Fake) *testDenyPullBackend {
	t.Helper()
	return &testDenyPullBackend{Backend: f}
}

type testDenyPullBackend struct {
	runtime.Backend
	mu     sync.Mutex
	denied []string
}

func (b *testDenyPullBackend) Pull(_ context.Context, image string, _ io.Writer) error {
	b.mu.Lock()
	b.denied = append(b.denied, image)
	b.mu.Unlock()
	return fmt.Errorf("test: pull %s denied: a matching instance needs no registry", image)
}

func (b *testDenyPullBackend) deniedOps() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.denied...)
}

// Case 1: cold start end-to-end through the Fake, default and explicit digest.
func TestUpColdStart(t *testing.T) {
	cases := []struct {
		name  string
		image string
		ref   string
	}{
		{name: "implicit default", ref: testDefaultImage},
		{name: "explicit digest", image: testImmutable, ref: testImmutable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)

			code, stdout, stderr := testRunUp(t, UpOptions{Image: tc.image, Backend: fake})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			created := testOnlyLabelled(t, fake)
			inst, err := state.Load(env.statePath())
			if err != nil {
				t.Fatalf("load state: %v", err)
			}
			want := testStarting(tc.ref) + testStarted(testUrlFor(port), "fake", inst.ContainerID, tc.ref)
			if stdout != want {
				t.Fatalf("stdout %q, want starting then started %q", stdout, want)
			}
			if stdout == testUrlFor(port)+"\n" {
				t.Fatalf("stdout is a bare URL line: %q", stdout)
			}
			if stderr != "" {
				t.Fatalf("successful cold start wrote to stderr: %q", stderr)
			}

			container, err := fake.Inspect(context.Background(), created)
			if err != nil {
				t.Fatalf("inspect created container: %v", err)
			}
			if !container.Running || container.HostPort != port || container.Name != testContainerName() {
				t.Fatalf("created container %+v, want running on port %d named %s", container, port, testContainerName())
			}
			if got := container.Labels[testLabelImage]; got != tc.ref {
				t.Fatalf("image label %q, want %q", got, tc.ref)
			}
			if got := container.Labels[testLabelSettings]; got != testSettingsSHA256() {
				t.Fatalf("settings label %q, want %q", got, testSettingsSHA256())
			}
			if got := container.Labels[testLabelOwner]; got != testUidLabel() {
				t.Fatalf("owner label %q, want %q", got, testUidLabel())
			}
			secret := fake.Env(created)["SEARXNG_SECRET"]
			if secret == "" {
				t.Fatalf("created env carries no SEARXNG_SECRET: %v", fake.Env(created))
			}

			if inst.URL != testUrlFor(port) || inst.ContainerID != created || inst.Backend != "fake" || inst.Version != tc.ref {
				t.Fatalf("state record %+v, want url %s, container %s, backend fake, image %s", inst, testUrlFor(port), created, tc.ref)
			}
			if got := testPerm(t, env.statePath()); got != 0o600 {
				t.Fatalf("state file mode %o, want 0600", got)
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
			stateBytes, err := os.ReadFile(env.statePath())
			if err != nil {
				t.Fatalf("read state: %v", err)
			}
			if bytes.Contains(stateBytes, []byte(secret)) || bytes.Contains(settings, []byte(secret)) {
				t.Fatalf("the SEARXNG_SECRET value reached a managed file")
			}
			entries, err := os.ReadDir(env.stateDir())
			if err != nil {
				t.Fatalf("read state dir: %v", err)
			}
			var names []string
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			if strings.Join(names, ",") != "instance.json,settings.yml" {
				t.Fatalf("state dir entries %v, want [instance.json settings.yml]", names)
			}
			testWantStateDir(t, env, 0o700)

			if pulled := fake.Pulled(); len(pulled) != 1 || pulled[0] != tc.ref {
				t.Fatalf("pulled %v, want exactly [%s]", pulled, tc.ref)
			}
			testWantCreatedBy(t, fake, tc.ref)
			testWantNoImageOperations(t, fake)
			if stops, removes := testCountOp(fake.Calls(), "stop"), testCountOp(fake.Calls(), "remove"); stops != 0 || removes != 0 {
				t.Fatalf("cold start stopped/removed: %v", testCallLog(fake.Calls()))
			}

			requests := s.Requests()
			if len(requests) == 0 {
				t.Fatal("the healthz server recorded no request")
			}
			for _, request := range requests {
				if request.Path != "/healthz" {
					t.Fatalf("recorded a non-healthz request %q", request.Path)
				}
				if request.UserAgent != "blip/"+build.Version {
					t.Fatalf("healthz User-Agent %q, want %q", request.UserAgent, "blip/"+build.Version)
				}
			}
		})
	}
}

// Case 2: a healthy, structurally valid instance is reported once and left
// alone. The rows include a non-default selected ref and both short-ID wires.
func TestUpHealthyReuse(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		record  string
		image   string
		ref     string
		shorten bool
	}{
		{name: "implicit default", id: "seeded-1", record: "seeded-1", ref: testDefaultImage},
		{name: "explicit exact default", id: "seeded-1", record: "seeded-1", image: testDefaultImage, ref: testDefaultImage},
		{name: "explicit dated ref", id: "seeded-1", record: "seeded-1", image: "docker.io/searxng/searxng:2026.11.23-a7163d091", ref: "docker.io/searxng/searxng:2026.11.23-a7163d091"},
		{name: "explicit digest", id: "seeded-1", record: "seeded-1", image: testImmutable, ref: testImmutable},
		{name: "short listed id", id: testFullID, record: testFullID, ref: testDefaultImage, shorten: true},
		{name: "short recorded id", id: testFullID, record: testFullID[:12], ref: testDefaultImage, shorten: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, tc.id, true, port, tc.ref, testSettingsSHA256())
			testWriteState(t, env.statePath(), state.Instance{
				URL:         testUrlFor(port),
				ContainerID: tc.record,
				Backend:     "fake",
				Version:     tc.ref,
				StartedAt:   time.Now().UTC(),
			})
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			testAgeFile(t, env.statePath())
			testAgeFile(t, env.settingsPath())
			beforeState := testCaptureFile(t, env.statePath())
			beforeSettings := testCaptureFile(t, env.settingsPath())
			if tc.shorten {
				listed, err := fake.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
				if err != nil {
					t.Fatalf("list labelled containers: %v", err)
				}
				if len(listed) != 1 || listed[0] != testFullID[:12] {
					t.Fatalf("listed containers %v, want the 12-char prefix %q", listed, testFullID[:12])
				}
			}

			backend := testDenyPull(t, fake)
			code, stdout, stderr := testRunUp(t, UpOptions{Image: tc.image, Backend: backend})
			if code != 0 {
				t.Fatalf("exit %d, want 0; attempted pulls %v; stderr %q", code, backend.deniedOps(), stderr)
			}
			want := testAlready(testUrlFor(port), "fake", tc.id, tc.ref)
			if stdout != want {
				t.Fatalf("stdout %q, want the one already-running summary %q", stdout, want)
			}
			if stderr != "" {
				t.Fatalf("healthy reuse wrote to stderr: %q", stderr)
			}
			if denied := backend.deniedOps(); len(denied) != 0 {
				t.Fatalf("healthy reuse attempted pulls %v", denied)
			}
			testWantReadOnly(t, fake)
			testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
			testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
			if got := testMtime(t, env.settingsPath()); !got.Equal(beforeSettings.info.ModTime()) {
				t.Fatalf("settings mtime moved to %v, want %v", got, beforeSettings.info.ModTime())
			}
		})
	}
}

// A changed upstream digest for the same tag is invisible to up: reuse is
// decided from the local record and labels, never the registry.
func TestUpReuseIgnoresRegistry(t *testing.T) {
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
	backend := testDenyPull(t, fake)
	code, _, stderr := testRunUp(t, UpOptions{Backend: backend})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if denied := backend.deniedOps(); len(denied) != 0 {
		t.Fatalf("reuse contacted the registry: %v", denied)
	}
}

// Case 2b: after a clean down the next up is a cold start with a fresh secret.
func TestUpFreshSecrets(t *testing.T) {
	env := testNewInstanceEnv(t)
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
		t.Fatal("first container carries no SEARXNG_SECRET")
	}

	afterFirstUp := len(fake.Calls())
	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 || stdout != testDownLine || stderr != "" {
		t.Fatalf("down: exit %d, stdout %q, stderr %q; want 0, %q, empty", code, stdout, stderr, testDownLine)
	}
	if _, err := os.Stat(env.settingsPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("down kept settings.yml: %v", err)
	}
	if pulled := fake.Pulled(); len(pulled) != 1 {
		t.Fatalf("down touched the image cache: pulled %v", pulled)
	}
	for _, call := range fake.Calls()[afterFirstUp:] {
		switch call.Op {
		case "list", "inspect", "stop", "remove":
		default:
			t.Fatalf("down ran the %q operation: %v", call.Op, testCallLog(fake.Calls()[afterFirstUp:]))
		}
	}

	fake.Publish(port)
	if code, _, stderr := testRunUp(t, UpOptions{Backend: fake}); code != 0 {
		t.Fatalf("second up: exit %d, want 0; stderr %q", code, stderr)
	}
	if pulled := fake.Pulled(); len(pulled) != 2 || pulled[0] != testDefaultImage || pulled[1] != testDefaultImage {
		t.Fatalf("pulled %v, want one cold pull per start and none from down", pulled)
	}
	second := testOnlyLabelled(t, fake)
	if second == first {
		t.Fatalf("the second cold start reused container %s", first)
	}
	secondSecret := fake.Env(second)["SEARXNG_SECRET"]
	if secondSecret == "" || secondSecret == firstSecret {
		t.Fatalf("second secret %q, want a fresh non-empty secret distinct from %q", secondSecret, firstSecret)
	}
}

// Case 3: a labelled container without a record is an orphan, never adopted.
func TestUpAdoptRefused(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "orphan-1", true, port, testDefaultImage, testSettingsSHA256())

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	message := testWantFailure(t, code, stdout, stderr, 5, "adopt_refused")
	testWantRefreshHint(t, message)
	if !strings.Contains(strings.ToLower(message), "container") {
		t.Fatalf("adopt_refused message %q does not say what is wrong", message)
	}
	testWantNoHTTP(t, s)
	testWantNoMutations(t, fake)
	testWantNoPull(t, fake)
	testWantNoLockfile(t, env)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("adopt_refused wrote a state record (stat err %v)", err)
	}
}

// Case 4: every invalid structural state is refused, never repaired.
func TestUpInvalidState(t *testing.T) {
	type row struct {
		name  string
		setup func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int)
		image string
		// wantMessage, when set, must appear in the refusal.
		wantMessage string
	}
	valid := func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
		testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
		testWriteState(t, env.statePath(), state.Instance{
			URL:         testUrlFor(port),
			ContainerID: "seeded-1",
			Backend:     "fake",
			Version:     testDefaultImage,
			StartedAt:   time.Now().UTC(),
		})
		testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	}
	cases := []row{
		{
			name: "stopped recorded container with no published port",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, "seeded-1", false, 0, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "not running",
		},
		{
			name: "settings label differs",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, strings.Repeat("0", 64))
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "settings",
		},
		{
			name: "settings bytes changed",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteFile(t, env.settingsPath(), []byte("use_default_settings: false\n"), 0o644)
			},
			wantMessage: "settings",
		},
		{
			name: "settings file missing",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				if err := os.Remove(env.settingsPath()); err != nil {
					t.Fatalf("remove settings fixture: %v", err)
				}
			},
			wantMessage: "settings",
		},
		{
			name: "image label disagrees with record",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, "seeded-1", true, port, testOtherImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "image",
		},
		{
			name:        "selected ref differs from healthy record",
			setup:       valid,
			image:       testOtherImage,
			wantMessage: "image",
		},
		{
			name: "state url names another port",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port + 1), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
			},
			wantMessage: "url",
		},
		{
			name: "state url has an extra path component",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port) + "/", ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
			},
			wantMessage: "url",
		},
		{
			name: "state url is noncanonical",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteState(t, env.statePath(), state.Instance{URL: fmt.Sprintf("http://localhost:%d", port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
			},
			wantMessage: "url",
		},
		{
			name: "owner label differs",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				fake.Seed(runtime.Container{ID: "seeded-1", Name: testContainerName(), Image: testDefaultImage, Labels: map[string]string{testLabelOwner: "someone-else", testLabelImage: testDefaultImage, testLabelSettings: testSettingsSHA256()}, Running: true, HostPort: port})
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "owner",
		},
		{
			name: "recorded backend differs",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "podman", Version: testDefaultImage})
			},
			wantMessage: "backend",
		},
		{
			name: "additional labelled container",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testSeedBlip(t, fake, "leftover-2", true, port+1, testDefaultImage, testSettingsSHA256())
			},
			wantMessage: "not the recorded",
		},
		{
			name: "record gone while a labelled container remains",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, "leftover-2", true, port, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "gone-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "gone",
		},
		{
			name: "stale record with no labelled container",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "gone-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "gone",
		},
		{
			name: "malformed state",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteFile(t, env.statePath(), []byte("{"), 0o600)
			},
		},
		{
			name: "incomplete state",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				testWriteFile(t, env.statePath(), []byte(`{"url":"`+testUrlFor(port)+`"}`), 0o600)
			},
		},
		{
			name: "state path is a dangling symlink",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
				if err := os.Symlink("gone.json", env.statePath()); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "state path is a directory",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				valid(t, env, fake, port)
				if err := os.Remove(env.statePath()); err != nil {
					t.Fatalf("remove state fixture: %v", err)
				}
				if err := os.MkdirAll(env.statePath(), 0o700); err != nil {
					t.Fatalf("make state path a directory: %v", err)
				}
			},
		},
		{
			name: "short id that is not the recorded container",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				testSeedBlip(t, fake, testFullID, true, port, testDefaultImage, testSettingsSHA256())
				testSeedBlip(t, fake, testOtherFullID, true, port+1, testDefaultImage, testSettingsSHA256())
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: testFullID[:12], Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "not the recorded",
		},
		{
			name: "recorded id resolves to an unlabelled container",
			setup: func(t *testing.T, env testInstanceEnv, fake *runtime.Fake, port int) {
				fake.Seed(runtime.Container{ID: "unlabelled-1", Name: "someone-elses", Running: true, HostPort: port})
				testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "unlabelled-1", Backend: "fake", Version: testDefaultImage})
				testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			},
			wantMessage: "owner",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)
			tc.setup(t, env, fake, port)
			var beforeState, beforeSettings *testFile
			if info, err := os.Stat(env.statePath()); err == nil && info.Mode().IsRegular() {
				f := testCaptureFile(t, env.statePath())
				beforeState = &f
			}
			if info, err := os.Stat(env.settingsPath()); err == nil && info.Mode().IsRegular() {
				f := testCaptureFile(t, env.settingsPath())
				beforeSettings = &f
			}

			code, stdout, stderr := testRunUp(t, UpOptions{Image: tc.image, Backend: fake})
			message := testWantFailure(t, code, stdout, stderr, 5, "state_mismatch")
			testWantRefreshHint(t, message)
			if tc.wantMessage != "" && !strings.Contains(strings.ToLower(message), strings.ToLower(tc.wantMessage)) {
				t.Fatalf("state_mismatch message %q does not carry the row's reason %q", message, tc.wantMessage)
			}
			testWantNoHTTP(t, s)
			testWantNoMutations(t, fake)
			testWantNoPull(t, fake)
			testWantNoLockfile(t, env)
			if beforeState != nil {
				testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), *beforeState, 0o600)
			}
			if beforeSettings != nil {
				testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), *beforeSettings, 0o644)
			}
		})
	}
}

// Case 5: a running but unreadiness-answering instance is invalid, not
// replaced. The existing bounded poll runs; the fixture answers 500.
func TestUpRunningReadinessFailureIsInvalidState(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	testAgeFile(t, env.statePath())
	testAgeFile(t, env.settingsPath())
	beforeState := testCaptureFile(t, env.statePath())
	beforeSettings := testCaptureFile(t, env.settingsPath())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	message := testWantFailure(t, code, out.String(), errb.String(), 5, "state_mismatch")
	testWantRefreshHint(t, message)
	if ctx.Err() != nil {
		t.Fatalf("caller context ended with %v; the fixture must fail readiness by itself", ctx.Err())
	}
	testWantNoMutations(t, fake)
	testWantNoPull(t, fake)
	testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
	testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
	if got := testOnlyLabelled(t, fake); got != "seeded-1" {
		t.Fatalf("labelled container %q, want the untouched seeded-1", got)
	}
}

func TestUpReuseReadinessHonoursCancellation(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testutil.Start(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	beforeState := testCaptureFile(t, env.statePath())
	beforeSettings := testCaptureFile(t, env.settingsPath())
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var trace testTrace
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		trace.record(r)
		cancel()
		<-r.Context().Done()
	})
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	message := testWantFailure(t, code, out.String(), errb.String(), 4, "runtime_error")
	if !strings.Contains(message, "context canceled") {
		t.Fatalf("readiness failure did not identify cancellation: %q", message)
	}
	testWantTrace(t, &trace, "GET /healthz")
	testWantReadOnly(t, fake)
	testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
	testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
}

// Case 6: healthy reuse verifies direct readiness, once or after a transient
// redirect; a redirect is never followed.
func TestUpHealthyReuseReadiness(t *testing.T) {
	cases := []struct {
		name    string
		respond func(*testutil.SearXNG, *testTrace)
		want    []string
	}{
		{name: "direct 204", respond: func(s *testutil.SearXNG, tr *testTrace) { testRespondDirect(s, tr) }, want: []string{"GET /healthz"}},
		{name: "transient redirect then 204", respond: func(s *testutil.SearXNG, tr *testTrace) { testRespondTransientHealthz(s, tr, nil) }, want: []string{"GET /healthz", "GET /healthz"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testutil.Start(t)
			var trace testTrace
			tc.respond(s, &trace)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "seeded-1", true, port, testDefaultImage, testSettingsSHA256())
			testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			testAgeFile(t, env.statePath())
			testAgeFile(t, env.settingsPath())
			beforeState := testCaptureFile(t, env.statePath())
			beforeSettings := testCaptureFile(t, env.settingsPath())

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			if want := testAlready(testUrlFor(port), "fake", "seeded-1", testDefaultImage); stdout != want {
				t.Fatalf("stdout %q, want %q", stdout, want)
			}
			testWantTrace(t, &trace, tc.want...)
			testWantReadOnly(t, fake)
			testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
			testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
		})
	}
}

// A cold start retries both redirects and temporary failures without
// following redirects, and saves state only after the direct 2xx.
func TestUpColdRetriesUntilReady(t *testing.T) {
	for _, tc := range []struct {
		name      string
		responses []int
	}{
		{"redirect", []int{302, 204}},
		{"server booting", []int{500, 500, 204}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testutil.Start(t)
			var trace testTrace
			stateAtDirect := make(chan error, 1)
			s.Respond(func(w http.ResponseWriter, r *http.Request) {
				trace.record(r)
				if r.URL.Path != "/healthz" {
					http.NotFound(w, r)
					return
				}
				attempt := trace.healthzAttempts() - 1
				status := tc.responses[min(attempt, len(tc.responses)-1)]
				if status == 302 {
					w.Header().Set("Location", "/landing")
				}
				if status == 204 {
					_, err := os.Stat(env.statePath())
					select {
					case stateAtDirect <- err:
					default:
					}
				}
				w.WriteHeader(status)
			})
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d, want 0; stderr %q, want empty", code, stderr)
			}
			inst, err := state.Load(env.statePath())
			if err != nil {
				t.Fatalf("load state: %v", err)
			}
			if want := testStarting(testDefaultImage) + testStarted(testUrlFor(port), "fake", inst.ContainerID, testDefaultImage); stdout != want {
				t.Fatalf("stdout %q, want %q", stdout, want)
			}
			wantTrace := make([]string, len(tc.responses))
			for i := range wantTrace {
				wantTrace[i] = "GET /healthz"
			}
			testWantTrace(t, &trace, wantTrace...)
			select {
			case err := <-stateAtDirect:
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("state record stat while serving 204: %v, want %v", err, os.ErrNotExist)
				}
			default:
				t.Fatal("the ready response was never served")
			}
		})
	}
}

// Case 8: a cold start whose /healthz always redirects never follows it and
// fails at the caller's deadline, cleaning up its container.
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
	testWantColdFailure(t, code, out.String(), errb.String(), 4, "start_failed", testDefaultImage)
	if elapsed < callerDeadline-250*time.Millisecond || elapsed > 3*time.Second {
		t.Fatalf("up took %v with a %v caller deadline", elapsed, callerDeadline)
	}
	testNoLabelled(t, fake)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file exists after a failed cold start (stat err %v)", err)
	}
}

// Case 9: the readiness ceiling is the caller's context too; a hanging healthz
// is bounded by a short caller deadline.
func TestUpHangingHealthzHonoursCallerDeadline(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	gate := make(chan struct{})
	t.Cleanup(func() { close(gate) })
	s.Respond(func(w http.ResponseWriter, r *http.Request) { <-gate })
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	began := time.Now()
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	elapsed := time.Since(began)
	testWantColdFailure(t, code, out.String(), errb.String(), 4, "start_failed", testDefaultImage)
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("up took %v with a 1s caller deadline, want under 1.5s", elapsed)
	}
	created := testCreatedID(t, fake)
	log := testCallLog(fake.Calls())
	if stop, remove := testIndexOf(log, "stop:"+created), testIndexOf(log, "remove:"+created); stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of %s before its remove", log, created)
	}
	testNoLabelled(t, fake)
}

// Case 10: a cold pull failure prints only the starting line, writes no state
// record and creates nothing.
func TestUpPullFailure(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("pull", errors.New("registry unreachable"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	message := testWantColdFailure(t, code, stdout, stderr, 4, "pull_failed", testDefaultImage)
	if len(testStderrLines(stderr)) != 1 {
		t.Fatalf("pull failure stderr %q, want only the JSON error", stderr)
	}
	if !strings.Contains(message, "registry unreachable") {
		t.Fatalf("pull_failed message %q lacks the runtime detail", message)
	}
	if creates := testCountOp(fake.Calls(), "create"); creates != 0 {
		t.Fatalf("%d creates after a failed pull, want none: %v", creates, testCallLog(fake.Calls()))
	}
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file exists after a failed pull (stat err %v)", err)
	}
	// The starting line precedes settings provisioning and the pull: the
	// settings file is the cold start's before the pull, not a success artefact.
	if _, err := os.Stat(env.settingsPath()); err != nil {
		t.Fatalf("settings file missing after the failed pull: %v", err)
	}
}

func TestUpRefCannotSplitLifecycleStatus(t *testing.T) {
	const ref = "test:bad\nforged line\r"
	const displayed = `test:bad\nforged line\r`
	for _, reject := range []bool{true, false} {
		name := "runtime accepts raw ref"
		if reject {
			name = "runtime rejects raw ref"
		}
		t.Run(name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			fake := &runtime.Fake{}
			if reject {
				fake.Fail("pull", errors.New("invalid image reference"))
			} else {
				fake.Publish(testPortOf(t, testStartHealthz(t)))
			}
			opts := UpOptions{Backend: fake, Image: ref}
			code, stdout, stderr := testRunUp(t, opts)
			for _, call := range fake.Calls() {
				if call.Op == "pull" && call.Image != ref || call.Op == "create" && call.Spec.Image != ref {
					t.Fatalf("image ref changed at runtime boundary: %+v", call)
				}
			}
			if got := testCountOp(fake.Calls(), "pull"); got != 1 {
				t.Fatalf("pull count %d, want one", got)
			}
			if reject {
				message := testWantColdFailure(t, code, stdout, stderr, 4, "pull_failed", displayed)
				if !strings.Contains(message, "invalid image reference") {
					t.Fatalf("missing runtime error detail: %s", message)
				}
				return
			}
			inst, err := state.Load(env.statePath())
			if err != nil || inst.Version != ref {
				t.Fatalf("saved ref %q (err %v), want %q", inst.Version, err, ref)
			}
			want := testStarting(displayed) + testStarted(inst.URL, inst.Backend, inst.ContainerID, displayed)
			if code != 0 || stdout != want || stderr != "" {
				t.Fatalf("cold: exit %d, stdout %q, stderr %q; want 0, %q, empty", code, stdout, stderr, want)
			}
			code, stdout, stderr = testRunUp(t, opts)
			want = testAlready(inst.URL, inst.Backend, inst.ContainerID, displayed)
			if code != 0 || stdout != want || stderr != "" {
				t.Fatalf("reuse: exit %d, stdout %q, stderr %q; want 0, %q, empty", code, stdout, stderr, want)
			}
		})
	}
}

// Case 11: a create failure is start_failed with no state and no container.
func TestUpCreateFailure(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("create", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 4, "start_failed", testDefaultImage)
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file exists after a failed create (stat err %v)", err)
	}
}

// Case 12: a name conflict on a clean slate is the cold start's create failure.
func TestUpNameConflict(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Seed(runtime.Container{ID: "squatter", Name: testContainerName(), Running: true})

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 4, "start_failed", testDefaultImage)
	if creates := testCountOp(fake.Calls(), "create"); creates != 1 {
		t.Fatalf("%d create attempts, want one: %v", creates, testCallLog(fake.Calls()))
	}
	testNoLabelled(t, fake)
	if _, err := fake.Inspect(context.Background(), "squatter"); err != nil {
		t.Fatalf("the squatter container is gone: %v", err)
	}
	if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file exists after a name conflict (stat err %v)", err)
	}
}

// Case 13: a failed start stops and removes the new container, best-effort.
func TestUpStartFailureCleansUp(t *testing.T) {
	testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("start", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 4, "start_failed", testDefaultImage)
	if len(testStderrLines(stderr)) != 1 {
		t.Fatalf("cleaned-up start failure stderr %q, want only the JSON error", stderr)
	}
	created := testCreatedID(t, fake)
	log := testCallLog(fake.Calls())
	if stop, remove := testIndexOf(log, "stop:"+created), testIndexOf(log, "remove:"+created); stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of %s before its remove", log, created)
	}
	testNoLabelled(t, fake)
}

// Case 14: a post-start inspect failure cleans up the started container.
func TestUpPostStartInspectFailureCleansUp(t *testing.T) {
	testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("inspect", errors.New("engine said no"))

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 4, "runtime_error", testDefaultImage)
	created := testCreatedID(t, fake)
	log := testCallLog(fake.Calls())
	if stop, remove := testIndexOf(log, "stop:"+created), testIndexOf(log, "remove:"+created); stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of %s before its remove", log, created)
	}
	testNoLabelled(t, fake)
}

// Case 15: a cleanup whose remove is refused names the labelled leftover after
// the single JSON error; the earlier per-operation notices are gone.
func TestUpCleanupFailureNamesLeftover(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("remove", errors.New("engine said no"))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	stderr := errb.String()
	testWantColdFailure(t, code, out.String(), stderr, 4, "start_failed", testDefaultImage)
	leftover := testOnlyLabelled(t, fake)
	named := false
	for _, line := range testAfterObjectLines(t, stderr) {
		if strings.Contains(line, leftover) {
			named = true
		}
	}
	if !named {
		t.Fatalf("no plain-text stderr line after the error object names the leftover %s; stderr %q", leftover, stderr)
	}
}

// Case 16: a stop failure does not skip the remove.
func TestUpCleanupBestEffort(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	fake.Fail("stop", errors.New("engine said no"))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: fake}, &out, &errb)
	testWantColdFailure(t, code, out.String(), errb.String(), 4, "start_failed", testDefaultImage)
	if stops := testCountOp(fake.Calls(), "stop"); stops != 1 {
		t.Fatalf("%d stop calls, want the cleanup's single one: %v", stops, testCallLog(fake.Calls()))
	}
	testNoLabelled(t, fake)
}

// Case 17: the cleanup survives a cancelled caller context.
func TestUpCleanupSurvivesCancelledContext(t *testing.T) {
	testNewInstanceEnv(t)
	s := testutil.Start(t)
	s.RespondHealthz(500)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	code := Up(ctx, UpOptions{Backend: testCtxGuardBackend{backend: fake}}, &out, &errb)
	testWantColdFailure(t, code, out.String(), errb.String(), 4, "start_failed", testDefaultImage)
	if err := ctx.Err(); err == nil {
		t.Fatal("the failed up returned with the caller's context still live")
	}
	testNoLabelled(t, fake)
}

// Case 18: an invalid cold read-back port is start_failed and cleaned up.
func TestUpColdInvalidPublishedPort(t *testing.T) {
	testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	fake.Publish(70000)

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 4, "start_failed", testDefaultImage)
	created := testCreatedID(t, fake)
	testWantOrder(t, testCallLog(fake.Calls()), "create:"+testContainerName(), "start:"+created, "stop:"+created, "remove:"+created)
	testNoLabelled(t, fake)
}

// Case 19: a state-save failure after readiness cleans up the new container;
// the cleanup's own failure is the only later warning.
func TestUpStateSaveFailureCleansUp(t *testing.T) {
	cases := []struct {
		name string
		fail bool
	}{
		{name: "cleanup succeeds"},
		{name: "cleanup fails", fail: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
			if err := os.Chmod(env.stateDir(), 0o555); err != nil {
				t.Fatalf("make state dir read-only: %v", err)
			}
			t.Cleanup(func() { _ = os.Chmod(env.stateDir(), 0o700) })
			if f, err := os.CreateTemp(env.stateDir(), "probe"); err == nil {
				f.Close()
				os.Remove(f.Name())
				t.Skip("the state directory is writable by this process; state-save failure cannot be produced")
			}
			if tc.fail {
				fake.Fail("remove", errors.New("engine said no"))
			}

			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			testWantColdFailure(t, code, stdout, stderr, 5, "settings_write", testDefaultImage)
			if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("state file exists after a failed save (stat err %v)", err)
			}
			if tc.fail {
				leftover := testOnlyLabelled(t, fake)
				named := false
				for _, line := range testAfterObjectLines(t, stderr) {
					if strings.Contains(line, leftover) {
						named = true
					}
				}
				if !named {
					t.Fatalf("no plain-text line after the error names the leftover %s; stderr %q", leftover, stderr)
				}
			} else {
				testNoLabelled(t, fake)
			}
		})
	}
}

// Case 20: settings provisioning is cold-start work: equal bytes keep their
// identity and are chmodded to 0644; differing bytes are rewritten; a missing
// file is created.
func TestUpColdSettingsProvisioning(t *testing.T) {
	cases := []struct {
		name      string
		seed      []byte
		mode      os.FileMode
		wantWrite bool
	}{
		{name: "equal bytes at 0600", seed: testEmbeddedSettings, mode: 0o600},
		{name: "differing bytes", seed: []byte("use_default_settings: false\n"), mode: 0o644, wantWrite: true},
		{name: "missing file", mode: 0o644, wantWrite: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			fake := &runtime.Fake{}
			fake.Publish(port)
			if tc.seed != nil {
				testWriteFile(t, env.settingsPath(), tc.seed, tc.mode)
				testAgeFile(t, env.settingsPath())
			}
			var before *testFile
			if tc.seed != nil {
				f := testCaptureFile(t, env.settingsPath())
				before = &f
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
			if got := testPerm(t, env.settingsPath()); got != 0o644 {
				t.Fatalf("settings file mode %o, want 0644", got)
			}
			if before != nil {
				after := testCaptureFile(t, env.settingsPath())
				if tc.wantWrite {
					if os.SameFile(before.info, after.info) && after.info.ModTime().Equal(before.info.ModTime()) {
						t.Fatalf("differing settings were not rewritten")
					}
				} else {
					testWantSameFile(t, "settings file", after, *before, 0o644)
				}
			}
		})
	}
}

// Equal embedded bytes with a Linux special bit are corrected to exactly 0644
// at the bind source without replacing the file.
func TestUpSettingsClearsSpecialBits(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	if err := os.Chmod(env.settingsPath(), os.ModeSticky|0o644); err != nil {
		t.Fatalf("chmod the sticky fixture: %v", err)
	}
	info, err := os.Stat(env.settingsPath())
	if err != nil {
		t.Fatalf("stat the sticky fixture: %v", err)
	}
	if info.Mode()&os.ModeSticky == 0 {
		t.Fatalf("fixture mode %v carries no sticky bit", info.Mode())
	}
	before := testCaptureFile(t, env.settingsPath())

	code, _, stderr := testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	after := testCaptureFile(t, env.settingsPath())
	if !os.SameFile(before.info, after.info) || !bytes.Equal(after.data, before.data) {
		t.Fatalf("the settings file was replaced, want the same inode and bytes")
	}
	if after.info.Mode() != 0o644 {
		t.Fatalf("settings mode %v (%#o), want exactly 0644 with no special bits", after.info.Mode(), uint32(after.info.Mode()))
	}
}

// Case 21: an unreadable settings file is settings_write before any pull or
// create.
func TestUpSettingsWriteFails(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	if err := os.MkdirAll(env.settingsPath(), 0o755); err != nil {
		t.Fatalf("create settings path as a directory: %v", err)
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 5, "settings_write", testDefaultImage)
	if pulls := testCountOp(fake.Calls(), "pull"); pulls != 0 {
		t.Fatalf("%d pulls, want none: %v", pulls, testCallLog(fake.Calls()))
	}
	if creates := testCountOp(fake.Calls(), "create"); creates != 0 {
		t.Fatalf("%d creates, want none: %v", creates, testCallLog(fake.Calls()))
	}
}

// Case 22: equal embedded settings at 0000 are unreadable under this UID; the
// refusal writes no state and leaves the file untouched.
func TestUpSettingsUnreadableFails(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o000)
	if err := os.Chmod(env.settingsPath(), 0o000); err != nil {
		t.Fatalf("chmod settings fixture: %v", err)
	}
	before, err := os.Stat(env.settingsPath())
	if err != nil {
		t.Fatalf("stat settings fixture: %v", err)
	}
	if _, err := os.ReadFile(env.settingsPath()); err == nil {
		t.Skip("the 0000 settings fixture is readable by this process; the refusal cannot be observed")
	}

	code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
	testWantColdFailure(t, code, stdout, stderr, 5, "settings_write", testDefaultImage)
	if pulls, creates := testCountOp(fake.Calls(), "pull"), testCountOp(fake.Calls(), "create"); pulls != 0 || creates != 0 {
		t.Fatalf("call log %v carries a pull or create before the settings refusal", testCallLog(fake.Calls()))
	}
	after, err := os.Stat(env.settingsPath())
	if err != nil {
		t.Fatalf("stat the settings file after the refusal: %v", err)
	}
	if !os.SameFile(before, after) || after.Mode() != 0o000 {
		t.Fatalf("the refused up replaced or changed the 0000 settings file: %v", after.Mode())
	}
}

// Case 23: the cleanup deadline is the detached one, not the caller's.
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
	code := testAwaitCode(t, "the wedged cleanup", done, 5*time.Second)
	elapsed := time.Since(start)
	if elapsed >= 2*time.Second {
		t.Fatalf("up returned after %v, want the cleanup deadline %v", elapsed, cleanupDeadline)
	}
	stderr := errb.String()
	testWantColdFailure(t, code, out.String(), stderr, 4, "start_failed", testDefaultImage)
	leftover := testOnlyLabelled(t, fake)
	named := false
	for _, line := range testAfterObjectLines(t, stderr) {
		if strings.Contains(line, leftover) {
			named = true
		}
	}
	if !named {
		t.Fatalf("no plain-text line after the error names the leftover %s; stderr %q", leftover, stderr)
	}
}

// Case 24: the embedded settings carry the frozen M15 engine set.
func TestEmbeddedSettingsKeepOnly(t *testing.T) {
	const bareDefault = "use_default_settings: true"
	if bytes.Contains(settingsBytes, []byte(bareDefault)) {
		t.Fatalf("the embedded settings still carry %q", bareDefault)
	}
	want := []string{"google cse", "google cse images", "github", "stackoverflow", "mdn", "duckduckgo", "brave"}
	got, err := testKeepOnlyEntries(settingsBytes)
	if err != nil {
		t.Fatalf("the embedded settings put keep_only at the wrong depth: %v", err)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("keep_only carries %v, want %v", got, want)
	}
}

// Case 25: down removes owned containers and generated files, leaves foreign
// and unlabelled containers and unrelated files, keeps the directory inode and
// prints one summary.
func TestDownMixedCleanup(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, 41000, testDefaultImage, testSettingsSHA256())
	testSeedBlip(t, fake, "leftover-run", true, 41001, testDefaultImage, testSettingsSHA256())
	testSeedBlip(t, fake, "leftover-stop", false, 41002, testDefaultImage, testSettingsSHA256())
	fake.Seed(runtime.Container{ID: "foreign-1", Name: "foreign", Labels: map[string]string{testLabelOwner: "1001"}, Running: true, HostPort: 41003})
	fake.Seed(runtime.Container{ID: "plain-1", Name: "plain", Running: true, HostPort: 41004})
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage, StartedAt: time.Now().UTC()})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	testWriteFile(t, filepath.Join(env.stateDir(), "notes.txt"), []byte("keep me\n"), 0o600)
	for _, name := range []string{".instance-1.json", ".instance-42.json"} {
		testWriteFile(t, filepath.Join(env.stateDir(), name), []byte("{}\n"), 0o600)
	}
	testWriteFile(t, filepath.Join(env.stateDir(), ".instance-ab.json"), []byte("{}\n"), 0o600)
	beforeDir, err := os.Stat(env.stateDir())
	if err != nil {
		t.Fatalf("stat state dir: %v", err)
	}

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
	}
	if stdout != testDownLine {
		t.Fatalf("stdout %q, want the one down summary %q", stdout, testDownLine)
	}
	if stderr != "" {
		t.Fatalf("successful down wrote to stderr: %q", stderr)
	}
	for _, id := range []string{"seeded-1", "leftover-run", "leftover-stop"} {
		if _, err := fake.Inspect(context.Background(), id); !errors.Is(err, runtime.NotFound) {
			t.Fatalf("owned container %s survived down (inspect err %v)", id, err)
		}
	}
	for _, id := range []string{"foreign-1", "plain-1"} {
		if _, err := fake.Inspect(context.Background(), id); err != nil {
			t.Fatalf("unowned container %s was removed: %v", id, err)
		}
	}
	for _, call := range fake.Calls() {
		switch call.Op {
		case "list", "inspect", "stop", "remove":
		default:
			t.Fatalf("down ran the %q operation: %v", call.Op, testCallLog(fake.Calls()))
		}
	}
	for _, id := range []string{"seeded-1", "leftover-run", "leftover-stop"} {
		if testIndexOf(testCallLog(fake.Calls()), "remove:"+id) < 0 {
			t.Fatalf("down did not remove %s: %v", id, testCallLog(fake.Calls()))
		}
	}
	if testIndexOf(testCallLog(fake.Calls()), "remove:foreign-1") >= 0 || testIndexOf(testCallLog(fake.Calls()), "remove:plain-1") >= 0 {
		t.Fatalf("down removed an unowned container: %v", testCallLog(fake.Calls()))
	}
	afterDir, err := os.Stat(env.stateDir())
	if err != nil {
		t.Fatalf("stat state dir after down: %v", err)
	}
	if !os.SameFile(beforeDir, afterDir) {
		t.Fatalf("down replaced the state directory inode")
	}
	entries, err := os.ReadDir(env.stateDir())
	if err != nil {
		t.Fatalf("read state dir after down: %v", err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if strings.Join(names, ",") != ".instance-ab.json,notes.txt" {
		t.Fatalf("state dir entries %v, want [.instance-ab.json notes.txt]", names)
	}
	testWantNoLockfile(t, env)
}

// Case 26: a record alone is not authority to delete an unowned container.
func TestDownRecordedUnownedUntouched(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	fake.Seed(runtime.Container{ID: "foreign-1", Name: "foreign", Running: true, HostPort: 41000})
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "foreign-1", Backend: "fake", Version: testDefaultImage})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 || stdout != testDownLine || stderr != "" {
		t.Fatalf("down: exit %d, stdout %q, stderr %q; want 0, %q, empty", code, stdout, stderr, testDownLine)
	}
	if testIndexOf(testCallLog(fake.Calls()), "stop:foreign-1") >= 0 || testIndexOf(testCallLog(fake.Calls()), "remove:foreign-1") >= 0 {
		t.Fatalf("down mutated an unowned recorded id: %v", testCallLog(fake.Calls()))
	}
	if _, err := fake.Inspect(context.Background(), "foreign-1"); err != nil {
		t.Fatalf("the unowned recorded container is gone: %v", err)
	}
	testWantNoStateArtifacts(t, env)
	testWantStateDir(t, env, 0o700)
}

// Case 27: malformed and stale records never stop the label sweep.
func TestDownMalformedAndStaleRecords(t *testing.T) {
	cases := []struct {
		name  string
		write func(t *testing.T, env testInstanceEnv, port int)
	}{
		{name: "malformed", write: func(t *testing.T, env testInstanceEnv, port int) {
			testWriteFile(t, env.statePath(), []byte("{"), 0o600)
		}},
		{name: "stale id", write: func(t *testing.T, env testInstanceEnv, port int) {
			testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(port), ContainerID: "gone-1", Backend: "fake", Version: testDefaultImage})
		}},
		{name: "incomplete", write: func(t *testing.T, env testInstanceEnv, port int) {
			testWriteFile(t, env.statePath(), []byte(`{"url":"`+testUrlFor(port)+`"}`), 0o600)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			fake := &runtime.Fake{}
			testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())
			tc.write(t, env, 41000)
			testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)

			code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
			if code != 0 || stdout != testDownLine || stderr != "" {
				t.Fatalf("down: exit %d, stdout %q, stderr %q; want 0, %q, empty", code, stdout, stderr, testDownLine)
			}
			if _, err := fake.Inspect(context.Background(), "leftover-1"); !errors.Is(err, runtime.NotFound) {
				t.Fatalf("the labelled leftover survived (inspect err %v)", err)
			}
			testWantNoStateArtifacts(t, env)
		})
	}
}

// Case 27b: the label sweep's wire lists a 12-char id; down hands that listed
// abbreviation to stop and remove, and the container goes.
func TestDownSweepsShortListedID(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, testFullID, true, 41000, testDefaultImage, testSettingsSHA256())
	listed, err := fake.ListByLabel(context.Background(), testLabelOwner, testUidLabel())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(listed) != 1 || listed[0] != testFullID[:12] {
		t.Fatalf("listed containers %v, want the single 12-char prefix %q", listed, testFullID[:12])
	}

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	if code != 0 || stdout != testDownLine || stderr != "" {
		t.Fatalf("down: exit %d, stdout %q, stderr %q; want 0, %q, empty", code, stdout, stderr, testDownLine)
	}
	log := testCallLog(fake.Calls())
	id := ""
	for _, call := range fake.Calls() {
		if call.Op == "stop" {
			id = call.ID
			break
		}
	}
	if id == "" {
		t.Fatalf("call log %v carries no stop of the listed container", log)
	}
	if id != testFullID[:12] && id != testFullID {
		t.Fatalf("stop carried id %q, want the listed prefix %q or the stored full id", id, testFullID[:12])
	}
	stop, remove := testIndexOf(log, "stop:"+id), testIndexOf(log, "remove:"+id)
	if stop < 0 || remove < 0 || stop > remove {
		t.Fatalf("call log %v, want a stop of %s before its remove", log, id)
	}
	if got := testStopSeconds(t, fake, id); got != 5 {
		t.Fatalf("stop timeout %d, want 5", got)
	}
	if _, err := fake.Inspect(context.Background(), testFullID); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("the seeded container survived down (inspect err %v)", err)
	}
	testWantNoStateArtifacts(t, env)
	testWantStateDir(t, env, 0o700)
}

// Case 28: down is truthful when there was nothing to do, twice.
func TestDownNothingToDo(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	for i := 0; i < 2; i++ {
		code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
		if code != 0 || stdout != testDownLine || stderr != "" {
			t.Fatalf("down %d: exit %d, stdout %q, stderr %q; want 0, %q, empty", i+1, code, stdout, stderr, testDownLine)
		}
		testWantNoStateArtifacts(t, env)
		testWantStateDir(t, env, 0o700)
	}
	testWantNoMutations(t, fake)
}

// Case 29: a missing runtime still removes generated files, then reports exit
// 4 with empty stdout.
func TestDownRuntimeMissingStillCleansFiles(t *testing.T) {
	env := testNewInstanceEnv(t)
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "gone-1", Backend: "nerdctl", Version: testDefaultImage})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	testWriteFile(t, filepath.Join(env.stateDir(), ".instance-7.json"), []byte("{}\n"), 0o600)
	t.Setenv("PATH", t.TempDir())

	code, stdout, stderr := testRunDown(t, DownOptions{})
	testWantFailure(t, code, stdout, stderr, 4, "no_runtime")
	testWantNoStateArtifacts(t, env)
	if _, err := os.Stat(filepath.Join(env.stateDir(), ".instance-7.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("generated temp file survives a missing-runtime down (stat err %v)", err)
	}
	testWantStateDir(t, env, 0o700)
}

// Case 30: a list failure is exit 4 after file cleanup, with empty stdout.
func TestDownListFailure(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	fake.Fail("list", errors.New("engine said no"))
	testSeedBlip(t, fake, "recorded-1", true, 41000, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "recorded-1", Backend: "other-backend", Version: testDefaultImage})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
	message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
	if !strings.Contains(message, "engine said no") {
		t.Fatalf("error does not identify list failure: %s", message)
	}
	if _, err := fake.Inspect(context.Background(), "recorded-1"); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("verified recorded container survived a failed sweep (inspect err %v)", err)
	}
	testWantNoStateArtifacts(t, env)
}

// Case 31: every safe step is attempted after a stop/remove/file failure; the
// first failure is reported once and no success line is printed.
func TestDownBestEffort(t *testing.T) {
	t.Run("stop failure does not skip remove or files", func(t *testing.T) {
		env := testNewInstanceEnv(t)
		fake := &runtime.Fake{}
		testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())
		testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())
		testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
		fake.Fail("stop", errors.New("engine said no"))

		code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
		message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
		if !strings.Contains(message, "stop") {
			t.Fatalf("error %q does not name the stop failure", message)
		}
		if got := testCountOp(fake.Calls(), "stop"); got != 2 {
			t.Fatalf("stop calls %d, want 2: %v", got, testCallLog(fake.Calls()))
		}
		if got := testCountOp(fake.Calls(), "remove"); got != 2 {
			t.Fatalf("remove calls %d, want 2 despite the failed stops: %v", got, testCallLog(fake.Calls()))
		}
		testNoLabelled(t, fake)
		testWantNoStateArtifacts(t, env)
	})
	t.Run("remove failure still deletes generated files", func(t *testing.T) {
		env := testNewInstanceEnv(t)
		fake := &runtime.Fake{}
		testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())
		fake.Seed(runtime.Container{ID: "foreign-1", Name: "foreign", Labels: map[string]string{testLabelOwner: "1001"}, Running: true, HostPort: 41001})
		fake.Seed(runtime.Container{ID: "plain-1", Name: "plain", Running: true, HostPort: 41002})
		testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "leftover-1", Backend: "fake", Version: testDefaultImage})
		testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
		fake.Fail("remove", errors.New("engine said no"))

		code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
		message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
		if !strings.Contains(message, "remove") {
			t.Fatalf("error %q does not name the remove failure", message)
		}
		testWantNoStateArtifacts(t, env)
		if _, err := fake.Inspect(context.Background(), "leftover-1"); err != nil {
			t.Fatalf("the failed remove's container is gone: %v", err)
		}
		for _, id := range []string{"foreign-1", "plain-1"} {
			if _, err := fake.Inspect(context.Background(), id); err != nil {
				t.Fatalf("unowned container %s was removed during a failed down: %v", id, err)
			}
		}
	})
	t.Run("recorded failure still sweeps a labelled leftover", func(t *testing.T) {
		env := testNewInstanceEnv(t)
		fake := &runtime.Fake{}
		testSeedBlip(t, fake, "seeded-1", true, 41000, testDefaultImage, testSettingsSHA256())
		testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())
		testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
		testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
		fake.Fail("stop", errors.New("engine said no"))

		code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
		message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
		if !strings.Contains(message, "seeded-1") {
			t.Fatalf("error %q does not report the recorded container's first failure", message)
		}
		log := testCallLog(fake.Calls())
		if testIndexOf(log, "stop:leftover-2") < 0 || testIndexOf(log, "remove:leftover-2") < 0 {
			t.Fatalf("call log %v does not sweep the labelled leftover after the recorded failure", log)
		}
		testNoLabelled(t, fake)
		testWantNoStateArtifacts(t, env)
	})
	t.Run("state file removal failure still cleans the rest", func(t *testing.T) {
		env := testNewInstanceEnv(t)
		fake := &runtime.Fake{}
		testSeedBlip(t, fake, "leftover-1", true, 41000, testDefaultImage, testSettingsSHA256())
		if err := os.MkdirAll(env.statePath(), 0o700); err != nil {
			t.Fatalf("create state path as a directory: %v", err)
		}
		testWriteFile(t, filepath.Join(env.statePath(), "keep.json"), []byte("{}\n"), 0o600)
		testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)

		code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
		message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
		if !strings.Contains(message, "instance.json") {
			t.Fatalf("error %q does not name the state file", message)
		}
		if _, err := fake.Inspect(context.Background(), "leftover-1"); !errors.Is(err, runtime.NotFound) {
			t.Fatalf("the labelled leftover survived (inspect err %v)", err)
		}
		if _, err := os.Stat(env.settingsPath()); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("settings file survives a state-file removal failure (stat err %v)", err)
		}
	})
}

// Case 31b: an anonymous-volume warning from the runtime's remove is a
// failure, reported once in the JSON error; the container itself is gone and
// the warning is not repeated as a plain-text line.
func TestDownReportsAnonymousVolumeWarning(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "seeded-1", true, 41000, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	backend := &testVolumeWarningBackend{Backend: fake}

	code, stdout, stderr := testRunDown(t, DownOptions{Backend: backend})
	message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
	if !strings.Contains(strings.ToLower(message), "anonymous volume") {
		t.Fatalf("error %q does not identify the anonymous-volume failure", message)
	}
	if _, err := fake.Inspect(context.Background(), "seeded-1"); !errors.Is(err, runtime.NotFound) {
		t.Fatalf("the removed container survived (inspect err %v)", err)
	}
	for _, line := range testStderrLines(stderr) {
		if strings.HasPrefix(line, "{") {
			continue
		}
		if strings.Contains(strings.ToLower(line), "anonymous volume") {
			t.Fatalf("the anonymous-volume failure is repeated as a plain-text line: %q", line)
		}
	}
	testWantNoStateArtifacts(t, env)
}

func TestDownPreservesLaterAnonymousVolumeWarning(t *testing.T) {
	env := testNewInstanceEnv(t)
	fake := &runtime.Fake{}
	testSeedBlip(t, fake, "recorded-1", true, 41000, testDefaultImage, testSettingsSHA256())
	testSeedBlip(t, fake, "leftover-2", true, 41001, testDefaultImage, testSettingsSHA256())
	testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "recorded-1", Backend: "fake", Version: testDefaultImage})
	backend := &testVolumeWarningBackend{Backend: fake, onlyID: "leftover-2"}
	code, stdout, stderr := testRunDown(t, DownOptions{Backend: backend})
	message := testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
	if !strings.Contains(message, "recorded removal failure") {
		t.Fatalf("want the first removal failure in JSON, got %q", message)
	}
	if lines := testAfterObjectLines(t, stderr); len(lines) != 1 || !strings.Contains(lines[0], "failed to remove anonymous volumes") || !strings.Contains(lines[0], "leftover-2") {
		t.Fatalf("want one later warning identifying the leftover's anonymous-volume failure, got %q", lines)
	}
	testWantNoStateArtifacts(t, env)
}

type testVolumeWarningBackend struct {
	runtime.Backend
	onlyID string
}

func (b *testVolumeWarningBackend) Remove(ctx context.Context, id string) error {
	if b.onlyID != "" && id != b.onlyID {
		return errors.New("recorded removal failure")
	}
	if err := b.Backend.Remove(ctx, id); err != nil {
		return err
	}
	return &runtime.VolumeWarningError{Op: "rm " + id, Detail: "failed to remove anonymous volumes [vol-1]"}
}

// Case 32: the fail-fast directory lock. A held lock returns immediately with
// empty stdout, one contention error, no backend calls and no file writes; the
// uncontended command then succeeds.
func TestLifecycleLockContention(t *testing.T) {
	t.Run("up", func(t *testing.T) {
		env := testNewInstanceEnv(t)
		s := testStartHealthz(t)
		port := testPortOf(t, s)
		fake := &runtime.Fake{}
		fake.Publish(port)
		if err := os.MkdirAll(env.stateDir(), 0o700); err != nil {
			t.Fatalf("create state dir: %v", err)
		}
		held := testHoldStateDir(t, env.stateDir())

		done := make(chan struct {
			code           int
			stdout, stderr string
		}, 1)
		go func() {
			code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
			done <- struct {
				code           int
				stdout, stderr string
			}{code, stdout, stderr}
		}()
		select {
		case got := <-done:
			message := testWantFailure(t, got.code, got.stdout, got.stderr, 4, "runtime_error")
			if lines := testStderrLines(got.stderr); len(lines) != 1 {
				t.Fatalf("contended command wrote %d stderr lines, want only the one contention error: %q", len(lines), got.stderr)
			}
			if !strings.Contains(strings.ToLower(message), "lock") {
				t.Fatalf("contention message %q does not name the lock", message)
			}
			if calls := fake.Calls(); len(calls) != 0 {
				t.Fatalf("contended up reached the backend: %v", testCallLog(calls))
			}
			if _, err := os.Stat(env.statePath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("contended up wrote the state record (stat err %v)", err)
			}
			if _, err := os.Stat(env.settingsPath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("contended up wrote settings.yml (stat err %v)", err)
			}
			testWantNoLockfile(t, env)
		case <-time.After(2 * time.Second):
			t.Fatal("contended up did not return promptly; the lock is not nonblocking")
		}

		// Release and change every environment-selected path: the same
		// account-home fixture is still the one fixed managed path.
		if err := held.Unlock(); err != nil {
			t.Fatalf("release the lock: %v", err)
		}
		testChangeEnvironmentPaths(t)
		code, stdout, stderr := testRunUp(t, UpOptions{Backend: fake})
		if code != 0 {
			t.Fatalf("uncontended up: exit %d, want 0; stderr %q", code, stderr)
		}
		inst, err := state.Load(env.statePath())
		if err != nil {
			t.Fatalf("load state after uncontended up: %v", err)
		}
		if want := testStarting(testDefaultImage) + testStarted(testUrlFor(port), "fake", inst.ContainerID, testDefaultImage); stdout != want {
			t.Fatalf("uncontended up stdout %q, want %q", stdout, want)
		}
	})
	t.Run("down", func(t *testing.T) {
		env := testNewInstanceEnv(t)
		fake := &runtime.Fake{}
		testSeedBlip(t, fake, "seeded-1", true, 41000, testDefaultImage, testSettingsSHA256())
		testWriteState(t, env.statePath(), state.Instance{URL: testUrlFor(41000), ContainerID: "seeded-1", Backend: "fake", Version: testDefaultImage})
		testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
		testAgeFile(t, env.settingsPath())
		beforeSettings := testCaptureFile(t, env.settingsPath())
		held := testHoldStateDir(t, env.stateDir())

		done := make(chan struct {
			code           int
			stdout, stderr string
		}, 1)
		go func() {
			code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
			done <- struct {
				code           int
				stdout, stderr string
			}{code, stdout, stderr}
		}()
		select {
		case got := <-done:
			message := testWantFailure(t, got.code, got.stdout, got.stderr, 4, "runtime_error")
			if lines := testStderrLines(got.stderr); len(lines) != 1 {
				t.Fatalf("contended command wrote %d stderr lines, want only the one contention error: %q", len(lines), got.stderr)
			}
			if !strings.Contains(strings.ToLower(message), "lock") {
				t.Fatalf("contention message %q does not name the lock", message)
			}
			if calls := fake.Calls(); len(calls) != 0 {
				t.Fatalf("contended down reached the backend: %v", testCallLog(calls))
			}
			testWantStateDir(t, env, 0o700)
			if _, err := os.Stat(env.statePath()); err != nil {
				t.Fatalf("contended down changed the state record: %v", err)
			}
			testWantSameFile(t, "settings file after contention", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
		case <-time.After(2 * time.Second):
			t.Fatal("contended down did not return promptly; the lock is not nonblocking")
		}

		if err := held.Unlock(); err != nil {
			t.Fatalf("release the lock: %v", err)
		}
		testChangeEnvironmentPaths(t)
		code, stdout, stderr := testRunDown(t, DownOptions{Backend: fake})
		if code != 0 || stdout != testDownLine || stderr != "" {
			t.Fatalf("uncontended down: exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		testWantNoStateArtifacts(t, env)
	})
}

// Case 33: the lock is held through the last backend operation and released
// afterwards.
func TestLifecycleHoldsDirectoryLock(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	backend := &testLockProbeBackend{Backend: fake, dir: env.stateDir()}

	code, _, stderr := testRunUp(t, UpOptions{Backend: backend})
	if code != 0 {
		t.Fatalf("up: exit %d, want 0; stderr %q", code, stderr)
	}
	if backend.missed != "" {
		t.Fatalf("the flow reached %s without holding the directory lock", backend.missed)
	}
	testCanLockStateDir(t, env.stateDir())

	code, _, stderr = testRunDown(t, DownOptions{Backend: backend})
	if code != 0 {
		t.Fatalf("down: exit %d, want 0; stderr %q", code, stderr)
	}
	if backend.missed != "" {
		t.Fatalf("down reached %s without holding the directory lock", backend.missed)
	}
	testCanLockStateDir(t, env.stateDir())
}

// Case 34: account lookup failure never selects an environment path.
func TestAccountLookupFailureNoEnvironmentFallback(t *testing.T) {
	base := t.TempDir()
	envHome := filepath.Join(base, "env-home")
	envState := filepath.Join(base, "env-state")
	t.Setenv("HOME", envHome)
	t.Setenv("XDG_STATE_HOME", envState)
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(base, "env-run"))
	t.Setenv("TMPDIR", filepath.Join(base, "env-tmp"))
	envRecord := filepath.Join(envState, "blip", "instance.json")
	testWriteFile(t, envRecord, []byte(`{"url":"http://127.0.0.1:1"}`), 0o600)
	before := testCaptureFile(t, envRecord)

	old := state.LookupAccountHome
	state.LookupAccountHome = func(string) (string, error) { return "", errors.New("account lookup failed") }
	t.Cleanup(func() { state.LookupAccountHome = old })

	cases := []struct {
		name string
		run  func() (int, string, string)
	}{
		{name: "up", run: func() (int, string, string) {
			var out, errb bytes.Buffer
			code := Up(context.Background(), UpOptions{Backend: &runtime.Fake{}}, &out, &errb)
			return code, out.String(), errb.String()
		}},
		{name: "down", run: func() (int, string, string) {
			var out, errb bytes.Buffer
			code := Down(context.Background(), DownOptions{Backend: &runtime.Fake{}}, &out, &errb)
			return code, out.String(), errb.String()
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := tc.run()
			testWantFailure(t, code, stdout, stderr, 4, "runtime_error")
			testWantSameFile(t, "environment state record", testCaptureFile(t, envRecord), before, 0o600)
		})
	}
}

// Case 35: normal cold start and down create the managed directory at 0700 and
// never a lockfile.
func TestLifecycleDirectoryMode(t *testing.T) {
	env := testNewInstanceEnv(t)
	if _, err := os.Stat(env.stateDir()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("managed directory already exists before the case: %v", err)
	}
	code, _, stderr := testRunDown(t, DownOptions{Backend: &runtime.Fake{}})
	if code != 0 {
		t.Fatalf("down: exit %d, want 0; stderr %q", code, stderr)
	}
	testWantStateDir(t, env, 0o700)
	if err := os.Remove(env.stateDir()); err != nil {
		t.Fatalf("remove the empty managed directory for the cold-start half: %v", err)
	}

	s := testStartHealthz(t)
	port := testPortOf(t, s)
	fake := &runtime.Fake{}
	fake.Publish(port)
	code, _, stderr = testRunUp(t, UpOptions{Backend: fake})
	if code != 0 {
		t.Fatalf("up: exit %d, want 0; stderr %q", code, stderr)
	}
	testWantStateDir(t, env, 0o700)
}

// ---------------------------------------------------------------------------
// Fixtures and helpers below this line are shared by the cases above.
// ---------------------------------------------------------------------------

// testChangeEnvironmentPaths points HOME and every XDG/TMP variable at new,
// unrelated directories after the account-home seam is installed.
func testChangeEnvironmentPaths(t *testing.T) {
	t.Helper()
	base := t.TempDir()
	for name, sub := range map[string]string{
		"HOME":            "home",
		"XDG_STATE_HOME":  "state",
		"XDG_RUNTIME_DIR": "run",
		"TMPDIR":          "tmp",
	} {
		dir := filepath.Join(base, sub)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Setenv(name, dir)
	}
}

func testHoldStateDir(t *testing.T, dir string) *flock.Flock {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("create %s: %v", dir, err)
	}
	lock := flock.New(dir, flock.SetFlag(os.O_RDONLY))
	ok, err := lock.TryLock()
	if err != nil || !ok {
		t.Fatalf("hold the directory lock %s: ok=%v err=%v", dir, ok, err)
	}
	t.Cleanup(func() { _ = lock.Unlock() })
	return lock
}

func testCanLockStateDir(t *testing.T, dir string) {
	t.Helper()
	lock := flock.New(dir, flock.SetFlag(os.O_RDONLY))
	ok, err := lock.TryLock()
	if err != nil || !ok {
		t.Fatalf("the directory lock %s is still held after the command returned: ok=%v err=%v", dir, ok, err)
	}
	_ = lock.Unlock()
}

func testAfterObjectLines(t *testing.T, stderr string) []string {
	t.Helper()
	lines := testStderrLines(stderr)
	objects, objectAt := 0, -1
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

func testCreatedID(t *testing.T, f *runtime.Fake) string {
	t.Helper()
	created := ""
	for _, call := range f.Calls() {
		if call.Op == "start" {
			created = call.ID
		}
	}
	if created == "" {
		t.Fatalf("call log %v carries no start of the created container", testCallLog(f.Calls()))
	}
	return created
}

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

// testTrace records the method and path of every request a handler answered.
type testTrace struct {
	mu      sync.Mutex
	entries []string
}

func (tr *testTrace) record(r *http.Request) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.entries = append(tr.entries, r.Method+" "+r.URL.Path)
}

func (tr *testTrace) snapshot() []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return append([]string(nil), tr.entries...)
}

func (tr *testTrace) healthzAttempts() int {
	n := 0
	for _, entry := range tr.snapshot() {
		if entry == http.MethodGet+" /healthz" {
			n++
		}
	}
	return n
}

func testWantTrace(t *testing.T, tr *testTrace, want ...string) {
	t.Helper()
	got := tr.snapshot()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("healthz server recorded %v, want exactly %v", got, want)
	}
}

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

type testWedgedStopBackend struct {
	backend runtime.Backend
	stopped chan struct{}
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

type testLockProbeBackend struct {
	runtime.Backend
	dir    string
	missed string
}

func (b *testLockProbeBackend) check(op string) {
	if b.missed != "" {
		return
	}
	lock := flock.New(b.dir, flock.SetFlag(os.O_RDONLY))
	ok, err := lock.TryLock()
	if err == nil && ok {
		_ = lock.Unlock()
		b.missed = op
	}
}

func (b *testLockProbeBackend) ListByLabel(ctx context.Context, key, value string) ([]string, error) {
	b.check("list")
	return b.Backend.ListByLabel(ctx, key, value)
}

func (b *testLockProbeBackend) Inspect(ctx context.Context, id string) (runtime.Container, error) {
	b.check("inspect")
	return b.Backend.Inspect(ctx, id)
}

func (b *testLockProbeBackend) Pull(ctx context.Context, image string, progress io.Writer) error {
	b.check("pull")
	return b.Backend.Pull(ctx, image, progress)
}

func (b *testLockProbeBackend) Create(ctx context.Context, spec runtime.Spec) (string, error) {
	b.check("create")
	return b.Backend.Create(ctx, spec)
}

func (b *testLockProbeBackend) Start(ctx context.Context, id string) error {
	b.check("start")
	return b.Backend.Start(ctx, id)
}

func (b *testLockProbeBackend) Stop(ctx context.Context, id string, seconds int) error {
	b.check("stop")
	return b.Backend.Stop(ctx, id, seconds)
}

func (b *testLockProbeBackend) Remove(ctx context.Context, id string) error {
	b.check("remove")
	return b.Backend.Remove(ctx, id)
}

// The keep_only depth helpers are unchanged from the frozen M15 pin.
func testLeadingSpaces(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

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
				return nil, fmt.Errorf("`engines:` is indented %d spaces (line %d), want exactly %d", testLeadingSpaces(line), i+1, want)
			}
			enginesLine = i
			break
		}
		if testLeadingSpaces(line) == 0 {
			break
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
				return nil, fmt.Errorf("`keep_only:` is indented %d spaces (line %d), want exactly %d", testLeadingSpaces(line), i+1, want)
			}
			keepLine = i
			break
		}
		if testLeadingSpaces(line) <= 2 {
			break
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
			break
		}
		if !strings.HasPrefix(trimmed, "- ") {
			break
		}
		if want := 6; testLeadingSpaces(line) != want {
			return nil, fmt.Errorf("keep_only entry %q is indented %d spaces (line %d), want exactly %d", trimmed, testLeadingSpaces(line), i+1, want)
		}
		entries = append(entries, strings.TrimPrefix(line, "      - "))
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("`keep_only:` carries no six-space entries")
	}
	return entries, nil
}

// testNerdctlDigest is the repository target the PATH fixtures report: the
// digest an M16-style refresh would resolve and create from. The reuse fixture
// gives it to the running container it reports.
const testNerdctlDigest = "sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a"

// testNerdctlMovedDigest is the target the reuse fixture's mutable `:latest`
// would name if the tag had moved upstream. It differs from the digest the
// running container was created from; M17 reads neither, so the differing pair
// is a fixture input, not something the flow compares.
const testNerdctlMovedDigest = "sha256:5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b3c4d5e6f"

// testShellQuote wraps s in single quotes for /bin/sh; none of the fixture's
// strings carries a NUL, the one byte a shell string cannot hold.
func testShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// testNerdctlOnPath plants one realistic `nerdctl` on an isolated PATH and
// returns the reader of its argv log. The script answers the measured
// nerdctl 2.4.2 shapes for the one cold start the case runs: an empty labelled
// list, pull progress, a create whose first attempt loses its allocated port
// (the flow's own retry), a container id, start, and the docker-shape inspect
// of the one container on the healthz port. The image answers serve an
// M16-style digest refresh too, so the red it measures is the create's image
// argv, not a fixture refusing a command.
//
// ref is the selected ref the case runs with: the inspect answer labels the
// container with it, the way the real create would. The fixture's other
// measured facts: the inspect answer's HostPort is the loopback port the
// test's healthz server listens on, its label set is the flow's own (owner,
// selected ref, embedded settings digest), and its `.Image` is a repository
// digest distinct from the selected ref.
func testNerdctlOnPath(t *testing.T, port int, ref string) func() [][]string {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "calls")
	counterPath := filepath.Join(dir, "creates")

	alias := "docker.io/searxng/searxng@" + testNerdctlDigest
	container := fmt.Sprintf(`{"Id":"ctr-1","Name":%q,"Image":%q,`+
		`"State":{"Running":true},`+
		`"Config":{"Labels":{%q:%q,%q:%q,%q:%q}},`+
		`"NetworkSettings":{"Ports":{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":%q}]}}}`,
		testContainerName(), testNerdctlDigest,
		testLabelImage, ref,
		testLabelOwner, testUidLabel(),
		testLabelSettings, testSettingsSHA256(),
		strconv.Itoa(port))
	imageRow := fmt.Sprintf(`{"Name":%q,"Digest":%q}`, alias, testNerdctlDigest)
	const allocFailure = "time=\"2026-12-05T12:00:00-05:00\" level=fatal msg=\"failed to create container: bind: address already in use\"\n"

	var script strings.Builder
	script.WriteString("#!/bin/sh\n")
	script.WriteString("{\n  printf 'BEGIN\\n'\n  for arg in \"$@\"; do printf '%s\\n' \"$arg\"; done\n  printf 'END\\n'\n} >> " + testShellQuote(logPath) + "\n")
	script.WriteString("case \"$1\" in\n")
	script.WriteString("  pull) printf 'PULL-STDOUT %s\\n' \"$2\"; printf 'PULL-STDERR %s\\n' \"$2\" >&2; exit 0 ;;\n")
	script.WriteString("  ps) exit 0 ;;\n")
	script.WriteString("  image) printf '%s\\n' " + testShellQuote(testNerdctlDigest) + "; exit 0 ;;\n")
	script.WriteString("  images) printf '%s' " + testShellQuote(imageRow) + "; exit 0 ;;\n")
	script.WriteString("  tag) exit 0 ;;\n")
	script.WriteString("  create)\n")
	script.WriteString("    counter=" + testShellQuote(counterPath) + "\n")
	script.WriteString("    n=0\n")
	script.WriteString("    if [ -f \"$counter\" ]; then read -r n < \"$counter\"; fi\n")
	script.WriteString("    n=$((n + 1))\n")
	script.WriteString("    printf '%s\\n' \"$n\" > \"$counter\"\n")
	script.WriteString("    if [ \"$n\" -eq 1 ]; then printf '%s' " + testShellQuote(allocFailure) + " >&2; exit 1; fi\n")
	script.WriteString("    printf '%s\\n' 'ctr-1'\n")
	script.WriteString("    exit 0 ;;\n")
	script.WriteString("  start) exit 0 ;;\n")
	script.WriteString("  inspect) printf '%s' " + testShellQuote(container) + "; exit 0 ;;\n")
	script.WriteString("esac\n")
	script.WriteString("exit 0\n")
	if err := os.WriteFile(filepath.Join(dir, "nerdctl"), []byte(script.String()), 0o755); err != nil {
		t.Fatalf("write the fake nerdctl: %v", err)
	}
	t.Setenv("PATH", dir)
	return func() [][]string { return testNerdctlCalls(t, logPath) }
}

// testNerdctlReuseOnPath plants one `nerdctl` that answers only the read pair
// a healthy reuse needs and refuses, with a logged argv, every registry,
// image-management and mutating command. The running container it reports was
// created from a repository digest (`Config.Image`) while its selected label
// stays the mutable `:latest`; the fixture's would-be image answers name the
// moved tag's different digest.
func testNerdctlReuseOnPath(t *testing.T, port int) (calls func() [][]string, denied func() []string) {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "calls")
	deniedPath := filepath.Join(dir, "denied")

	container := fmt.Sprintf(`{"Id":"ctr-1","Name":%q,"Image":%q,`+
		`"State":{"Running":true},`+
		`"Config":{"Labels":{%q:%q,%q:%q,%q:%q}},`+
		`"NetworkSettings":{"Ports":{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":%q}]}}}`,
		testContainerName(), "docker.io/searxng/searxng@"+testNerdctlDigest,
		testLabelImage, testDefaultImage,
		testLabelOwner, testUidLabel(),
		testLabelSettings, testSettingsSHA256(),
		strconv.Itoa(port))
	movedRow := fmt.Sprintf(`{"Name":"docker.io/searxng/searxng:latest","Digest":%q}`, testNerdctlMovedDigest)

	var script strings.Builder
	script.WriteString("#!/bin/sh\n")
	script.WriteString("{\n  printf 'BEGIN\\n'\n  for arg in \"$@\"; do printf '%s\\n' \"$arg\"; done\n  printf 'END\\n'\n} >> " + testShellQuote(logPath) + "\n")
	script.WriteString("deny() { printf '%s\\n' \"$*\" >> " + testShellQuote(deniedPath) + "; printf 'denied: %s\\n' \"$1\" >&2; exit 1; }\n")
	script.WriteString("case \"$1\" in\n")
	script.WriteString("  ps) printf 'ctr-1\\n'; exit 0 ;;\n")
	script.WriteString("  inspect) printf '%s' " + testShellQuote(container) + "; exit 0 ;;\n")
	script.WriteString("  image) printf '%s\\n' " + testShellQuote(testNerdctlMovedDigest) + "; deny \"$@\" ;;\n")
	script.WriteString("  images) printf '%s\\n' " + testShellQuote(movedRow) + "; deny \"$@\" ;;\n")
	script.WriteString("  pull|tag|create|start|stop|rm) deny \"$@\" ;;\n")
	script.WriteString("  *) deny \"$@\" ;;\n")
	script.WriteString("esac\n")
	if err := os.WriteFile(filepath.Join(dir, "nerdctl"), []byte(script.String()), 0o755); err != nil {
		t.Fatalf("write the fake nerdctl: %v", err)
	}
	t.Setenv("PATH", dir)
	return func() [][]string { return testNerdctlCalls(t, logPath) },
		func() []string { return testNerdctlDenied(t, deniedPath) }
}

// testNerdctlDenied reads the fake nerdctl's refusal log: one argv per line.
func testNerdctlDenied(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		t.Fatalf("read the fake nerdctl refusal log: %v", err)
	}
	var denied []string
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" {
			denied = append(denied, line)
		}
	}
	return denied
}

// testNerdctlCalls parses the fake nerdctl's BEGIN/END argv log.
func testNerdctlCalls(t *testing.T, path string) [][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the fake nerdctl call log: %v", err)
	}
	var calls [][]string
	var current []string
	inBlock := false
	for _, line := range strings.Split(string(data), "\n") {
		switch line {
		case "BEGIN":
			inBlock = true
			current = nil
		case "END":
			if inBlock {
				calls = append(calls, current)
				inBlock = false
			}
		default:
			if inBlock {
				current = append(current, line)
			}
		}
	}
	return calls
}

// Case (M17), the representative composition: `up` through Detect and the real
// nerdctl backend, observed as the argv nerdctl received. One explicit `pull`
// of the fully qualified selected ref, then the create's two attempts (the
// port retry) both name that same ref as the last argument — no `--pull`, no
// resolved digest. No tag, image lookup or image listing is ever invoked, and
// the run still prints only the URL, records the selected ref as the state
// version and writes the embedded settings.
//
// The rows are the implicit default — the pin this case froze — and the two
// explicit refs threaded through the same real argv: a dated tag and an
// immutable digest. Both explicit rows must reach Detect and nerdctl byte for
// byte, with the same one-pull/one-ref/label/state shape as the default; the
// default row keeps the create's port retry pin untouched.
//
// Red against M16: the measured create argv ends with
// `docker.io/searxng/searxng@sha256:<resolved>` after a tag/verify pair and an
// image lookup.
func TestUpDefaultNerdctlPullsOnceAndCreatesBySelectedRef(t *testing.T) {
	cases := []struct {
		name  string
		image string // UpOptions.Image; "" selects the default in `up`
		ref   string // the selected ref the fixture and assertions carry
	}{
		{name: "implicit default", ref: testDefaultImage},
		{name: "explicit dated tag", image: testDatedImage, ref: testDatedImage},
		{name: "explicit immutable digest", image: testImmutableImage, ref: testImmutableImage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testNewInstanceEnv(t)
			s := testStartHealthz(t)
			port := testPortOf(t, s)
			recorded := testNerdctlOnPath(t, port, tc.ref)

			// No Backend: Detect must find the fake nerdctl on PATH.
			code, stdout, stderr := testRunUp(t, UpOptions{Image: tc.image})
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr %q", code, stderr)
			}
			if stderr != "" {
				t.Fatalf("cold start wrote raw pull/progress chatter to stderr: %q", stderr)
			}
			inst, err := state.Load(env.statePath())
			if err != nil {
				t.Fatalf("load state: %v", err)
			}
			if want := testStarting(tc.ref) + testStarted(testUrlFor(port), "nerdctl", inst.ContainerID, tc.ref); stdout != want {
				t.Fatalf("stdout %q, want starting then started %q", stdout, want)
			}

			calls := recorded()
			if len(calls) == 0 {
				t.Fatal("the fake nerdctl recorded no invocation")
			}
			var pullAt, firstCreateAt, creates, pulls int
			for i, argv := range calls {
				if len(argv) == 0 {
					continue
				}
				switch argv[0] {
				case "pull":
					pulls++
					if pullAt == 0 {
						pullAt = i + 1
					}
				case "create":
					creates++
					if firstCreateAt == 0 {
						firstCreateAt = i + 1
					}
					if got := argv[len(argv)-1]; got != tc.ref {
						t.Fatalf("create argv %q ends with image %q, want the selected ref %q", argv, got, tc.ref)
					}
					// The create labels the selected ref, the same fact the state
					// version records.
					labelled := false
					for j, arg := range argv {
						if arg == "-l" && j+1 < len(argv) && argv[j+1] == testLabelImage+"="+tc.ref {
							labelled = true
						}
						if arg == "--pull" || strings.HasPrefix(arg, "--pull=") {
							t.Fatalf("create argv %q carries %q; M17 has no digest create to pin", argv, arg)
						}
					}
					if !labelled {
						t.Fatalf("create argv %q carries no %s=%s label", argv, testLabelImage, tc.ref)
					}
				}
			}
			if pulls != 1 {
				t.Fatalf("%d pull invocations, want exactly one across the create port retry: %q", pulls, calls)
			}
			if got := calls[pullAt-1]; len(got) != 2 || got[0] != "pull" || got[1] != tc.ref {
				t.Fatalf("pull argv %q, want exactly [pull %s]", got, tc.ref)
			}
			if creates != 2 {
				t.Fatalf("%d create invocations, want the failed attempt and the port retry: %q", creates, calls)
			}
			if pullAt > firstCreateAt {
				t.Fatalf("the pull is at invocation %d, after the first create at %d: %q", pullAt, firstCreateAt, calls)
			}
			for _, argv := range calls {
				if len(argv) == 0 {
					continue
				}
				switch argv[0] {
				case "tag", "image", "images":
					t.Fatalf("nerdctl received the image-management command %q; M17 leaves image identity and caching to nerdctl", argv)
				case "stop", "rm":
					t.Fatalf("a cold start ran the destructive command %q: %q", argv, calls)
				}
			}

			// The run's own record: selected ref in state, embedded settings, URL.
			inst, err = state.Load(env.statePath())
			if err != nil {
				t.Fatalf("load state: %v", err)
			}
			if inst.Version != tc.ref {
				t.Fatalf("state version %q, want the selected ref %q", inst.Version, tc.ref)
			}
			if inst.ContainerID != "ctr-1" || inst.URL != testUrlFor(port) {
				t.Fatalf("state record %+v, want ctr-1 at %s", inst, testUrlFor(port))
			}
			settings, err := os.ReadFile(env.settingsPath())
			if err != nil {
				t.Fatalf("read the settings file: %v", err)
			}
			if !bytes.Equal(settings, testEmbeddedSettings) {
				t.Fatalf("settings file %q, want the embedded bytes", settings)
			}
		})
	}
}

// Case (M17), the representative digest-created reuse: a running container
// M16 created from a repository digest, the mutable `:latest` label still
// selected, and the tag now naming a different digest. Every registry,
// image-management and mutating nerdctl command is refused and logged; the run
// must answer from the local container alone — direct readiness, the same id
// and URL, byte-identical state and settings. The two differing identities are
// fixture inputs, not something the flow reads.
//
// Red against M16: the guard pass still reaches Pull, which this fixture
// refuses, so the run exits 4 pull_failed instead of reusing the instance.
func TestUpDigestCreatedReuseDeniesImageOperationsOnPath(t *testing.T) {
	env := testNewInstanceEnv(t)
	s := testStartHealthz(t)
	port := testPortOf(t, s)
	callsOf, deniedOf := testNerdctlReuseOnPath(t, port)
	testWriteState(t, env.statePath(), state.Instance{
		URL:         testUrlFor(port),
		ContainerID: "ctr-1",
		Backend:     "nerdctl",
		Version:     testDefaultImage,
		StartedAt:   time.Now().UTC(),
	})
	testWriteFile(t, env.settingsPath(), testEmbeddedSettings, 0o644)
	testAgeFile(t, env.statePath())
	testAgeFile(t, env.settingsPath())
	beforeState := testCaptureFile(t, env.statePath())
	beforeSettings := testCaptureFile(t, env.settingsPath())

	// No Backend: Detect must find the fake nerdctl on PATH.
	code, stdout, stderr := testRunUp(t, UpOptions{})
	if code != 0 {
		t.Fatalf("exit %d, want 0; denied %q; stderr %q", code, deniedOf(), stderr)
	}
	if stderr != "" {
		t.Fatalf("healthy reuse wrote to stderr: %q", stderr)
	}
	inst, err := state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if want := testAlready(testUrlFor(port), "nerdctl", inst.ContainerID, testDefaultImage); stdout != want {
		t.Fatalf("stdout %q, want the already-running summary %q", stdout, want)
	}

	// Direct readiness: the managed endpoint was probed, and nothing else was.
	requests := s.Requests()
	if len(requests) == 0 {
		t.Fatal("the healthz server recorded no request: the reuse was not verified directly")
	}
	for _, req := range requests {
		if req.Path != "/healthz" {
			t.Fatalf("healthz server recorded path %q, want only /healthz", req.Path)
		}
	}

	// The logged operations: the read pair, in order, and no refused command.
	if denied := deniedOf(); len(denied) != 0 {
		t.Fatalf("the reuse was refused %q; a matching instance needs no engine write", denied)
	}
	calls := callsOf()
	want := [][]string{
		{"ps", "-a", "--filter", "label=" + testLabelOwner + "=" + testUidLabel(), "-q"},
		{"inspect", "--format", "{{json .}}", "ctr-1"},
	}
	if len(calls) != len(want) {
		t.Fatalf("nerdctl invocations %q, want exactly %q", calls, want)
	}
	for i := range want {
		if strings.Join(calls[i], "\x00") != strings.Join(want[i], "\x00") {
			t.Fatalf("nerdctl invocation %d %q, want %q", i, calls[i], want[i])
		}
	}

	// Same container id, URL, state and settings bytes.
	inst, err = state.Load(env.statePath())
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if inst.ContainerID != "ctr-1" || inst.URL != testUrlFor(port) || inst.Version != testDefaultImage {
		t.Fatalf("state record %+v, want ctr-1 at %s with %s", inst, testUrlFor(port), testDefaultImage)
	}
	testWantSameFile(t, "state record", testCaptureFile(t, env.statePath()), beforeState, 0o600)
	testWantSameFile(t, "settings file", testCaptureFile(t, env.settingsPath()), beforeSettings, 0o644)
}
