package runtime

// Fake is the in-memory Backend the instance tests wire instead of a real
// runtime (DESIGN §2). It never dials, never execs and never starts HTTP:
// the test listens on 127.0.0.1:0 itself and hands the port to the Fake
// through the Spec. The zero Fake is ready to use; the call log records
// every operation in order so a test can assert what the flow did (and,
// more often, what it never did).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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

// shortIDLen is the abbreviated id length nerdctl's CLI lists and accepts:
// 12 hex characters.
const shortIDLen = 12

// Fake is an in-memory Backend with seeded containers, stateful
// transitions, both port modes, failure injection and a call log.
type Fake struct {
	mu         sync.Mutex
	containers map[string]Container
	env        map[string]map[string]string
	images     map[string]string // ref -> local repository target digest
	order      []string          // ids in seed/create order, so listing is stable
	pending    map[string]int
	pulled     []string
	calls      []Call
	failures   map[string]error
	nextErr    error
	nextID     int
	nextPort   int
	published  int // the port the next zero-HostPort Create publishes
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
	if container.ImageDigest == "" && container.Image != "" {
		container.ImageDigest = f.knownDigest(container.Image)
	}
	f.containers[container.ID] = copyContainer(container)
}

// Publish wires the port the next zero-HostPort Create publishes to port,
// instead of the Fake's own sequence. It is one-shot — the next zero-HostPort
// Create resumes the sequence. The instance tests use it to hand the flow the
// loopback port their healthz server listens on.
func (f *Fake) Publish(port int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.published = port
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
// key=value, in seed/create order, in nerdctl's listing wire: the 12-char
// prefix of each id, ids of 12 characters or fewer unchanged. That is the
// shape the 2026-11-26 closing smoke measured for
// `nerdctl ps -a --filter label=… -q`, and the only managed backend's wire.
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
// id. The id is resolved by lookup: an exact key wins, otherwise a unique
// prefix match against the stored ids, in either direction — the way nerdctl
// accepts abbreviated ids. An ambiguous or non-matching id is NotFound.
func (f *Fake) Inspect(_ context.Context, id string) (Container, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "inspect", ID: id}); err != nil {
		return Container{}, err
	}
	stored, ok := f.lookup(id)
	if !ok {
		return Container{}, f.notFound("inspect", id)
	}
	return copyContainer(f.containers[stored]), nil
}

// listedID is the id ListByLabel answers: the stored id's 12-char prefix, as
// nerdctl's `ps -q` lists it, with ids of 12 characters or fewer unchanged.
// The caller holds f.mu.
func (f *Fake) listedID(id string) string {
	if len(id) <= shortIDLen {
		return id
	}
	return id[:shortIDLen]
}

// lookup resolves id to a stored key: an exact key first, then the unique
// prefix match nerdctl's CLI accepts for every operation. The caller holds
// f.mu.
func (f *Fake) lookup(id string) (string, bool) {
	if _, ok := f.containers[id]; ok {
		return id, true
	}
	return f.resolvePrefix(id)
}

// resolvePrefix is the unique prefix match lookup falls back to, in either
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
// observable through the Fake. A nil writer is fine. The pulled ref gains a
// stable local target digest, the value ResolveDigest answers afterwards.
func (f *Fake) Pull(_ context.Context, image string, progress io.Writer) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "pull", Image: image}); err != nil {
		return err
	}
	f.init()
	f.pulled = append(f.pulled, image)
	if _, ok := f.images[image]; !ok {
		f.images[image] = fakeDigestOf(image)
	}
	if progress != nil {
		if _, err := fmt.Fprintf(progress, "Pulling %s\n", image); err != nil {
			return fmt.Errorf("fake: pull %s: write progress: %w", image, err)
		}
	}
	return nil
}

// ResolveDigest returns the stored local repository target digest for ref. A
// ref that already names a digest resolves to exactly that digest (nerdctl's
// native answer); otherwise only a ref the local store actually holds — one an
// earlier Pull or Tag recorded — resolves. An unknown ref is NotFound, the
// same way the real store refuses it, instead of inventing an identity.
func (f *Fake) ResolveDigest(_ context.Context, ref string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "image", Image: ref}); err != nil {
		return "", err
	}
	f.init()
	if digest, ok := f.images[ref]; ok {
		return digest, nil
	}
	if _, digest, ok := strings.Cut(ref, "@sha256:"); ok {
		return "sha256:" + digest, nil
	}
	return "", f.notFound("image", ref)
}

