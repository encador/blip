---
agent: architect
milestone: M21
files:
  - AGENTS.md
  - DESIGN.md
  - DECISIONS.md
  - PLAN.md
  - internal/instance/instance.go
  - internal/instance/down.go
  - internal/instance/instance_test.go
  - internal/runtime/nerdctl.go
  - internal/runtime/nerdctl_test.go
  - internal/cli/cli.go
  - internal/cli/search.go
  - internal/cli/doctor.go
  - internal/cli/help.go
  - internal/cli/cli_test.go
  - internal/cli/config_test.go
  - internal/cli/search_test.go
  - internal/cli/doctor_test.go
  - internal/cli/instance_test.go
  - internal/config/config.go
  - internal/config/config_test.go
  - internal/state/state.go
  - internal/state/state_test.go
---

## Why

Make managed teardown and creation explicit. `down` leaves a clean slate
for Blip-owned SearXNG resources while retaining the image cache and the
empty managed state directory. `up` creates only from a clean instance state,
reports healthy reuse, and never silently replaces a container. Both commands
report normal lifecycle status once on stdout, without a separate URL-only or
script mode. Clients using the managed URL refuse invalid state rather than
sending work to it. Flag/env URLs are
user-managed by source (even if the string equals the managed URL); their
custom settings and containers are outside this policy.

This unstarted revision supersedes the output-only draft for M21. At
`da941a8`, the instance flow can replace a running container on disagreement,
search trusts the recorded URL without checking the container, and down
retains `settings.yml` and uses plain `nerdctl rm`. nerdctl 2.4.2 supports
per-container anonymous-volume deletion: its `RemoveContainer` implementation
uses the container's recorded anonymous-volume list, not a volume prune.
M17 still governs image identity, tag pulls, and caching. Separately,
`task check` already implements the acceptance gate, but agent instructions
still direct agents to type out the equivalent Go command chain.

## Do

Before execution, reconcile this draft with HEAD. The draft-stage changes
in `PLAN.md` record the proposal, and the `AGENTS.md` gate-timing clarification
applies independently; neither authorizes dispatch. Keep the current gate
invocation until Task 3.

On explicit execution of 0399, open M21 in `PLAN.md` and move the two
managed-instance issues and the `task check` issue into its scope. Update
the affected `DESIGN.md` sections (§2–6, §8–11 as applicable) and append the
corresponding decision before dispatch. Dispatch three tasks in order.

### Task 1 — Make the managed instance lifecycle explicit

**One directory and a fail-fast lock.** All managed Blip files live under
`~/.local/state/blip/`, where the home comes from the OS account for the same
UID used in the ownership label. Do not derive it from `$HOME`,
`XDG_STATE_HOME`, `XDG_RUNTIME_DIR`, or `$TMPDIR`, and do not fall back to
an environment-selected directory if account lookup fails. There is no
migration or automatic cleanup of old paths in this milestone. `up` and
`down` create the managed directory at 0700 if needed and take one nonblocking
exclusive lock on the **directory itself**, using the existing `gofrs/flock`
library with a read-only open and no create flag for the lock target. Never
create or unlink a separate `instance.lock` file. Keep the directory in place
and hold its lock through the last managed operation, then release it. If
busy, promptly return one JSON `runtime_error` on stderr (exit 4) naming
the contention, with empty stdout, no progress lines, no runtime operations
and no writes to managed files. No polling or waiting; other
lock failures likewise stay exit 4. Managed clients read from the same fixed
path but never create or lock the directory. Tests use temporary account-home
fixtures via a test seam, not a new production environment override; the Go
gate must not read or change the real account's managed instance files.

