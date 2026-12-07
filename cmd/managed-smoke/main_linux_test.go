//go:build linux

package main

// Executable-boundary tests for the managed-smoke helper.
//
// Every case builds this package into a disposable binary and observes only
// what a caller can see: the command line, the environment, the emitted run
// identifiers, the exit status, stderr, and the nerdctl/nsenter/ip/rm calls the
// helper makes. The host runtime is replaced by a controlled fixture: fake
// tools on PATH, a Unix socket in a current-user XDG_RUNTIME_DIR, and a rootless
// child pid file. Nothing here reaches a daemon, Docker Hub, or a real namespace
// or bridge.
//
// The fixture keeps three regions apart:
//   - bin/:       fake tools on PATH (nerdctl, nsenter, ip, rm);
//   - log/state/: fixture control and observation, never touched by the helper;
//   - tmp/:       TMPDIR for the helper's own scratch, which the helper must
//     remove (or retain and report) as the contract says.
//
// Signal-injection cases synchronize on fixture markers (a blocked container
// listing, a scenario child pid file), never on a sleep that guesses timing.

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	smokeRef       = "docker.io/searxng/searxng:latest"
	smokeOtherRef  = "docker.io/searxng/searxng:next"
	smokeSecret    = "hunter2-managed-smoke-secret"
	smokeDefaultTO = 240
)

// smokeFixture is one controlled runtime plus its observation surface.
type smokeFixture struct {
	t          *testing.T
	root       string
	binDir     string
	logPath    string
	stateDir   string
	outDir     string
	runtimeDir string
	tmpDir     string
	homeDir    string
	helper     string
	pid        string
}

func smokeNewFixture(t *testing.T, faults string) *smokeFixture {
	t.Helper()
	// A short root keeps the fixture's Unix socket path inside the platform
	// limit, unlike the long paths t.TempDir derives from the test name.
	root, err := os.MkdirTemp("", "msfx-")
	if err != nil {
		t.Fatalf("fixture: temp root: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	fx := &smokeFixture{
		t:          t,
		root:       root,
		binDir:     filepath.Join(root, "bin"),
		logPath:    filepath.Join(root, "log", "calls.log"),
		stateDir:   filepath.Join(root, "state"),
		outDir:     filepath.Join(root, "out"),
		runtimeDir: filepath.Join(root, "runtime"),
		tmpDir:     filepath.Join(root, "tmp"),
		homeDir:    filepath.Join(root, "home"),
	}
	for _, dir := range []string{
		fx.binDir, filepath.Dir(fx.logPath), fx.stateDir, fx.outDir, fx.tmpDir, fx.homeDir,
		filepath.Join(fx.runtimeDir, "containerd"),
		filepath.Join(fx.runtimeDir, "containerd-rootless"),
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("fixture: create %s: %v", dir, err)
		}
	}
	// The rootless daemon is identified by a child pid file; the pid names a
	// live process owned by this user so the fixture stays plausible.
	fx.pid = strconv.Itoa(os.Getpid())
	if err := os.WriteFile(fx.path(fx.runtimeDir, "containerd-rootless", "child_pid"), []byte(fx.pid+"\n"), 0o600); err != nil {
		t.Fatalf("fixture: write child pid: %v", err)
	}
	// The preflight only stats this socket; nothing connects to it.
	ln, err := net.Listen("unix", fx.path(fx.runtimeDir, "containerd", "containerd.sock"))
	if err != nil {
		t.Fatalf("fixture: runtime socket: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	if faults != "" {
		if err := os.WriteFile(fx.path(fx.stateDir, "faults"), []byte(faults+"\n"), 0o600); err != nil {
			t.Fatalf("fixture: write faults: %v", err)
		}
	}
	fx.writeTools()
	fx.helper = fx.buildHelper()
	return fx
}

func (fx *smokeFixture) path(elem ...string) string {
	return filepath.Join(elem...)
}

func (fx *smokeFixture) out(name string) string {
	return fx.path(fx.outDir, name)
}

func (fx *smokeFixture) buildHelper() string {
	fx.t.Helper()
	out := fx.path(fx.root, "managed-smoke")
	cmd := exec.Command("go", "build", "-o", out, ".")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		fx.t.Fatalf("helper is not buildable from this package: go build . failed: %v\n%s", err, stderr.String())
	}
	if _, err := os.Stat(out); err != nil {
		fx.t.Fatalf("helper build produced no binary: %v", err)
	}
	return out
}

func (fx *smokeFixture) writeTools() {
	fx.t.Helper()
	tools := map[string]string{
		"nerdctl": smokeNerdctlBody,
		"nsenter": smokeNsenterBody,
		"ip":      smokeIPBody,
		"rm":      smokeRMBody,
	}
	for name, body := range tools {
		script := strings.ReplaceAll(smokeToolPreamble, "__TAG__", name) + body
		if err := os.WriteFile(fx.path(fx.binDir, name), []byte(script), 0o755); err != nil {
			fx.t.Fatalf("fixture: write %s: %v", name, err)
		}
	}
}

func (fx *smokeFixture) writeScenario(name, body string) string {
	fx.t.Helper()
	path := fx.out(name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		fx.t.Fatalf("fixture: write scenario %s: %v", name, err)
	}
	return path
}

// smokeQuote renders a fixture path as one shell word.
func smokeQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// env is the helper environment: a private PATH, HOME, XDG_RUNTIME_DIR and
// TMPDIR, with host runtime variables kept out.
func (fx *smokeFixture) env() []string {
	env := []string{
		"PATH=" + fx.binDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + fx.homeDir,
		"XDG_RUNTIME_DIR=" + fx.runtimeDir,
		"TMPDIR=" + fx.tmpDir,
		"SMOKE_FX_ROOT=" + fx.root,
	}
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch {
		case strings.HasPrefix(name, "BLIP_"),
			strings.HasPrefix(name, "NERDCTL_"),
			strings.HasPrefix(name, "CONTAINERD_"),
			strings.HasPrefix(name, "XDG_"),
			strings.HasPrefix(name, "SMOKE_FX_"),
			name == "HOME", name == "TMPDIR", name == "PATH",
			name == "DOCKER_HOST", name == "NETCONFPATH",
			name == "BLIP_SEARXNG_URL", name == "SEARXNG_URL":
			continue
		}
		env = append(env, kv)
	}
	return env
}

