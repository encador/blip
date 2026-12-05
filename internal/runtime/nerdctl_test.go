package runtime_test

// The nerdctl CLI backend (DESIGN §9's third runtime), frozen by job 0130
// from architect job 0123 task 2. The harness is a fake `nerdctl` shell
// script on an injected PATH: it records every invocation's argv, then
// answers with the stdout/stderr/exit the test's plan scripts for that
// invocation. The backend under test comes from `Detect(ctx, "nerdctl")`,
// the only exported route to it, which also pins detection = exec.LookPath.
//
// Cases 8-12 were added by job 0133 from the review of job 0132: they pin
// Start/Stop/Remove's NotFound mapping, the allocation classifier's scope,
// the pinned-HostPort create path, a stopped container's inspect and a pull
// with no progress writer.
//
// Measured against real nerdctl 2.4.2 before freezing (job 0130, read-only):
// `inspect --format '{{json .}}'` is docker-shape JSON whose `.Image` is a
// `sha256:…` string (the ref only lives in `Config.Labels["com.blip.image"]`),
// a missing object exits 1 with `level=fatal msg="1 errors: [no such object
// <id>]"`, `ps -a --filter label=<k=v> -q` prints ids one per line, and
// `stop -t <n>` takes the seconds as an int. The fake's plan fixtures below
// reproduce those shapes; the assertions read only what the case list pins.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/encador/blip/internal/runtime"
)

// imageRef is the image every create and pull case names.
const imageRef = "docker.io/searxng/searxng:2026.11.23-a7163d091"

// nerdctlStep is one invocation's scripted answer: stdout and stderr are
// written verbatim, then the script exits with code.
type nerdctlStep struct {
	stdout string
	stderr string
	exit   int
}

// fakeNerdctl is an executable `nerdctl` script plus the log of every argv it
// received. It uses only shell builtins, so it works even when PATH contains
// nothing but its own directory.
type fakeNerdctl struct {
	dir     string
	script  string
	calls   string
	counter string
}

// startFakeNerdctl plants a fake nerdctl on PATH and returns it with the
// scripted plan. The caller's PATH is restored by t.Setenv's cleanup.
func startFakeNerdctl(t *testing.T, plan ...nerdctlStep) *fakeNerdctl {
	t.Helper()
	return startFakeNerdctlInDir(t, t.TempDir(), plan...)
}

// startFakeNerdctlInDir is startFakeNerdctl with an explicit bin directory,
// so the detection case can plant the fake in its isolated PATH.
func startFakeNerdctlInDir(t *testing.T, dir string, plan ...nerdctlStep) *fakeNerdctl {
	t.Helper()
	f := &fakeNerdctl{
		dir:     dir,
		script:  filepath.Join(dir, "nerdctl"),
		calls:   filepath.Join(dir, "calls"),
		counter: filepath.Join(dir, "counter"),
	}
	if err := os.WriteFile(f.counter, []byte("0\n"), 0o644); err != nil {
		t.Fatalf("write fake nerdctl counter: %v", err)
	}
	f.writeScript(t, plan)
	return f
}

// writeScript writes the fake with one case arm per plan step. Beyond the
// plan it exits 0 silently; the cases that care assert the invocation count.
func (f *fakeNerdctl) writeScript(t *testing.T, plan []nerdctlStep) {
	t.Helper()
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	fmt.Fprintf(&b, "calls=%s\n", shellQuote(f.calls))
	fmt.Fprintf(&b, "counter=%s\n", shellQuote(f.counter))
	b.WriteString("{\n")
	b.WriteString("  printf 'BEGIN\\n'\n")
	b.WriteString("  for arg in \"$@\"; do\n")
	b.WriteString("    printf '%s\\n' \"$arg\"\n")
	b.WriteString("  done\n")
	b.WriteString("  printf 'END\\n'\n")
	b.WriteString("} >> \"$calls\"\n")
	b.WriteString("if [ -f \"$counter\" ]; then\n")
	b.WriteString("  read -r n < \"$counter\"\n")
	b.WriteString("else\n")
	b.WriteString("  n=0\n")
	b.WriteString("fi\n")
	b.WriteString("n=$((n + 1))\n")
	b.WriteString("printf '%s\\n' \"$n\" > \"$counter\"\n")
	b.WriteString("case \"$n\" in\n")
	for i, step := range plan {
		fmt.Fprintf(&b, "%d)\n", i+1)
		if step.stdout != "" {
			fmt.Fprintf(&b, "  printf '%%s' %s\n", shellQuote(step.stdout))
		}
		if step.stderr != "" {
			fmt.Fprintf(&b, "  printf '%%s' %s >&2\n", shellQuote(step.stderr))
		}
		fmt.Fprintf(&b, "  exit %d\n", step.exit)
		b.WriteString("  ;;\n")
	}
	b.WriteString("esac\n")
	b.WriteString("exit 0\n")
	if err := os.WriteFile(f.script, []byte(b.String()), 0o755); err != nil {
		t.Fatalf("write fake nerdctl script: %v", err)
	}
}