**Managed state and `up`.** Keep ownership checks, canonical published
loopback URL, no adoption, existing state schema, readiness policy, and
single-run containers. Cold create requires no record
and no current-user Blip-labelled container. Any present but unusable record,
record pointing at a gone container, additional or mismatched containers, or
container without a record is invalid; do not repair it. Preserve short-ID
handling and do not let a current-user label on a different container satisfy
the recorded ID. Require a running container, matching embedded settings
hash label and on-disk `settings.yml` bytes, and matching recorded image ref
and image label. `up` also compares to its selected ref and waits for direct
2xx readiness on a structurally valid running instance, using the existing
bounded poll. When readiness fails without caller cancellation, report it as
invalid and do not replace. Retain `adopt_refused` (5) for a labelled container
without a record and use `state_mismatch` (5) for other confirmed invalid
state in `up`; both say what is wrong and tell the caller to run
`blip instance down` then `blip instance up`. Actual runtime or caller
cancellation failures retain exit 4. Refusals do not pull, stop, remove,
create, restart, repair state, or modify settings.

After a clean `down`, cold `up` provisions the embedded settings at 0644,
pulls `docker.io/searxng/searxng:latest` (or the exact explicit `--image` ref)
using nerdctl's cache as usual, creates with a fresh secret, checks readiness,
and saves the record before reporting success. Keep existing cleanup for the
new container on a failed start, not for an old container. No digest resolution,
image alias creation, cached-image fallback on failed pull, or refresh check
on healthy reuse; no new flags. Cold `up` emits a plain-text starting line
before provisioning or pulling, then a started summary only after readiness
and save. Reuse emits one already-running summary (no starting or started
claim). Both summaries give the ready URL, backend name, container ID, and
selected image ref. Never emit a bare URL line. A failed cold `up` may already
have printed the starting line, but never emits a success summary. Retain
useful runtime error text and the existing warning if the new container could
not be cleaned up.

**`down`.** With the same lock, stop and remove all current-user
Blip-labelled containers, including stopped and unrecorded ones. A state
record by itself is not authority to delete: verify the owner label before
mutating a recorded ID, and attempt the label sweep even if the record or
recorded operation failed. A container named by malformed, foreign, or stale
state is never touched without that label. Use nerdctl's per-container
`rm --volumes` for Blip removals (also on a failed cold start); it removes
associated anonymous volumes, not named volumes or image cache. Do not
suppress a nerdctl warning that its anonymous-volume removal failed or present
it as clean success. Do not force-remove, prune, delete old orphaned volumes
of unknown ownership, or traverse nerdctl's storage. Remove `instance.json`,
`settings.yml`, and stale atomic-save temporary files matching the state
package's generated `.instance-<digits>.json` names in Blip's state directory.
Keep the locked state directory itself and any unrelated files; if it held
only Blip-generated files, successful `down` leaves it empty. Never remove
or replace the directory: a concurrent attempt may already have opened its
old inode even though lock acquisition does not wait. Keep down best-effort:
attempt every safe step (including file cleanup when the runtime is missing
or unavailable), tolerate already gone, and report the first failure as one
JSON error. A later runtime warning about anonymous volumes still names the
incomplete cleanup, without duplicating a diagnostic already in the JSON
error. Replace per-container operation notices with one final plain-text
outcome on complete success, also truthful when there was nothing to do
(e.g. `Managed SearXNG is down; image cache retained`). On failure there is
no success line and stdout remains empty.

**Lifecycle output.** Emit all normal `up` and `down` text on stdout, with
one format whether shown in a terminal, redirected, piped, or captured by
an agent. No terminal detection, script output mode, or duplicate notices.
Stderr is for one existing JSON error on failure plus relevant warnings;
never expose raw pull chatter or low-level operation notices. Keep each
status on one line. Do not change data-command output formats.

Update composed help to show the explicit refresh, plain-text lifecycle
status, fixed managed state path and cleanup scope. Remove the managed
`SEARXNG_URL=$(blip instance up)` example and its URL-only claim. Preserve
byte-identity across instance help spellings and top-level embedding.
Keep the request and diagnosis behavior of `search` and `doctor` unchanged
in this task, apart from the fixed state path; Task 2 adds the validation.