// smokeRun is one helper process that may be signalled while it runs. Output
// goes to files, not pipes: a leaked scenario child inheriting the pipe must
// not make Wait block until the child exits.
type smokeRun struct {
	cmd      *exec.Cmd
	outPath  string
	errPath  string
	done     chan error
	finished bool
}

type smokeResult struct {
	code      int
	stdout    string
	stderr    string
	scratch   string
	namespace string
	bridge    string
	subnet    string
}

func (fx *smokeFixture) start(t *testing.T, timeout int, scenario string) *smokeRun {
	t.Helper()
	cmd := exec.Command(fx.helper, "--timeout", strconv.Itoa(timeout), "--", scenario)
	cmd.Env = fx.env()
	// The helper gets its own process group so a fixture mistake can never
	// signal the test process.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	run := &smokeRun{
		cmd:     cmd,
		outPath: fx.path(fx.root, "helper-stdout"),
		errPath: fx.path(fx.root, "helper-stderr"),
		done:    make(chan error, 1),
	}
	stdout, err := os.Create(run.outPath)
	if err != nil {
		t.Fatalf("fixture: helper stdout: %v", err)
	}
	defer stdout.Close()
	stderr, err := os.Create(run.errPath)
	if err != nil {
		t.Fatalf("fixture: helper stderr: %v", err)
	}
	defer stderr.Close()
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	go func() { run.done <- cmd.Wait() }()
	t.Cleanup(func() {
		if run.finished {
			return
		}
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-run.done
		run.finished = true
	})
	return run
}

func (fx *smokeFixture) run(t *testing.T, timeout int, scenario string) smokeResult {
	t.Helper()
	return fx.start(t, timeout, scenario).wait(t, 90*time.Second)
}

func (r *smokeRun) wait(t *testing.T, limit time.Duration) smokeResult {
	t.Helper()
	select {
	case <-r.done:
	case <-time.After(limit):
		_ = syscall.Kill(-r.cmd.Process.Pid, syscall.SIGKILL)
		<-r.done
		r.finished = true
		t.Fatalf("helper did not exit within %s", limit)
	}
	r.finished = true
	res := smokeResult{
		code:   r.cmd.ProcessState.ExitCode(),
		stdout: smokeReadFile(t, r.outPath),
		stderr: smokeReadFile(t, r.errPath),
	}
	res.scratch, res.namespace, res.bridge, res.subnet = smokeIdentifiers(res.stderr)
	return res
}

func (r *smokeRun) signal(t *testing.T, sig os.Signal) {
	t.Helper()
	if err := r.cmd.Process.Signal(sig); err != nil {
		t.Fatalf("signal helper with %v: %v", sig, err)
	}
}

var (
	smokeScratchRe   = regexp.MustCompile(`scratch=(\S+)`)
	smokeNamespaceRe = regexp.MustCompile(`namespace=(\S+)`)
	smokeBridgeRe    = regexp.MustCompile(`bridge=(\S+)`)
	smokeSubnetRe    = regexp.MustCompile(`subnet=(\S+)`)
)

func smokeIdentifiers(stderr string) (scratch, namespace, bridge, subnet string) {
	return smokeGroup(smokeScratchRe, stderr), smokeGroup(smokeNamespaceRe, stderr),
		smokeGroup(smokeBridgeRe, stderr), smokeGroup(smokeSubnetRe, stderr)
}

func smokeGroup(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return m[1]
}

