//go:build linux

// Command managed-smoke runs a trusted Blip scenario in disposable rootless
// nerdctl state, then removes the state it created.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const opBound = 25 * time.Second

var allowedOps = map[string]bool{
	"ps": true, "inspect": true, "pull": true, "create": true, "start": true,
	"stop": true, "rm": true, "tag": true, "image": true, "images": true,
}

var overrideFlags = map[string]bool{
	"--net": true, "--network": true, "--namespace": true, "--address": true,
	"--host": true, "--data-root": true, "--cni-netconfpath": true, "--cni-path": true,
	"--runtime": true, "--bridge-ip": true,
}

func runtimeOverride(op, arg string) bool {
	name, _, _ := strings.Cut(arg, "=")
	if overrideFlags[name] {
		return true
	}
	if len(name) < 2 || name[0] != '-' || name[1] == '-' {
		return false
	}
	// The global aliases -a/-H (address) and -n (namespace) may also
	// occur after a boolean shorthand in a bundle. Do not mistake an
	// attached option value (e.g. -eNAME=value) for more shorthands.
	boolShort := map[string]string{
		"ps": "ahlqs", "inspect": "hs", "pull": "hq", "create": "iPqt",
		"start": "ahi", "stop": "h", "rm": "fhv", "tag": "h", "images": "ahq", "image": "hs",
	}
	for _, flag := range name[1:] {
		switch flag {
		case 'H':
			return true
		case 'a':
			if op != "ps" && op != "images" && op != "start" {
				return true
			}
		case 'n':
			return op != "ps" // ps -n is a local integer limit.
		}
		if !strings.ContainsRune(boolShort[op], flag) {
			break
		}
	}
	return false
}

var refPattern = regexp.MustCompile(`^[a-zA-Z0-9._/:@-]+$`)

type shimConfig struct {
	Runtime string   `json:"runtime"`
	Nerdctl []string `json:"nerdctl"`
}

type helper struct {
	scratch    string
	namespace  string
	bridge     string
	subnet     netip.Prefix
	nerdctl    string
	global     []string
	runtimeEnv []string
	scenarioEn []string
	pidfile    string
	pid        string
	netID      string
	routeDsts  []string
}

func main() {
	if filepath.Base(os.Args[0]) == "nerdctl" {
		os.Exit(shimMain(os.Args[1:]))
	}
	os.Exit(helperMain(os.Args[1:]))
}

type interruption struct {
	signals chan os.Signal
	first   os.Signal
}

func (s *interruption) pending() bool {
	if s.first == nil {
		select {
		case s.first = <-s.signals:
		default:
		}
	}
	return s.first != nil
}

func (s *interruption) status(other int) int {
	if s.pending() {
		return 128 + int(s.first.(syscall.Signal))
	}
	return other
}