Source scope: `internal/instance/{instance,down}.go`,
`internal/runtime/nerdctl.go`, `internal/cli/help.go`, and
`internal/state/state.go` for the fixed path and test isolation. Test scope:
`internal/instance/instance_test.go`, `internal/runtime/nerdctl_test.go`,
`internal/cli/instance_test.go`, and `internal/state/state_test.go`;
`internal/cli/{cli,config,search,doctor}_test.go` and
`internal/config/config_test.go` for fixed-path fixture migration only.
Reuse the existing public-flow and CLI fixtures.

| Fixture and action | Expected |
| --- | --- |
| No record and no labelled container; inert nerdctl with distinct stdout/stderr pull markers; ready endpoint. Run `up` with the default, and with an explicit digest in another row. | One pull and create from the exact ref; settings are embedded bytes at 0644, a fresh secret is used, and state contains the ready URL and actual new ID/backend/ref. Captured stdout contains starting then started with all four details, no bare URL or raw/per-operation notices; stderr is empty. Repeat yields only one already-running summary on stdout with the same details, no pull/mutation or file rewrite. A changed upstream digest for the same tag does not matter. |
| Recorded and labelled container is stopped (including no published port), settings label differs, settings bytes are changed or missing, image label and record disagree, or URL/owner/backend/ID disagrees; cover unreadable/malformed state, stale state and additional or orphan labels. Run `up`. Also request a different `--image` for a healthy recorded container. | Exit 5 and refresh instructions with the specified error code. No HTTP for structural refusal, no runtime or file mutation. |
| Running structurally valid container does not return direct readiness; use a bounded fixture. Also fail the cold pull, and fail after create in rows with cleanup success and cleanup failure, including a state-save failure after readiness. | Existing running container is not touched; `up` returns the invalid-state hint when readiness fails. Failed cold path has only the starting status on stdout, one existing JSON failure with runtime detail on stderr, and only an attributable cleanup warning after it when needed. |
| Resolve the same UID in two invocations with different `HOME`, `XDG_STATE_HOME`, `XDG_RUNTIME_DIR`, and `TMPDIR`, using a disposable account-home fixture. Hold an exclusive lock on its Blip directory and invoke `up` and `down` separately with a short watchdog, then release it. | Both use the same fixed path; both contenders exit 4 promptly with one contention error, empty stdout, zero runtime calls and unchanged files. A subsequent uncontended command acquires the lock. Account lookup failure does not select an environment path. No lockfile is created. |
| `down` with recorded/leftover containers, stopped and running, associated anonymous volumes, generated files, another user's labelled container and an unlabelled container; include a record pointing at an unowned ID, malformed/stale record, unrelated files in a separate row, and a second `down`. | Only owned containers and associated anonymous volumes and named Blip artifacts are removed; no runtime pruning, unrelated volume/file removal or image/alias change. The same state-directory inode remains, empty when it held only generated files, with no `instance.lock`. One final text summary on stdout, no individual runtime notices, and empty stderr on complete/repeated cleanup. |
| `down` with a stop/remove/list failure, runtime missing, file removal failure or an anonymous-volume failure warning after container removal. | Exit 4, first failure once, still attempt all other safe operations, empty stdout. Preserve unowned resources and identify an anonymous-volume failure even when nerdctl returns zero. |
| Run all instance help spellings and top-level help with no runtime present. | Success with empty stderr, identical instance section, byte-embedded at top level; describes explicit refresh, scope and streams, no blanket cleanup claim or managed env example. |

### Task 2 — Validate managed clients before requests