// calls is every fake-tool invocation, in order.
func (fx *smokeFixture) calls() []string {
	data, err := os.ReadFile(fx.logPath)
	if err != nil {
		return nil
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func (fx *smokeFixture) stateFile(name string) string {
	data, err := os.ReadFile(fx.path(fx.stateDir, name))
	if err != nil {
		return ""
	}
	return string(data)
}

func (fx *smokeFixture) stateLines(name string) []string {
	var lines []string
	for _, line := range strings.Split(fx.stateFile(name), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

func smokeMatch(lines []string, pattern string) []int {
	re := regexp.MustCompile(pattern)
	var hits []int
	for i, line := range lines {
		if re.MatchString(line) {
			hits = append(hits, i)
		}
	}
	return hits
}

func smokeRequireCall(t *testing.T, res smokeResult, lines []string, pattern, why string) int {
	t.Helper()
	hits := smokeMatch(lines, pattern)
	if len(hits) == 0 {
		t.Fatalf("%s: the helper never ran /%s/; calls:\n%s\nhelper stderr:\n%s",
			why, pattern, strings.Join(lines, "\n"), res.stderr)
	}
	return hits[0]
}

func smokeRequireNoCall(t *testing.T, res smokeResult, lines []string, pattern, why string) {
	t.Helper()
	if hits := smokeMatch(lines, pattern); len(hits) > 0 {
		t.Fatalf("%s: the helper ran /%s/ at line %d:\n%s\nhelper stderr:\n%s",
			why, pattern, hits[0], lines[hits[0]], res.stderr)
	}
}

func smokeRequireOrder(t *testing.T, res smokeResult, lines []string, patterns ...string) {
	t.Helper()
	next := 0
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		found := -1
		for i := next; i < len(lines); i++ {
			if re.MatchString(lines[i]) {
				found = i
				break
			}
		}
		if found < 0 {
			t.Fatalf("helper calls are out of order: no /%s/ after line %d; calls:\n%s\nhelper stderr:\n%s",
				pattern, next, strings.Join(lines, "\n"), res.stderr)
		}
		next = found + 1
	}
}

func (fx *smokeFixture) requireNoViolation(t *testing.T, res smokeResult, lines []string) {
	t.Helper()
	for _, line := range lines {
		if strings.HasPrefix(line, "violation ") {
			t.Fatalf("fixture observed a contract violation: %s\nhelper stderr:\n%s", line, res.stderr)
		}
	}
}

func (fx *smokeFixture) requireIdentifiers(t *testing.T, res smokeResult) {
	t.Helper()
	if res.scratch == "" || res.namespace == "" || res.bridge == "" || res.subnet == "" {
		t.Fatalf("helper did not emit all run identifiers (scratch= namespace= bridge= subnet=); stderr:\n%s", res.stderr)
	}
	if !filepath.IsAbs(res.scratch) {
		t.Fatalf("emitted scratch %q is not absolute", res.scratch)
	}
}

// requirePreflight pins the rootless preflight commands and their order.
func (fx *smokeFixture) requirePreflight(t *testing.T, res smokeResult) {
	t.Helper()
	lines := fx.calls()
	pid := regexp.QuoteMeta(fx.pid)
	ns := `^nsenter --target ` + pid + ` --user --net `
	smokeRequireOrder(t, res, lines,
		ns+`readlink /proc/self/ns/net$`,
		ns+`ip -j -4 route show table all$`,
	)
	// The namespace route listing and the host route listing are the same ip
	// command; the fixture sees one wrapped line and at least one bare one.
	if hits := smokeMatch(lines, `^ip -j -4 route show table all$`); len(hits) < 2 {
		t.Fatalf("preflight did not list both the namespace and the host routes; calls:\n%s", strings.Join(lines, "\n"))
	}
	smokeRequireCall(t, res, lines, ns+`ip -j link show$`, "preflight must check the proposed bridge name")
	smokeRequireCall(t, res, lines, `namespace (ls|list)`, "preflight/initial namespace listing")
}

func (fx *smokeFixture) requireOwnedGone(t *testing.T, res smokeResult) {
	t.Helper()
	if got := fx.stateLines("namespaces"); len(got) != 0 {
		t.Errorf("helper left namespaces %v behind; calls:\n%s", got, strings.Join(fx.calls(), "\n"))
	}
	if got := strings.TrimSpace(fx.stateFile("bridge-present")); got == "live" {
		t.Errorf("helper left the fixture bridge attached; calls:\n%s", strings.Join(fx.calls(), "\n"))
	}
	if got := fx.stateLines("containers"); len(got) != 0 {
		t.Errorf("helper left containers %v behind; calls:\n%s", got, strings.Join(fx.calls(), "\n"))
	}
	fx.requireScratch(t, res, false)
}

func (fx *smokeFixture) requireScratch(t *testing.T, res smokeResult, wantExists bool) {
	t.Helper()
	_, err := os.Stat(res.scratch)
	switch {
	case wantExists && err != nil:
		t.Errorf("scratch %s is gone but the contract retains it here: %v", res.scratch, err)
	case !wantExists && err == nil:
		t.Errorf("scratch %s still exists", res.scratch)
	case !wantExists && !os.IsNotExist(err):
		t.Errorf("stat scratch %s: %v", res.scratch, err)
	}
	if !wantExists {
		return
	}
	// A retained scratch is the helper's evidence, not a leak to keep around.
	if err == nil {
		path := filepath.Clean(res.scratch)
		if filepath.Dir(path) != "/tmp" || !strings.HasPrefix(filepath.Base(path), "blip-smoke-") {
			t.Errorf("refusing to remove unexpected scratch path %q", path)
			return
		}
		// Verify the retained scratch used this fixture, not a previous run.
		config := smokeReadFile(t, filepath.Join(path, "runtime.json"))
		if !strings.Contains(config, fx.runtimeDir+`"`) {
			t.Errorf("refusing to remove scratch %q without this fixture's runtime", path)
			return
		}
		t.Cleanup(func() {
			if err := os.RemoveAll(path); err != nil {
				t.Errorf("remove fixture scratch: %v", err)
			}
		})
	}
}

func (fx *smokeFixture) requireScenarioRan(t *testing.T, res smokeResult, want bool) {
	t.Helper()
	_, err := os.Stat(fx.out("ran"))
	switch {
	case want && err != nil:
		t.Fatalf("trusted scenario did not run: %v\nhelper stderr:\n%s", err, res.stderr)
	case !want && err == nil:
		t.Fatalf("trusted scenario ran although setup failed; helper stderr:\n%s", res.stderr)
	}
}

func (fx *smokeFixture) requireIncompleteReport(t *testing.T, res smokeResult, step string) {
	t.Helper()
	lower := strings.ToLower(res.stderr)
	if !strings.Contains(res.stderr, res.scratch) {
		t.Errorf("stderr does not report the retained scratch path %s:\n%s", res.scratch, res.stderr)
	}
	if !strings.Contains(lower, step) {
		t.Errorf("stderr does not name the failed cleanup step %q:\n%s", step, res.stderr)
	}
	marked := false
	for _, marker := range []string{"incomplete", "cleanup failed", "cleanup error", "did not complete"} {
		if strings.Contains(lower, marker) {
			marked = true
			break
		}
	}
	if !marked {
		t.Errorf("stderr does not report an incomplete cleanup:\n%s", res.stderr)
	}
}

func (fx *smokeFixture) waitForFile(t *testing.T, path string, limit time.Duration) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("fixture marker %s did not appear within %s; calls:\n%s", path, limit, strings.Join(fx.calls(), "\n"))
}

func (fx *smokeFixture) releaseListing() {
	_ = os.WriteFile(fx.path(fx.stateDir, "ps-released"), nil, 0o600)
}

// smokeProcessRunning reports whether pid is a live (non-zombie) process.
func smokeProcessRunning(pid int) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	text := string(data)
	end := strings.LastIndex(text, ")")
	if end < 0 || end+2 >= len(text) {
		return false
	}
	return text[end+2] != 'Z'
}

func (fx *smokeFixture) waitForChildGone(t *testing.T, res smokeResult, pid int, limit time.Duration) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if !smokeProcessRunning(pid) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("scenario child %d is still running; calls:\n%s\nhelper stderr:\n%s",
		pid, strings.Join(fx.calls(), "\n"), res.stderr)
}