// shellQuote wraps s in single quotes for /bin/sh. Arguments and fixtures in
// this file never contain a NUL, the one byte a shell string cannot carry.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// backend puts the fake on PATH and returns the nerdctl backend Detect finds;
// detection does not invoke any operation, so the call log stays empty.
func (f *fakeNerdctl) backend(t *testing.T) runtime.Backend {
	t.Helper()
	t.Setenv("PATH", f.dir)
	backend, err := runtime.Detect()
	if err != nil {
		t.Fatalf("Detect(nerdctl) with the fake on PATH: %v", err)
	}
	if backend == nil {
		t.Fatal("Detect(nerdctl) returned a nil backend with no error")
	}
	if got := backend.Name(); got != "nerdctl" {
		t.Fatalf("backend %q, want nerdctl", got)
	}
	return backend
}

// recorded returns every invocation's argv, in order.
func (f *fakeNerdctl) recorded(t *testing.T) [][]string {
	t.Helper()
	data, err := os.ReadFile(f.calls)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatalf("read fake nerdctl call log: %v", err)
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

// single returns the one invocation recorded so far.
func (f *fakeNerdctl) single(t *testing.T) []string {
	t.Helper()
	calls := f.recorded(t)
	if len(calls) != 1 {
		t.Fatalf("fake nerdctl saw %d invocations, want 1: %q", len(calls), calls)
	}
	return calls[0]
}

// Case 1 — pull: exactly `nerdctl pull <ref>`, the ref passed through, the
// fake's stdout forwarded to the writer byte-identically; exit 1 is an error
// carrying the fake's stderr text.
func TestNerdctlPull(t *testing.T) {
	const progress = "Pulling from searxng/searxng\nDigest: sha256:deadbeef\n"

	t.Run("argv, ref and progress", func(t *testing.T) {
		fake := startFakeNerdctl(t, nerdctlStep{stdout: progress})
		backend := fake.backend(t)

		var got bytes.Buffer
		if err := backend.Pull(context.Background(), imageRef, &got); err != nil {
			t.Fatalf("Pull: %v", err)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"pull", imageRef}) {
			t.Fatalf("argv %q, want [pull %s]", argv, imageRef)
		}
		if got.String() != progress {
			t.Fatalf("progress %q, want the fake's stdout %q byte-identically", got.String(), progress)
		}
	})

	t.Run("exit 1 carries stderr", func(t *testing.T) {
		const stderr = "Error response from daemon: manifest unknown\n"
		fake := startFakeNerdctl(t, nerdctlStep{stdout: "Pulling\n", stderr: stderr, exit: 1})
		backend := fake.backend(t)

		var got bytes.Buffer
		err := backend.Pull(context.Background(), imageRef, &got)
		if err == nil {
			t.Fatalf("Pull exit 1 returned nil, want an error carrying %q (progress %q)", stderr, got.String())
		}
		if !strings.Contains(err.Error(), strings.TrimSpace(stderr)) {
			t.Fatalf("error %q does not carry the fake's stderr %q", err, stderr)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"pull", imageRef}) {
			t.Fatalf("argv %q, want [pull %s]", argv, imageRef)
		}
	})
}

// nerdctlCreateSpec is the spec every create case sends. HostPort 0 is the
// nerdctl mode: the backend allocates the loopback port in Go and passes it
// as `-p 127.0.0.1:<port>:8080`.
func nerdctlCreateSpec() runtime.Spec {
	return runtime.Spec{
		Name:       "blip-searxng-1000",
		Image:      imageRef,
		HostPort:   0,
		Env:        map[string]string{"SEARXNG_SECRET": "s3cr3t"},
		Labels:     map[string]string{"com.blip.image": imageRef, "com.blip.searxng": "1000"},
		BindSource: "/tmp/blip/settings.yml",
		BindTarget: "/etc/searxng/settings.yml",
	}
}

// publishedPort reads the `-p 127.0.0.1:<port>:8080` value from argv and
// returns the port. It fails the test unless the publish string has exactly
// the pinned loopback shape and a legal TCP port.
func publishedPort(t *testing.T, argv []string) int {
	t.Helper()
	if len(argv) < 5 {
		t.Fatalf("argv %q is too short to carry the -p publish", argv)
	}
	if argv[3] != "-p" {
		t.Fatalf("argv %q: argv[3] = %q, want -p", argv, argv[3])
	}
	parts := strings.Split(argv[4], ":")
	if len(parts) != 3 || parts[0] != "127.0.0.1" || parts[2] != "8080" {
		t.Fatalf("publish %q, want 127.0.0.1:<port>:8080", argv[4])
	}
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		t.Fatalf("publish %q: port %q is not an integer: %v", argv[4], parts[1], err)
	}
	if port < 1 || port > 65535 {
		t.Fatalf("publish %q: port %d is outside 1..65535", argv[4], port)
	}
	return port
}