func helperMain(args []string) int {
	timeout := 240
	var command []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--timeout":
			if i+1 >= len(args) {
				return usageError("--timeout needs a value")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return usageError("--timeout needs an integer")
			}
			timeout = n
		case strings.HasPrefix(arg, "--timeout="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--timeout="))
			if err != nil {
				return usageError("--timeout needs an integer")
			}
			timeout = n
		case arg == "--":
			command = args[i+1:]
			i = len(args)
		default:
			return usageError("unexpected argument " + arg)
		}
	}
	if timeout < 1 || timeout > 900 {
		return usageError("require a timeout of 1-900 seconds")
	}
	if len(command) == 0 {
		return usageError("require -- COMMAND [ARG ...]")
	}
	runtimeEnv := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeEnv == "" || !filepath.IsAbs(runtimeEnv) {
		return usageError("XDG_RUNTIME_DIR must point to the host's rootless daemon")
	}

	h := &helper{pidfile: filepath.Join(runtimeEnv, "containerd-rootless", "child_pid")}
	if err := h.preflight(runtimeEnv); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		return 1
	}

	token, err := randomToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		return 1
	}
	h.namespace = "blip-smoke-" + token
	h.bridge = "bs" + token
	subnet, err := pickSubnet(h.routeDsts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		return 1
	}
	h.subnet = subnet
	if err := h.checkBridgeName(); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		return 1
	}

	// A run owns scratch as soon as it exists, so signals are handled before
	// the first resource is created. The handler only records the first
	// delivery; teardown itself is never cancelled by a signal.
	state := &interruption{signals: make(chan os.Signal, 2)}
	signal.Notify(state.signals, syscall.SIGINT, syscall.SIGTERM)
	// Keep notification active through os.Exit, including the final cleanup.
	scratch, err := os.MkdirTemp("/tmp", "blip-smoke-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		return 1
	}
	h.scratch = scratch
	if err := h.setup(runtimeEnv); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		return h.removeOnlyScratch(state, 1)
	}
	fmt.Fprintf(os.Stderr, "managed-smoke: scratch=%s namespace=%s bridge=%s subnet=%s\n",
		h.scratch, h.namespace, h.bridge, h.subnet)

	if state.pending() {
		return h.removeOnlyScratch(state, 1)
	}

	if exists, err := h.namespaceExists(); err != nil || exists {
		if err != nil {
			fmt.Fprintf(os.Stderr, "managed-smoke: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "managed-smoke: smoke namespace already exists: %s\n", h.namespace)
		}
		return h.removeOnlyScratch(state, 1)
	}
	if state.pending() {
		return h.removeOnlyScratch(state, 1)
	}

	created := false
	createErr := h.do("namespace", "create", h.namespace)
	if createErr == nil {
		created = true
	}

	code := 1
	var failed []string
	if created {
		if !state.pending() {
			var groupErr error
			code, groupErr = h.runScenario(command, timeout, state)
			if groupErr != nil {
				failed = append(failed, "scenario process group")
				fmt.Fprintf(os.Stderr, "managed-smoke: cleanup scenario process group: %v\n", groupErr)
			}
		}
	} else {
		fmt.Fprintf(os.Stderr, "managed-smoke: create namespace: %v\n", createErr)
	}

	h.cleanup(created, &failed)
	if len(failed) > 0 {
		fmt.Fprintf(os.Stderr, "managed-smoke: cleanup incomplete; inspect %s\n", h.scratch)
		return 1
	}
	return state.status(code)
}

func (h *helper) removeOnlyScratch(state *interruption, code int) int {
	if err := os.RemoveAll(h.scratch); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: cleanup scratch: %v; retained at %s\n", err, h.scratch)
		return 1
	}
	return state.status(code)
}

func usageError(msg string) int {
	fmt.Fprintf(os.Stderr, "managed-smoke: %s\nusage: managed-smoke --timeout SECONDS -- COMMAND [ARG ...]\n", msg)
	return 2
}

func (h *helper) preflight(runtimeEnv string) error {
	if os.Geteuid() == 0 {
		return errors.New("requires rootless nerdctl/containerd, not a root daemon")
	}
	nerdctl, err := exec.LookPath("nerdctl")
	if err != nil {
		return errors.New("requires nerdctl on PATH")
	}
	h.nerdctl, err = filepath.Abs(nerdctl)
	if err != nil {
		return err
	}
	sock := filepath.Join(runtimeEnv, "containerd", "containerd.sock")
	info, err := os.Stat(sock)
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		return errors.New("requires a running rootless nerdctl/containerd in XDG_RUNTIME_DIR")
	}
	dirInfo, err := os.Stat(runtimeEnv)
	if err != nil {
		return err
	}
	if stat, ok := dirInfo.Sys().(*syscall.Stat_t); !ok || stat.Uid != uint32(os.Geteuid()) {
		return errors.New("XDG_RUNTIME_DIR is not owned by the current user")
	}
	pidData, err := os.ReadFile(h.pidfile)
	if err != nil {
		return errors.New("requires a running rootless nerdctl/containerd in XDG_RUNTIME_DIR")
	}
	h.pid = strings.TrimSpace(string(pidData))
	pid, err := strconv.Atoi(h.pid)
	if err != nil || pid <= 1 {
		return errors.New("invalid rootless child PID")
	}
	netID, err := h.nsOutput("readlink", "/proc/self/ns/net")
	if err != nil {
		return err
	}
	h.netID = strings.TrimSpace(netID)
	own, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		return err
	}
	if h.netID == own {
		return errors.New("rootless daemon does not have a separate network namespace")
	}
	nsRoutes, err := h.nsOutput("ip", "-j", "-4", "route", "show", "table", "all")
	if err != nil {
		return err
	}
	hostRoutes, err := hostOutput("ip", "-j", "-4", "route", "show", "table", "all")
	if err != nil {
		return err
	}
	nsDsts, err := routeDsts(nsRoutes)
	if err != nil {
		return fmt.Errorf("namespace routes: %w", err)
	}
	hostDsts, err := routeDsts(hostRoutes)
	if err != nil {
		return fmt.Errorf("host routes: %w", err)
	}
	h.routeDsts = append(nsDsts, hostDsts...)
	return nil
}