func TestManagedSmokeTimeoutArguments(t *testing.T) {
	fx := smokeNewFixture(t, "")
	scenario := fx.markerScenario()
	for _, tc := range []struct {
		name string
		args []string
		code int
	}{
		{"below minimum", []string{"--timeout=0", "--", scenario}, 2},
		{"above maximum", []string{"--timeout", "901", "--", scenario}, 2},
		{"not seconds", []string{"--timeout", "abc", "--", scenario}, 2},
		{"missing separator", []string{scenario}, 2},
		{"default accepted", []string{"--", scenario}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, fx.helper, tc.args...)
			cmd.Env = fx.env()
			output, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code {
				t.Fatalf("want exit %d, got %v: %s", tc.code, err, output)
			}
			fx.requireScenarioRan(t, smokeResult{stderr: string(output)}, tc.code == 0)
		})
	}
}

func TestManagedSmokeSetupFailures(t *testing.T) {
	t.Run("initial namespace listing fails", func(t *testing.T) {
		fx := smokeNewFixture(t, "list-fail")
		res := fx.run(t, smokeDefaultTO, fx.markerScenario())
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		fx.requirePreflight(t, res)
		if res.code != 1 {
			t.Fatalf("exit status = %d, want 1 after a failed initial namespace listing; helper stderr:\n%s", res.code, res.stderr)
		}
		lines := fx.calls()
		smokeRequireNoCall(t, res, lines, `namespace create`, "a failed initial listing must not create a namespace")
		smokeRequireNoCall(t, res, lines, `namespace remove`, "a failed initial listing must not remove a namespace it did not create")
		smokeRequireNoCall(t, res, lines, `(^| )ip link delete`, "a failed initial listing must not delete a bridge")
		fx.requireScenarioRan(t, res, false)
		fx.requireScratch(t, res, false)
	})

	t.Run("initial listing reports the proposed namespace", func(t *testing.T) {
		fx := smokeNewFixture(t, "list-present")
		res := fx.run(t, smokeDefaultTO, fx.markerScenario())
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		fx.requirePreflight(t, res)
		if res.code != 1 {
			t.Fatalf("exit status = %d, want 1 when the proposed namespace is already present; helper stderr:\n%s", res.code, res.stderr)
		}
		lines := fx.calls()
		smokeRequireNoCall(t, res, lines, `namespace create`, "an already-present namespace must not be created")
		smokeRequireNoCall(t, res, lines, `namespace remove`, "a namespace reported as already present must not be removed")
		smokeRequireNoCall(t, res, lines, `(^| )ip link delete`, "a bridge this run did not create must not be deleted")
		fx.requireScenarioRan(t, res, false)
		fx.requireScratch(t, res, false)
	})

	t.Run("namespace creation fails after recording", func(t *testing.T) {
		fx := smokeNewFixture(t, "create-fail")
		res := fx.run(t, smokeDefaultTO, fx.markerScenario())
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		fx.requirePreflight(t, res)
		if res.code != 1 {
			t.Fatalf("exit status = %d, want 1 after a failed namespace creation; helper stderr:\n%s", res.code, res.stderr)
		}
		lines := fx.calls()
		// The fixture recorded the namespace before reporting failure, so the
		// helper must treat it as a partial creation and remove it.
		recorded := fx.stateLines("created-namespaces")
		if len(recorded) != 1 || recorded[0] != res.namespace {
			t.Fatalf("fixture did not record the partially created namespace %q: %v", res.namespace, recorded)
		}
		smokeRequireOrder(t, res, lines,
			`namespace create `+regexp.QuoteMeta(res.namespace),
			`namespace remove `+regexp.QuoteMeta(res.namespace),
		)
		smokeRequireNoCall(t, res, lines, `(^| )ip link delete`, "a bridge this run did not create must not be deleted")
		fx.requireScenarioRan(t, res, false)
		fx.requireOwnedGone(t, res)
	})
}

func (fx *smokeFixture) markerScenario() string {
	return fx.writeScenario("scenario.sh", "#!/bin/sh\n: > "+smokeQuote(fx.out("ran"))+"\nexit 0\n")
}

func (fx *smokeFixture) createScenario(name string, code int) string {
	return fx.writeScenario(name, fmt.Sprintf("#!/bin/sh\nset -e\nnerdctl create --name c --pull=missing %s\n: > %s\nexit %d\n",
		smokeQuote(smokeRef), smokeQuote(fx.out("ran")), code))
}

func (fx *smokeFixture) childScenario(name, container string) string {
	return fx.writeScenario(name, fmt.Sprintf(`#!/bin/sh
set -e
nerdctl create --name %s --pull=missing %s
sleep 60 &
printf '%%s\n' "$!" > %s
: > %s
wait
`, container, smokeQuote(smokeRef), smokeQuote(fx.out("child.pid")), smokeQuote(fx.out("ready"))))
}