Preserve precedence: `--url` > `BLIP_SEARXNG_URL` > `SEARXNG_URL` > managed
state. If a flag or env wins, do not inspect/list containers, compare settings,
or create/remove local files, even for an exact URL match. Keep doctor's
existing file-only diagnostic of local state when a user-managed URL wins;
do not introduce any managed-runtime finding or new dial gate on this route.
`read` is independent. For managed `search` and `doctor` (including `--probe`),
reuse Task 1's read-only structural validation before any SearXNG HTTP. Do
not compare to the default tag for those clients: a managed instance created
with `--image` is valid when its label agrees with the saved selected ref.
Do not add a duplicate readiness poll: valid search sends its normal `/search`
request, and valid doctor makes its normal `/healthz`/probe calls. Existing
HTTP failures retain their command semantics. Validation is a pre-request
check, not a lock held across HTTP. When no override or record exists, use a
read-only current-user label lookup if available to distinguish an orphan
from a clean slate. If no runtime is available to make that lookup and no
record exists, preserve `no_url` (4); never infer a managed container from a
failed lookup. With a present record, unavailable runtime or backend failures
cannot fall through to HTTP.

Managed `search` emits exactly one JSON stderr `state_mismatch` (exit 5)
with the invalid reason and `down` then `up` hint, no payload. Managed
`doctor` retains its diagnosis envelope: `ok:false`, `reachable:false`,
`problems:[{code:"state.invalid",message:…}]` with the same hint, exit 5,
no probes, no stderr error object. Keep any readable, usable state record
and URL/source in that envelope. Missing runtime or failure to inspect a
present record is unverified, not confirmed invalid: exit 4, an existing
`no_runtime`/`runtime_error` JSON error for search and a `runtime.unavailable`
problem for doctor. Preserve usage-error precedence, doctor's findings on
stdout, and the clean-no-URL hint. No new dependency, periodic checker,
state marker or runtime configuration.

Describe the flag/env management boundary in composed help without changing
its routing or format. Source scope: `internal/instance/instance.go` for
sharing the validator without changing Task 1's behavior,
`internal/config/config.go` for shared override resolution, and
`internal/cli/{cli,search,doctor,help}.go`. Test scope: existing
`internal/cli/{cli,config,search,doctor,instance}_test.go`,
`internal/config/config_test.go`, and `internal/instance/instance_test.go`
for shared validation regressions. Keep explicit URL resolution behavior;
the managed path must separately distinguish absent state from invalid state.

| Fixture and action | Expected |
| --- | --- |
| Use the invalid structural cases from Task 1: stopped container, missing or mismatched settings, invalid state/ownership/URL/ref, and stale, extra or orphan labelled containers. Run managed `search` and `doctor` with and without `--probe`, including cases whose endpoint would otherwise answer. | Exit 5 and the command-specific refresh hint; no SearXNG HTTP, runtime mutation, or file mutation. |
| A healthy, structurally valid managed container uses a matching non-default ref. Run managed `search` and `doctor` with and without `--probe` against the disposable fixture. | Use the recorded URL and preserve the normal request sequence and output. Do not compare to the default image or add a separate readiness request. |
| Existing invalid managed instance but `--url`, `BLIP_SEARXNG_URL` or `SEARXNG_URL` wins, including an override equal to the recorded URL. Exercise `search`, `doctor`, and `doctor --probe` on a disposable endpoint, with valid local state metadata but a stopped or mismatched container. Repeat with no managed files and no runtime. | Normal external command behavior; no runtime detection/queries, no managed settings check, no writes or new local files. Preserve precedence, invalid flag handling, and the existing doctor's file-only diagnostic. |
| No explicit URL and no record or managed label; then record present and backend inaccessible. | First case preserves `no_url` (4) and no payload. Second is unverified (4) with the specified command output, no HTTP; an orphan positively found by label is invalid (5), not `no_url`. |
| Inspect the relevant composed help sections with no runtime present. | Help describes the flag/env management boundary and remains byte-identical across each section's spellings and top-level embedding. |

### Task 3 — Make `task check` the canonical acceptance gate

Edit only `AGENTS.md`. Instruct agents and newly drafted jobs to invoke
`task check` from the repository root instead of copying the Go command
chain. Keep all existing rules for when the gate is required, including no
gate for standalone docs-only edits or unstarted job drafts, and keep any
additional task-specific checks. The gate still runs build, vet, formatter
check, and uncached tests in order, stops on failure, rejects all vet or
formatter output, and never rewrites files. Do not edit `Taskfile.yml`,
implementation, tests, or historical jobs. No live managed run for Task 3.