func (h *helper) checkBridgeName() error {
	out, err := h.nsOutput("ip", "-j", "link", "show")
	if err != nil {
		return err
	}
	var links []struct {
		Ifname string `json:"ifname"`
	}
	if err := json.Unmarshal([]byte(out), &links); err != nil {
		return fmt.Errorf("ip link show: %w", err)
	}
	for _, link := range links {
		if link.Ifname == h.bridge {
			return fmt.Errorf("smoke bridge already exists: %s", h.bridge)
		}
	}
	return nil
}

func (h *helper) nsOutput(args ...string) (string, error) {
	return hostOutput(append([]string{"nsenter", "--target", h.pid, "--user", "--net"}, args...)...)
}

// boundedCommand runs in its own process group so a timeout also ends any
// descendants that inherited the runtime command's pipes.
func boundedCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 3 * time.Second
	return cmd
}

func hostOutput(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opBound)
	defer cancel()
	cmd := boundedCommand(ctx, args[0], args[1:]...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func (h *helper) nsRun(args ...string) error {
	return h.nsExec(append([]string{"nsenter", "--target", h.pid, "--user", "--net"}, args...)...)
}

func (h *helper) nsExec(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), opBound)
	defer cancel()
	cmd := boundedCommand(ctx, args[0], args[1:]...)
	cmd.Env = h.runtimeEnv
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (h *helper) do(args ...string) error {
	return h.nerdctlDo(nil, args...)
}

func (h *helper) output(args ...string) (string, error) {
	var stdout bytes.Buffer
	err := h.nerdctlDo(&stdout, args...)
	return stdout.String(), err
}

func (h *helper) nerdctlDo(stdout *bytes.Buffer, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), opBound)
	defer cancel()
	argv := append(append([]string{}, h.global...), args...)
	cmd := boundedCommand(ctx, h.nerdctl, argv...)
	cmd.Env = h.runtimeEnv
	if stdout != nil {
		cmd.Stdout = stdout
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (h *helper) setup(runtimeEnv string) error {
	for _, name := range []string{"bin", "cni", "config", "data", "docker", "home", "ipam", "runtime", "state", "tmp", "cache"} {
		if err := os.Mkdir(filepath.Join(h.scratch, name), 0o700); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(h.scratch, "nerdctl.toml"), nil, 0o600); err != nil {
		return err
	}
	if err := h.writeCNI(); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.Symlink(exe, filepath.Join(h.scratch, "bin", "nerdctl")); err != nil {
		return err
	}
	h.global = []string{
		"--address", filepath.Join(runtimeEnv, "containerd", "containerd.sock"),
		"--namespace", h.namespace,
		"--data-root", filepath.Join(h.scratch, "data"),
		"--cni-netconfpath", filepath.Join(h.scratch, "cni"),
	}
	config := shimConfig{Runtime: runtimeEnv, Nerdctl: append([]string{h.nerdctl}, h.global...)}
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(h.scratch, "runtime.json"), data, 0o600); err != nil {
		return err
	}

	base := filteredEnv()
	isolated := append(base,
		"HOME="+filepath.Join(h.scratch, "home"),
		"XDG_CONFIG_HOME="+filepath.Join(h.scratch, "config"),
		"XDG_STATE_HOME="+filepath.Join(h.scratch, "state"),
		"XDG_CACHE_HOME="+filepath.Join(h.scratch, "cache"),
		"XDG_DATA_HOME="+filepath.Join(h.scratch, "data"),
		"DOCKER_CONFIG="+filepath.Join(h.scratch, "docker"),
		"TMPDIR="+filepath.Join(h.scratch, "tmp"),
		"BLIP_SMOKE_DIR="+h.scratch,
		"BLIP_SMOKE_TRACE="+filepath.Join(h.scratch, "nerdctl.calls"),
	)
	h.runtimeEnv = append(append([]string{}, isolated...),
		"XDG_RUNTIME_DIR="+runtimeEnv,
		"NERDCTL_TOML="+filepath.Join(h.scratch, "nerdctl.toml"),
	)
	h.scenarioEn = append(isolated,
		"XDG_RUNTIME_DIR="+filepath.Join(h.scratch, "runtime"),
		"PATH="+h.scenarioPath(),
	)
	return nil
}

