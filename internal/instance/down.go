// `blip instance down` (DESIGN §9): the attributable cleaner. It holds the
// same fail-fast directory lock as `up`, removes only current-user
// Blip-labelled containers with `rm --volumes`, deletes Blip-generated files
// and keeps the locked directory itself. "Already gone" is success at every
// step; the first real failure is reported once after every safe step was
// attempted.

package instance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
)

// DownOptions is `blip instance down`'s input. Backend nil means Detect finds
// the managed runtime (nerdctl in PATH).
type DownOptions struct {
	Backend runtime.Backend
}

// Down stops and removes the managed instance's owned containers, removes
// Blip-generated state files and emits one plain-text summary on complete
// success. On failure stdout stays empty and stderr carries the first failure
// once. The managed directory remains in place with its inode untouched.
func Down(ctx context.Context, opts DownOptions, stdout, stderr io.Writer) int {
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
	var detectErr error
	if backend == nil {
		backend, detectErr = runtime.Detect()
	}

	f := downFlow{
		ctx:       ctx,
		backend:   backend,
		owner:     strconv.Itoa(os.Getuid()),
		statePath: statePath,
	}
	if detectErr != nil {
		f.first = &failure{exitFailure, codeNoRuntime, detectErr.Error()}
	} else {
		f.removeContainers()
	}
	// File cleanup is safe even when runtime operations fail or never ran.
	f.removeGeneratedFiles()

	if f.first != nil {
		code := f.first.render(stderr)
		for _, warning := range f.laterWarnings {
			fmt.Fprintf(stderr, "blip: %s\n", warning)
		}
		return code
	}
	fmt.Fprint(stdout, downFormat)
	return exitOK
}

type downFlow struct {
	ctx           context.Context
	backend       runtime.Backend
	owner         string
	statePath     string
	first         *failure
	laterWarnings []string
}

func (f *downFlow) remember(format string, args ...any) {
	if f.first == nil {
		f.first = &failure{exitFailure, codeRuntimeError, fmt.Sprintf(format, args...)}
	}
}

func (f *downFlow) removeContainers() {
	// The recorded container is an independent cleanup opportunity even if
	// listing fails. The record suggests an ID but never confers ownership.
	attempted := make(map[string]bool)
	if inst, err := loadManagedRecord(f.statePath); err == nil && inst.ContainerID != "" {
		f.removeOwned(inst.ContainerID, attempted)
	}
	labelled, err := f.backend.ListByLabel(f.ctx, ownerLabel, f.owner)
	if err != nil {
		f.remember("list containers labelled %s=%s: %v", ownerLabel, f.owner, err)
		return
	}
	for _, id := range labelled {
		f.removeOwned(id, attempted)
	}
}

func (f *downFlow) removeOwned(id string, attempted map[string]bool) {
	// Inspect to verify ownership and resolve short IDs before mutation.
	container, err := f.backend.Inspect(f.ctx, id)
	if err != nil {
		if !errors.Is(err, runtime.NotFound) {
			f.remember("inspect container %s: %v", id, err)
		}
		return
	}
	if container.Labels[ownerLabel] != f.owner {
		return
	}
	if container.ID == "" || !sameContainer(id, container.ID) {
		f.remember("cannot verify container %s: runtime returned ID %q", id, container.ID)
		return
	}
	id = container.ID
	if attempted[id] {
		return
	}
	attempted[id] = true
	if err := f.backend.Stop(f.ctx, id, stopTimeout); err != nil && !errors.Is(err, runtime.NotFound) {
		f.remember("stop container %s: %v", id, err)
	}
	if err := f.backend.Remove(f.ctx, id); err != nil && !errors.Is(err, runtime.NotFound) {
		var warning *runtime.VolumeWarningError
		if errors.As(err, &warning) {
			message := fmt.Sprintf("container %s was removed but its anonymous volumes were not: %s", id, warning.Detail)
			if f.first == nil {
				f.remember("%s", message)
			} else {
				f.laterWarnings = append(f.laterWarnings, message)
			}
			return
		}
		f.remember("remove container %s: %v", id, err)
	}
}

// removeGeneratedFiles deletes instance.json, settings.yml and stale atomic
// save temporaries matching the state package's `.instance-<digits>.json`
// names. Unrelated files stay, the directory stays, and every removal is
// attempted even after an earlier one failed.
func (f *downFlow) removeGeneratedFiles() {
	remove := func(path string) {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			f.remember("remove %s: %v", path, err)
		}
	}
	dir := filepath.Dir(f.statePath)
	remove(f.statePath)
	remove(filepath.Join(dir, settingsFileName))
	entries, err := os.ReadDir(dir)
	if err != nil {
		f.remember("read %s: %v", dir, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() && generatedStateTemp(entry.Name()) {
			remove(filepath.Join(dir, entry.Name()))
		}
	}
}

// generatedStateTemp reports whether name is one of state.Save's atomic
// temporaries: `.instance-<digits>.json`. A look-alike such as
// `.instance-ab.json` is unrelated and stays.
func generatedStateTemp(name string) bool {
	if !strings.HasPrefix(name, ".instance-") || !strings.HasSuffix(name, ".json") {
		return false
	}
	digits := strings.TrimSuffix(strings.TrimPrefix(name, ".instance-"), ".json")
	if digits == "" {
		return false
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