// assertCreateArgv pins case 2's exact argv: --name, -p, -e, every label as
// -l k=v, -v <source>:<target>:ro, then the image. Label order is not pinned
// (the spec is a map); the set is.
func assertCreateArgv(t *testing.T, argv []string, spec runtime.Spec) {
	t.Helper()
	if len(argv) < 10 {
		t.Fatalf("argv %q is too short for create", argv)
	}
	if argv[0] != "create" {
		t.Fatalf("argv[0] = %q, want create", argv[0])
	}
	if argv[1] != "--name" || argv[2] != spec.Name {
		t.Fatalf("argv %q, want --name %s", argv[1:3], spec.Name)
	}
	publishedPort(t, argv)
	if argv[5] != "-e" || argv[6] != "SEARXNG_SECRET=s3cr3t" {
		t.Fatalf("argv %q, want -e SEARXNG_SECRET=s3cr3t", argv[5:7])
	}

	labels := map[string]string{}
	i := 7
	for i < len(argv) && argv[i] == "-l" {
		if i+1 >= len(argv) {
			t.Fatalf("argv %q: trailing -l with no value", argv)
		}
		key, value, ok := strings.Cut(argv[i+1], "=")
		if !ok {
			t.Fatalf("label %q is not k=v", argv[i+1])
		}
		labels[key] = value
		i += 2
	}
	if !reflect.DeepEqual(labels, spec.Labels) {
		t.Fatalf("labels %v, want every label %v, each as -l k=v", labels, spec.Labels)
	}
	if i+3 != len(argv) {
		t.Fatalf("argv %q, want -v <source>:<target>:ro <image> after the labels", argv)
	}
	if argv[i] != "-v" {
		t.Fatalf("argv[%d] = %q, want -v", i, argv[i])
	}
	if want := spec.BindSource + ":" + spec.BindTarget + ":ro"; argv[i+1] != want {
		t.Fatalf("bind %q, want %q", argv[i+1], want)
	}
	if argv[i+2] != spec.Image {
		t.Fatalf("image %q, want %q", argv[i+2], spec.Image)
	}
	for _, arg := range argv {
		if arg == "--rm" {
			t.Fatalf("argv %q carries --rm; containers are single-run", argv)
		}
		if arg == "--restart" || strings.HasPrefix(arg, "--restart=") {
			t.Fatalf("argv %q carries a restart flag; containers are single-run", argv)
		}
	}
}

// bindable confirms the recorded port can actually be bound on loopback. The
// backend allocated it by listening on 127.0.0.1:0 and closing, so it must be
// free again once Create returns.
func bindable(t *testing.T, port int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatalf("recorded port %d is not bindable on 127.0.0.1: %v", port, err)
	}
	ln.Close()
}

// Case 2 — create argv and the Go-allocated port. The fake answers "newid";
// the returned id is that stdout line. The recorded port is nonzero, legal
// and bindable, and no --rm/restart flag appears.
func TestNerdctlCreate(t *testing.T) {
	spec := nerdctlCreateSpec()
	fake := startFakeNerdctl(t, nerdctlStep{stdout: "newid\n"})
	backend := fake.backend(t)

	id, err := backend.Create(context.Background(), spec)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id != "newid" {
		t.Fatalf("Create returned id %q, want the fake's stdout line newid", id)
	}

	argv := fake.single(t)
	assertCreateArgv(t, argv, spec)
	bindable(t, publishedPort(t, argv))
}

