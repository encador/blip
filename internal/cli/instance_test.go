package cli_test

// `blip instance up|down`'s CLI surface (DESIGN §3–§5, §9) under M21: the
// explicit lifecycle, plain-text status on stdout, and the fixed account-home
// managed directory. The flag/help/routing pins survive from the earlier
// surface jobs; the flow pins carry the M21 outcomes.
//
// Every flow case injects `cli.InstanceBackend` with a runtime.Fake and isolates
// the account-home seam; the one `no_runtime` case deliberately leaves the
// backend nil and strips PATH, so nerdctl detection finds nothing on every
// machine. No case may reach the machine's own managed files or runtimes.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofrs/flock"

	"github.com/encador/blip/internal/cli"
	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
	"github.com/encador/blip/internal/testutil"
)

// The instance contract's label, image and name shapes, spelled here so the
// CLI test states the fixture itself.
const (
	cliLabelOwner    = "com.blip.searxng"
	cliLabelImage    = "com.blip.image"
	cliLabelSettings = "com.blip.settings-sha256"

	cliDefaultImage = "docker.io/searxng/searxng:latest"
)

// testCLIUID is the owner label value and the container-name suffix.
func testCLIUID() string { return strconv.Itoa(os.Getuid()) }

// testCLIContainerName is DESIGN §3.1's container name for this user.
func testCLIContainerName() string { return "blip-searxng-" + testCLIUID() }

// testCLIURL is the ready URL the lifecycle summaries name for a published
// loopback port.
func testCLIURL(port int) string { return fmt.Sprintf("http://127.0.0.1:%d", port) }

// testCLIStatePath is the isolated instance record path: the account-home
// fixture plus the fixed managed location, never an environment-selected path.
func testCLIStatePath(t *testing.T) string {
	t.Helper()
	path, err := state.DefaultPath()
	if err != nil {
		t.Fatalf("resolve the isolated state path: %v", err)
	}
	return path
}

// testCLISettingsPath is the isolated settings file path.
func testCLISettingsPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(filepath.Dir(testCLIStatePath(t)), "settings.yml")
}

// testCLISettingsDigest is the digest the embedded settings file's bytes
// carry. Reading the real embedded file keeps the fixture in step with the
// build without importing an unexported constant.
func testCLISettingsDigest(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "instance", "settings.yml"))
	if err != nil {
		t.Fatalf("read the embedded settings file: %v", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// testCLIIsolate points every path the instance flow resolves at a fresh temp
// tree and removes every configuration source. It extends search_test's
// isolate with the runtime and temp directories the instance lock uses.
func testCLIIsolate(t *testing.T) {
	t.Helper()
	isolate(t)
	base := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(base, "run"))
	t.Setenv("TMPDIR", filepath.Join(base, "tmp"))
}

// testCLIWithBackend injects backend through the CLI seam and restores the
// previous value at cleanup.
func testCLIWithBackend(t *testing.T, backend runtime.Backend) {
	t.Helper()
	old := cli.InstanceBackend
	cli.InstanceBackend = backend
	t.Cleanup(func() { cli.InstanceBackend = old })
}

// testCLIStartHealthz starts a healthz-200 fake instance and returns it and
// its loopback port.
func testCLIStartHealthz(t *testing.T) (*testutil.SearXNG, int) {
	t.Helper()
	s := testutil.Start(t)
	s.RespondHealthz(200)
	u := strings.TrimPrefix(s.URL, "http://127.0.0.1:")
	port, err := strconv.Atoi(u)
	if err != nil {
		t.Fatalf("testutil URL %q carries no loopback port: %v", s.URL, err)
	}
	return s, port
}

// testCLISeedBlip seeds a container with the label set a healthy blip
// container carries.
func testCLISeedBlip(t *testing.T, f *runtime.Fake, id string, port int) {
	t.Helper()
	f.Seed(runtime.Container{
		ID:       id,
		Name:     testCLIContainerName(),
		Image:    cliDefaultImage,
		Labels:   testCLIBlipLabels(t),
		Running:  true,
		HostPort: port,
	})
}

// testCLIBlipLabels is the label set `up` verifies.
func testCLIBlipLabels(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		cliLabelOwner:    testCLIUID(),
		cliLabelImage:    cliDefaultImage,
		cliLabelSettings: testCLISettingsDigest(t),
	}
}

// testCLIWriteState writes the record a previous successful up would leave.
func testCLIWriteState(t *testing.T, id string, port int) {
	t.Helper()
	if err := state.Save(testCLIStatePath(t), state.Instance{
		URL:         testCLIURL(port),
		ContainerID: id,
		Backend:     "fake",
		Version:     cliDefaultImage,
		StartedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write state: %v", err)
	}
}

// testCLIHealthyBackend is a fake with one running, healthy blip container
// and the agreeing state record.
func testCLIHealthyBackend(t *testing.T, id string, port int) *runtime.Fake {
	t.Helper()
	fake := &runtime.Fake{}
	testCLISeedBlip(t, fake, id, port)
	testCLIWriteState(t, id, port)
	data, err := os.ReadFile(filepath.Join("..", "instance", "settings.yml"))
	if err != nil {
		t.Fatalf("read the embedded settings file: %v", err)
	}
	if err := os.WriteFile(testCLISettingsPath(t), data, 0o644); err != nil {
		t.Fatalf("write managed settings: %v", err)
	}
	return fake
}

// testCLIReuseWithArgs runs a healthy fixed-path fixture through CLI routing.
func testCLIReuseWithArgs(t *testing.T, args ...string) {
	t.Helper()
	testCLIIsolate(t)
	_, port := testCLIStartHealthz(t)
	testCLIWithBackend(t, testCLIHealthyBackend(t, "seeded-1", port))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, args...)
	if code != 0 || errb.Len() != 0 {
		t.Fatalf("%v: exit %d, want 0; stderr %q, want empty", args, code, errb.String())
	}
	if want := "Managed SearXNG is already running: url=" + testCLIURL(port) + " backend=fake container=seeded-1 image=" + cliDefaultImage + "\n"; out.String() != want {
		t.Fatalf("%v: stdout %q, want the already-running summary %q", args, out.String(), want)
	}
}

// testCLIStderrError decodes the single JSON error object on stderr, wherever
// plain-text progress lines sit around it.
func testCLIStderrError(t *testing.T, stderr string) (code, message string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
	found := 0
	for _, line := range lines {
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

// testCLIWantError asserts a failed instance CLI call: the exit code, empty
// stdout and exactly one stderr error object carrying code.
func testCLIWantError(t *testing.T, got int, stdout, stderr string, exit int, code string) string {
	t.Helper()
	if got != exit {
		t.Fatalf("exit %d, want %d; stdout %q; stderr %q", got, exit, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("a failed instance command printed to stdout: %q", stdout)
	}
	gotCode, message := testCLIStderrError(t, stderr)
	if gotCode != code {
		t.Fatalf("error code %q, want %q; stderr %q", gotCode, code, stderr)
	}
	return message
}

// testCLIWantColdError asserts a failed cold start through the CLI: the
// starting line is the only stdout and the single error object carries code.
func testCLIWantColdError(t *testing.T, got int, stdout, stderr string, exit int, code string) string {
	t.Helper()
	if got != exit {
		t.Fatalf("exit %d, want %d; stdout %q; stderr %q", got, exit, stdout, stderr)
	}
	want := "Starting managed SearXNG (image " + cliDefaultImage + ")\n"
	if stdout != want {
		t.Fatalf("stdout %q, want only the starting line %q", stdout, want)
	}
	gotCode, message := testCLIStderrError(t, stderr)
	if gotCode != code {
		t.Fatalf("error code %q, want %q; stderr %q", gotCode, code, stderr)
	}
	return message
}

// testCLIWantNoMutations asserts a rejected command never created, started,
// stopped or removed a container.
func testCLIWantNoMutations(t *testing.T, fake *runtime.Fake) {
	t.Helper()
	for _, call := range fake.Calls() {
		switch call.Op {
		case "create", "start", "stop", "remove":
			t.Fatalf("a rejected command mutated: %s %s", call.Op, call.ID)
		}
	}
}

// TestInstanceUpRejectsRuntimeFlag (M7 case 3): `--runtime` is gone from up's
// surface, so any value is pflag's unknown flag: exit 2 invalid_flag before
// the flow runs, zero mutation calls. The backend is healthy, so the pre-M7
// surface would have exited 0 instead of refusing.
func TestInstanceUpRejectsRuntimeFlag(t *testing.T) {
	for _, name := range []string{"docker", "podman"} {
		t.Run(name, func(t *testing.T) {
			testCLIIsolate(t)
			_, port := testCLIStartHealthz(t)
			fake := testCLIHealthyBackend(t, "seeded-1", port)
			testCLIWithBackend(t, fake)

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "instance", "up", "--runtime", name)
			testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
			testCLIWantNoMutations(t, fake)
		})
	}
}

// TestInstanceUpImageFlagSurface: an empty --image is exit 2 invalid_flag.
func TestInstanceUpImageFlagSurface(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up", "--image", "")
	testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
}

// TestInstanceUpRejectsPositional: a positional after up's flags is exit 2.
func TestInstanceUpRejectsPositional(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up", "--image", "x", "extra")
	testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
}

// TestInstanceUpDoubleDashEndsFlags: the DECISIONS 2026-11-26 `--` resolution
// — what follows the terminator is a positional, so `instance up -- --help`
// is exit 2 invalid_flag, not usage.
func TestInstanceUpDoubleDashEndsFlags(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up", "--", "--help")
	if code != 2 {
		t.Fatalf("instance up -- --help: exit %d, want 2; stdout %q; stderr %q", code, out.String(), errb.String())
	}
	if out.Len() != 0 {
		t.Fatalf("instance up -- --help printed usage to stdout: %q", out.String())
	}
	errCode, _ := testCLIStderrError(t, errb.String())
	if errCode != "invalid_flag" {
		t.Fatalf("instance up -- --help: error code %q, want invalid_flag", errCode)
	}
}

// TestInstanceUpHelp: up's help is text, exit 0, carries --image and --url,
// and carries no --runtime line (M7 case 8).
func TestInstanceUpHelp(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up", "--help")
	if code != 0 {
		t.Fatalf("instance up --help: exit %d, want 0; stderr %q", code, errb.String())
	}
	text := out.String()
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Fatalf("instance up --help must be text: %q", text)
	}
	for _, want := range []string{"--image", "--url"} {
		if !strings.Contains(text, want) {
			t.Fatalf("instance up --help does not mention %q: %q", want, text)
		}
	}
	if strings.Contains(text, "--runtime") {
		t.Fatalf("instance up --help mentions --runtime, which up no longer takes: %q", text)
	}
	if errb.Len() != 0 {
		t.Fatalf("instance up --help wrote to stderr: %q", errb.String())
	}
}

// TestInstanceDownHelp: down's help is text, exit 0, carries --url, and
// carries no --runtime (M7 case 8). Corrected in place by job 0289: the
// composed surface has one merged instance section covering up and down, and
// that section carries --image (up's flag) — the old pin forbade --image in
// down's help, a text the merged section cannot satisfy.
func TestInstanceDownHelp(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "down", "--help")
	if code != 0 {
		t.Fatalf("instance down --help: exit %d, want 0; stderr %q", code, errb.String())
	}
	text := out.String()
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Fatalf("instance down --help must be text: %q", text)
	}
	if !strings.Contains(text, "--url") {
		t.Fatalf("instance down --help does not mention --url: %q", text)
	}
	if strings.Contains(text, "--runtime") {
		t.Fatalf("instance down --help mentions --runtime, which down no longer takes: %q", text)
	}
	if errb.Len() != 0 {
		t.Fatalf("instance down --help wrote to stderr: %q", errb.String())
	}
}