func filteredEnv() []string {
	drop := map[string]bool{
		"BLIP_SEARXNG_URL": true, "SEARXNG_URL": true, "DOCKER_HOST": true, "NETCONFPATH": true,
	}
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if drop[name] || strings.HasPrefix(name, "CONTAINERD_") || strings.HasPrefix(name, "NERDCTL_") || strings.HasPrefix(name, "BLIP_SMOKE_") {
			continue
		}
		env = append(env, kv)
	}
	return env
}

func (h *helper) writeCNI() error {
	// Keep nerdctl's logical default name; only the actual bridge and IPAM
	// storage are unique. Shape matches the nerdctl 2.4 default bridge.
	id := sha256.Sum256([]byte("bridge"))
	conf := map[string]any{
		"cniVersion": "1.0.0",
		"name":       "bridge",
		"nerdctlID":  hex.EncodeToString(id[:]),
		"nerdctlLabels": map[string]string{
			"nerdctl/default-network": "true",
		},
		"plugins": []any{
			map[string]any{
				"type": "bridge", "bridge": h.bridge, "isGateway": true, "ipMasq": true, "hairpinMode": true,
				"ipam": map[string]any{
					"type": "host-local", "dataDir": filepath.Join(h.scratch, "ipam"),
					"ranges": [][]map[string]string{{
						{"subnet": h.subnet.String(), "gateway": h.subnet.Addr().Next().String()},
					}},
					"routes": []map[string]string{{"dst": "0.0.0.0/0"}},
				},
			},
			map[string]any{"type": "portmap", "capabilities": map[string]bool{"portMappings": true}},
			map[string]any{"type": "firewall", "backend": "iptables", "ingressPolicy": "same-bridge"},
			map[string]any{"type": "tuning"},
		},
	}
	data, err := json.Marshal(conf)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(h.scratch, "cni", "nerdctl-bridge.conflist"), data, 0o600)
}

func (h *helper) namespaceExists() (bool, error) {
	out, err := h.output("namespace", "ls", "-q")
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == h.namespace {
			return true, nil
		}
	}
	return false, nil
}

func (h *helper) scenarioPath() string {
	return filepath.Join(h.scratch, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
}

func (h *helper) runScenario(argv []string, seconds int, state *interruption) (int, error) {
	path := argv[0]
	if !strings.ContainsRune(path, '/') {
		// exec.Command otherwise resolves against the helper's host PATH.
		if shim, err := exec.LookPath(filepath.Join(h.scratch, "bin", path)); err == nil {
			path = shim
		}
	}
	cmd := exec.Command(path, argv[1:]...)
	cmd.Env = h.scenarioEn
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: scenario: %v\n", err)
		return 1, nil
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(time.Duration(seconds) * time.Second)
	defer timer.Stop()
	code := 1
	select {
	case err := <-done:
		code = exitStatus(err)
	case <-timer.C:
		fmt.Fprintln(os.Stderr, "managed-smoke: scenario timed out")
		code = 124
	case state.first = <-state.signals:
	}
	return code, stopScenarioGroup(cmd.Process.Pid)
}

// The leader can exit before its children, including on normal scenario exit.
// Check the whole group, not just cmd.Wait, before starting runtime cleanup.
func stopScenarioGroup(pgid int) error {
	for _, phase := range []struct {
		sig   syscall.Signal
		grace time.Duration
	}{{syscall.SIGTERM, 5 * time.Second}, {syscall.SIGKILL, time.Second}} {
		if err := syscall.Kill(-pgid, phase.sig); errors.Is(err, syscall.ESRCH) {
			return nil
		} else if err != nil {
			return err
		}
		deadline := time.Now().Add(phase.grace)
		for {
			live, err := groupRunning(pgid)
			if err != nil || !live {
				return err
			}
			if !time.Now().Before(deadline) {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	return errors.New("scenario still running after SIGKILL")
}

func groupRunning(pgid int) (bool, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false, err
	}
	group := strconv.Itoa(pgid)
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		stat, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "stat"))
		if err != nil {
			continue // Process gone or not visible to this user.
		}
		// comm can contain spaces and parentheses. Following its last ')' are
		// state, parent PID and process group. Zombies cannot race cleanup.
		fields := strings.Fields(string(stat[bytes.LastIndexByte(stat, ')')+1:]))
		if len(fields) >= 3 && fields[2] == group && fields[0] != "Z" && fields[0] != "X" {
			return true, nil
		}
	}
	return false, nil
}