// Case 3 — a create whose stderr is allocation-shaped gets exactly one retry
// with a fresh loopback port; a second failure is an error and stops there.
func TestNerdctlCreatePortRetry(t *testing.T) {
	const allocFailure = "time=\"2026-11-26T12:00:00-05:00\" level=fatal msg=\"failed to create container: bind: address already in use\"\n"
	spec := nerdctlCreateSpec()

	t.Run("one retry with a fresh port", func(t *testing.T) {
		fake := startFakeNerdctl(t,
			nerdctlStep{stderr: allocFailure, exit: 1},
			nerdctlStep{stdout: "newid\n"},
		)
		backend := fake.backend(t)

		id, err := backend.Create(context.Background(), spec)
		if err != nil {
			t.Fatalf("Create with one allocation failure: %v", err)
		}
		if id != "newid" {
			t.Fatalf("Create returned id %q, want newid", id)
		}

		calls := fake.recorded(t)
		if len(calls) != 2 {
			t.Fatalf("fake create saw %d invocations, want exactly 2: %q", len(calls), calls)
		}
		first := publishedPort(t, calls[0])
		second := publishedPort(t, calls[1])
		if first == second {
			t.Fatalf("retry reused port %d; the two -p ports must differ", first)
		}
		bindable(t, second)
	})

	t.Run("second failure is an error", func(t *testing.T) {
		const secondFailure = "time=\"2026-11-26T12:00:01-05:00\" level=fatal msg=\"failed to create container: bind: address already in use again\"\n"
		fake := startFakeNerdctl(t,
			nerdctlStep{stderr: allocFailure, exit: 1},
			nerdctlStep{stderr: secondFailure, exit: 1},
		)
		backend := fake.backend(t)

		_, err := backend.Create(context.Background(), spec)
		if err == nil {
			t.Fatal("Create after two allocation failures returned nil, want an error")
		}
		if !strings.Contains(err.Error(), strings.TrimSpace(secondFailure)) {
			t.Fatalf("error %q does not carry the second failure's stderr %q", err, secondFailure)
		}

		calls := fake.recorded(t)
		if len(calls) != 2 {
			t.Fatalf("fake create saw %d invocations, want exactly 2: %q", len(calls), calls)
		}
		first := publishedPort(t, calls[0])
		second := publishedPort(t, calls[1])
		if first == second {
			t.Fatalf("retry reused port %d; the two -p ports must differ", first)
		}
	})
}

// Case 4 — start/stop/rm argv, with stop's seconds passed through (5 is the
// pinned timeout, 2 shows it is the argument and not a constant); each
// operation's stderr is carried into its error.
func TestNerdctlStartStopRemove(t *testing.T) {
	ctx := context.Background()
	ops := []struct {
		name   string
		invoke func(runtime.Backend) error
		want   []string
	}{
		{
			name:   "start",
			invoke: func(b runtime.Backend) error { return b.Start(ctx, "cid") },
			want:   []string{"start", "cid"},
		},
		{
			name:   "stop 5",
			invoke: func(b runtime.Backend) error { return b.Stop(ctx, "cid", 5) },
			want:   []string{"stop", "-t", "5", "cid"},
		},
		{
			name:   "stop 2",
			invoke: func(b runtime.Backend) error { return b.Stop(ctx, "cid", 2) },
			want:   []string{"stop", "-t", "2", "cid"},
		},
		{
			name:   "rm",
			invoke: func(b runtime.Backend) error { return b.Remove(ctx, "cid") },
			want:   []string{"rm", "cid"},
		},
	}

	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			fake := startFakeNerdctl(t)
			backend := fake.backend(t)

			if err := op.invoke(backend); err != nil {
				t.Fatalf("%s: %v", op.name, err)
			}
			if argv := fake.single(t); !reflect.DeepEqual(argv, op.want) {
				t.Fatalf("argv %q, want %q", argv, op.want)
			}
		})

		t.Run(op.name+" stderr carried into the error", func(t *testing.T) {
			stderr := "Error: " + op.name + " failed: boom\n"
			fake := startFakeNerdctl(t, nerdctlStep{stderr: stderr, exit: 1})
			backend := fake.backend(t)

			err := op.invoke(backend)
			if err == nil {
				t.Fatalf("%s exit 1 returned nil, want an error carrying %q", op.name, stderr)
			}
			if !strings.Contains(err.Error(), strings.TrimSpace(stderr)) {
				t.Fatalf("error %q does not carry the fake's stderr %q", err, stderr)
			}
			if argv := fake.single(t); !reflect.DeepEqual(argv, op.want) {
				t.Fatalf("argv %q, want %q", argv, op.want)
			}
		})
	}
}

// inspectJSON is the docker-shape `nerdctl inspect --format '{{json .}}'`
// answer measured on real nerdctl 2.4.2: Name has no leading slash, .Image is
// the image sha, the ref is the com.blip.image label, the published port is
// a string under NetworkSettings.Ports["8080/tcp"].
const inspectDigest = "sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a"

const inspectJSON = `{"Id":"abc123","Created":"2026-11-26T12:00:00Z","Name":"blip-x",` +
	`"State":{"Status":"running","Running":true,"Paused":false,"Restarting":false},"Image":"` + inspectDigest + `",` +
	`"Config":{"Labels":{"com.blip.image":"` + imageRef + `","com.blip.searxng":"1000"}},` +
	`"NetworkSettings":{"Ports":{"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":"9377"}]}}}`