// Case 2 of job 0289 (routing) — `instance --help`, `instance up --help` and
// `instance down --help` all print the one merged instance section, exit 0,
// stderr empty: the up usage block, --image, the down sentence; none of them
// prints another command's section. Measured at this base: bare
// `instance --help` prints the global block (no --image, no down sentence),
// up and down print their own separate texts, and down's carries no --image.
func TestInstanceHelpPrintsOneMergedSection(t *testing.T) {
	testCLIIsolate(t)
	testCLIWithBackend(t, &runtime.Fake{})

	cases := []struct {
		name string
		args []string
	}{
		{name: "instance", args: []string{"instance", "--help"}},
		{name: "instance up", args: []string{"instance", "up", "--help"}},
		{name: "instance down", args: []string{"instance", "down", "--help"}},
	}
	texts := make([]string, 0, len(cases))
	for _, tc := range cases {
		text := runHelp(t, tc.args...)
		wantSectionUsage(t, tc.name, text, "instance up")
		if !strings.Contains(text, "--image") {
			t.Fatalf("%s --help does not carry the merged section's --image flag: %q", tc.name, text)
		}
		if !strings.Contains(text, "Stop and remove the managed instance") {
			t.Fatalf("%s --help does not carry the down sentence: %q", tc.name, text)
		}
		for _, other := range []string{"--limit", "--max-chars", "--probe"} {
			if strings.Contains(text, other) {
				t.Fatalf("%s --help prints another command's flag %q: %q", tc.name, other, text)
			}
		}
		texts = append(texts, text)
	}
	for i := 1; i < len(texts); i++ {
		if texts[i] != texts[0] {
			t.Fatalf("%s --help prints a different text from %s --help, want the one merged instance section", cases[i].name, cases[0].name)
		}
	}
}

// Case 1 of the sweep review 0291, the one spot where help does not win over
// a bad --url: `instance --url garbage up --help` and `instance --url garbage
// down --help` must be exit 0 with the instance section and empty stderr,
// like every other spelling in the sweep. The mirror `blip --url garbage
// instance up --help` already exits 0 with that section (measured), so the two
// positions disagree only here.
// Measured at this base: exit 2, `invalid_flag` "invalid --url \"garbage\""
// and no help text: the pre-word branch parses with SetInterspersed(false),
// stops at `up`/`down`, so its preHelp never sees the post-word --help, and the
// URL check fails before up/down's own flagset parses. Both subtests fail here
// for that reason.
func TestInstancePreWordBadURLDoesNotHideHelp(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "up", args: []string{"instance", "--url", "garbage", "up", "--help"}},
		{name: "down", args: []string{"instance", "--url", "garbage", "down", "--help"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testCLIIsolate(t)
			testCLIWithBackend(t, &runtime.Fake{})

			text := runHelp(t, tc.args...)
			wantSectionUsage(t, tc.name, text, "instance up")
		})
	}
}

// Case 3 of review 0291: the post-word bad --url does not hide up's help —
// `instance up --url garbage --help` is exit 0 with the instance section and
// empty stderr, since up's own flagset sees --help and --url is validated
// afterwards. The pre-word mirror is the red pin above.
// Measured at this base: exit 0, 378 bytes opening with "blip instance up",
// stderr empty — green.
func TestInstanceUpPostWordBadURLDoesNotHideHelp(t *testing.T) {
	testCLIIsolate(t)
	testCLIWithBackend(t, &runtime.Fake{})

	text := runHelp(t, "instance", "up", "--url", "garbage", "--help")
	wantSectionUsage(t, "instance up --url garbage --help", text, "instance up")
}

// TestInstanceDownFlagSurface: down takes no --image; it is exit 2
// invalid_flag. The --runtime refusal is TestInstanceDownRejectsRuntimeFlag.
func TestInstanceDownFlagSurface(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "down", "--image", "x")
	testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	testCLIWantNoMutations(t, fake)
}

// TestInstanceDownRejectsRuntimeFlag (M7 case 3): down's surface is closed
// the same way; a passed --runtime is an unknown flag, exit 2 invalid_flag,
// and the backend and record are left alone.
func TestInstanceDownRejectsRuntimeFlag(t *testing.T) {
	for _, name := range []string{"docker", "podman"} {
		t.Run(name, func(t *testing.T) {
			testCLIIsolate(t)
			fake := testCLIHealthyBackend(t, "seeded-1", 41000)
			testCLIWithBackend(t, fake)

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "instance", "down", "--runtime", name)
			testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
			testCLIWantDownUntouched(t, fake)
		})
	}
}

// testCLIWantDownUntouched asserts a rejected down left the backend and the
// record alone: no mutation call at all, and the state file still in place.
func testCLIWantDownUntouched(t *testing.T, fake *runtime.Fake) {
	t.Helper()
	for _, call := range fake.Calls() {
		switch call.Op {
		case "create", "start", "stop", "remove":
			t.Fatalf("a rejected down mutated: %s %s", call.Op, call.ID)
		}
	}
	if _, err := os.Stat(testCLIStatePath(t)); err != nil {
		t.Fatalf("state file %s was touched by a rejected down: %v", testCLIStatePath(t), err)
	}
}

// Review case 3: a positional after down is exit 2 invalid_flag, rejected
// before any mutation and before the record is deleted.
func TestInstanceDownRejectsPositional(t *testing.T) {
	testCLIIsolate(t)
	fake := testCLIHealthyBackend(t, "seeded-1", 41000)
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "down", "extra")
	testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	testCLIWantDownUntouched(t, fake)
}

// Review case 4 (M7 shape): any --runtime is now an unknown flag, exit 2
// invalid_flag, which Down rejects before taking the lock and leaves the
// backend and record alone.
func TestInstanceDownRejectsUnknownRuntime(t *testing.T) {
	testCLIIsolate(t)
	fake := testCLIHealthyBackend(t, "seeded-1", 41000)
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "down", "--runtime", "bogus")
	testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	testCLIWantDownUntouched(t, fake)
}

// TestInstanceURLFlag: a passed --url is validated in either position and is
// otherwise unused; a good one does not change the flow.
func TestInstanceURLFlag(t *testing.T) {
	t.Run("up validates a bad pre-word url", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=garbage", "instance", "up")
		testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	})

	t.Run("up validates a bad post-word url", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up", "--url", "garbage")
		testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	})

	t.Run("up ignores a good pre-word url", func(t *testing.T) {
		testCLIReuseWithArgs(t, "--url", "http://ok.example", "instance", "up")
	})

	t.Run("up ignores a good post-word url", func(t *testing.T) {
		testCLIReuseWithArgs(t, "instance", "up", "--url", "http://ok.example")
	})

	t.Run("down validates a bad pre-word url", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=garbage", "instance", "down")
		testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	})

	t.Run("down validates a bad post-word url", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "down", "--url", "garbage")
		testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
	})

	t.Run("down ignores a good url in either position", func(t *testing.T) {
		for _, args := range [][]string{
			{"--url", "http://ok.example", "instance", "down"},
			{"instance", "down", "--url", "http://ok.example"},
		} {
			testCLIIsolate(t)
			fake := &runtime.Fake{}
			testCLIWithBackend(t, fake)

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 0 {
				t.Fatalf("%v: exit %d, want 0; stderr %q", args, code, errb.String())
			}
			if want := "Managed SearXNG is down; image cache retained\n"; out.String() != want {
				t.Fatalf("%v stdout %q, want the down summary %q", args, out.String(), want)
			}
		}
	})
}

// TestInstanceUnknownCommands: bare `instance` and `instance foo` stay
// unknown_command, unchanged from M1.
func TestInstanceUnknownCommands(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "bare", args: []string{"instance"}, want: "instance"},
		{name: "unknown word", args: []string{"instance", "foo"}, want: "instance foo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testCLIIsolate(t)
			fake := &runtime.Fake{}
			testCLIWithBackend(t, fake)

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, tc.args...)
			message := testCLIWantError(t, code, out.String(), errb.String(), 2, "unknown_command")
			if !strings.Contains(message, tc.want) {
				t.Fatalf("message %q does not name %q", message, tc.want)
			}
		})
	}
}

// TestInstanceErrorRegistry: every instance error code renders the §3
// single-line JSON object and exits 4 or 5.
func TestInstanceErrorRegistry(t *testing.T) {
	t.Run("no_runtime", func(t *testing.T) {
		// M7 case 9: detection is nerdctl in PATH alone. An empty PATH with
		// no backend injected is no_runtime on every machine; the socket-era
		// variables are scrubbed too, so the current tree cannot find a
		// machine runtime either.
		testCLIIsolate(t)
		testCLIWithBackend(t, nil)
		t.Setenv("PATH", t.TempDir())
		t.Setenv("DOCKER_HOST", "")
		t.Setenv("HOME", t.TempDir())
		t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		message := testCLIWantError(t, code, out.String(), errb.String(), 4, "no_runtime")
		if !strings.Contains(message, "--url") {
			t.Fatalf("no_runtime message %q does not suggest --url", message)
		}
	})

	t.Run("pull_failed", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		fake.Fail("pull", errors.New("registry unreachable"))
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		testCLIWantColdError(t, code, out.String(), errb.String(), 4, "pull_failed")
	})

	t.Run("start_failed", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		fake.Fail("create", errors.New("engine said no"))
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		testCLIWantColdError(t, code, out.String(), errb.String(), 4, "start_failed")
	})

	t.Run("runtime_error", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		fake.Fail("list", errors.New("engine said no"))
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		testCLIWantError(t, code, out.String(), errb.String(), 4, "runtime_error")
	})

	t.Run("adopt_refused", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		fake.Seed(runtime.Container{
			ID:       "orphan-1",
			Name:     testCLIContainerName(),
			Labels:   map[string]string{cliLabelOwner: testCLIUID()},
			Running:  true,
			HostPort: 41000,
		})
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		testCLIWantError(t, code, out.String(), errb.String(), 5, "adopt_refused")
	})

	t.Run("state_mismatch", func(t *testing.T) {
		testCLIIsolate(t)
		path := testCLIStatePath(t)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create state dir: %v", err)
		}
		if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
			t.Fatalf("write malformed state: %v", err)
		}
		fake := &runtime.Fake{}
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		testCLIWantError(t, code, out.String(), errb.String(), 5, "state_mismatch")
	})

	t.Run("settings_write", func(t *testing.T) {
		testCLIIsolate(t)
		path := testCLISettingsPath(t)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("create the settings path as a directory: %v", err)
		}
		fake := &runtime.Fake{}
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up")
		testCLIWantColdError(t, code, out.String(), errb.String(), 5, "settings_write")
	})
}

// TestInstanceUpCLISuccess: up through the CLI with the fake runtime and a
// testutil healthz — starting and started lines on stdout, empty stderr.
func TestInstanceUpCLISuccess(t *testing.T) {
	testCLIIsolate(t)
	_, port := testCLIStartHealthz(t)
	fake := &runtime.Fake{}
	fake.Publish(port)
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up")
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, errb.String())
	}
	inst, err := state.Load(testCLIStatePath(t))
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	want := "Starting managed SearXNG (image " + cliDefaultImage + ")\n" +
		"Managed SearXNG is running: url=" + testCLIURL(port) + " backend=fake container=" + inst.ContainerID + " image=" + cliDefaultImage + "\n"
	if out.String() != want {
		t.Fatalf("stdout %q, want starting then started %q", out.String(), want)
	}
	if errb.Len() != 0 {
		t.Fatalf("successful up wrote to stderr: %q", errb.String())
	}
}