// Tag registers target as a local alias of source, as nerdctl's tag does: the
// exact target ref is what the alias verification looks up, and it resolves to
// the source's stored local target digest.
func (f *Fake) Tag(_ context.Context, source, target string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "tag", Image: source}); err != nil {
		return err
	}
	f.init()
	sourceDigest, ok := f.images[source]
	if !ok {
		return f.notFound("tag", source)
	}
	f.images[target] = sourceDigest
	return nil
}

// VerifyAlias checks the exact local alias by its full name: only a ref a Tag
// or Pull actually stored answers at all, and it must resolve to digest. An
// absent or mismatched alias is an error, never a derived stand-in identity.
func (f *Fake) VerifyAlias(_ context.Context, alias, digest string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "verify", Image: alias}); err != nil {
		return err
	}
	f.init()
	stored, ok := f.images[alias]
	if !ok {
		return f.notFound("image", alias)
	}
	if stored != digest {
		return fmt.Errorf("fake: image %s resolves to %s, not %s", alias, stored, digest)
	}
	return nil
}

// Create adds a stopped container and returns its generated id. A zero
// Spec.HostPort is assigned a port now and published on Start; a nonzero
// one is used as given. A name another container still holds is a conflict,
// the way a runtime answers a duplicate create with a 409: a create that runs
// before the old container's Remove fails here too, and a removed container's
// name is free again.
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
		ID:          id,
		Name:        spec.Name,
		Image:       spec.Image,
		ImageDigest: f.knownDigest(spec.Image),
		Labels:      spec.Labels,
		Running:     false,
		HostPort:    spec.HostPort,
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
// assigned for a zero HostPort. Like Inspect it takes the abbreviated id
// nerdctl's CLI accepts: an exact key first, then a unique prefix match, so
// the 12-char id `ps -q` lists names the stored container. An ambiguous or
// non-matching id wraps NotFound. The call log keeps the id the caller
// passed.
func (f *Fake) Start(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "start", ID: id}); err != nil {
		return err
	}
	stored, ok := f.lookup(id)
	if !ok {
		return f.notFound("start", id)
	}
	container := f.containers[stored]
	container.Running = true
	if port, ok := f.pending[stored]; ok {
		container.HostPort = port
		delete(f.pending, stored)
	}
	f.containers[stored] = container
	return nil
}

// Stop marks the container stopped. The id may be abbreviated as it may be on
// nerdctl's CLI — an exact key first, then a unique prefix match — and the
// stored container is the one mutated. An ambiguous or non-matching id wraps
// NotFound. The call log keeps the id the caller passed.
func (f *Fake) Stop(_ context.Context, id string, seconds int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "stop", ID: id, Seconds: seconds}); err != nil {
		return err
	}
	stored, ok := f.lookup(id)
	if !ok {
		return f.notFound("stop", id)
	}
	container := f.containers[stored]
	container.Running = false
	f.containers[stored] = container
	return nil
}

// Remove deletes the container the id resolves to: nerdctl's CLI accepts an
// abbreviated id, so an exact key first, then a unique prefix match, and the
// stored container and its bookkeeping are what go. An ambiguous or
// non-matching id wraps NotFound. The call log keeps the id the caller
// passed.
func (f *Fake) Remove(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.record(Call{Op: "remove", ID: id}); err != nil {
		return err
	}
	stored, ok := f.lookup(id)
	if !ok {
		return f.notFound("remove", id)
	}
	delete(f.containers, stored)
	delete(f.env, stored)
	delete(f.pending, stored)
	for i, existing := range f.order {
		if existing == stored {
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
		f.images = make(map[string]string)
		f.pending = make(map[string]int)
		f.failures = make(map[string]error)
	}
}

// knownDigest is ref's local target digest: its own digest when the ref names
// one, otherwise the identity Pull recorded, or a stable digest derived from
// the ref. The caller holds f.mu and has called init.
func (f *Fake) knownDigest(ref string) string {
	if _, digest, ok := strings.Cut(ref, "@sha256:"); ok {
		return "sha256:" + digest
	}
	if digest, ok := f.images[ref]; ok {
		return digest
	}
	return fakeDigestOf(ref)
}

// fakeDigestOf is the stable local identity the Fake gives a ref: a canonical
// sha256 digest of the ref, never pull progress text or a config id.
func fakeDigestOf(ref string) string {
	sum := sha256.Sum256([]byte(ref))
	return "sha256:" + hex.EncodeToString(sum[:])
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
