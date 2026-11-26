package runtime

// Fake is the in-memory Backend the instance tests wire instead of a real
// runtime (DESIGN §2). It never dials, never execs and never starts HTTP:
// the test listens on 127.0.0.1:0 itself and hands the port to the Fake
// through the Spec. The zero Fake is ready to use; the call log records
// every operation in order so a test can assert what the flow did (and,
// more often, what it never did).

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
)

// Call is one operation the Fake recorded. Op is the operation name the
// failure injection uses ("list", "inspect", "pull", "create", "start",
// "stop", "remove"); the remaining fields carry that operation's arguments
// (Spec only for create, ID for the id-carrying operations).
type Call struct {
	Op      string
	ID      string
	Image   string
	Key     string
	Value   string
	Seconds int
	Spec    Spec
}

// shortIDLen is the abbreviated id length the docker and nerdctl CLIs list
// and accept: 12 hex characters.
const shortIDLen = 12

// Fake is an in-memory Backend with seeded containers, stateful
// transitions, both port modes, failure injection and a call log.
type Fake struct {
	mu         sync.Mutex
	containers map[string]Container
	env        map[string]map[string]string
	order      []string // ids in seed/create order, so listing is stable
	pending    map[string]int
	pulled     []string
	calls      []Call
	failures   map[string]error
	nextErr    error
	nextID     int
	nextPort   int
	published  int  // the port the next zero-HostPort Create publishes
	shortIDs   bool // ListByLabel answers 12-char prefixes, as `ps -q` does
}

// Name reports "fake", which no real backend uses.
func (f *Fake) Name() string { return "fake" }

// Seed adds a container as if it already existed, e.g. one left behind by a
// crashed run. Labels are the flow's evidence, so seed them explicitly.
func (f *Fake) Seed(container Container) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.init()
	if _, exists := f.containers[container.ID]; !exists {
		f.order = append(f.order, container.ID)
	}
	f.containers[container.ID] = copyContainer(container)
}

// Publish wires the next Create's daemon-picked port to port: a Create with
// a zero Spec.HostPort publishes port on Start instead of the Fake's own
// sequence. It is one-shot — the next zero-HostPort Create resumes the
// sequence. The instance tests use it to hand the flow the loopback port
// their healthz server listens on.
func (f *Fake) Publish(port int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.published = port
}

// ShortIDs chooses the id form ListByLabel answers. Off — the zero Fake, and
// the default every existing pin runs in — is docker's Engine API shape: the
// full id the Fake stores. On is the docker/nerdctl *CLI* shape the
// 2026-11-26 closing smoke measured for nerdctl's `ps -a --filter label=… -q`:
// the 12-char prefix of each id, ids of 12 characters or fewer unchanged. The
// mode changes the wire, not what can be looked up: Inspect resolves either
// form against the stored ids.
func (f *Fake) ShortIDs(enable bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.shortIDs = enable
}

// Fail makes every subsequent op fail with err; Fail(op, nil) clears the
// injection. Op is a Call.Op name.
func (f *Fake) Fail(op string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.init()
	if err == nil {
		delete(f.failures, op)
		return
	}
	f.failures[op] = err
}

// FailNext makes the next operation, whatever it is, fail with err. The
// injection is consumed by that call.
func (f *Fake) FailNext(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextErr = err
}

// Calls returns the operations recorded so far, in order.
func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Call(nil), f.calls...)
}

// Pulled returns the image refs pulled so far, in order.
func (f *Fake) Pulled() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.pulled...)
}

// Env returns a copy of the environment a container was created with, or
// nil for an unknown id.
func (f *Fake) Env(id string) map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	env, ok := f.env[id]
	if !ok {
		return nil
	}
	out := make(map[string]string, len(env))
	for key, value := range env {
		out[key] = value
	}
	return out
}

// ListByLabel returns the ids of the containers whose labels carry
// key=value, in seed/create order.
func (f *Fake) ListByLabel(_ context.Context, key, value string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "list", Key: key, Value: value}); err != nil {
		return nil, err
	}
	var ids []string
	for _, id := range f.order {
		if f.containers[id].Labels[key] == value {
			ids = append(ids, f.listedID(id))
		}
	}
	return ids, nil
}

// Inspect returns the container, or an error wrapping NotFound for an unknown
// id. An id that is not an exact key is resolved by unique prefix match
// against the stored ids, in either direction — the argument a prefix of a
// stored id, or a stored id a prefix of the argument — the way the docker and
// nerdctl CLIs accept abbreviated ids. Exact match wins first; an ambiguous or
// non-matching id is NotFound.
func (f *Fake) Inspect(_ context.Context, id string) (Container, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "inspect", ID: id}); err != nil {
		return Container{}, err
	}
	container, ok := f.containers[id]
	if !ok {
		resolved, found := f.resolvePrefix(id)
		if !found {
			return Container{}, f.notFound("inspect", id)
		}
		container = f.containers[resolved]
	}
	return copyContainer(container), nil
}

// listedID is the id ListByLabel answers: the stored id, or its 12-char prefix
// in the short-id listing mode. The caller holds f.mu.
func (f *Fake) listedID(id string) string {
	if !f.shortIDs || len(id) <= shortIDLen {
		return id
	}
	return id[:shortIDLen]
}