// TestInstanceDownCLISuccess: down through the CLI prints one summary on
// stdout and leaves the managed directory empty but in place.
func TestInstanceDownCLISuccess(t *testing.T) {
	testCLIIsolate(t)
	fake := &runtime.Fake{}
	testCLISeedBlip(t, fake, "seeded-1", 41000)
	testCLIWriteState(t, "seeded-1", 41000)
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "down")
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, errb.String())
	}
	if want := "Managed SearXNG is down; image cache retained\n"; out.String() != want {
		t.Fatalf("stdout %q, want the down summary %q", out.String(), want)
	}
	if errb.Len() != 0 {
		t.Fatalf("successful down wrote to stderr: %q", errb.String())
	}
	if _, err := os.Stat(testCLIStatePath(t)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists (stat err %v)", testCLIStatePath(t), err)
	}
	if _, err := os.Stat(filepath.Dir(testCLIStatePath(t))); err != nil {
		t.Fatalf("down removed the managed directory: %v", err)
	}
	ids, err := fake.ListByLabel(context.Background(), cliLabelOwner, testCLIUID())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("labelled containers %v survived down", ids)
	}
}

// A stale record is a Task 1 refusal: exit 5 state_mismatch, the record kept
// byte-for-byte, no runtime mutation and no HTTP. Search is unchanged in Task 1
// and still resolves the readable record; Task 2 adds its managed validation.
func TestInstanceStaleStateRefusedAndKept(t *testing.T) {
	testCLIIsolate(t)
	path := testCLIStatePath(t)
	record := state.Instance{
		URL:         "http://127.0.0.1:1",
		ContainerID: "gone-1",
		Backend:     "fake",
		Version:     cliDefaultImage,
		StartedAt:   time.Now().UTC(),
	}
	if err := state.Save(path, record); err != nil {
		t.Fatalf("write the stale state record: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the stale record: %v", err)
	}
	_, port := testCLIStartHealthz(t)
	fake := &runtime.Fake{}
	fake.Publish(port)
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up")
	message := testCLIWantError(t, code, out.String(), errb.String(), 5, "state_mismatch")
	for _, want := range []string{"blip instance down", "blip instance up"} {
		if !strings.Contains(message, want) {
			t.Fatalf("state_mismatch message %q does not carry %q", message, want)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the refused up removed the state record: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("the refused up rewrote the record: %q, want %q", after, before)
	}
	testCLIWantNoMutations(t, fake)
}

// Case 6: both commands' help text describes --url as validated and not used
// — the flag is checked where it is passed and otherwise ignored.
func TestInstanceURLFlagHelpSaysValidatedNotUsed(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "up", args: []string{"instance", "up", "--help"}},
		{name: "down", args: []string{"instance", "down", "--help"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testCLIIsolate(t)
			testCLIWithBackend(t, &runtime.Fake{})

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, tc.args...)
			if code != 0 {
				t.Fatalf("instance %s --help: exit %d, want 0; stderr %q", tc.name, code, errb.String())
			}
			text := out.String()
			line := ""
			for _, candidate := range strings.Split(text, "\n") {
				if strings.Contains(candidate, "--url") {
					line = candidate
					break
				}
			}
			if line == "" {
				t.Fatalf("instance %s --help does not describe --url: %q", tc.name, text)
			}
			lowered := strings.ToLower(line)
			for _, want := range []string{"validated", "not used"} {
				if !strings.Contains(lowered, want) {
					t.Fatalf("instance %s --help's --url line %q does not describe the flag as %q: %q", tc.name, line, want, text)
				}
			}
		})
	}
}

// The instance section's M21 facts: explicit refresh (`down` then `up`),
// plain-text lifecycle status on stdout with warnings/errors on stderr, the
// fixed account-home state path, the directory lock and the cleanup scope. No
// bare-URL substitution example survives.
func TestInstanceHelpContent(t *testing.T) {
	isolate(t)
	args := []string{"instance", "--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			name:    "lifecycle status streams",
			args:    args,
			want:    []string{"stdout", "stderr", "warnings", "status"},
			regexps: []string{`(?i)lifecycle status[^.]{0,120}stdout`},
		},
		{
			name:    "explicit refresh",
			args:    args,
			want:    []string{"down", "up"},
			regexps: []string{`(?i)refresh[^.]{0,120}down[^.]{0,120}up`},
		},
		{
			name: "fixed managed path",
			args: args,
			want: []string{"~/.local/state/blip/"},
		},
		{
			name: "directory lock and cleanup scope",
			args: args,
			want: []string{"lock", "image cache"},
			wantAny: [][]string{
				{"anonymous volumes", "volumes"},
				{"settings.yml", "generated state", "generated files"},
			},
		},
		{
			name: "image flag",
			args: args,
			want: []string{"--image"},
		},
		{
			name:  "exit codes",
			args:  args,
			codes: []string{"0", "4", "5"},
		},
	})
	if text := runHelp(t, args...); strings.Contains(text, "SEARXNG_URL=$(blip instance up)") {
		t.Fatalf("instance help still carries the removed URL-only substitution example: %q", text)
	}
}

// TestInstanceHelpRoutingByteIdentity pins the pre-word --help routing for the
// merged instance section: a --help before or after the subcommand word prints
// the same bytes, and it wins over a bad --url before the word too. It joins
// the routing-case idiom of TestInstanceSubcommandWithGlobalsBeforeWord
// (search_test.go); the byte comparison lives here, so a section missing a flag
// or the down text reddens, not just the opening usage block.
// Measured at this base: all three spellings print the merged section
// byte-identically (0294 made the routing uniform) — regression pins.
func TestInstanceHelpRoutingByteIdentity(t *testing.T) {
	isolate(t)
	cases := []struct {
		name      string
		args      []string
		reference []string
	}{
		{
			name:      "help before down",
			args:      []string{"instance", "--help", "down"},
			reference: []string{"instance", "down", "--help"},
		},
		{
			name:      "help before up wins over a bad url",
			args:      []string{"instance", "--help", "up", "--url", "garbage"},
			reference: []string{"instance", "up", "--help"},
		},
		{
			name:      "help before up",
			args:      []string{"instance", "--help", "up"},
			reference: []string{"instance", "up", "--help"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := runHelp(t, tc.reference...)
			got := runHelp(t, tc.args...)
			if got != want {
				t.Fatalf("%v printed %d bytes, not the %d bytes of %v:\n--- got ---\n%s\n--- want ---\n%s", tc.args, len(got), len(want), tc.reference, got, want)
			}
		})
	}
}

// Case 4 of job 0299's contract, frozen by job 0301: the merged instance
// section states its exit codes per subcommand — up 0/4/5, with 5 naming the
// adopt_refused, state_mismatch and settings_write causes (DESIGN §9); down
// 0/4, best-effort and never 5 (DESIGN §5) — and the --image line is scoped to
// up, saying down rejects the flag.
// Measured before the fix: the block reads "0 success · 4 no runtime or
// backend failure · 5 state mismatch" for both commands at once — no
// per-subcommand split, one of the three 5 causes, and nothing saying down
// never exits 5 — while the --image line ("image ref (default the pinned
// build)") names no subcommand; so this case fails today for those reasons.
func wantManagedReset(t *testing.T, message, reason string) {
	t.Helper()
	if !strings.Contains(message, reason) || !strings.Contains(message, "run 'blip instance down', then 'blip instance up'") {
		t.Errorf("diagnostic %q lacks reason %q or ordered refresh hint", message, reason)
	}
}

func TestManagedClientBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, code, reason string
		exit               int
	}{
		{"healthy", "", "", 0},
		{"healthy locked", "", "", 0},
		{"stopped", "state_mismatch", "not running", 5},
		{"missing settings", "state_mismatch", "unreadable", 5},
		{"changed settings", "state_mismatch", "embedded bytes", 5},
		{"settings label", "state_mismatch", "settings digest", 5},
		{"owner", "state_mismatch", "owner label", 5},
		{"url", "state_mismatch", "managed endpoint", 5},
		{"image", "state_mismatch", "recorded image", 5},
		{"no image ref", "state_mismatch", "no image ref", 5},
		{"backend", "state_mismatch", "runtime in effect", 5},
		{"stale", "state_mismatch", "is gone", 5},
		{"extra", "state_mismatch", "not the recorded", 5},
		{"orphan", "state_mismatch", "no state record", 5},
		{"missing runtime", "no_runtime", "", 4},
		{"list failure", "runtime_error", "fixture failure", 4},
		{"inspect failure", "runtime_error", "fixture failure", 4},
		{"clean", "no_url", "", 4},
		{"clean with list failure", "no_url", "", 4},
		{"account lookup failure", "no_url", "", 4},
		{"flag", "", "", 0},
		{"preferred env", "", "", 0},
		{"alias env", "", "", 0},
		{"flag without runtime", "", "", 0},
		{"preferred env without runtime", "", "", 0},
		{"alias env without runtime", "", "", 0},
	} {
		for _, cmd := range []struct{ args, paths []string }{
			{[]string{"search", "blip-doctor"}, []string{"/search"}},
			{[]string{"doctor"}, []string{"/healthz"}},
			{[]string{"doctor", "--probe"}, []string{"/healthz", "/config", "/search", "/search", "/search"}},
		} {
			t.Run(tc.name+"/"+strings.Join(cmd.args, " "), func(t *testing.T) {
				dir := isolateConfigEnv(t)
				s := startDoctorProbeFake(t)
				port, err := strconv.Atoi(strings.TrimPrefix(s.URL, "http://127.0.0.1:"))
				if err != nil {
					t.Fatal(err)
				}
				args := slices.Clone(cmd.args)
				source := "state"
				switch strings.TrimSuffix(tc.name, " without runtime") {
				case "flag":
					source = "flag"
					args = append(args, "--url", s.URL)
					t.Setenv("BLIP_SEARXNG_URL", s.URL+"/loser")
				case "preferred env":
					source = "env"
					t.Setenv("BLIP_SEARXNG_URL", s.URL)
					t.Setenv("SEARXNG_URL", s.URL+"/loser")
				case "alias env":
					source = "env"
					t.Setenv("SEARXNG_URL", s.URL)
				}
				external := source != "state"
				if external {
					t.Setenv("BLIP_SEARCH_PROXIES", filepath.Join(dir, "missing-pool.txt"))
					t.Setenv("BLIP_SEARCH_PROXY", "http://invalid.example:1080")
				}
				withoutRuntime := tc.code == "no_runtime" || strings.HasSuffix(tc.name, "without runtime")
				hasRecord := tc.code != "no_url" && tc.name != "orphan" && !(external && withoutRuntime)
				const ref = "docker.io/searxng/searxng:fixture"
				inst := state.Instance{URL: s.URL, ContainerID: "managed", Backend: "fake", Version: ref}
				labels := testCLIBlipLabels(t)
				labels[cliLabelImage] = ref
				fake := &runtime.Fake{}
				switch tc.name {
				case "url":
					inst.URL += "/unexpected"
				case "backend":
					inst.Backend = "other"
				case "owner":
					labels[cliLabelOwner] = "other"
				case "image":
					labels[cliLabelImage] = "other"
				case "no image ref":
					inst.Version = ""
					delete(labels, cliLabelImage)
				case "settings label":
					labels[cliLabelSettings] = "other"
				case "extra":
					testCLISeedBlip(t, fake, "extra", port)
				case "list failure", "clean with list failure":
					fake.Fail("list", errors.New("fixture failure"))
				case "inspect failure":
					fake.Fail("inspect", errors.New("fixture failure"))
				}
				if !withoutRuntime {
					testCLIWithBackend(t, fake)
				}
				if tc.name != "stale" && (hasRecord || tc.name == "orphan") {
					fake.Seed(runtime.Container{ID: inst.ContainerID, Running: tc.name != "stopped" && !external, HostPort: port, Labels: labels})
				}
				wantRecord := "null"
				if hasRecord {
					if err := state.Save(testCLIStatePath(t), inst); err != nil {
						t.Fatal(err)
					}
					data, err := os.ReadFile(testCLIStatePath(t))
					if err != nil {
						t.Fatal(err)
					}
					wantRecord = string(data)
					if tc.name != "missing settings" && !external {
						settings, err := os.ReadFile(filepath.Join("..", "instance", "settings.yml"))
						if err != nil {
							t.Fatal(err)
						}
						if tc.name == "changed settings" {
							settings = []byte("changed")
						}
						if err := os.WriteFile(testCLISettingsPath(t), settings, 0o644); err != nil {
							t.Fatal(err)
						}
					}
				}
				if tc.name == "healthy locked" {
					lock := flock.New(dir, flock.SetFlag(os.O_RDONLY))
					ok, err := lock.TryLock()
					if err != nil || !ok {
						t.Fatalf("lock fixture directory: locked=%t, err=%v", ok, err)
					}
					t.Cleanup(func() { _ = lock.Close() })
				}
				if tc.name == "account lookup failure" {
					state.LookupAccountHome = func(string) (string, error) { return "", errors.New("account not found") }
				}
				before := managedFiles(t, dir)
				var out, errb bytes.Buffer
				got := runCLI(t, &out, &errb, args...)
				if !slices.Equal(before, managedFiles(t, dir)) {
					t.Error("client changed managed files")
				}
				for _, call := range fake.Calls() {
					if external || tc.name == "account lookup failure" || (call.Op != "list" && call.Op != "inspect") {
						t.Errorf("unexpected runtime operation: %s", call.Op)
					}
				}
				var paths []string
				for _, request := range s.Requests() {
					paths = append(paths, request.Path)
				}
				wantPaths := cmd.paths
				if tc.exit != 0 {
					wantPaths = nil
				}
				if !slices.Equal(paths, wantPaths) {
					t.Errorf("HTTP sequence %v, want %v", paths, wantPaths)
				}
				if got != tc.exit {
					t.Fatalf("exit %d, want %d; stdout %s stderr %s", got, tc.exit, &out, &errb)
				}
				if tc.code == "no_url" || (args[0] == "search" && got != 0) {
					message := testCLIWantError(t, got, out.String(), errb.String(), tc.exit, tc.code)
					if strings.Count(errb.String(), "\n") != 1 {
						t.Errorf("extra stderr: %q", &errb)
					}
					if got == 5 {
						wantManagedReset(t, message, tc.reason)
					} else if tc.code == "no_url" && (!strings.Contains(message, "BLIP_SEARXNG_URL") || !strings.Contains(message, "blip instance up")) {
						t.Errorf("missing clean-slate hint: %q", message)
					} else if !strings.Contains(message, tc.reason) {
						t.Errorf("missing runtime reason: %q", message)
					}
					return
				}
				if errb.Len() != 0 || !json.Valid(out.Bytes()) {
					t.Fatalf("expected JSON stdout only; stdout %q stderr %q", &out, &errb)
				}
				if args[0] == "search" {
					return
				}
				payload := decodeDoctorPayload(t, out.String())
				if payload.OK != (got == 0) || payload.Reachable != (got == 0) {
					t.Errorf("unexpected doctor status: %s", &out)
				}
				if !hasRecord && !external {
					if payload.Source != nil || payload.URL != nil {
						t.Errorf("unexpected URL/source: %s", &out)
					}
				} else if payload.Source == nil || *payload.Source != source || payload.URL == nil || *payload.URL != inst.URL {
					t.Errorf("URL/source lost: %s", &out)
				}
				if string(payload.Instance) != wantRecord {
					t.Errorf("instance = %s, want %s", payload.Instance, wantRecord)
				}
				if got != 0 {
					raw := decodeDoctorRaw(t, out.String())
					for _, key := range []string{"version", "limiter", "public_instance", "engines"} {
						if _, present := raw[key]; present {
							t.Errorf("unexpected probe field %q in refused diagnosis", key)
						}
					}
				}
				switch got {
				case 5:
					wantOneProblem(t, payload, "state.invalid")
					wantManagedReset(t, payload.Problems[0].Message, tc.reason)
				case 4:
					wantOneProblem(t, payload, "runtime.unavailable")
					if !strings.Contains(payload.Problems[0].Message, tc.reason) {
						t.Errorf("missing runtime reason: %s", &out)
					}
				case 0:
					if len(payload.Problems) != 0 {
						t.Errorf("unexpected doctor problems: %s", &out)
					}
				}
			})
		}
	}
}