// Case 5 — inspect decodes the docker shape: Running from State.Running,
// HostPort from NetworkSettings.Ports, Labels, Name and ID; Image comes from
// the com.blip.image label while ImageDigest comes from the wire's own .Image,
// independently of that label. A no-such-object exit 1 wraps the NotFound
// sentinel.
func TestNerdctlInspect(t *testing.T) {
	t.Run("docker shape", func(t *testing.T) {
		fake := startFakeNerdctl(t, nerdctlStep{stdout: inspectJSON})
		backend := fake.backend(t)

		got, err := backend.Inspect(context.Background(), "abc123")
		if err != nil {
			t.Fatalf("Inspect: %v", err)
		}
		want := runtime.Container{
			ID:          "abc123",
			Name:        "blip-x",
			Image:       imageRef,
			ImageDigest: inspectDigest,
			Labels:      map[string]string{"com.blip.image": imageRef, "com.blip.searxng": "1000"},
			Running:     true,
			HostPort:    9377,
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Container %+v, want %+v", got, want)
		}
		if got.Image != imageRef {
			t.Fatalf("Image %q, want the com.blip.image label %q, never the sha from .Image", got.Image, imageRef)
		}
		if got.ImageDigest != inspectDigest {
			t.Fatalf("ImageDigest %q, want the wire's .Image %q, independently of the label %q", got.ImageDigest, inspectDigest, imageRef)
		}

		argv := fake.single(t)
		if want := []string{"inspect", "--format", "{{json .}}", "abc123"}; !reflect.DeepEqual(argv, want) {
			t.Fatalf("argv %q, want %q", argv, want)
		}
	})

	t.Run("no such object is NotFound", func(t *testing.T) {
		const stderr = "time=\"2026-11-26T12:00:00-05:00\" level=fatal msg=\"1 errors: [no such object abc123]\"\n"
		fake := startFakeNerdctl(t, nerdctlStep{stderr: stderr, exit: 1})
		backend := fake.backend(t)

		_, err := backend.Inspect(context.Background(), "abc123")
		if !errors.Is(err, runtime.NotFound) {
			t.Fatalf("Inspect no-such-object error %v, want errors.Is(err, runtime.NotFound)", err)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"inspect", "--format", "{{json .}}", "abc123"}) {
			t.Fatalf("argv %q, want [inspect --format {{json .}} abc123]", argv)
		}
	})
}

// Case 6 — list: exactly `nerdctl ps -a --filter label=<k=v> -q`, ids are
// stdout lines in order; empty stdout is an empty slice.
func TestNerdctlList(t *testing.T) {
	t.Run("ids in order", func(t *testing.T) {
		fake := startFakeNerdctl(t, nerdctlStep{stdout: "id1\nid2\n"})
		backend := fake.backend(t)

		ids, err := backend.ListByLabel(context.Background(), "com.blip.searxng", "1000")
		if err != nil {
			t.Fatalf("ListByLabel: %v", err)
		}
		if want := []string{"id1", "id2"}; !reflect.DeepEqual(ids, want) {
			t.Fatalf("ids %q, want %q (order preserved)", ids, want)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"ps", "-a", "--filter", "label=com.blip.searxng=1000", "-q"}) {
			t.Fatalf("argv %q, want [ps -a --filter label=com.blip.searxng=1000 -q]", argv)
		}
	})

	t.Run("empty stdout", func(t *testing.T) {
		fake := startFakeNerdctl(t)
		backend := fake.backend(t)

		ids, err := backend.ListByLabel(context.Background(), "com.blip.searxng", "1000")
		if err != nil {
			t.Fatalf("ListByLabel: %v", err)
		}
		if len(ids) != 0 {
			t.Fatalf("ids %q, want an empty slice for empty stdout", ids)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"ps", "-a", "--filter", "label=com.blip.searxng=1000", "-q"}) {
			t.Fatalf("argv %q, want [ps -a --filter label=com.blip.searxng=1000 -q]", argv)
		}
	})
}

// Case 7 — detection is exec.LookPath: the fake on PATH yields a backend
// named nerdctl; with nerdctl absent, Detect returns ErrNoRuntime naming it.
func TestNerdctlDetect(t *testing.T) {
	t.Run("fake on PATH", func(t *testing.T) {
		env := isolateDetectEnv(t)
		fake := startFakeNerdctlInDir(t, env.bin)
		t.Setenv("PATH", env.bin)

		backend, err := runtime.Detect()
		if err != nil {
			t.Fatalf("Detect(nerdctl) with the fake on PATH: %v", err)
		}
		if backend == nil {
			t.Fatal("Detect(nerdctl) returned a nil backend with no error")
		}
		if got := backend.Name(); got != "nerdctl" {
			t.Fatalf("backend %q, want nerdctl", got)
		}
		if calls := fake.recorded(t); len(calls) != 0 {
			t.Fatalf("detection invoked nerdctl %d times, want 0: %q", len(calls), calls)
		}
	})

	t.Run("absent from PATH", func(t *testing.T) {
		isolateDetectEnv(t)

		_, err := runtime.Detect()
		if !errors.Is(err, runtime.ErrNoRuntime) {
			t.Fatalf("Detect(nerdctl) without nerdctl error %v, want errors.Is(err, runtime.ErrNoRuntime)", err)
		}
		if !strings.Contains(err.Error(), "nerdctl") {
			t.Fatalf("error %q does not name nerdctl", err)
		}
	})
}