| Fixture and action | Expected |
| --- | --- |
| Read the revised `AGENTS.md` against the existing Taskfile. | `task check` is the single gate invocation; the copied Go command chain is gone. Gate triggers, exceptions, extra checks and fail-fast/no-output/no-rewrite semantics are unchanged. |
| Run `task check` at the Task 3 boundary with the committed Taskfile. | The existing task passes from the repository root without changing files. If it does not implement the documented gate, report the mismatch rather than changing it in this docs-only task. |

## Read

- `AGENTS.md` and `Taskfile.yml` for the existing gate and Task 3.
- `DESIGN.md` §2–§6, §8–§11, M17 decision and `PLAN.md` Open Issues.
- `internal/instance/{instance,down}.go`, `internal/state/state.go`,
  `internal/config/config.go`, and `internal/cli/{cli,search,doctor}.go` for
  trust, lock, existing state artifacts, precedence and outputs.
- `internal/runtime/nerdctl.go`, and the existing public flow tests.
- [nerdctl 2.4.2 `rm` reference](https://github.com/containerd/nerdctl/blob/v2.4.2/docs/command-reference.md#whale-nerdctl-rm)
  and [anonymous-volume removal source](https://github.com/containerd/nerdctl/blob/v2.4.2/pkg/cmd/container/remove.go):
  runtime can warn about volume removal failures even when container removal
  succeeds. M17's [live finding](../0384-explore-pull-on-create.tester/log.md)
  did not establish who owned previous orphaned volume directories.

## Done when

Use the project gate in `AGENTS.md` at each task boundary and milestone
close. Tasks 1 and 2 use the existing invocation; Task 3 and the milestone
close use `task check`, without changing the checks. For Tasks 1 and 2,
verify each task's deterministic rows using isolated fixtures and loopback
HTTP only, including the built CLI help checks. In Task 1, check captured
lifecycle stdout/stderr as above without adding a terminal-specific output
path. Record reproducible acceptance commands.

After approval only, at Task 2 delivery and milestone close, run the full
direct live scenario on the dedicated dev VM with
the normal current-user rootless runtime and normal Blip state, following
`AGENTS.md`. This can stop an existing managed Blip instance. Build with
`task build`; use `./bin/blip` directly. Live services allowed: the default
Docker Hub SearXNG ref and local `/healthz` only (no engine traffic). Use
`timeout --foreground` (up ≤120 s, down ≤45 s, runtime commands ≤20 s,
loopback HTTP ≤5 s, scenario ≤450 s including final teardown). Unset URL
overrides for managed assertions; no runtime shim, alternate state root,
namespace, network setup, pruning, or other workload mutation. Clean down,
start, repeat up (same ID/URL/files and already-running status), then stop
only the recorded, ownership-verified instance via nerdctl. Check lifecycle
status as text; read the ready URL from the saved record for HTTP assertions,
not from `up` stdout. Assert `up`,
`search` and `doctor` refuse with the reset hint, without replacing it. Run
down and prove the ID and all generated state files are gone, the same
empty state directory remains with no separate lockfile, and the pulled
image remains in cache. Do not run an older Blip CLI concurrently. If a
legacy runtime lock already exists, leave it untouched. Identify any anonymous
volumes on the container via runtime metadata before removal; prove they are gone
and unrelated preexisting volumes remain. If no associated anonymous
volumes are present, record that fact and preserve the deterministic scoped
`rm --volumes` and warning cases. Confirm one subsequent fresh `up` succeeds.
Reserve time within the outer bound and attempt final `down` with the same
binary even on failure. Preserve evidence of failure or incomplete teardown.
The architect repeats the gate and milestone checks at close.

## Stop if

Do not dispatch before the user explicitly executes 0399. Block if a clean
slate for attributable resources requires pruning, deleting unverified
resources, breaking lock safety, or crossing the agreed user-managed URL
boundary. Do not declare a failed or unverified live cleanup successful.