func TestSearchFlagIgnoresMalformedState(t *testing.T) {
	dir := isolateConfigEnv(t)
	writeDoctorState(t, dir, "garbage")
	s := startDoctorProbeFake(t)
	fake := &runtime.Fake{}
	testCLIWithBackend(t, fake)
	var out, errb bytes.Buffer
	if code := runCLI(t, &out, &errb, "search", "--url", s.URL, "blip-doctor"); code != 0 || errb.Len() != 0 || !json.Valid(out.Bytes()) {
		t.Fatalf("external search: exit %d stdout %q stderr %q", code, &out, &errb)
	}
	if requests := s.Requests(); len(requests) != 1 || requests[0].Path != "/search" {
		t.Fatalf("external search requests: %+v", requests)
	}
	if calls := fake.Calls(); len(calls) != 0 {
		t.Fatalf("user-managed search called the runtime: %+v", calls)
	}
}

func managedFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	snapshot := []string{"directory exists"}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		snapshot = append(snapshot, fmt.Sprintf("%s %s %s %s", entry.Name(), info.Mode(), info.ModTime(), data))
	}
	return snapshot
}

func TestInstanceHelpStatesExitCodesPerSubcommand(t *testing.T) {
	isolate(t)
	text := runHelp(t, "instance", "--help")
	block := helpExitCodeBlock(t, "instance", text)
	flat := strings.Join(strings.Fields(block), " ")
	lower := strings.ToLower(flat)
	t.Logf("measured instance exit-codes block: %q", flat)

	if !regexp.MustCompile(`(?i)\bup\b[^.]{0,160}\b0\b[^.]{0,160}\b4\b[^.]{0,160}\b5\b`).MatchString(flat) {
		t.Fatalf("the instance exit-codes block does not state up's codes as 0/4/5; measured block: %q", flat)
	}
	for _, cause := range []string{"adopt_refused", "state_mismatch", "settings_write"} {
		if !strings.Contains(lower, cause) {
			t.Fatalf("the instance exit-codes block does not name up's %q cause for exit 5; measured block: %q", cause, flat)
		}
	}

	// down is the second half: 0/4 and, if 5 is mentioned at all (it may be,
	// to say down never exits it — DESIGN §5), only negated. Splitting at the
	// word keeps the two subcommands' codes apart: up's 5 cannot stand in for
	// down's.
	downAt := regexp.MustCompile(`(?i)\bdown\b`).FindStringIndex(flat)
	if downAt == nil {
		t.Fatalf("the instance exit-codes block never names down; its codes are stated per subcommand: %q", flat)
	}
	down := flat[downAt[0]:]
	if !regexp.MustCompile(`\b0\b`).MatchString(down) || !regexp.MustCompile(`\b4\b`).MatchString(down) {
		t.Fatalf("the instance exit-codes block does not state down's codes as 0/4; measured down half: %q", down)
	}
	if regexp.MustCompile(`\b5\b`).MatchString(down) &&
		!containsAnyFold(down, []string{"never 5", "never exit 5", "never exits 5", "not 5", "no 5", "cannot exit 5", "cannot be 5", "does not exit 5", "do not exit 5"}) {
		t.Fatalf("the instance exit-codes block names 5 by down unnegated, but down never exits 5 (DESIGN §5); measured down half: %q", down)
	}

	var imageLine string
	for _, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && fields[0] == "--image" {
			imageLine = strings.TrimSpace(line)
			break
		}
	}
	if imageLine == "" {
		t.Fatalf("the merged instance section carries no --image listing:\n%s", text)
	}
	t.Logf("measured --image line: %q", imageLine)
	lowered := strings.ToLower(imageLine)
	if !strings.Contains(lowered, "up") || !strings.Contains(lowered, "down") {
		t.Fatalf("the --image line %q is not scoped to up (it must name down as the command that refuses the flag)", imageLine)
	}
	if !containsAnyFold(lowered, []string{"rejects", "rejected", "not accepted", "does not take", "does not accept", "up only", "up-only", "only for up", "not down"}) {
		t.Fatalf("the --image line %q does not say down rejects the flag: %q", imageLine, text)
	}
}

// The Task 2 proxy pins (architect job 0413). Every case drives the real
// `blip instance up|down` path through the fake runtime and a loopback
// healthz fixture; the installed settings, record and create spec are read
// back from the managed files and the fake's call log, never from an
// implementation helper. No case reads the external pool or makes an
// external request.

const (
	testCLIProxyURL  = "socks5://127.0.0.1:1080"
	testCLIProxyURL2 = "socks5h://[::1]:1081"
	testCLIProxyURL3 = "socks5://[2001:db8::1]:1082"
	testCLIProxyURL4 = "socks5://127.0.0.1:1083"
)

type testCLIProxyInstance struct {
	fake   *runtime.Fake
	server *testutil.SearXNG
	port   int
}

// testCLIProxyIsolate extends the instance isolation with the search proxy
// settings and the ambient proxy variables: every new case starts with no
// selected source and no ambient proxy input.
func testCLIProxyIsolate(t *testing.T) {
	t.Helper()
	testCLIIsolate(t)
	for _, name := range []string{
		"ALL_PROXY", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY",
	} {
		t.Setenv(name, "")
	}
}

// testCLIProxyStart starts the healthz fixture and an empty fake runtime.
func testCLIProxyStart(t *testing.T) *testCLIProxyInstance {
	t.Helper()
	testCLIProxyIsolate(t)
	s, port := testCLIStartHealthz(t)
	fake := &runtime.Fake{}
	fake.Publish(port)
	testCLIWithBackend(t, fake)
	return &testCLIProxyInstance{fake: fake, server: s, port: port}
}

// testCLIProxyWritePool writes a pool fixture, one raw line per argument.
func testCLIProxyWritePool(t *testing.T, path string, lines ...string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create pool directory: %v", err)
	}
	body := ""
	if len(lines) > 0 {
		body = strings.Join(lines, "\n") + "\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write pool %s: %v", path, err)
	}
	return path
}

func testCLIProxyAbsClean(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		t.Fatalf("absolute clean path %q: %v", path, err)
	}
	return abs
}