func exitStatus(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if code := exitErr.ExitCode(); code >= 0 {
			return code
		}
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
	}
	return 1
}

func (h *helper) cleanup(created bool, failed *[]string) {
	step := func(label string, fn func() error) {
		if err := fn(); err != nil {
			*failed = append(*failed, label)
			fmt.Fprintf(os.Stderr, "managed-smoke: cleanup %s: %v\n", label, err)
		}
	}
	if created {
		step("list containers", func() error {
			out, err := h.output("ps", "-aq")
			if err != nil {
				return err
			}
			for _, id := range strings.Fields(out) {
				step("remove container "+id, func() error { return h.do("rm", "-f", "--", id) })
			}
			return nil
		})
		step("volumes", func() error { return h.do("volume", "prune", "-a", "-f") })
		step("images", func() error { return h.do("image", "prune", "-a", "-f") })
		step("namespace", func() error { return h.do("namespace", "remove", h.namespace) })
		step("bridge", h.removeBridge)
	} else {
		step("check interrupted namespace creation", func() error {
			exists, err := h.namespaceExists()
			if err != nil {
				return err
			}
			if !exists {
				return nil
			}
			return h.do("namespace", "remove", h.namespace)
		})
	}
	if len(*failed) > 0 {
		return
	}
	if created {
		// Rootless container files may belong to mapped UIDs.
		step("scratch", func() error { return h.nsRun("rm", "-rf", "--", h.scratch) })
	} else {
		step("scratch", func() error { return os.RemoveAll(h.scratch) })
	}
}

func (h *helper) removeBridge() error {
	pid, err := os.ReadFile(h.pidfile)
	if err != nil {
		return err
	}
	netID, err := h.nsOutput("readlink", "/proc/self/ns/net")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(pid)) != h.pid || strings.TrimSpace(netID) != h.netID {
		return errors.New("rootless network namespace changed; refusing bridge cleanup")
	}
	out, err := h.nsOutput("ip", "-j", "-d", "link", "show")
	if err != nil {
		return err
	}
	var links []struct {
		Ifname   string `json:"ifname"`
		Linkinfo struct {
			InfoKind string `json:"info_kind"`
		} `json:"linkinfo"`
	}
	if err := json.Unmarshal([]byte(out), &links); err != nil {
		return fmt.Errorf("ip -j -d link show: %w", err)
	}
	for _, link := range links {
		if link.Ifname != h.bridge {
			continue
		}
		if link.Linkinfo.InfoKind != "bridge" {
			return fmt.Errorf("not a bridge: %s", h.bridge)
		}
		return h.nsRun("ip", "link", "delete", "dev", h.bridge)
	}
	return nil
}