// resolvePrefix is the unique prefix match Inspect falls back to, in either
// direction. The caller holds f.mu and has already tried the exact key. An
// empty id matches nothing and two candidates are ambiguous, so both stay
// NotFound.
func (f *Fake) resolvePrefix(id string) (string, bool) {
	if id == "" {
		return "", false
	}
	match := ""
	for _, stored := range f.order {
		if !strings.HasPrefix(stored, id) && !strings.HasPrefix(id, stored) {
			continue
		}
		if match != "" {
			return "", false
		}
		match = stored
	}
	return match, match != ""
}

// Pull records the ref, reports success and writes a progress line to the
// writer, so the instance flow's pull progress (task 3 pins it on stderr) is
// observable through the Fake. A nil writer is fine.
func (f *Fake) Pull(_ context.Context, image string, progress io.Writer) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "pull", Image: image}); err != nil {
		return err
	}
	f.pulled = append(f.pulled, image)
	if progress != nil {
		if _, err := fmt.Fprintf(progress, "Pulling %s\n", image); err != nil {
			return fmt.Errorf("fake: pull %s: write progress: %w", image, err)
		}
	}
	return nil
}

// Create adds a stopped container and returns its generated id. A zero
// Spec.HostPort is assigned a port now and published on Start; a nonzero
// one is used as given. A name another container still holds is a conflict,
// the way docker and podman answer POST /containers/create with a 409: a
// create that runs before the old container's Remove fails here too, and a
// removed container's name is free again.
func (f *Fake) Create(_ context.Context, spec Spec) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "create", Spec: spec}); err != nil {
		return "", err
	}
	f.init()

	if err := f.nameConflict(spec.Name); err != nil {
		return "", err
	}

	id := fmt.Sprintf("fake-%d", f.nextID+1)
	for {
		if _, taken := f.containers[id]; !taken {
			break
		}
		f.nextID++
		id = fmt.Sprintf("fake-%d", f.nextID+1)
	}
	f.nextID++

	container := Container{
		ID:       id,
		Name:     spec.Name,
		Image:    spec.Image,
		Labels:   spec.Labels,
		Running:  false,
		HostPort: spec.HostPort,
	}
	if spec.HostPort == 0 {
		if f.published != 0 {
			f.pending[id] = f.published
			f.published = 0
		} else {
			f.nextPort++
			f.pending[id] = 32768 + f.nextPort - 1
		}
	}
	f.containers[id] = copyContainer(container)
	f.order = append(f.order, id)
	if len(spec.Env) > 0 {
		env := make(map[string]string, len(spec.Env))
		for key, value := range spec.Env {
			env[key] = value
		}
		f.env[id] = env
	}
	return id, nil
}

// Start marks the container running and publishes the port the Fake
// assigned in the daemon-picks mode.
func (f *Fake) Start(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "start", ID: id}); err != nil {
		return err
	}
	container, ok := f.containers[id]
	if !ok {
		return f.notFound("start", id)
	}
	container.Running = true
	if port, ok := f.pending[id]; ok {
		container.HostPort = port
		delete(f.pending, id)
	}
	f.containers[id] = container
	return nil
}

// Stop marks the container stopped.
func (f *Fake) Stop(_ context.Context, id string, seconds int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "stop", ID: id, Seconds: seconds}); err != nil {
		return err
	}
	container, ok := f.containers[id]
	if !ok {
		return f.notFound("stop", id)
	}
	container.Running = false
	f.containers[id] = container
	return nil
}

// Remove deletes the container; an unknown id wraps NotFound.
func (f *Fake) Remove(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "remove", ID: id}); err != nil {
		return err
	}
	if _, ok := f.containers[id]; !ok {
		return f.notFound("remove", id)
	}
	delete(f.containers, id)
	delete(f.env, id)
	delete(f.pending, id)
	for i, existing := range f.order {
		if existing == id {
			f.order = append(f.order[:i], f.order[i+1:]...)
			break
		}
	}
	return nil
}

// record logs the call and returns the injected failure, if any. The caller
// holds f.mu. Injections are checked after the call is logged, so a test
// still sees the operation that failed.
func (f *Fake) record(call Call) error {
	f.calls = append(f.calls, call)
	if err := f.failures[call.Op]; err != nil {
		return err
	}
	if f.nextErr != nil {
		err := f.nextErr
		f.nextErr = nil
		return err
	}
	return nil
}

// notFound is the Fake's NotFound error for op. The caller holds f.mu.
func (f *Fake) notFound(op, id string) error {
	return fmt.Errorf("fake: %s %s: %w", op, id, NotFound)
}

// nameConflict is the Fake's 409-shaped answer when a container still holds
// name. The caller holds f.mu. An empty name is unnamed here as it is on a
// daemon, so it never conflicts.
func (f *Fake) nameConflict(name string) error {
	if name == "" {
		return nil
	}
	for _, id := range f.order {
		if f.containers[id].Name == name {
			return fmt.Errorf("fake: create %s: engine status 409: container name %q is already in use", name, name)
		}
	}
	return nil
}

// init lazily creates the Fake's maps, so the zero Fake is usable.
func (f *Fake) init() {
	if f.containers == nil {
		f.containers = make(map[string]Container)
		f.env = make(map[string]map[string]string)
		f.pending = make(map[string]int)
		f.failures = make(map[string]error)
	}
}

// copyContainer returns container with its label map copied, so neither the
// Fake's state nor the caller's leaks into the other.
func copyContainer(container Container) Container {
	if container.Labels == nil {
		return container
	}
	labels := make(map[string]string, len(container.Labels))
	for key, value := range container.Labels {
		labels[key] = value
	}
	container.Labels = labels
	return container
}
