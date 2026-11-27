---
status: done
---
## State
Base: 8ad81f08002df11318e11b97a60ca17479fbff4f
Done: nerdctl-only reduction implemented; `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` green (EXIT=0). One `## Done when` clause cannot be met as written — see Blocked.
Blocked: The grep clause "no `DOCKER_HOST` / `--runtime` anywhere under `internal/`" is unsatisfiable without a test edit or a path outside `files:`. Measured: (a) `internal/cli/instance_test.go` contains `"--runtime"` argv literals at :238 and :372 and `DOCKER_HOST` at :555, and `internal/runtime/runtime_test.go` contains `DOCKER_HOST` at :34/:44/:141 — these are the frozen M7 cases 2 and 3 themselves, which the job says must stay green and which cannot exist without those strings; (b) `internal/cli/cli.go:139` still says "their own flags (--runtime, --image)" in a comment — `cli.go` is not in `files:`, so I may not fix it. Production code is otherwise clean for the other greps: `newEngineClient`, `PortBindings`, `dockerCandidates`, `podmanCandidates`, `podman.sock` -> no matches anywhere under `internal/`. Runs: `grep -rn -- 'DOCKER_HOST' internal/` -> 11 hits, all in the two frozen test files; `grep -rn -- '--runtime' internal/` -> 14 hits: 13 in the frozen `internal/cli/instance_test.go` plus `internal/cli/cli.go:139`. Which of these is in scope is a decision for the runner/architect, not me.
## Work
- read: work/0167-m7-nerdctl-only-impl.writer/job.md
- read: work/0163-m7-single-runtime.architect/job.md - task 1 contract, the decisions the job defers to
- read: internal/runtime/runtime.go, internal/runtime/runtime_test.go - code being reduced and its frozen pins
- read: internal/runtime/fake.go - the ShortIDs mode and listedID to delete
- read: internal/runtime/nerdctl_test.go (detect call sites + argv pins only) - to confirm `Detect()` call sites already adjusted and no other `Detect` use
- read: internal/instance/instance.go, internal/instance/down.go - UpOptions/DownOptions, validRuntime, Detect call sites
- read: internal/cli/instance.go, internal/cli/instance_test.go - the flagsets/usage texts and the frozen CLI pins
- read: internal/runtime/nerdctl.go (header, inspect decode, createArgs) - to find symbols nerdctl.go takes from the deleted docker.go
- read: internal/runtime/docker.go (symbol list, then header via grep) - before deletion, to enumerate what it defined; the content was removed before the shared-symbol check
- read: internal/cli/cli.go:125-155 - beyond `## Read`: forced by the `--runtime` grep hit at cli.go:139, to see whether it was production surface (it is a comment, and cli.go is outside `files:`)
- read: internal/instance/instance_test.go (short-id cases, down cases) - beyond `## Read` as a whole file: to confirm which ids down/up fixtures seed, so the unconditional 12-char listing does not change down's sweep pins
- read: DESIGN.md:421-540 (§9) - usage without --runtime, one-row detection table, no_runtime meaning
- changed: internal/runtime/runtime.go - package doc now says nerdctl is the only managed backend (no Engine API client, detection is LookPath); Backend/Container/Spec/NotFound docs de-dockerised; `Detect()` parameterless and ctx-less, LookPath only; `ErrNoRuntime` message now "runtime: no nerdctl in PATH (install nerdctl, or pass --url to use an existing instance)"; candidate, allCandidates, dockerCandidates, podmanCandidates, namedCandidates, dockerHostSocket, dialable, detectDialTimeout, scan and the net/os/filepath/strings/time/fmt imports deleted
- changed: internal/runtime/runtime.go - added `searxngPort`, `labelImage` and the `enginePort` type (shared with nerdctl.go) — decision: docker.go was their only home and nerdctl.go may not be touched, so the package-level wire names moved to the package-level file that is in `files:`; nerdctl.go stays byte-identical
- changed: internal/runtime/docker.go - deleted (rm, no git); docker_test.go was already gone
- changed: internal/runtime/fake.go - `ShortIDs` method and the `shortIDs` field deleted; `listedID` answers the 12-char prefix unconditionally (ids <= 12 chars unchanged); ListByLabel/Inspect/Publish/Start/Create docs reworded to nerdctl/one-runtime facts; Inspect's either-direction prefix resolution and both port modes untouched
- changed: internal/instance/instance.go - `UpOptions` loses `Runtime`; `validRuntime` and its message deleted; detection is `runtime.Detect()` (ErrNoRuntime still maps to exit 4 `no_runtime`); sameContainer doc now attributes the short-id wire to nerdctl only
- changed: internal/instance/down.go - `DownOptions` loses `Runtime`; its own `validRuntime` check and message deleted; detection is `runtime.Detect()`
- changed: internal/cli/instance.go - both flagsets lose `--runtime` (and the `runtimeName` variable); both usage texts lose the `--runtime` line; up's `UpOptions` and down's `DownOptions` calls drop the field; down's doc comment now says "--url only". A passed `--runtime` is pflag's unknown-flag refusal (exit 2 invalid_flag), no special message
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> `EXIT=0`, all packages ok (`internal/cli 0.086s`, `internal/instance 14.076s`, `internal/runtime 0.054s`, rest ok), no gofmt output
- ran: `go test ./internal/runtime -count=1 -run 'TestDetectNoRuntime|TestDetectIgnoresDockerHost|TestNerdctlDetect' -v` -> PASS (all three, both TestNerdctlDetect subtests)
- ran: `go test ./internal/instance -count=1 -run 'TestUpIdempotentShortListedID|TestUpIdempotentShortRecordedID|TestUpStoppedShortListedIDRecreateUsesFullID|TestUpStateMismatch' -v` -> PASS, including the "short id that is not a prefix of the recorded" state_mismatch row
- ran: `go test ./internal/cli -count=1 -run 'TestInstanceUpRejectsRuntimeFlag|TestInstanceDownRejectsRuntimeFlag|TestInstanceUpHelp|TestInstanceDownHelp|TestInstanceUpRejectsPositional|TestInstanceErrorRegistry' -v` -> PASS (runtime-flag refusals for docker+podman, both help texts, positional carrier, `no_runtime` registry row)
- ran: `grep -rn -- 'newEngineClient\|PortBindings\|dockerCandidates\|podmanCandidates' internal/` -> none
- ran: `grep -rn -- 'podman\.sock' internal/` -> none
- ran: `grep -rn -- 'DOCKER_HOST' internal/` -> 11 hits, all frozen test fixtures (`internal/runtime/runtime_test.go`, `internal/cli/instance_test.go`); no production hit
- ran: `grep -rn -- '--runtime' internal/` -> 14 hits: `internal/cli/cli.go:139` (comment, file outside `files:`) + 13 in frozen `internal/cli/instance_test.go`; no production flag surface left
- ran: `grep -rln 'docker' internal --include='*_test.go'` -> cli/doctor_test.go, cli/instance_test.go, state/state_test.go, runtime/runtime_test.go, runtime/nerdctl_test.go, instance/instance_test.go — beyond the two named fixture files the rest are the frozen `docker.io/searxng/...` image refs and the frozen cases' own `docker`/`podman` argv values (case 3) and comments about the removed backends

Decisions where the contract was silent:
- `searxngPort`, `labelImage` and `enginePort` moved from the deleted docker.go into runtime.go rather than nerdctl.go (not writable) or fake.go (not their subject). Values unchanged: `searxngPort = "8080/tcp"`, `labelImage = "com.blip.image"`, `enginePort{HostIP string \`json:"HostIp"\`; HostPort string \`json:"HostPort"\`}` — HostPort is the only field nerdctl.go reads; the JSON tag spelling matches the docker-shape field it decodes and is not exercised by the frozen pins.
- `ErrNoRuntime`'s exact wording is mine (the case pins `errors.Is`, `nerdctl` and `--url` substrings and the absence of `docker`/`podman`). I chose "no nerdctl in PATH" to state §9's one remaining meaning.
- `exitUsage` (2) and `codeInvalidFlag` ("invalid_flag") stay declared in internal/instance even though the library no longer raises them: §5's exit map and the closed error registry still include both, and the CLI raises them before the library is reached (the `--runtime` refusal is pflag's). Unused constants do not fail build/vet.
- `nerdctl.go` is untouched per the job, so its stale prose ("§9's third backend", "the same docker shape the Engine API answers") remains; editing it was explicitly forbidden and it is not in `files:`.