// Case 8 — Start/Stop/Remove of a missing id is NotFound. Measured on real
// nerdctl 2.4.2: each of start/stop/rm of a missing id exits 1 with
// `level=fatal msg="1 errors:\nno such container: <id>"` — "no such
// container", where inspect says "no such object".
func TestNerdctlStartStopRemoveNotFound(t *testing.T) {
	ctx := context.Background()
	missing := `time="2026-11-26T12:00:00-05:00" level=fatal msg="1 errors:\nno such container: cid"` + "\n"
	ops := []struct {
		name   string
		invoke func(runtime.Backend) error
	}{
		{
			name:   "start",
			invoke: func(b runtime.Backend) error { return b.Start(ctx, "cid") },
		},
		{
			name:   "stop",
			invoke: func(b runtime.Backend) error { return b.Stop(ctx, "cid", 5) },
		},
		{
			name:   "rm",
			invoke: func(b runtime.Backend) error { return b.Remove(ctx, "cid") },
		},
	}

	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			fake := startFakeNerdctl(t, nerdctlStep{stderr: missing, exit: 1})
			backend := fake.backend(t)

			err := op.invoke(backend)
			if !errors.Is(err, runtime.NotFound) {
				t.Fatalf("%s of a missing id error %v, want errors.Is(err, runtime.NotFound) for stderr %q", op.name, err, missing)
			}
		})
	}
}

// Case 9 — a create failure that is not allocation-shaped gets exactly one
// invocation. Measured on real nerdctl 2.4.2: a name clash exits 1 with
// `level=fatal msg="name-store error\nname \"…\" is already used by ID …"`,
// which carries no address/port-allocation phrase, so a second attempt on a
// fresh port cannot help.
func TestNerdctlCreateNonAllocationFailure(t *testing.T) {
	const nameClash = `time="2026-11-26T12:00:00-05:00" level=fatal msg="name-store error\nname \"blip-searxng-1000\" is already used by ID \"3f5aa516028b\""` + "\n"
	spec := nerdctlCreateSpec()
	fake := startFakeNerdctl(t, nerdctlStep{stderr: nameClash, exit: 1})
	backend := fake.backend(t)

	_, err := backend.Create(context.Background(), spec)
	if err == nil {
		t.Fatalf("Create with a name clash returned nil, want an error carrying %q", nameClash)
	}
	if !strings.Contains(err.Error(), strings.TrimSpace(nameClash)) {
		t.Fatalf("error %q does not carry the fake's stderr %q", err, nameClash)
	}
	if calls := fake.recorded(t); len(calls) != 1 {
		t.Fatalf("fake create saw %d invocations, want exactly 1 for a non-allocation-shaped failure: %q", len(calls), calls)
	}
}

// Case 10 — a create whose spec pins HostPort 9001 publishes that port and
// nothing else: the retry after an allocation-shaped failure repeats the pin
// (there is no fresh port to offer) and the outcome is the second attempt's.
func TestNerdctlCreatePinnedPort(t *testing.T) {
	const allocFailure = "time=\"2026-11-26T12:00:00-05:00\" level=fatal msg=\"failed to create container: bind: address already in use\"\n"
	const pinned = "127.0.0.1:9001:8080"
	spec := nerdctlCreateSpec()
	spec.HostPort = 9001

	publishOf := func(t *testing.T, argv []string) string {
		t.Helper()
		if len(argv) < 5 || argv[3] != "-p" {
			t.Fatalf("argv %q carries no -p publish", argv)
		}
		return argv[4]
	}

	t.Run("argv carries the pinned port", func(t *testing.T) {
		fake := startFakeNerdctl(t, nerdctlStep{stdout: "newid\n"})
		backend := fake.backend(t)

		id, err := backend.Create(context.Background(), spec)
		if err != nil {
			t.Fatalf("Create with pinned HostPort 9001: %v", err)
		}
		if id != "newid" {
			t.Fatalf("Create returned id %q, want the fake's stdout line newid", id)
		}
		argv := fake.single(t)
		assertCreateArgv(t, argv, spec)
		if got := publishOf(t, argv); got != pinned {
			t.Fatalf("publish %q, want %q", got, pinned)
		}
	})

	t.Run("allocation failure retries the pinned port", func(t *testing.T) {
		fake := startFakeNerdctl(t,
			nerdctlStep{stderr: allocFailure, exit: 1},
			nerdctlStep{stdout: "newid\n"},
		)
		backend := fake.backend(t)

		id, err := backend.Create(context.Background(), spec)
		if err != nil {
			t.Fatalf("Create with one allocation failure and a pinned port: %v", err)
		}
		if id != "newid" {
			t.Fatalf("Create returned id %q, want the second attempt's stdout line newid", id)
		}
		calls := fake.recorded(t)
		if len(calls) != 2 {
			t.Fatalf("fake create saw %d invocations, want exactly 2: %q", len(calls), calls)
		}
		for i, argv := range calls {
			if got := publishOf(t, argv); got != pinned {
				t.Fatalf("invocation %d publish %q, want the pinned %q", i+1, got, pinned)
			}
		}
	})
}