func TestManagedSmokeInterrupts(t *testing.T) {
	t.Run("SIGTERM during initial namespace listing", func(t *testing.T) {
		fx := smokeNewFixture(t, "list-block")
		run := fx.start(t, smokeDefaultTO, fx.markerScenario())
		fx.waitForFile(t, fx.path(fx.stateDir, "list-started"), 30*time.Second)
		run.signal(t, syscall.SIGTERM)
		if err := os.WriteFile(fx.path(fx.stateDir, "list-released"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		res := run.wait(t, 60*time.Second)
		fx.requireIdentifiers(t, res)
		fx.requireScenarioRan(t, res, false)
		if res.code != 143 {
			t.Errorf("exit = %d, want 143; stderr:\n%s", res.code, res.stderr)
		}
		lines := fx.calls()
		fx.requireNoViolation(t, res, lines)
		smokeRequireNoCall(t, res, lines, `namespace (create|remove)|ip link delete`, "interrupted preflight must not mutate runtime state")
		fx.requireScratch(t, res, false)
	})

	for _, tc := range []struct {
		name   string
		signal syscall.Signal
		code   int
	}{
		{"SIGTERM during cleanup listing", syscall.SIGTERM, 143},
		{"SIGINT during cleanup listing", syscall.SIGINT, 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := smokeNewFixture(t, "ps-block")
			run := fx.start(t, smokeDefaultTO, fx.createScenario("scenario.sh", 0))
			fx.waitForFile(t, fx.path(fx.stateDir, "ps-started"), 30*time.Second)
			run.signal(t, tc.signal)
			fx.releaseListing()
			res := run.wait(t, 60*time.Second)
			fx.requireNoViolation(t, res, fx.calls())
			fx.requireIdentifiers(t, res)
			fx.requireScenarioRan(t, res, true)
			if res.code != tc.code {
				t.Fatalf("exit status = %d, want %d for %v during a blocked cleanup listing; helper stderr:\n%s",
					res.code, tc.code, tc.signal, res.stderr)
			}
			lines := fx.calls()
			// The signal must not skip the remaining bounded steps: the
			// container listing, namespace, bridge and scratch all run.
			smokeRequireOrder(t, res, lines,
				`nerdctl .* ps `,
				`namespace remove `+regexp.QuoteMeta(res.namespace),
				`ip -j -d link show`,
				`ip link delete dev `+regexp.QuoteMeta(res.bridge),
				`rm -rf -- `+regexp.QuoteMeta(res.scratch),
			)
			fx.requireOwnedGone(t, res)
		})
	}

	t.Run("SIGTERM while the scenario and its child run", func(t *testing.T) {
		fx := smokeNewFixture(t, "ps-check-child")
		run := fx.start(t, smokeDefaultTO, fx.childScenario("scenario.sh", "c5"))
		fx.waitForFile(t, fx.out("ready"), 30*time.Second)
		child, err := fx.readPid(fx.out("child.pid"))
		if err != nil {
			t.Fatalf("fixture: scenario child pid: %v", err)
		}
		if !smokeProcessRunning(child) {
			t.Fatalf("fixture: scenario child %d was not running before the signal", child)
		}
		t.Cleanup(func() {
			if smokeProcessRunning(child) {
				_ = syscall.Kill(child, syscall.SIGKILL)
			}
		})
		run.signal(t, syscall.SIGTERM)
		res := run.wait(t, 60*time.Second)
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		if res.code != 143 {
			t.Fatalf("exit status = %d, want 143 for SIGTERM while the scenario runs; helper stderr:\n%s", res.code, res.stderr)
		}
		fx.waitForChildGone(t, res, child, 10*time.Second)
		if fx.stateFile("ps-saw-child") != "" {
			t.Fatalf("cleanup listed containers while the scenario child was still running; calls:\n%s", strings.Join(fx.calls(), "\n"))
		}
		fx.requireOwnedGone(t, res)
	})
}

func (fx *smokeFixture) readPid(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func TestManagedSmokeCleanupFailures(t *testing.T) {
	t.Run("cleanup operation fails", func(t *testing.T) {
		fx := smokeNewFixture(t, "ns-remove-fail")
		res := fx.run(t, smokeDefaultTO, fx.createScenario("scenario.sh", 0))
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		if res.code == 0 || res.code == 130 || res.code == 143 {
			t.Fatalf("exit status = %d, want a nonzero cleanup-failure status; helper stderr:\n%s", res.code, res.stderr)
		}
		lines := fx.calls()
		smokeRequireOrder(t, res, lines,
			`namespace remove `+regexp.QuoteMeta(res.namespace),
			`ip -j -d link show`,
			`ip link delete dev `+regexp.QuoteMeta(res.bridge),
		)
		fx.requireIncompleteReport(t, res, "namespace")
		fx.requireScratch(t, res, true)
		if got := fx.stateLines("namespaces"); len(got) == 0 {
			t.Fatalf("fixture did not keep the namespace the helper failed to remove")
		}
	})

	t.Run("cleanup operation fails during an interrupt", func(t *testing.T) {
		fx := smokeNewFixture(t, "ps-block ns-remove-fail")
		run := fx.start(t, smokeDefaultTO, fx.createScenario("scenario.sh", 0))
		fx.waitForFile(t, fx.path(fx.stateDir, "ps-started"), 30*time.Second)
		run.signal(t, syscall.SIGTERM)
		fx.releaseListing()
		res := run.wait(t, 60*time.Second)
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		if res.code == 0 || res.code == 130 || res.code == 143 {
			t.Fatalf("exit status = %d, want a nonzero cleanup-failure status, not an interrupt success; helper stderr:\n%s", res.code, res.stderr)
		}
		lines := fx.calls()
		smokeRequireOrder(t, res, lines,
			`nerdctl .* ps `,
			`namespace remove `+regexp.QuoteMeta(res.namespace),
			`ip link delete dev `+regexp.QuoteMeta(res.bridge),
		)
		fx.requireIncompleteReport(t, res, "namespace")
		fx.requireScratch(t, res, true)
	})
}

func TestManagedSmokeScenarioOutcomes(t *testing.T) {
	t.Run("leader exits with child still running", func(t *testing.T) {
		fx := smokeNewFixture(t, "ps-check-child")
		scenario := fx.writeScenario("leader.sh", fmt.Sprintf(`#!/bin/sh
set -eu
sh -c 'trap "" TERM; echo $$ > "$1"; exec sleep 60' sh %s &
while [ ! -s %s ]; do sleep 0.01; done
exit 0
`, smokeQuote(fx.out("child.pid")), smokeQuote(fx.out("child.pid"))))
		res := fx.run(t, smokeDefaultTO, scenario)
		pid, err := fx.readPid(fx.out("child.pid"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if smokeProcessRunning(pid) {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		})
		if res.code != 0 || fx.stateFile("ps-saw-child") != "" {
			t.Fatalf("exit=%d or cleanup raced the surviving child; stderr:\n%s", res.code, res.stderr)
		}
		fx.waitForChildGone(t, res, pid, time.Second)
		fx.requireIdentifiers(t, res)
		fx.requireOwnedGone(t, res)
	})

	t.Run("scenario exits 23", func(t *testing.T) {
		fx := smokeNewFixture(t, "")
		res := fx.run(t, smokeDefaultTO, fx.createScenario("scenario.sh", 23))
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		if res.code != 23 {
			t.Fatalf("exit status = %d, want 23 when the scenario exits 23; helper stderr:\n%s", res.code, res.stderr)
		}
		fx.requireOwnedGone(t, res)
	})

	t.Run("scenario times out with a child still running", func(t *testing.T) {
		fx := smokeNewFixture(t, "ps-check-child")
		run := fx.start(t, 5, fx.childScenario("scenario.sh", "c7"))
		fx.waitForFile(t, fx.out("ready"), 20*time.Second)
		child, err := fx.readPid(fx.out("child.pid"))
		if err != nil {
			t.Fatalf("fixture: scenario child pid: %v", err)
		}
		if !smokeProcessRunning(child) {
			t.Fatalf("fixture: scenario child %d was not running at the scenario timeout", child)
		}
		t.Cleanup(func() {
			if smokeProcessRunning(child) {
				_ = syscall.Kill(child, syscall.SIGKILL)
			}
		})
		res := run.wait(t, 60*time.Second)
		fx.requireNoViolation(t, res, fx.calls())
		fx.requireIdentifiers(t, res)
		if res.code != 124 {
			t.Fatalf("exit status = %d, want 124 when the scenario exceeds its timeout; helper stderr:\n%s", res.code, res.stderr)
		}
		fx.waitForChildGone(t, res, child, 10*time.Second)
		if fx.stateFile("ps-saw-child") != "" {
			t.Fatalf("cleanup listed containers while the timed-out scenario child was still running; calls:\n%s", strings.Join(fx.calls(), "\n"))
		}
		fx.requireOwnedGone(t, res)
	})
}

func TestManagedSmokeShim(t *testing.T) {
	fx := smokeNewFixture(t, "")
	scenario := fx.writeScenario("shim.sh", fmt.Sprintf(`#!/bin/sh
set -u
out=%s
trace=${BLIP_SMOKE_TRACE:-}
if [ -z "$trace" ] || [ ! -f "$trace" ]; then
  shim=$(command -v nerdctl)
  trace=$(dirname -- "$(dirname -- "$shim")")/nerdctl.calls
fi
BLIP_SMOKE_READ_ONLY=1 nerdctl stop c0
printf 'stop=%%s\n' "$?" >> "$out/shim-status"
BLIP_SMOKE_DENY_PULL=1 nerdctl pull %s
printf 'pull=%%s\n' "$?" >> "$out/shim-status"
nerdctl create --name s1 --env SEARXNG_SECRET=%s --pull=missing %s
printf 'create=%%s\n' "$?" >> "$out/shim-status"
nerdctl ps --namespace not-ours
printf 'override=%%s\n' "$?" >> "$out/shim-status"
nerdctl inspect -nnot-ours s1
printf 'short-override=%%s\n' "$?" >> "$out/shim-status"
nerdctl ps -qHnot-ours
printf 'bundled-override=%%s\n' "$?" >> "$out/shim-status"
BLIP_SMOKE_READ_ONLY=1 nerdctl ps -a
printf 'read-ps=%%s\n' "$?" >> "$out/shim-status"
BLIP_SMOKE_READ_ONLY=1 nerdctl inspect s1
printf 'read-inspect=%%s\n' "$?" >> "$out/shim-status"
if [ -f "$trace" ]; then
  cp -- "$trace" "$out/trace"
else
  : > "$out/trace-missing"
fi
exit 0
`, smokeQuote(fx.outDir), smokeQuote(smokeOtherRef), smokeQuote(smokeSecret), smokeQuote(smokeRef)))
	res := fx.run(t, smokeDefaultTO, scenario)
	fx.requireNoViolation(t, res, fx.calls())
	fx.requireIdentifiers(t, res)
	if res.code != 0 {
		t.Fatalf("exit status = %d, want 0 for a completed trusted scenario; helper stderr:\n%s", res.code, res.stderr)
	}
	if _, err := os.Stat(fx.out("trace-missing")); err == nil {
		t.Fatalf("scenario could not locate the shim trace (BLIP_SMOKE_TRACE and <scratch>/nerdctl.calls both absent)")
	}

	status := map[string]string{}
	for _, line := range strings.Split(smokeReadFile(t, fx.out("shim-status")), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			status[key] = value
		}
	}
	for _, denied := range []string{"stop", "pull", "override", "short-override", "bundled-override"} {
		if value, ok := status[denied]; !ok || value == "0" {
			t.Fatalf("shim %q status = %q, want a refusal; helper stderr:\n%s", denied, value, res.stderr)
		}
	}
	for _, allowed := range []string{"create", "read-ps", "read-inspect"} {
		if value := status[allowed]; value != "0" {
			t.Fatalf("shim %s status = %q, want 0; helper stderr:\n%s", allowed, value, res.stderr)
		}
	}

	trace := smokeTraceLines(t, fx)
	want := []string{"stop", "pull\t" + smokeOtherRef, "create\t" + smokeRef, "create-pull-flag", "ps", "inspect"}
	if strings.Join(trace, "\n") != strings.Join(want, "\n") {
		t.Fatalf("trace = %q, want exactly %q", trace, want)
	}
	lines := fx.calls()
	smokeRequireNoCall(t, res, lines, ` stop `, "a denied read-only mutation must not be forwarded")
	smokeRequireNoCall(t, res, lines, regexp.QuoteMeta(smokeOtherRef), "a denied pull must not be forwarded")
	smokeRequireNoCall(t, res, lines, `not-ours`, "explicit namespace overrides must not be forwarded")
	smokeRequireCall(t, res, lines, ` ps -a$`, "read-only ps must forward")
	smokeRequireCall(t, res, lines, ` inspect s1$`, "read-only inspect must forward")
	created := smokeRequireCall(t, res, lines, `--cni-netconfpath \S+ create `, "the shim must forward create")
	line := lines[created]
	for _, want := range []string{
		"--namespace " + res.namespace,
		"SEARXNG_SECRET=" + smokeSecret,
		smokeRef,
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("forwarded create missing %q:\n%s", want, line)
		}
	}
	if !strings.Contains(strings.Join(lines, "\n"), smokeSecret) {
		t.Fatalf("the secret never reached the runtime; calls:\n%s", strings.Join(lines, "\n"))
	}
	fx.requireOwnedGone(t, res)
}

func smokeReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture: read %s: %v", path, err)
	}
	return string(data)
}

