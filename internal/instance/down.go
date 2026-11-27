// `blip instance down` (DESIGN §9): the universal cleaner. It holds the same
// blocking instance lock as `up`, reads the state record best-effort, stops
// and removes the container it names, deletes the record and then always
// sweeps every container carrying the owner label, so a crashed run leaves
// nothing behind. "Already gone" is success at every step.

package instance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"

	"github.com/encador/blip/internal/runtime"
	"github.com/encador/blip/internal/state"
)

// DownOptions is `blip instance down`'s input. Backend nil means Detect picks
// one in §9's order; Runtime filters that detection (empty means auto).
type DownOptions struct {
	Runtime string
	Backend runtime.Backend
}

// Down stops and removes the local instance, deletes its state record and
// sweeps labelled leftovers, returning the process exit code. stdout stays
// empty; one plain-text line per mutation goes to stderr, in `up`'s wording.
func Down(ctx context.Context, opts DownOptions, stdout, stderr io.Writer) int {
	if !validRuntime(opts.Runtime) {
		return failAs(stderr, exitUsage, codeInvalidFlag, fmt.Sprintf("unknown runtime %q (want auto, docker, podman or nerdctl)", opts.Runtime))
	}

	lock, err := acquireLock()
	if err != nil {
		return failAs(stderr, exitFailure, codeRuntimeError, err.Error())
	}
	defer func() { _ = lock.Unlock() }()

	backend := opts.Backend
	if backend == nil {
		backend, err = runtime.Detect(ctx, opts.Runtime)
		if err != nil {
			return failAs(stderr, exitFailure, codeNoRuntime, err.Error())
		}
	}

	statePath, err := state.DefaultPath()
	if err != nil {
		return failAs(stderr, exitFailure, codeRuntimeError, err.Error())
	}

	f := &downFlow{flow: &flow{
		ctx:       ctx,
		backend:   backend,
		owner:     strconv.Itoa(os.Getuid()),
		statePath: statePath,
		stderr:    stderr,
	}}
	return f.run()
}

// downFlow is one Down run. It embeds Up's flow for the shared backend, owner,
// state path and stderr, and uses only the fields the cleaner needs.
type downFlow struct {
	*flow
}

// stopAndRemoveBestEffort is §9's stop-then-remove for one container, with
// down's best-effort contract: a failed stop does not skip the remove, and the
// first failure is returned only after both were attempted. The 5 s timeout,
// the NotFound tolerance and the plain-text action lines are the ones
// f.stopAndRemove uses; Up's helper itself is left untouched, because its call
// sites abort the whole flow rather than sweeping on.
func (f *downFlow) stopAndRemoveBestEffort(id string) *failure {
	var first *failure
	if err := f.backend.Stop(f.ctx, id, stopTimeout); err != nil {
		if !errors.Is(err, runtime.NotFound) {
			first = &failure{exitFailure, codeRuntimeError, fmt.Sprintf("stop container %s: %v", id, err)}
		}
	} else {
		fmt.Fprintf(f.stderr, "blip: stopped container %s\n", id)
	}
	if err := f.backend.Remove(f.ctx, id); err != nil {
		if !errors.Is(err, runtime.NotFound) && first == nil {
			first = &failure{exitFailure, codeRuntimeError, fmt.Sprintf("remove container %s: %v", id, err)}
		}
	} else {
		fmt.Fprintf(f.stderr, "blip: removed container %s\n", id)
	}
	return first
}

// run is §9's down sequence: the recorded container, the state file, then the
// label sweep. The state read is best-effort and "already gone" is success
// everywhere, because down is the cleaner of last resort.
//
// Every step is attempted even when an earlier one fails: a failure on the
// recorded container must not strand its record or the labelled leftovers, and
// a failure on one labelled container must not skip the rest. The first
// failure is remembered and reported once, after everything has been tried.
func (f *downFlow) run() int {
	var first *failure

	// A malformed, incomplete or unreadable record must not stop the cleanup
	// it exists to describe: every read or parse error is ignored here.
	if inst, err := state.Load(f.statePath); err == nil && inst.ContainerID != "" {
		if fail := f.stopAndRemoveBestEffort(inst.ContainerID); fail != nil && first == nil {
			first = fail
		}
	}

	// The record goes regardless of what the read found; an already-absent
	// file is not a failure, any other remove failure is.
	if err := os.Remove(f.statePath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		if first == nil {
			first = &failure{exitFailure, codeRuntimeError, fmt.Sprintf("remove %s: %v", f.statePath, err)}
		}
	}

	// The sweep always runs, even without a record: a crashed run may have
	// left a labelled container behind, and that is what the label is for.
	labelled, err := f.backend.ListByLabel(f.ctx, ownerLabel, f.owner)
	if err != nil {
		if first == nil {
			first = &failure{exitFailure, codeRuntimeError, fmt.Sprintf("list containers labelled %s=%s: %v", ownerLabel, f.owner, err)}
		}
	} else {
		for _, id := range labelled {
			if fail := f.stopAndRemoveBestEffort(id); fail != nil && first == nil {
				first = fail
			}
		}
	}

	if first != nil {
		return first.render(f.stderr)
	}
	return exitOK
}
