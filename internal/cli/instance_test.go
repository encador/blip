package cli_test

// `blip instance up|down`'s CLI surface (DESIGN §3–§5, §9), frozen by job
// 0151 from architect job 0123 task 4. The instance branch still exits
// through the M1 stub: these cases are red until the writer lands
// `internal/cli/instance.go`, the `InstanceBackend` injection seam and the
// real branch in `cli.Run`.
//
// Every flow case injects `cli.InstanceBackend` with a runtime.Fake; the one
// `no_runtime` case deliberately leaves it nil and strips PATH, so nerdctl
// detection finds nothing on every machine. No case may reach the machine's
// own runtimes.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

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

	cliDatedImage = "docker.io/searxng/searxng:2026.11.23-a7163d091"
)

// testCLIUID is the owner label value and the container-name suffix.
func testCLIUID() string { return strconv.Itoa(os.Getuid()) }

// testCLIContainerName is DESIGN §3.1's container name for this user.
func testCLIContainerName() string { return "blip-searxng-" + testCLIUID() }

// testCLIURL is the URL line `up` prints for a published loopback port.
func testCLIURL(port int) string { return fmt.Sprintf("http://127.0.0.1:%d", port) }

// testCLIStatePath is the isolated instance record path.
func testCLIStatePath(t *testing.T) string {
	t.Helper()
	home := os.Getenv("XDG_STATE_HOME")
	if home == "" {
		t.Fatal("XDG_STATE_HOME is not isolated")
	}
	return filepath.Join(home, "blip", "instance.json")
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
		Image:    cliDatedImage,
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
		cliLabelImage:    cliDatedImage,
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
		Version:     cliDatedImage,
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
	// The seeded image is dated, so a default-image up recreates the
	// container; the replacement create takes a daemon-picked port. Publish
	// the port the caller's healthz server listens on, so the migrated
	// container's readiness probe reaches it.
	fake.Publish(port)
	testCLIWriteState(t, id, port)
	return fake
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
		if !strings.Contains(text, "Stop and remove the local instance") {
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
		testCLIIsolate(t)
		_, port := testCLIStartHealthz(t)
		fake := testCLIHealthyBackend(t, "seeded-1", port)
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url", "http://ok.example", "instance", "up", "--image", cliDatedImage)
		if code != 0 {
			t.Fatalf("exit %d, want 0; stderr %q", code, errb.String())
		}
		if out.String() != testCLIURL(port)+"\n" {
			t.Fatalf("stdout %q, want the URL line %q", out.String(), testCLIURL(port)+"\n")
		}
	})

	t.Run("up ignores a good post-word url", func(t *testing.T) {
		testCLIIsolate(t)
		_, port := testCLIStartHealthz(t)
		fake := testCLIHealthyBackend(t, "seeded-1", port)
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up", "--url", "http://ok.example", "--image", cliDatedImage)
		if code != 0 {
			t.Fatalf("exit %d, want 0; stderr %q", code, errb.String())
		}
		if out.String() != testCLIURL(port)+"\n" {
			t.Fatalf("stdout %q, want the URL line %q", out.String(), testCLIURL(port)+"\n")
		}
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
			if out.Len() != 0 {
				t.Fatalf("%v printed to stdout: %q", args, out.String())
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
		code := runCLI(t, &out, &errb, "instance", "up", "--image", cliDatedImage)
		testCLIWantError(t, code, out.String(), errb.String(), 4, "pull_failed")
	})

	t.Run("start_failed", func(t *testing.T) {
		testCLIIsolate(t)
		fake := &runtime.Fake{}
		fake.Fail("create", errors.New("engine said no"))
		testCLIWithBackend(t, fake)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up", "--image", cliDatedImage)
		testCLIWantError(t, code, out.String(), errb.String(), 4, "start_failed")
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
		testCLIWantError(t, code, out.String(), errb.String(), 5, "settings_write")
	})
}

// TestInstanceUpCLISuccess: up through the CLI with the fake runtime and a
// testutil healthz — the URL line alone on stdout, pull progress and mutation
// lines plain text on stderr.
func TestInstanceUpCLISuccess(t *testing.T) {
	testCLIIsolate(t)
	_, port := testCLIStartHealthz(t)
	fake := &runtime.Fake{}
	fake.Publish(port)
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up", "--image", cliDatedImage)
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, errb.String())
	}
	if out.String() != testCLIURL(port)+"\n" {
		t.Fatalf("stdout %q, want only the URL line %q", out.String(), testCLIURL(port)+"\n")
	}

	stderr := errb.String()
	if !strings.Contains(stderr, "Pulling "+cliDatedImage+"\n") {
		t.Fatalf("stderr %q lacks the fake pull progress line", stderr)
	}
	if !strings.Contains(stderr, "blip: creating container "+testCLIContainerName()+"\n") {
		t.Fatalf("stderr %q lacks the plain-text create line", stderr)
	}
	if !strings.Contains(stderr, "blip: starting container ") {
		t.Fatalf("stderr %q lacks the plain-text start line", stderr)
	}
	for _, line := range strings.Split(strings.TrimSuffix(stderr, "\n"), "\n") {
		if strings.HasPrefix(line, "{") {
			t.Fatalf("a successful up wrote a JSON line to stderr: %q", stderr)
		}
	}
}