// stoppedInspectJSON is the docker-shape answer measured on real nerdctl 2.4.2
// for a container that was created but never started: State.Running false and
// an empty NetworkSettings.Ports map, so nothing was published.
const stoppedInspectJSON = `{"Id":"abc123","Created":"2026-11-26T12:00:00Z","Name":"blip-x",` +
	`"State":{"Status":"","Running":false,"Paused":false,"Restarting":false},` +
	`"Image":"sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a",` +
	`"Config":{"Labels":{"com.blip.image":"` + imageRef + `","com.blip.searxng":"1000"}},` +
	`"NetworkSettings":{"Ports":{}}}`

// Case 11 — inspect of a stopped container: Running false, HostPort 0 (nothing
// published), and no error.
func TestNerdctlInspectStopped(t *testing.T) {
	fake := startFakeNerdctl(t, nerdctlStep{stdout: stoppedInspectJSON})
	backend := fake.backend(t)

	got, err := backend.Inspect(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("Inspect of a stopped container: %v", err)
	}
	if got.Running {
		t.Fatalf("Running true, want false for State.Running false")
	}
	if got.HostPort != 0 {
		t.Fatalf("HostPort %d, want 0 for an empty NetworkSettings.Ports", got.HostPort)
	}
}

// Case 12 — pull with a nil progress writer: a manifest-unknown failure is an
// error carrying the stderr (not a panic), and a success path returns nil.
func TestNerdctlPullNilProgress(t *testing.T) {
	t.Run("exit 1 carries stderr", func(t *testing.T) {
		const stderr = "Error response from daemon: manifest unknown\n"
		fake := startFakeNerdctl(t, nerdctlStep{stdout: "Pulling\n", stderr: stderr, exit: 1})
		backend := fake.backend(t)

		err := backend.Pull(context.Background(), imageRef, nil)
		if err == nil {
			t.Fatalf("Pull with a nil writer and exit 1 returned nil, want an error carrying %q", stderr)
		}
		if !strings.Contains(err.Error(), strings.TrimSpace(stderr)) {
			t.Fatalf("error %q does not carry the fake's stderr %q", err, stderr)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"pull", imageRef}) {
			t.Fatalf("argv %q, want [pull %s]", argv, imageRef)
		}
	})

	t.Run("success with a nil writer", func(t *testing.T) {
		fake := startFakeNerdctl(t, nerdctlStep{stdout: "Pulling from searxng/searxng\nDigest: sha256:deadbeef\n"})
		backend := fake.backend(t)

		if err := backend.Pull(context.Background(), imageRef, nil); err != nil {
			t.Fatalf("Pull with a nil writer: %v", err)
		}
		if argv := fake.single(t); !reflect.DeepEqual(argv, []string{"pull", imageRef}) {
			t.Fatalf("argv %q, want [pull %s]", argv, imageRef)
		}
	})
}