func testCLIProxyStateRaw(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(testCLIStatePath(t))
	if err != nil {
		t.Fatalf("read state: %v", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("state is not a JSON object: %v", err)
	}
	return raw
}

func testCLIProxyStateString(t *testing.T, raw map[string]json.RawMessage, key string) (string, bool) {
	t.Helper()
	value, present := raw[key]
	if !present {
		return "", false
	}
	var got string
	if err := json.Unmarshal(value, &got); err != nil {
		t.Fatalf("state %s is not a JSON string: %v", key, err)
	}
	return got, true
}

func testCLIProxyYAMLIndent(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

// testCLIProxyYAMLKeyValue splits a YAML mapping line into its unquoted key
// and scalar suffix. Blip's generated settings are plain block YAML, so this
// reads the installed shape without importing a YAML implementation.
func testCLIProxyYAMLKeyValue(line string) (key, value string, ok bool) {
	for i := 0; i < len(line); i++ {
		if line[i] != ':' {
			continue
		}
		if i+1 < len(line) && line[i+1] != ' ' && line[i+1] != '\t' {
			continue
		}
		key = strings.Trim(strings.TrimSpace(line[:i]), `"'`)
		return key, strings.TrimSpace(line[i+1:]), true
	}
	return "", "", false
}

// testCLIProxySplitYAMLList splits a one-line YAML flow list on commas that
// are not inside quotes. The synthetic endpoints carry no commas, but the
// quotes still matter because a safely serialized URL may be quoted.
func testCLIProxySplitYAMLList(body string) []string {
	var parts []string
	start := 0
	quote := byte(0)
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '\'', '"':
			if quote == 0 {
				quote = body[i]
			} else if quote == body[i] {
				quote = 0
			}
		case ',':
			if quote == 0 {
				parts = append(parts, body[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, body[start:])
	return parts
}

func testCLIProxyYAMLScalar(t *testing.T, value string) string {
	t.Helper()
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		var decoded string
		if err := json.Unmarshal([]byte(value), &decoded); err != nil {
			t.Fatalf("decode quoted settings scalar %q: %v", value, err)
		}
		return decoded
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	}
	return value
}

// testCLIProxySettingsURLs reads the installed outgoing.proxies all:// list,
// in file order. found is false when the generated settings carry no proxy
// block at all.
func testCLIProxySettingsURLs(t *testing.T, settings []byte) (urls []string, found bool) {
	t.Helper()
	lines := strings.Split(string(settings), "\n")
	outgoingAt := -1
	for i, line := range lines {
		if testCLIProxyYAMLIndent(line) != 0 {
			continue
		}
		key, _, ok := testCLIProxyYAMLKeyValue(strings.TrimSpace(line))
		if !ok || key != "outgoing" {
			continue
		}
		if outgoingAt >= 0 {
			t.Fatalf("generated settings carries more than one top-level outgoing: block:\n%s", settings)
		}
		outgoingAt = i
	}
	if outgoingAt < 0 {
		return nil, false
	}

	proxiesAt := -1
	for i := outgoingAt + 1; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if testCLIProxyYAMLIndent(line) == 0 {
			break
		}
		key, _, ok := testCLIProxyYAMLKeyValue(trimmed)
		if ok && key == "proxies" {
			proxiesAt = i
			break
		}
	}
	if proxiesAt < 0 {
		return nil, false
	}

	allAt, allValue := -1, ""
	for i := proxiesAt + 1; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if testCLIProxyYAMLIndent(line) <= testCLIProxyYAMLIndent(lines[proxiesAt]) {
			break
		}
		key, value, ok := testCLIProxyYAMLKeyValue(trimmed)
		if ok && key == "all://" {
			allAt, allValue = i, value
			break
		}
	}
	if allAt < 0 {
		return nil, false
	}

	if allValue != "" {
		if !strings.HasPrefix(allValue, "[") || !strings.HasSuffix(allValue, "]") {
			t.Fatalf("all:// carries %q, want a YAML list", allValue)
		}
		body := strings.TrimSpace(allValue[1 : len(allValue)-1])
		if body == "" {
			return nil, true
		}
		for _, part := range testCLIProxySplitYAMLList(body) {
			urls = append(urls, testCLIProxyYAMLScalar(t, part))
		}
		return urls, true
	}

	keyIndent := testCLIProxyYAMLIndent(lines[allAt])
	for i := allAt + 1; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := testCLIProxyYAMLIndent(line)
		if indent <= keyIndent {
			break
		}
		if !strings.HasPrefix(trimmed, "-") {
			t.Fatalf("unexpected line in the all:// list: %q", line)
		}
		entry := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
		urls = append(urls, testCLIProxyYAMLScalar(t, entry))
	}
	return urls, true
}

func testCLIProxyWantEmbeddedDefaults(t *testing.T, settings []byte) {
	t.Helper()
	for _, marker := range []string{
		"use_default_settings:",
		"keep_only:",
		"- google cse",
		"- google cse images",
		"- github",
		"- stackoverflow",
		"- mdn",
		"- duckduckgo",
		"- brave",
		"formats: [html, json]",
		"limiter: false",
		"public_instance: false",
		"image_proxy: false",
		"request_timeout: 3.0",
		"max_request_timeout: 10.0",
	} {
		if !bytes.Contains(settings, []byte(marker)) {
			t.Fatalf("generated settings lost the embedded default %q:\n%s", marker, settings)
		}
	}
}

func testCLIProxyRecordedContainer(t *testing.T, fake *runtime.Fake) runtime.Container {
	t.Helper()
	raw := testCLIProxyStateRaw(t)
	id, ok := testCLIProxyStateString(t, raw, "container_id")
	if !ok || id == "" {
		t.Fatalf("state records no container_id: %v", raw)
	}
	container, err := fake.Inspect(context.Background(), id)
	if err != nil {
		t.Fatalf("inspect recorded container %s: %v", id, err)
	}
	return container
}

func testCLIProxyReseedLabel(t *testing.T, fake *runtime.Fake, key, value string) runtime.Container {
	t.Helper()
	container := testCLIProxyRecordedContainer(t, fake)
	container.Labels[key] = value
	fake.Seed(container)
	return container
}

func testCLIProxyReseedSettingsDigest(t *testing.T, fake *runtime.Fake, settings []byte) runtime.Container {
	t.Helper()
	sum := sha256.Sum256(settings)
	return testCLIProxyReseedLabel(t, fake, cliLabelSettings, hex.EncodeToString(sum[:]))
}

func testCLIProxyEditState(t *testing.T, edit func(map[string]json.RawMessage)) []byte {
	t.Helper()
	raw := testCLIProxyStateRaw(t)
	edit(raw)
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("encode edited state: %v", err)
	}
	if err := os.WriteFile(testCLIStatePath(t), data, 0o600); err != nil {
		t.Fatalf("write edited state: %v", err)
	}
	return data
}

func testCLIProxyCreatedSpec(t *testing.T, fake *runtime.Fake) runtime.Spec {
	t.Helper()
	var spec runtime.Spec
	found := false
	for _, call := range fake.Calls() {
		if call.Op == "create" {
			spec = call.Spec
			found = true
		}
	}
	if !found {
		t.Fatalf("the fake recorded no create: %v", fake.Calls())
	}
	return spec
}

// testCLIProxyWantInstalled checks the installed configuration independently:
// the managed settings shape and mode, the record's source fields, the
// settings digest label, the bind source and target, and the container's
// separate secret. kind is "none", "file" or "url".
func testCLIProxyWantInstalled(t *testing.T, fake *runtime.Fake, kind, source string, wantURLs []string) {
	t.Helper()
	settingsPath := testCLISettingsPath(t)
	settings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read managed settings: %v", err)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatalf("stat managed settings: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Fatalf("managed settings mode %o, want 0644", got)
	}

	raw := testCLIProxyStateRaw(t)
	fileValue, hasFile := testCLIProxyStateString(t, raw, "proxy_file")
	urlValue, hasURL := testCLIProxyStateString(t, raw, "proxy_url")
	stateBytes, err := os.ReadFile(testCLIStatePath(t))
	if err != nil {
		t.Fatalf("read state: %v", err)
	}

	switch kind {
	case "none":
		embedded, err := os.ReadFile(filepath.Join("..", "instance", "settings.yml"))
		if err != nil {
			t.Fatalf("read embedded settings: %v", err)
		}
		if !bytes.Equal(settings, embedded) {
			t.Fatalf("no-proxy settings changed:\n got: %q\nwant: %q", settings, embedded)
		}
		if hasFile || hasURL {
			t.Fatalf("no-proxy state carries a proxy source: %v", raw)
		}
	case "file":
		if !hasFile || fileValue != source {
			t.Fatalf("state proxy_file = %q (present %t), want %q", fileValue, hasFile, source)
		}
		if hasURL {
			t.Fatalf("state carries both proxy_file and proxy_url: %v", raw)
		}
		if !filepath.IsAbs(fileValue) || filepath.Clean(fileValue) != fileValue {
			t.Fatalf("state proxy_file %q is not absolute and lexically clean", fileValue)
		}
		gotURLs, found := testCLIProxySettingsURLs(t, settings)
		if !found {
			t.Fatalf("file-mode settings carries no outgoing.proxies all:// list:\n%s", settings)
		}
		if !slices.Equal(gotURLs, wantURLs) {
			t.Fatalf("installed all:// list %v, want %v", gotURLs, wantURLs)
		}
		for _, endpoint := range wantURLs {
			if bytes.Contains(stateBytes, []byte(endpoint)) {
				t.Fatalf("state record carries pool endpoint %q: %s", endpoint, stateBytes)
			}
		}
		testCLIProxyWantEmbeddedDefaults(t, settings)
	case "url":
		if !hasURL || urlValue != source {
			t.Fatalf("state proxy_url = %q (present %t), want %q", urlValue, hasURL, source)
		}
		if hasFile {
			t.Fatalf("state carries both proxy_file and proxy_url: %v", raw)
		}
		gotURLs, found := testCLIProxySettingsURLs(t, settings)
		if !found {
			t.Fatalf("single-URL settings carries no outgoing.proxies all:// list:\n%s", settings)
		}
		if !slices.Equal(gotURLs, wantURLs) {
			t.Fatalf("installed all:// list %v, want the one-entry %v", gotURLs, wantURLs)
		}
		testCLIProxyWantEmbeddedDefaults(t, settings)
	default:
		t.Fatalf("unknown proxy source kind %q", kind)
	}

	sum := sha256.Sum256(settings)
	wantDigest := hex.EncodeToString(sum[:])
	container := testCLIProxyRecordedContainer(t, fake)
	if got := container.Labels[cliLabelSettings]; got != wantDigest {
		t.Fatalf("settings digest label %q, want the installed bytes' %q", got, wantDigest)
	}
	if kind == "none" {
		embedded, err := os.ReadFile(filepath.Join("..", "instance", "settings.yml"))
		if err == nil {
			sum := sha256.Sum256(embedded)
			if wantDigest != hex.EncodeToString(sum[:]) {
				t.Fatalf("no-proxy settings digest %q is not the embedded digest", wantDigest)
			}
		}
	}

	spec := testCLIProxyCreatedSpec(t, fake)
	if spec.BindSource != settingsPath || spec.BindTarget != "/etc/searxng/settings.yml" {
		t.Fatalf("create bind %q:%q, want %q:%q", spec.BindSource, spec.BindTarget, settingsPath, "/etc/searxng/settings.yml")
	}
	env := fake.Env(container.ID)
	secret := env["SEARXNG_SECRET"]
	if secret == "" || len(env) != 1 || bytes.Contains(settings, []byte(secret)) {
		t.Fatal("expected only a separate SEARXNG_SECRET in the environment and no secret in settings")
	}
}

func testCLIProxyWantStatus(t *testing.T, stdout, kind, source string, poolURLs []string) {
	t.Helper()
	switch kind {
	case "none":
		if strings.Contains(stdout, "proxy_file=") || strings.Contains(stdout, "proxy_url=") {
			t.Fatalf("no-proxy status names a source: %q", stdout)
		}
	case "file":
		if kind == "file" && !strings.Contains(stdout, "proxy_file="+source) {
			t.Fatalf("status %q does not identify proxy_file=%s", stdout, source)
		}
		for _, endpoint := range poolURLs {
			if strings.Contains(stdout, endpoint) {
				t.Fatalf("status leaks pool endpoint %q: %q", endpoint, stdout)
			}
		}
	case "url":
		if !strings.Contains(stdout, "proxy_url="+source) {
			t.Fatalf("status %q does not identify proxy_url=%s", stdout, source)
		}
	default:
		t.Fatalf("unknown proxy source kind %q", kind)
	}
}

func testCLIProxyWantNoSettingsOrState(t *testing.T) {
	t.Helper()
	for _, path := range []string{testCLIStatePath(t), testCLISettingsPath(t)} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s exists after a rejected proxy selection (stat err %v)", path, err)
		}
	}
}

func testCLIProxyCallsSince(t *testing.T, fake *runtime.Fake, from int) []runtime.Call {
	t.Helper()
	calls := fake.Calls()
	if from < 0 || from > len(calls) {
		t.Fatalf("call index %d outside %d calls", from, len(calls))
	}
	return calls[from:]
}