// TestInstanceDownCLISuccess: down through the CLI exits 0 with empty stdout.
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
	if out.Len() != 0 {
		t.Fatalf("down printed to stdout: %q", out.String())
	}
	if _, err := os.Stat(testCLIStatePath(t)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s still exists (stat err %v)", testCLIStatePath(t), err)
	}
	ids, err := fake.ListByLabel(context.Background(), cliLabelOwner, testCLIUID())
	if err != nil {
		t.Fatalf("list labelled containers: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("labelled containers %v survived down", ids)
	}
}

// ---------------------------------------------------------------------------
// Task 8 of architect job 0221 (DESIGN §9, revised 2026-11-28): the stale
// record a failed up must delete, and the --url help text on both commands.
// ---------------------------------------------------------------------------

// Case 2, the CLI composition: a failed up whose recorded container is gone
// deletes instance.json, and search in the same isolated environment — no
// BLIP_SEARXNG_URL — then answers the honest exit-4 no_url hint instead of
// dialling the dead URL the stale record named.
func TestInstanceFailedUpLeavesSearchUnconfigured(t *testing.T) {
	testCLIIsolate(t)
	// The stale record: the backend does not know the id it names, so the
	// failed up must not leave it behind.
	if err := state.Save(testCLIStatePath(t), state.Instance{
		URL:         "http://127.0.0.1:1",
		ContainerID: "gone-1",
		Backend:     "fake",
		Version:     cliDatedImage,
		StartedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write the stale state record: %v", err)
	}
	fake := &runtime.Fake{}
	fake.Fail("pull", errors.New("registry unreachable"))
	testCLIWithBackend(t, fake)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "instance", "up")
	testCLIWantError(t, code, out.String(), errb.String(), 4, "pull_failed")

	if _, err := os.Stat(testCLIStatePath(t)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file %s survived a failed up whose recorded container is gone (stat err %v); search would resolve its dead URL", testCLIStatePath(t), err)
	}

	// No BLIP_SEARXNG_URL (isolate scrubbed it) and no record: nothing is
	// configured, so search must say so rather than dial a dead URL.
	var searchOut, searchErr bytes.Buffer
	searchCode := runCLI(t, &searchOut, &searchErr, "search", "test", "query")
	message := testCLIWantError(t, searchCode, searchOut.String(), searchErr.String(), 4, "no_url")
	for _, want := range []string{"no SearXNG instance configured", "BLIP_SEARXNG_URL", "blip instance up"} {
		if !strings.Contains(message, want) {
			t.Fatalf("no_url message %q does not carry the hint's %q", message, want)
		}
	}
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

// The instance section's facts, frozen by job 0295 (task 2 of
// work/0287-agent-help.architect/job.md): `up` prints only the URL line to
// stdout (the `SEARXNG_URL=$(blip instance up)` substitution), progress and
// warnings on stderr; `down` is best-effort and prints nothing on stdout;
// `--image`; and the exit codes. One row per fact; see helpFactCase.
// Measured at this base: the --image row is already carried by the merged
// section task 1 moved in (green, regression pin); the up/stdout, down and
// exit-code rows redden — the section never names the streams, the
// substitution form, best-effort down, or its exit codes.
func TestInstanceHelpContent(t *testing.T) {
	isolate(t)
	args := []string{"instance", "--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			name: "up prints only the URL line",
			args: args,
			want: []string{"stdout", "stderr", "warnings"},
			wantAny: [][]string{
				{"SEARXNG_URL=$(blip instance up)", "SEARXNG_URL=$(blip instance", "$(blip instance up)"},
				{"progress", "status lines"},
			},
		},
		{
			// Tightened by job 0298 from review 0297: "best-effort" alone used
			// to satisfy this row, and "stdout" could come from up's URL-line
			// sentence. The regexp keeps down, best-effort and the
			// nothing-on-stdout fact in one sentence: it cannot cross a period,
			// and down's usage line reaches up's stdout only across the period
			// after "print its URL.". Deleting "and nothing is printed on
			// stdout" reddens the row.
			name: "down is best-effort",
			args: args,
			want: []string{"down", "stdout"},
			regexps: []string{
				`(?i)down[^.]{0,240}best-effort[^.]{0,240}((nothing|no output)[^.]{0,120}stdout|stdout[^.]{0,120}(nothing|no output))`,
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