// Case 13 (M16, architect job 0360 task 1): a create whose Image is the
// immutable repository reference the flow resolved — `repo@sha256:…` — carries
// the docker-CLI no-implicit-pull flag as its own argv pair `--pull never`
// before the image, while the labels still name the selected ref (the
// `:latest` tag, not the digest). The job settles the spelling as the separate
// pair; the image stays the last argument, so nerdctl can never re-resolve the
// mutable tag. Nothing supplies a pull from create's side: the flow's one
// explicit pull is the only fetch.
//
// Measured on nerdctl 2.4.2 (architect job 0360): `repo@sha256:…` is
// inspectable and create accepts `--pull never`. Red against this base, whose
// create argv has no --pull at all and renders the image as passed.
func TestNerdctlCreateImmutableRefPinsNoPull(t *testing.T) {
	const (
		latestRef    = "docker.io/searxng/searxng:latest"
		latestDigest = "sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a"
	)
	immutableRef := "docker.io/searxng/searxng@" + latestDigest

	spec := nerdctlCreateSpec()
	spec.Image = immutableRef
	spec.Labels = map[string]string{
		"com.blip.image":           latestRef,
		"com.blip.searxng":         "1000",
		"com.blip.settings-sha256": strings.Repeat("ab", 32),
	}
	fake := startFakeNerdctl(t, nerdctlStep{stdout: "newid\n"})
	backend := fake.backend(t)

	id, err := backend.Create(context.Background(), spec)
	if err != nil {
		t.Fatalf("Create from the immutable ref: %v", err)
	}
	if id != "newid" {
		t.Fatalf("Create returned id %q, want the fake's stdout line newid", id)
	}

	argv := fake.single(t)
	if len(argv) < 3 || argv[0] != "create" {
		t.Fatalf("argv %q, want a create invocation", argv)
	}
	if got := argv[len(argv)-1]; got != immutableRef {
		t.Fatalf("image argument %q, want the immutable ref %q last, never the mutable tag %q", got, immutableRef, latestRef)
	}
	pullAt := -1
	for i, arg := range argv {
		if arg == "--pull" || strings.HasPrefix(arg, "--pull=") {
			if pullAt >= 0 {
				t.Fatalf("argv %q carries %d --pull flags, want exactly one", argv, 2)
			}
			pullAt = i
		}
	}
	if pullAt < 0 {
		t.Fatalf("argv %q carries no --pull flag; an immutable create must forbid the implicit pull", argv)
	}
	if argv[pullAt] != "--pull" || pullAt+1 >= len(argv) || argv[pullAt+1] != "never" {
		t.Fatalf("argv %q: the no-pull flag is not the separate pair --pull never", argv)
	}

	labels := map[string]string{}
	for i := 3; i < pullAt; i++ {
		if argv[i] != "-l" {
			continue
		}
		key, value, ok := strings.Cut(argv[i+1], "=")
		if !ok {
			t.Fatalf("label %q is not k=v", argv[i+1])
		}
		labels[key] = value
	}
	if !reflect.DeepEqual(labels, spec.Labels) {
		t.Fatalf("labels %v, want every label %v", labels, spec.Labels)
	}
	if got := labels["com.blip.image"]; got != latestRef {
		t.Fatalf("com.blip.image label %q, want the selected ref %q, not the resolved digest", got, latestRef)
	}
	for _, arg := range argv {
		if arg == "--rm" || arg == "--restart" || strings.HasPrefix(arg, "--restart=") {
			t.Fatalf("argv %q carries %q; containers are single-run", argv, arg)
		}
	}
}

// Case 14 (M16 review pin, job 0373): VerifyAlias is the exact-name check the
// default refresh's alias pin needs, reached through the public
// runtime.ImageBackend surface rather than an internal type. Measured on
// nerdctl 2.4.2 (job 0360/0372): `images --no-trunc --format '{{json .}}'`
// prints one JSON Name/Digest element per line, Name the exact local reference
// including `repo@sha256:…`.
//
// The alias is present only when exactly one row's Name equals it exactly,
// that row parses, and its Digest is non-empty and the expected one. A digest
// that appears only under another Name, a duplicated exact Name, a malformed
// JSON line and an exact Name with an empty Digest are all errors; an
// unambiguous exact row succeeds. Green on this base: the validation already
// behaves this way.
func TestNerdctlVerifyAlias(t *testing.T) {
	const (
		alias = "docker.io/searxng/searxng@" + inspectDigest
		// otherDigest is a representative second local target: the digest
		// under some other Name, or a foreign row's own target.
		otherDigest = "sha256:5e6f708192a3b4c5d6e7f8091a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d"
	)
	row := func(name, digest string) string {
		return fmt.Sprintf(`{"Name":%q,"Digest":%q}`, name, digest)
	}
	cases := []struct {
		name    string
		stdout  string
		wantErr bool
	}{
		{
			name:   "exact unambiguous row",
			stdout: row(imageRef, otherDigest) + "\n" + row(alias, inspectDigest) + "\n",
		},
		{
			name:    "no row names the alias though the digest appears elsewhere",
			stdout:  row(imageRef, inspectDigest) + "\n" + row("docker.io/library/alpine:latest", otherDigest) + "\n",
			wantErr: true,
		},
		{
			name:    "duplicate exact name",
			stdout:  row(alias, inspectDigest) + "\n" + row(alias, inspectDigest) + "\n",
			wantErr: true,
		},
		{
			name:    "malformed JSON line",
			stdout:  `{"Name":"` + alias + `","Digest":` + "\n",
			wantErr: true,
		},
		{
			name:    "matching name with empty digest",
			stdout:  row(alias, "") + "\n" + row("docker.io/library/alpine:latest", inspectDigest) + "\n",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := startFakeNerdctl(t, nerdctlStep{stdout: tc.stdout})
			backend := fake.backend(t)
			images, ok := backend.(runtime.ImageBackend)
			if !ok {
				t.Fatalf("the nerdctl backend %T does not expose runtime.ImageBackend", backend)
			}

			err := images.VerifyAlias(context.Background(), alias, inspectDigest)
			if tc.wantErr && err == nil {
				t.Fatalf("VerifyAlias with rows %q returned nil, want an error", tc.stdout)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("VerifyAlias with rows %q: %v", tc.stdout, err)
			}
			want := []string{"images", "--no-trunc", "--format", "{{json .}}"}
			if argv := fake.single(t); !reflect.DeepEqual(argv, want) {
				t.Fatalf("argv %q, want %q", argv, want)
			}
		})
	}
}