func testCLIProxyWantReadOnlySince(t *testing.T, fake *runtime.Fake, from int) {
	t.Helper()
	for _, call := range testCLIProxyCallsSince(t, fake, from) {
		if call.Op != "list" && call.Op != "inspect" {
			t.Fatalf("unexpected runtime operation after the fixture: %s %s", call.Op, call.ID)
		}
	}
}

func testCLIProxyWantUnchanged(t *testing.T, stateBefore, settingsBefore []byte) {
	t.Helper()
	stateAfter, err := os.ReadFile(testCLIStatePath(t))
	if err != nil {
		t.Fatalf("read state after the command: %v", err)
	}
	if !bytes.Equal(stateAfter, stateBefore) {
		t.Fatalf("state changed:\n got: %s\nwant: %s", stateAfter, stateBefore)
	}
	settingsAfter, err := os.ReadFile(testCLISettingsPath(t))
	if err != nil {
		t.Fatalf("read settings after the command: %v", err)
	}
	if !bytes.Equal(settingsAfter, settingsBefore) {
		t.Fatalf("settings changed:\n got: %q\nwant: %q", settingsAfter, settingsBefore)
	}
}

func testCLIProxyWantRefreshHint(t *testing.T, message string) {
	t.Helper()
	down := strings.Index(message, "blip instance down")
	up := strings.Index(message, "blip instance up")
	if down < 0 || up < 0 || down > up {
		t.Fatalf("message %q does not name 'blip instance down' then 'blip instance up'", message)
	}
}

// testCLIProxyNoDial offers a listening local endpoint and checks for queued
// connections after up returns. No real SOCKS exchange is needed.
func testCLIProxyNoDial(t *testing.T) (string, func()) {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return "socks5://" + listener.Addr().String(), func() {
		t.Helper()
		if err := listener.SetDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		conn, err := listener.Accept()
		if conn != nil {
			conn.Close()
			t.Fatal("up dialed the selected proxy")
		}
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("accept failed for a reason other than no connection: %v", err)
		}
	}
}

func TestInstanceProxyProvisioning(t *testing.T) {
	t.Run("no input retains the embedded settings and record", func(t *testing.T) {
		fx := testCLIProxyStart(t)

		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up"); code != 0 {
			t.Fatalf("instance up: exit %d, want 0; stderr %q", code, errb.String())
		}
		testCLIProxyWantInstalled(t, fx.fake, "none", "", nil)
		testCLIProxyWantStatus(t, out.String(), "none", "", nil)
		raw := testCLIProxyStateRaw(t)
		containerID, _ := testCLIProxyStateString(t, raw, "container_id")
		want := "Starting managed SearXNG (image " + cliDefaultImage + ")\n" +
			"Managed SearXNG is running: url=" + testCLIURL(fx.port) + " backend=fake container=" + containerID + " image=" + cliDefaultImage + "\n"
		if out.String() != want {
			t.Fatalf("no-proxy output %q, want the unchanged summary %q", out.String(), want)
		}
		if errb.Len() != 0 {
			t.Fatalf("successful up wrote to stderr: %q", errb.String())
		}
	})

	t.Run("one single URL needs no file", func(t *testing.T) {
		fx := testCLIProxyStart(t)

		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxy", testCLIProxyURL); code != 0 {
			t.Fatalf("instance up --proxy: exit %d, want 0; stderr %q", code, errb.String())
		}
		testCLIProxyWantInstalled(t, fx.fake, "url", testCLIProxyURL, []string{testCLIProxyURL})
		testCLIProxyWantStatus(t, out.String(), "url", testCLIProxyURL, nil)
		if strings.Contains(out.String(), "proxy_file=") {
			t.Fatalf("single-URL status names a file: %q", out.String())
		}
		if errb.Len() != 0 {
			t.Fatalf("successful up wrote to stderr: %q", errb.String())
		}
	})

	t.Run("single environment URL is installed without a reachability check", func(t *testing.T) {
		fx := testCLIProxyStart(t)
		endpoint, wantNoDial := testCLIProxyNoDial(t)
		t.Setenv("BLIP_SEARCH_PROXY", "  "+endpoint+"  ")
		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up"); code != 0 || errb.Len() != 0 {
			t.Fatalf("instance up with single URL environment: exit %d; stderr %q", code, errb.String())
		}
		testCLIProxyWantInstalled(t, fx.fake, "url", endpoint, []string{endpoint})
		testCLIProxyWantStatus(t, out.String(), "url", endpoint, nil)
		wantNoDial()
	})

	t.Run("pool file trims, skips blanks and preserves order without dialing", func(t *testing.T) {
		fx := testCLIProxyStart(t)
		base := t.TempDir()
		endpoint, wantNoDial := testCLIProxyNoDial(t)
		hostnameEndpoint := strings.Replace(endpoint, "127.0.0.1", "LoCaLhOsT", 1)
		pool := testCLIProxyWritePool(t, filepath.Join(base, "nested", "pool.txt"),
			"  "+endpoint+"  ",
			"",
			"\t"+testCLIProxyURL2+"\t",
			"   ",
			hostnameEndpoint+"   ",
			testCLIProxyURL3,
		)
		selected := base + "/nested/./../nested/pool.txt"
		wantSource := testCLIProxyAbsClean(t, selected)
		wantURLs := []string{endpoint, testCLIProxyURL2, hostnameEndpoint, testCLIProxyURL3}

		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", selected); code != 0 {
			t.Fatalf("instance up --proxies: exit %d, want 0; stderr %q", code, errb.String())
		}
		if wantSource != testCLIProxyAbsClean(t, pool) {
			t.Fatalf("fixture source %q does not clean to %q", selected, wantSource)
		}
		testCLIProxyWantInstalled(t, fx.fake, "file", wantSource, wantURLs)
		testCLIProxyWantStatus(t, out.String(), "file", wantSource, wantURLs)
		wantNoDial()
		if errb.Len() != 0 {
			t.Fatalf("successful up wrote to stderr: %q", errb.String())
		}
	})

	t.Run("ambient proxy variables are not a selected source", func(t *testing.T) {
		fx := testCLIProxyStart(t)
		t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
		t.Setenv("HTTPS_PROXY", "http://127.0.0.1:3129")
		t.Setenv("ALL_PROXY", "socks5://127.0.0.1:1090")
		t.Setenv("NO_PROXY", "example.invalid")

		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up"); code != 0 {
			t.Fatalf("instance up: exit %d, want 0; stderr %q", code, errb.String())
		}
		testCLIProxyWantInstalled(t, fx.fake, "none", "", nil)
		testCLIProxyWantStatus(t, out.String(), "none", "", nil)
	})
}

func TestInstanceProxyPrecedence(t *testing.T) {
	type testCase struct {
		name  string
		setup func(t *testing.T, pool string) (args []string, env map[string]string)
		kind  string
		urls  []string
	}

	cases := []testCase{
		{
			name: "both flags: pool file wins",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxies", pool, "--proxy", testCLIProxyURL}, nil
			},
			kind: "file",
			urls: []string{testCLIProxyURL2, testCLIProxyURL3},
		},
		{
			name: "both flags in reverse order: pool file still wins",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", testCLIProxyURL, "--proxies", pool}, nil
			},
			kind: "file",
			urls: []string{testCLIProxyURL2, testCLIProxyURL3},
		},
		{
			name: "both environment settings: pool file wins",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up"}, map[string]string{
					"BLIP_SEARCH_PROXIES": pool,
					"BLIP_SEARCH_PROXY":   testCLIProxyURL,
				}
			},
			kind: "file",
			urls: []string{testCLIProxyURL2, testCLIProxyURL3},
		},
		{
			name: "URL flag wins over an unusable pool environment setting",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", testCLIProxyURL}, map[string]string{
					"BLIP_SEARCH_PROXIES": filepath.Join(t.TempDir(), "missing.txt"),
				}
			},
			kind: "url",
			urls: []string{testCLIProxyURL},
		},
		{
			name: "pool flag wins over an unusable URL environment setting",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxies", pool}, map[string]string{
					"BLIP_SEARCH_PROXY": "http://lower.example:1080",
				}
			},
			kind: "file",
			urls: []string{testCLIProxyURL2, testCLIProxyURL3},
		},
		{
			name: "pool flag wins over an explicit blank URL flag",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxies", pool, "--proxy", ""}, nil
			},
			kind: "file",
			urls: []string{testCLIProxyURL2, testCLIProxyURL3},
		},
		{
			name: "pool environment setting wins over an unusable URL environment setting",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up"}, map[string]string{
					"BLIP_SEARCH_PROXIES": pool,
					"BLIP_SEARCH_PROXY":   "http://lower.example:1080",
				}
			},
			kind: "file",
			urls: []string{testCLIProxyURL2, testCLIProxyURL3},
		},
		{
			name: "blank environment settings are unset",
			setup: func(t *testing.T, pool string) ([]string, map[string]string) {
				return []string{"instance", "up"}, map[string]string{
					"BLIP_SEARCH_PROXIES": "",
					"BLIP_SEARCH_PROXY":   "",
				}
			},
			kind: "none",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := testCLIProxyStart(t)
			pool := testCLIProxyWritePool(t, filepath.Join(t.TempDir(), "pool.txt"), testCLIProxyURL2, testCLIProxyURL3)
			args, env := tc.setup(t, pool)
			for name, value := range env {
				t.Setenv(name, value)
			}

			var out, errb bytes.Buffer
			if code := runCLI(t, &out, &errb, args...); code != 0 {
				t.Fatalf("%v: exit %d, want 0; stderr %q", args, code, errb.String())
			}
			source := ""
			switch tc.kind {
			case "file":
				source = testCLIProxyAbsClean(t, pool)
			case "url":
				source = testCLIProxyURL
			}
			testCLIProxyWantInstalled(t, fx.fake, tc.kind, source, tc.urls)
			testCLIProxyWantStatus(t, out.String(), tc.kind, source, tc.urls)
			if errb.Len() != 0 {
				t.Fatalf("successful up wrote to stderr: %q", errb.String())
			}
		})
	}
}