func smokeTraceLines(t *testing.T, fx *smokeFixture) []string {
	t.Helper()
	data, err := os.ReadFile(fx.out("trace"))
	if err != nil {
		t.Fatalf("fixture: read copied shim trace: %v", err)
	}
	if strings.Contains(string(data), smokeSecret) {
		t.Fatalf("shim trace contains the fixture secret:\n%s", data)
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		lines = append(lines, strings.TrimRight(line, " \t"))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

const smokeToolPreamble = `#!/bin/sh
# Managed-smoke controlled runtime fixture. Never touches the host runtime.
set -u
tag='__TAG__'
root=${SMOKE_FX_ROOT:-}
self=$0
case "$self" in
/*) ;;
*) self=$(command -v -- "$self" 2>/dev/null || printf '%s' "$self") ;;
esac
if [ -z "$root" ]; then
  self=$(readlink -f -- "$self" 2>/dev/null || printf '%s' "$self")
  root=$(dirname -- "$(dirname -- "$self")")
fi
state=$root/state
log=$root/log/calls.log
faults=$(cat "$state/faults" 2>/dev/null || printf '')
had_fault() {
  case " $faults " in
  *" $1 "*) return 0 ;;
  esac
  return 1
}
record() { printf '%s %s\n' "$tag" "$*" >> "$log"; }
violation() { printf 'violation %s\n' "$*" >> "$log"; printf 'fixture-violation: %s\n' "$*" >&2; exit 65; }
child_alive() {
  pid=$(cat "$root/out/child.pid" 2>/dev/null) || return 1
  [ -n "$pid" ] || return 1
  [ -r "/proc/$pid/stat" ] || return 1
  sr=$(sed 's/.*) //' "/proc/$pid/stat" 2>/dev/null)
  case "$sr" in
  Z*) return 1 ;;
  esac
  return 0
}
`

const smokeNerdctlBody = `record "$@"
addr=
ns=
data_root=
cni=
while [ $# -gt 0 ]; do
  case "$1" in
  --address|--namespace|--data-root|--cni-netconfpath)
    key=$1
    [ $# -ge 2 ] || violation "$key without a value"
    val=$2
    case "$key" in
    --address) addr=$val ;;
    --namespace) ns=$val ;;
    --data-root) data_root=$val ;;
    --cni-netconfpath) cni=$val ;;
    esac
    shift 2 ;;
  --address=*) addr=${1#*=}; shift ;;
  --namespace=*) ns=${1#*=}; shift ;;
  --data-root=*) data_root=${1#*=}; shift ;;
  --cni-netconfpath=*) cni=${1#*=}; shift ;;
  --) shift; break ;;
  -*) violation "unexpected nerdctl global option $1" ;;
  *) break ;;
  esac
done
[ $# -gt 0 ] || violation "nerdctl without an operation"
op=$1
shift
case "$op" in
namespace)
  [ $# -gt 0 ] || violation "namespace without a subcommand"
  sub=$1
  shift
  case "$sub" in
  ls|list)
    if had_fault list-block; then
      : > "$state/list-started"
      while [ ! -f "$state/list-released" ]; do sleep 0.05; done
    fi
    if had_fault list-fail; then
      [ -n "$cni" ] && [ -d "$cni" ] || violation "namespace listing before scratch setup"
      exit 1
    fi
    if had_fault list-present; then
      printf '%s\n' "$ns"
      exit 0
    fi
    cat "$state/namespaces" 2>/dev/null || true
    exit 0 ;;
  create)
    [ $# -eq 1 ] || violation "namespace create expects one name"
    printf '%s\n' "$1" >> "$state/created-namespaces"
    printf '%s\n' "$1" >> "$state/namespaces"
    if had_fault create-fail; then
      exit 1
    fi
    exit 0 ;;
  remove|rm)
    [ $# -eq 1 ] || violation "namespace remove expects one name"
    had_fault ns-remove-fail && exit 1
    if [ -f "$state/namespaces" ]; then
      grep -v -x -F -- "$1" "$state/namespaces" > "$state/namespaces.tmp" || true
      mv -- "$state/namespaces.tmp" "$state/namespaces"
    fi
    exit 0 ;;
  *) violation "unsupported namespace subcommand $sub" ;;
  esac ;;
ps)
  if had_fault ps-check-child; then
    child_alive && : > "$state/ps-saw-child"
  fi
  if had_fault ps-block; then
    : > "$state/ps-started"
    i=0
    while [ ! -f "$state/ps-released" ]; do
      i=$((i + 1))
      [ "$i" -gt 1200 ] && violation "container listing was never released"
      sleep 0.05
    done
  fi
  cat "$state/containers" 2>/dev/null || true
  exit 0 ;;
rm)
  for arg in "$@"; do
    case "$arg" in
    -*) continue ;;
    esac
    if [ -f "$state/containers" ]; then
      grep -v -x -F -- "$arg" "$state/containers" > "$state/containers.tmp" || true
      mv -- "$state/containers.tmp" "$state/containers"
    fi
  done
  exit 0 ;;
create)
  name=
  ref=
  while [ $# -gt 0 ]; do
    case "$1" in
    --name) name=$2; shift 2 ;;
    --name=*) name=${1#*=}; shift ;;
    --env|-e|--volume|-v|-p|--publish) shift 2 ;;
    --*) shift ;;
    *) ref=$1; shift ;;
    esac
  done
  [ -n "$ref" ] || violation "create without an image reference"
  id=${name:-ctr1}
  bridge=
  for conf in "$cni"/*.conflist; do
    [ -f "$conf" ] || continue
    bridge=$(sed -n 's/.*"bridge"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$conf" | head -n 1)
    [ -n "$bridge" ] && break
  done
  [ -n "$bridge" ] || violation "no bridge name in the CNI config under $cni"
  printf '%s\n' "$bridge" > "$state/bridge-name"
  printf 'live\n' > "$state/bridge-present"
  printf '%s\n' "$id" >> "$state/containers"
  exit 0 ;;
pull|stop|start|inspect|tag|images|volume|image)
  exit 0 ;;
*) violation "unsupported nerdctl operation $op" ;;
esac
`

const smokeNsenterBody = `record "$@"
pidfile=$root/runtime/containerd-rootless/child_pid
target=
while [ $# -gt 0 ]; do
  case "$1" in
  --target) shift; [ $# -gt 0 ] || violation "--target without a value"; target=$1; shift ;;
  --target=*) target=${1#*=}; shift ;;
  --user|--net) shift ;;
  --) shift; break ;;
  *) break ;;
  esac
done
[ -n "$target" ] || violation "nsenter without --target"
[ -f "$pidfile" ] || violation "nsenter without a rootless child pid"
[ "$target" = "$(cat "$pidfile")" ] || violation "nsenter target $target is not the fixture child"
[ $# -gt 0 ] || violation "nsenter without a command"
if [ "$1" = readlink ] && [ "$2" = /proc/self/ns/net ]; then
  printf '%s\n' 'net:[4026532999]'
  exit 0
fi
exec "$@"
`

const smokeIPBody = `record "$@"
detail=0
while [ $# -gt 0 ]; do
  case "$1" in
  -d|--detail) detail=1; shift ;;
  -j|--json|-4|--ipv4) shift ;;
  *) break ;;
  esac
done
[ $# -gt 0 ] || violation "ip without a subcommand"
case "$1" in
route)
  printf '%s\n' '[{"dst":"192.168.1.0/24","dev":"eth0","gateway":"192.168.1.1"},{"dst":"10.100.0.0/16","dev":"eth1","gateway":"10.100.0.1"},{"dst":"default","gateway":"192.168.1.1"}]'
  exit 0 ;;
link)
  shift
  [ $# -gt 0 ] || violation "ip link without an action"
  case "$1" in
  show)
    bridge=
    if [ -f "$state/bridge-name" ]; then
      bridge=$(cat "$state/bridge-name")
    fi
    live=0
    if [ -f "$state/bridge-present" ] && [ "$(cat "$state/bridge-present")" = live ]; then
      live=1
    fi
    if [ "$detail" = 1 ]; then
      printf '[{"ifname":"lo","linkinfo":{"info_kind":"loopback"}},{"ifname":"eth0","linkinfo":{"info_kind":"ether"}}'
      if [ "$live" = 1 ] && [ -n "$bridge" ]; then
        printf ',{"ifname":"%s","linkinfo":{"info_kind":"bridge"}}' "$bridge"
      fi
      printf ']\n'
    else
      printf '%s\n' '[{"ifname":"lo"},{"ifname":"eth0"}]'
    fi
    exit 0 ;;
  delete)
    shift
    [ $# -ge 2 ] && [ "$1" = dev ] || violation "ip link delete expects dev NAME"
    name=$2
    if [ ! -f "$state/bridge-present" ] || [ "$(cat "$state/bridge-present")" != live ] || [ "$name" != "$(cat "$state/bridge-name" 2>/dev/null)" ]; then
      violation "ip link delete $name without a live fixture bridge"
    fi
    printf 'deleted\n' > "$state/bridge-present"
    exit 0 ;;
  *) violation "unsupported ip link action $1" ;;
  esac ;;
*) violation "unsupported ip subcommand $1" ;;
esac
`

const smokeRMBody = `record "$@"
target=
for arg in "$@"; do
  case "$arg" in
  -*) continue ;;
  esac
  target=$arg
done
[ -n "$target" ] || violation "rm without a target"
case "$target" in
/|/tmp|/tmp/|/home|/usr|/etc|/var|/dev|/proc|/sys|/boot|/run|/root|/opt|/srv|/mnt|/media)
  violation "refusing to remove $target" ;;
/*/*) ;;
*) violation "refusing to remove $target: not a scratch path" ;;
esac
case "${SMOKE_FX_ROOT:-/no-such-fixture-root}/" in
"$target"/*) violation "refusing to remove fixture ancestor $target" ;;
esac
case "$(pwd)/" in
"$target"/*) violation "refusing to remove working-directory ancestor $target" ;;
esac
[ -d "$target" ] || violation "rm target $target is not a directory"
if [ -x /usr/bin/rm ]; then
  exec /usr/bin/rm "$@"
fi
exec /bin/rm "$@"
`