func randomToken() (string, error) {
	buf := make([]byte, 5)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func routeDsts(output string) ([]string, error) {
	var routes []struct {
		Dst string `json:"dst"`
	}
	if err := json.Unmarshal([]byte(output), &routes); err != nil {
		return nil, err
	}
	var dsts []string
	for _, route := range routes {
		dsts = append(dsts, route.Dst)
	}
	return dsts, nil
}

func pickSubnet(dsts []string) (netip.Prefix, error) {
	var used []netip.Prefix
	for _, dst := range dsts {
		if dst == "" || dst == "default" || dst == "0.0.0.0/0" {
			continue
		}
		// `ip -j` can print a bare IPv4 host route as well as a CIDR.
		if prefix, err := netip.ParsePrefix(dst); err == nil {
			if prefix.Addr().Is4() {
				used = append(used, prefix.Masked())
			}
			continue
		}
		if addr, err := netip.ParseAddr(dst); err == nil && addr.Is4() {
			used = append(used, netip.PrefixFrom(addr, 32))
		}
	}
	// 10.224.0.0/11 holds 8192 /24 candidates. Start at a random offset so
	// concurrent runs do not all race for the same subnet.
	const candidates = 8192
	seed := make([]byte, 2)
	if _, err := rand.Read(seed); err != nil {
		return netip.Prefix{}, err
	}
	start := (int(seed[0])<<8 | int(seed[1])) % candidates
	for i := 0; i < candidates; i++ {
		n := (start + i) % candidates
		addr := netip.AddrFrom4([4]byte{10, byte(224 + n/256), byte(n % 256), 0})
		candidate := netip.PrefixFrom(addr, 24)
		free := true
		for _, prefix := range used {
			if candidate.Overlaps(prefix) {
				free = false
				break
			}
		}
		if free {
			return candidate, nil
		}
	}
	return netip.Prefix{}, errors.New("no unused smoke subnet in 10.224.0.0/11")
}

func shimMain(args []string) int {
	shimPath := os.Args[0]
	if !filepath.IsAbs(shimPath) {
		found, err := exec.LookPath("nerdctl")
		if err != nil {
			fmt.Fprintln(os.Stderr, "managed-smoke: shim: cannot locate itself")
			return 2
		}
		shimPath = found
	}
	root := filepath.Dir(filepath.Dir(shimPath))
	data, err := os.ReadFile(filepath.Join(root, "runtime.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: shim: %v\n", err)
		return 2
	}
	var config shimConfig
	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: shim: %v\n", err)
		return 2
	}
	op := ""
	if len(args) > 0 {
		op = args[0]
	}
	if !allowedOps[op] || (op == "image" && (len(args) < 2 || args[1] != "inspect")) {
		fmt.Fprintln(os.Stderr, "managed-smoke: unsupported nerdctl operation")
		return 2
	}
	for _, arg := range args[1:] {
		if runtimeOverride(op, arg) {
			fmt.Fprintln(os.Stderr, "managed-smoke: explicit runtime/network overrides are not supported")
			return 2
		}
	}
	tracePath := filepath.Join(root, "nerdctl.calls")
	trace, err := os.OpenFile(tracePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		ref := ""
		if (op == "pull" || op == "create") && len(args) > 1 {
			ref = args[len(args)-1]
		}
		line := op
		if ref != "" && refPattern.MatchString(ref) {
			line += "\t" + ref
		}
		fmt.Fprintln(trace, line)
		if op == "create" {
			for _, arg := range args[1:] {
				if name, _, _ := strings.Cut(arg, "="); name == "--pull" {
					fmt.Fprintln(trace, "create-pull-flag")
					break
				}
			}
		}
		trace.Close()
	} else {
		fmt.Fprintf(os.Stderr, "managed-smoke: shim: trace: %v\n", err)
		return 1
	}
	if (os.Getenv("BLIP_SMOKE_READ_ONLY") == "1" && op != "ps" && op != "inspect") ||
		(os.Getenv("BLIP_SMOKE_DENY_PULL") == "1" && op == "pull") {
		fmt.Fprintf(os.Stderr, "managed-smoke: denied %s\n", op)
		return 3
	}
	argv := append(append([]string{}, config.Nerdctl...), args...)
	// syscall.Exec does not deduplicate environment keys like exec.Cmd does.
	env := append(filteredEnv(),
		"XDG_RUNTIME_DIR="+config.Runtime,
		"NERDCTL_TOML="+filepath.Join(root, "nerdctl.toml"),
	)
	for i, kv := range env[:len(env)-2] {
		if strings.HasPrefix(kv, "XDG_RUNTIME_DIR=") {
			env = append(env[:i], env[i+1:]...)
			break
		}
	}
	if err := syscall.Exec(config.Nerdctl[0], argv, env); err != nil {
		fmt.Fprintf(os.Stderr, "managed-smoke: shim: %v\n", err)
		return 1
	}
	return 0
}