func TestInstanceProxyInvalidInput(t *testing.T) {
	type testCase struct {
		name       string
		setup      func(t *testing.T, dir string) (args []string, env map[string]string)
		selector   string
		line       int
		forbidden  []string
		skipAsRoot bool
	}

	fileCase := func(name, content, selector string, line int, forbidden ...string) testCase {
		return testCase{
			name: name,
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				pool := testCLIProxyWritePool(t, filepath.Join(dir, "pool.txt"), content)
				return []string{"instance", "up", "--proxies", pool}, nil
			},
			selector:  selector,
			line:      line,
			forbidden: forbidden,
		}
	}

	cases := []testCase{
		{
			name: "blank proxy flag",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", ""}, nil
			},
			selector: "--proxy",
		},
		{
			name: "blank proxies flag wins over valid proxy flag",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxies", "", "--proxy", testCLIProxyURL}, nil
			},
			selector: "--proxies",
		},
		{
			name: "missing pool file",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxies", filepath.Join(dir, "missing.txt")}, nil
			},
			selector: "--proxies",
		},
		{
			name: "non-regular pool file",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxies", dir}, nil
			},
			selector: "--proxies",
		},
		{
			name: "unreadable pool file",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				pool := testCLIProxyWritePool(t, filepath.Join(dir, "unreadable.txt"), testCLIProxyURL)
				if err := os.Chmod(pool, 0); err != nil {
					t.Fatalf("make pool unreadable: %v", err)
				}
				return []string{"instance", "up", "--proxies", pool}, nil
			},
			selector:   "--proxies",
			skipAsRoot: true,
		},
		{
			name: "oversized pool file",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				lines := make([]string, 0, 60000)
				for i := 0; i < 60000; i++ {
					lines = append(lines, testCLIProxyURL)
				}
				pool := testCLIProxyWritePool(t, filepath.Join(dir, "large.txt"), lines...)
				return []string{"instance", "up", "--proxies", pool}, nil
			},
			selector: "--proxies",
		},
		fileCase("blank-only pool file", "\n \n\t\n", "--proxies", 0),
		fileCase("bad endpoint scheme", "http://NEEDLE:1080", "--proxies", 1, "NEEDLE"),
		fileCase("missing endpoint host", "socks5://:1080", "--proxies", 1),
		fileCase("malformed hostname", "socks5://invalid..example:1080", "--proxies", 1),
		fileCase("missing endpoint port", "socks5://127.0.0.1", "--proxies", 1),
		fileCase("port above range", "socks5://127.0.0.1:65536", "--proxies", 1),
		fileCase("port zero", "socks5://127.0.0.1:0", "--proxies", 1),
		fileCase("userinfo", "socks5://NEEDLE:NEEDLE@127.0.0.1:1080", "--proxies", 1, "NEEDLE"),
		fileCase("path component", "socks5://127.0.0.1:1080/NEEDLE", "--proxies", 1, "NEEDLE"),
		fileCase("query component", "socks5://127.0.0.1:1080?NEEDLE=1", "--proxies", 1, "NEEDLE"),
		fileCase("fragment component", "socks5://127.0.0.1:1080#NEEDLE", "--proxies", 1, "NEEDLE"),
		fileCase("internal whitespace", "socks5://127.0.0.1:10 80", "--proxies", 1),
		fileCase("control character", "socks5://127.0.0.1:1080\x01", "--proxies", 1),
		fileCase("bad entry reports its physical line", testCLIProxyURL+"\n\nhttp://NEEDLE:1080", "--proxies", 3, "NEEDLE"),
		{
			name: "higher-precedence invalid flag wins over a valid URL flag",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", testCLIProxyURL, "--proxies", filepath.Join(dir, "missing.txt")}, nil
			},
			selector: "--proxies",
		},
		{
			name: "invalid pool environment setting wins over a valid URL environment setting",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up"}, map[string]string{
					"BLIP_SEARCH_PROXIES": filepath.Join(dir, "missing.txt"),
					"BLIP_SEARCH_PROXY":   testCLIProxyURL,
				}
			},
			selector: "BLIP_SEARCH_PROXIES",
		},
		{
			name: "invalid URL flag",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", "http://NEEDLE:1080"}, nil
			},
			selector:  "--proxy",
			forbidden: []string{"NEEDLE"},
		},
		{
			name: "single URL userinfo is rejected and redacted",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", "socks5://NEEDLE:NEEDLE@127.0.0.1:1080"}, nil
			},
			selector:  "--proxy",
			forbidden: []string{"NEEDLE"},
		},
		{
			name: "single URL with a path is rejected and redacted",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up", "--proxy", "socks5://127.0.0.1:1080/NEEDLE"}, nil
			},
			selector:  "--proxy",
			forbidden: []string{"NEEDLE"},
		},
		{
			name: "invalid URL environment setting",
			setup: func(t *testing.T, dir string) ([]string, map[string]string) {
				return []string{"instance", "up"}, map[string]string{"BLIP_SEARCH_PROXY": "http://NEEDLE:1080"}
			},
			selector:  "BLIP_SEARCH_PROXY",
			forbidden: []string{"NEEDLE"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.skipAsRoot && os.Geteuid() == 0 {
				t.Skip("root can read a 0000 file")
			}
			fx := testCLIProxyStart(t)
			args, env := tc.setup(t, t.TempDir())
			for name, value := range env {
				t.Setenv(name, value)
			}

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			message := testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
			selector := regexp.MustCompile(regexp.QuoteMeta(tc.selector) + `\b`)
			if !selector.MatchString(message) {
				t.Fatalf("message %q does not name the selected input %q", message, tc.selector)
			}
			if strings.Contains(strings.ToLower(message), "unknown flag") {
				t.Fatalf("message %q is the pre-feature unknown-flag error, not proxy validation", message)
			}
			if tc.line > 0 {
				pattern := regexp.MustCompile(`(?i)\bline\s*[:#]?\s*` + strconv.Itoa(tc.line) + `\b`)
				if !pattern.MatchString(message) {
					t.Fatalf("message %q does not name line %d", message, tc.line)
				}
			}
			for _, forbidden := range tc.forbidden {
				if strings.Contains(errb.String(), forbidden) {
					t.Fatalf("stderr %q echoes the invalid proxy input marker %q", errb.String(), forbidden)
				}
			}
			testCLIProxyWantNoSettingsOrState(t)
			testCLIWantNoMutations(t, fx.fake)
			if pulls := fx.fake.Pulled(); len(pulls) != 0 {
				t.Fatalf("rejected proxy selection pulled %v", pulls)
			}
			if requests := fx.server.Requests(); len(requests) != 0 {
				t.Fatalf("rejected proxy selection sent %d HTTP requests: %+v", len(requests), requests)
			}
		})
	}
}

func TestInstanceProxyReuse(t *testing.T) {
	t.Run("file source reuse ignores edited and deleted pool", func(t *testing.T) {
		fx := testCLIProxyStart(t)
		pool := testCLIProxyWritePool(t, filepath.Join(t.TempDir(), "pool.txt"), testCLIProxyURL, testCLIProxyURL2)
		wantSource := testCLIProxyAbsClean(t, pool)
		wantURLs := []string{testCLIProxyURL, testCLIProxyURL2}

		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", pool); code != 0 {
			t.Fatalf("cold proxied up: exit %d, want 0; stderr %q", code, errb.String())
		}
		testCLIProxyWantInstalled(t, fx.fake, "file", wantSource, wantURLs)
		stateBefore, err := os.ReadFile(testCLIStatePath(t))
		if err != nil {
			t.Fatalf("read state: %v", err)
		}
		settingsBefore, err := os.ReadFile(testCLISettingsPath(t))
		if err != nil {
			t.Fatalf("read settings: %v", err)
		}
		containerBefore := testCLIProxyRecordedContainer(t, fx.fake)
		callsBefore := len(fx.fake.Calls())
		pullsBefore := len(fx.fake.Pulled())

		// Editing the source must not change the installed list or the reuse
		// decision, and a no-input up must not read it.
		testCLIProxyWritePool(t, pool, testCLIProxyURL4)
		var reuseOut, reuseErr bytes.Buffer
		if code := runCLI(t, &reuseOut, &reuseErr, "instance", "up"); code != 0 {
			t.Fatalf("reuse with no input after editing the pool: exit %d, want 0; stderr %q", code, reuseErr.String())
		}
		if !strings.Contains(reuseOut.String(), "already running") {
			t.Fatalf("edited-pool reuse did not report the running instance: %q", reuseOut.String())
		}
		testCLIProxyWantStatus(t, reuseOut.String(), "file", wantSource, wantURLs)
		testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
		testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
		if got := len(fx.fake.Pulled()); got != pullsBefore {
			t.Fatalf("edited-pool reuse pulled %d images, want the existing %d", got, pullsBefore)
		}
		if got := testCLIProxyRecordedContainer(t, fx.fake); got.ID != containerBefore.ID {
			t.Fatalf("edited-pool reuse changed container %q to %q", containerBefore.ID, got.ID)
		} else if got.Labels[cliLabelSettings] != containerBefore.Labels[cliLabelSettings] {
			t.Fatalf("edited-pool reuse changed the settings digest label")
		}

		// Deleting the original file must not matter: the recorded path still
		// matches, and reuse never reopens the source.
		if err := os.Remove(pool); err != nil {
			t.Fatalf("delete the original pool: %v", err)
		}
		callsBefore = len(fx.fake.Calls())
		var sameOut, sameErr bytes.Buffer
		if code := runCLI(t, &sameOut, &sameErr, "instance", "up", "--proxies", pool); code != 0 {
			t.Fatalf("reuse with the deleted same path: exit %d, want 0; stderr %q", code, sameErr.String())
		}
		if !strings.Contains(sameOut.String(), "already running") {
			t.Fatalf("deleted-pool reuse did not report the running instance: %q", sameOut.String())
		}
		testCLIProxyWantStatus(t, sameOut.String(), "file", wantSource, wantURLs)
		testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
		testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
		if got := len(fx.fake.Pulled()); got != pullsBefore {
			t.Fatalf("deleted-pool reuse pulled %d images, want the existing %d", got, pullsBefore)
		}
	})

	t.Run("identical single URL reuses", func(t *testing.T) {
		fx := testCLIProxyStart(t)
		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxy", testCLIProxyURL); code != 0 {
			t.Fatalf("cold single-URL up: exit %d, want 0; stderr %q", code, errb.String())
		}
		testCLIProxyWantInstalled(t, fx.fake, "url", testCLIProxyURL, []string{testCLIProxyURL})
		stateBefore, err := os.ReadFile(testCLIStatePath(t))
		if err != nil {
			t.Fatalf("read state: %v", err)
		}
		settingsBefore, err := os.ReadFile(testCLISettingsPath(t))
		if err != nil {
			t.Fatalf("read settings: %v", err)
		}
		containerBefore := testCLIProxyRecordedContainer(t, fx.fake)
		pullsBefore := len(fx.fake.Pulled())

		for _, args := range [][]string{
			{"instance", "up"},
			{"instance", "up", "--proxy", testCLIProxyURL},
		} {
			callsBefore := len(fx.fake.Calls())
			var reuseOut, reuseErr bytes.Buffer
			if code := runCLI(t, &reuseOut, &reuseErr, args...); code != 0 {
				t.Fatalf("%v: exit %d, want 0; stderr %q", args, code, reuseErr.String())
			}
			testCLIProxyWantStatus(t, reuseOut.String(), "url", testCLIProxyURL, nil)
			testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
			testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
			if got := len(fx.fake.Pulled()); got != pullsBefore {
				t.Fatalf("%v pulled %d images, want the existing %d", args, got, pullsBefore)
			}
			if got := testCLIProxyRecordedContainer(t, fx.fake); got.ID != containerBefore.ID {
				t.Fatalf("%v changed container %q to %q", args, containerBefore.ID, got.ID)
			} else if got.Labels[cliLabelSettings] != containerBefore.Labels[cliLabelSettings] {
				t.Fatalf("%v changed the settings digest label", args)
			}
		}
	})
}

func TestInstanceProxyMismatch(t *testing.T) {
	type testCase struct {
		name  string
		start func(t *testing.T, fx *testCLIProxyInstance, dir string) (pool string, source string)
		args  func(t *testing.T, dir, pool string) []string
	}

	fileStart := func(t *testing.T, fx *testCLIProxyInstance, dir string) (string, string) {
		pool := testCLIProxyWritePool(t, filepath.Join(dir, "pool.txt"), testCLIProxyURL, testCLIProxyURL2)
		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", pool); code != 0 {
			t.Fatalf("cold file up: exit %d, want 0; stderr %q", code, errb.String())
		}
		return pool, testCLIProxyAbsClean(t, pool)
	}
	urlStart := func(t *testing.T, fx *testCLIProxyInstance, dir string) (string, string) {
		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "up", "--proxy", testCLIProxyURL); code != 0 {
			t.Fatalf("cold URL up: exit %d, want 0; stderr %q", code, errb.String())
		}
		return "", testCLIProxyURL
	}

	cases := []testCase{
		{
			name:  "different path with identical contents",
			start: fileStart,
			args: func(t *testing.T, dir, pool string) []string {
				other := testCLIProxyWritePool(t, filepath.Join(dir, "other.txt"), testCLIProxyURL, testCLIProxyURL2)
				return []string{"instance", "up", "--proxies", other}
			},
		},
		{
			name:  "different nonexistent pool still mismatches",
			start: fileStart,
			args: func(t *testing.T, dir, pool string) []string {
				return []string{"instance", "up", "--proxies", filepath.Join(dir, "missing.txt")}
			},
		},
		{
			name:  "different explicit URL",
			start: urlStart,
			args: func(t *testing.T, dir, pool string) []string {
				return []string{"instance", "up", "--proxy", testCLIProxyURL4}
			},
		},
		{
			name:  "source mode change file to URL",
			start: fileStart,
			args: func(t *testing.T, dir, pool string) []string {
				return []string{"instance", "up", "--proxy", testCLIProxyURL}
			},
		},
		{
			name:  "source mode change URL to file",
			start: urlStart,
			args: func(t *testing.T, dir, pool string) []string {
				selected := testCLIProxyWritePool(t, filepath.Join(dir, "pool.txt"), testCLIProxyURL)
				return []string{"instance", "up", "--proxies", selected}
			},
		},
		{
			name: "selected source against a legacy no-proxy record",
			start: func(t *testing.T, fx *testCLIProxyInstance, dir string) (string, string) {
				testCLISeedBlip(t, fx.fake, "seeded-1", fx.port)
				testCLIWriteState(t, "seeded-1", fx.port)
				embedded, err := os.ReadFile(filepath.Join("..", "instance", "settings.yml"))
				if err != nil {
					t.Fatalf("read embedded settings: %v", err)
				}
				if err := os.WriteFile(testCLISettingsPath(t), embedded, 0o644); err != nil {
					t.Fatalf("write embedded settings: %v", err)
				}
				return "", ""
			},
			args: func(t *testing.T, dir, pool string) []string {
				selected := testCLIProxyWritePool(t, filepath.Join(dir, "pool.txt"), testCLIProxyURL)
				return []string{"instance", "up", "--proxies", selected}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := testCLIProxyStart(t)
			dir := t.TempDir()
			pool, _ := tc.start(t, fx, dir)
			stateBefore, err := os.ReadFile(testCLIStatePath(t))
			if err != nil {
				t.Fatalf("read state: %v", err)
			}
			settingsBefore, err := os.ReadFile(testCLISettingsPath(t))
			if err != nil {
				t.Fatalf("read settings: %v", err)
			}
			callsBefore := len(fx.fake.Calls())
			requestsBefore := len(fx.server.Requests())
			pullsBefore := len(fx.fake.Pulled())

			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, tc.args(t, dir, pool)...)
			message := testCLIWantError(t, code, out.String(), errb.String(), 5, "state_mismatch")
			testCLIProxyWantRefreshHint(t, message)
			testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
			testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
			if got := len(fx.fake.Pulled()); got != pullsBefore {
				t.Fatalf("refused mismatch pulled %d images, want the existing %d", got, pullsBefore)
			}
			if got := len(fx.server.Requests()); got != requestsBefore {
				t.Fatalf("refused mismatch sent %d readiness requests, want no new HTTP", got-requestsBefore)
			}
		})
	}
}

func TestInstanceProxyRefreshAndClear(t *testing.T) {
	fx := testCLIProxyStart(t)
	dir := t.TempDir()
	poolA := testCLIProxyWritePool(t, filepath.Join(dir, "pool-a.txt"), testCLIProxyURL, testCLIProxyURL2)

	var out, errb bytes.Buffer
	if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", poolA); code != 0 {
		t.Fatalf("first proxied up: exit %d, want 0; stderr %q", code, errb.String())
	}
	testCLIProxyWantInstalled(t, fx.fake, "file", testCLIProxyAbsClean(t, poolA), []string{testCLIProxyURL, testCLIProxyURL2})
	first := testCLIProxyRecordedContainer(t, fx.fake)

	var downOut, downErr bytes.Buffer
	if code := runCLI(t, &downOut, &downErr, "instance", "down"); code != 0 {
		t.Fatalf("down before refresh: exit %d, want 0; stderr %q", code, downErr.String())
	}
	if want := "Managed SearXNG is down; image cache retained\n"; downOut.String() != want {
		t.Fatalf("down stdout %q, want %q", downOut.String(), want)
	}
	if _, err := os.Stat(testCLISettingsPath(t)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("down kept settings.yml: %v", err)
	}
	if _, err := os.Stat(testCLIStatePath(t)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("down kept instance.json: %v", err)
	}

	fx.fake.Publish(fx.port)
	poolB := testCLIProxyWritePool(t, filepath.Join(dir, "pool-b.txt"), testCLIProxyURL4)
	out.Reset()
	errb.Reset()
	if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", poolB); code != 0 {
		t.Fatalf("up after refresh: exit %d, want 0; stderr %q", code, errb.String())
	}
	second := testCLIProxyRecordedContainer(t, fx.fake)
	if second.ID == first.ID {
		t.Fatalf("refresh reused container %q, want a fresh create after down", first.ID)
	}
	testCLIProxyWantInstalled(t, fx.fake, "file", testCLIProxyAbsClean(t, poolB), []string{testCLIProxyURL4})
	testCLIProxyWantStatus(t, out.String(), "file", testCLIProxyAbsClean(t, poolB), []string{testCLIProxyURL4})
	if got := len(fx.fake.Pulled()); got != 2 {
		t.Fatalf("pulled %d images, want one cold pull per create after the deliberate refresh", got)
	}

	// Clearing is a fresh create without any selected source, never a
	// silent mutation of the running instance.
	fx.fake.Publish(fx.port)
	downOut.Reset()
	downErr.Reset()
	if code := runCLI(t, &downOut, &downErr, "instance", "down"); code != 0 {
		t.Fatalf("down before clearing: exit %d, want 0; stderr %q", code, downErr.String())
	}
	out.Reset()
	errb.Reset()
	if code := runCLI(t, &out, &errb, "instance", "up"); code != 0 {
		t.Fatalf("up after clearing: exit %d, want 0; stderr %q", code, errb.String())
	}
	testCLIProxyWantInstalled(t, fx.fake, "none", "", nil)
	testCLIProxyWantStatus(t, out.String(), "none", "", nil)
	if got := len(fx.fake.Pulled()); got != 3 {
		t.Fatalf("pulled %d images, want one per cold create including the clearing create", got)
	}
}

func TestInstanceProxyHelp(t *testing.T) {
	t.Run("help wins over invalid environment input", func(t *testing.T) {
		testCLIProxyIsolate(t)
		t.Setenv("BLIP_SEARCH_PROXIES", filepath.Join(t.TempDir(), "missing.txt"))
		t.Setenv("BLIP_SEARCH_PROXY", "http://invalid.example:1080")
		for _, args := range [][]string{
			{"instance", "up", "--help"},
			{"instance", "down", "--help"},
			{"instance", "--help"},
		} {
			text := runHelp(t, args...)
			if !strings.Contains(text, "--proxies") || !strings.Contains(text, "--proxy") {
				t.Fatalf("%v help does not document both proxy flags despite invalid environment input: %q", args, text)
			}
		}
	})

	t.Run("documents format precedence rotation and refresh", func(t *testing.T) {
		testCLIProxyIsolate(t)
		text := runHelp(t, "instance", "up", "--help")
		flat := strings.ToLower(strings.Join(strings.Fields(text), " "))
		for _, want := range []string{
			"--proxy", "--proxies",
			"BLIP_SEARCH_PROXY", "BLIP_SEARCH_PROXIES",
			"1 mib", "socks5", "refresh", "down", "up",
		} {
			if !strings.Contains(flat, strings.ToLower(want)) {
				t.Fatalf("instance help does not carry %q:\n%s", want, text)
			}
		}
		if !containsAnyFold(flat, []string{"precedence", "wins over", "higher priority", "highest first"}) {
			t.Fatalf("instance help does not document the source precedence:\n%s", text)
		}
		if !containsAnyFold(flat, []string{"one endpoint per line", "endpoint per line", "one endpoint each line", "one per line"}) {
			t.Fatalf("instance help does not document the one-endpoint-per-line file format:\n%s", text)
		}
		if !containsAnyFold(flat, []string{"rotate", "rotates", "rotation", "round-robin", "round robin"}) {
			t.Fatalf("instance help does not document the pool's rotation scope:\n%s", text)
		}
	})
}

func TestInstanceDownProxySurface(t *testing.T) {
	t.Run("ordinary teardown ignores invalid proxy environment", func(t *testing.T) {
		testCLIProxyIsolate(t)
		s, port := testCLIStartHealthz(t)
		fake := testCLIHealthyBackend(t, "seeded-1", port)
		testCLIWithBackend(t, fake)
		t.Setenv("BLIP_SEARCH_PROXIES", filepath.Join(t.TempDir(), "missing.txt"))
		t.Setenv("BLIP_SEARCH_PROXY", "http://NEEDLE:1080")

		var out, errb bytes.Buffer
		if code := runCLI(t, &out, &errb, "instance", "down"); code != 0 {
			t.Fatalf("down with invalid proxy environment: exit %d, want 0; stderr %q", code, errb.String())
		}
		if want := "Managed SearXNG is down; image cache retained\n"; out.String() != want {
			t.Fatalf("down stdout %q, want %q", out.String(), want)
		}
		if errb.Len() != 0 {
			t.Fatalf("down wrote to stderr: %q", errb.String())
		}
		if _, err := os.Stat(testCLIStatePath(t)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("ordinary down kept instance.json: %v", err)
		}
		if requests := s.Requests(); len(requests) != 0 {
			t.Fatalf("ordinary down sent %d HTTP requests: %+v", len(requests), requests)
		}
	})

	t.Run("both proxy flags are rejected without teardown", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []string
		}{
			{name: "proxy URL", args: []string{"instance", "down", "--proxy", testCLIProxyURL}},
			{name: "proxies file", args: []string{"instance", "down", "--proxies", "/tmp/pool.txt"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				testCLIProxyIsolate(t)
				s, port := testCLIStartHealthz(t)
				fake := testCLIHealthyBackend(t, "seeded-1", port)
				testCLIWithBackend(t, fake)
				stateBefore, err := os.ReadFile(testCLIStatePath(t))
				if err != nil {
					t.Fatalf("read state: %v", err)
				}
				settingsBefore, err := os.ReadFile(testCLISettingsPath(t))
				if err != nil {
					t.Fatalf("read settings: %v", err)
				}

				var out, errb bytes.Buffer
				code := runCLI(t, &out, &errb, tc.args...)
				testCLIWantError(t, code, out.String(), errb.String(), 2, "invalid_flag")
				testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
				testCLIWantNoMutations(t, fake)
				if requests := s.Requests(); len(requests) != 0 {
					t.Fatalf("%v sent %d HTTP requests: %+v", tc.args, len(requests), requests)
				}
			})
		}
	})
}

func TestInstanceProxyStatusEscapesSourcePath(t *testing.T) {
	fx := testCLIProxyStart(t)
	pool := testCLIProxyWritePool(t, filepath.Join(t.TempDir(), "pool\nline.txt"), testCLIProxyURL)
	wantSource := testCLIProxyAbsClean(t, pool)
	if !strings.Contains(wantSource, "\n") {
		t.Fatalf("fixture path %q carries no newline", wantSource)
	}

	var out, errb bytes.Buffer
	if code := runCLI(t, &out, &errb, "instance", "up", "--proxies", pool); code != 0 {
		t.Fatalf("instance up with a newline in the pool path: exit %d, want 0; stderr %q", code, errb.String())
	}
	testCLIProxyWantInstalled(t, fx.fake, "file", wantSource, []string{testCLIProxyURL})
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("status with a newline in the path printed %d lines, want the two lifecycle lines: %q", len(lines), out.String())
	}
	if !strings.Contains(lines[1], "proxy_file=") {
		t.Fatalf("escaped status does not identify proxy_file: %q", lines[1])
	}
	if strings.Contains(lines[0]+lines[1], wantSource) {
		t.Fatalf("status printed the raw newline path instead of escaping it: %q", out.String())
	}
}
