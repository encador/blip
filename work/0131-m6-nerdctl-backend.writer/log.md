---
status: done
---
## State
Base: 945d5e380c6a2e0597e89003d77700017e55a4c4
Done: nerdctl CLI backend implemented in internal/runtime/nerdctl.go, stub and errNerdctlUnwired removed from internal/runtime/runtime.go; frozen internal/runtime/nerdctl_test.go green unmodified (all 7 cases, 26 subtests) and the full gate is green.
Blocked: -
## Work
- read: work/0131-m6-nerdctl-backend.writer/job.md - the task itself.
- read: work/0131-m6-nerdctl-backend.writer/log.md - the prepared log, Base left as stamped.
- read: internal/runtime/nerdctl_test.go - the frozen contract: argv pins, the Go-allocated port, the one port retry, the docker-shape inspect decode, NotFound, list shape, detection.
- read: internal/runtime/runtime.go - Backend interface, Container/Spec, NotFound/ErrNoRuntime, Detect/scan (unchanged), and the stub to remove.
- read: internal/runtime/docker.go - for the shared decode shape and idioms: reused the package's `searxngPort` and `labelImage` constants and `enginePort` type rather than redeclaring them; mirrored its TrimPrefix("/") on Name, its label-sourced Image, its `if container.ID == "" { container.ID = id }` fallback and its atoi-with-ignore on HostPort.
- read: work/0123-m6-instance.architect/job.md (task 2 section and the measured facts in ## Why) - named by ## Read; confirmed the measured nerdctl facts and the no---rm/no-restart and never-`start` pins.
- read: go.mod - Go 1.27.3, so no dependency is needed for the exec backend; checked for existing helpers before adding names (grep for errNerdctlUnwired/nerdctlBackend/sortedKeys/firstLine/invoke/allocationShaped) - only the stub sites and internal/read's unrelated firstLine, which is in another package.
- changed: internal/runtime/nerdctl.go - new file: the real nerdctlBackend with Name/ListByLabel/Inspect/Pull/Create/Start/Stop/Remove over exec.CommandContext, plus the small helpers (invokeNerdctl, nerdctlError, createArgs, createPort, allocateLoopbackPort, allocationShaped, firstLine, sortedKeys, lockedWriter).
- changed: internal/runtime/runtime.go - deleted the `nerdctlBackend` stub's doc comment, struct decl, `errNerdctlUnwired` and the seven placeholder methods; the struct and its methods now live in nerdctl.go, so `&nerdctlBackend{}` in scan still compiles. Nothing else in the file moved: Detect/scan/allCandidates/dialable are untouched. The `io` import stays (Backend.Pull's io.Writer) and `errors` stays (the two sentinels).
- ran: go build ./... -> ok
- ran: go vet ./... -> clean (no output)
- ran: gofmt -l . -> no output (exit 0)
- ran: go test ./internal/runtime/... -count=1 -> ok github.com/encador/blip/internal/runtime 0.024s
- ran: go test ./internal/runtime/... -count=1 -run TestNerdctl -v -> PASS, 7 top-level cases / 26 subtests, all green (Pull 2, Create 1, CreatePortRetry 2, StartStopRemove 8, Inspect 2, List 2, Detect 2 plus parents)
- ran: go test ./internal/runtime/... -count=20 -run 'TestNerdctlCreatePortRetry|TestNerdctlCreate|TestNerdctlPull' -> ok 0.109s (the retry's "ports must differ" and "port is bindable" assertions are stable across repeats)
- ran: go test ./internal/runtime/... -race -count=1 -> ok 1.049s (extra check, not part of the gate: Pull writes stdout and stderr from two exec copier goroutines, so they share a mutex-wrapped writer)
- ran: go build ./... && go vet ./... && gofmt -l . ; go test ./... -count=1 -> the whole gate green: no vet output, no gofmt hit, every package ok (cli, config, egress, read, runtime, search, state) and the four no-test-file packages listed as such.
- shape argv: `pull <image>`; `create --name <name> -p 127.0.0.1:<port>:8080 -e K=V … -l K=V … -v <src>:<dst>:ro <image>` (env then labels, both key-sorted so one spec gives one argv; no `--rm`, no restart flag; the container port is taken from `searxngPort` with its `/tcp` suffix trimmed so 8080 has one source); `start <id>`; `stop -t <seconds> <id>`; `rm <id>`; `inspect --format {{json .}} <id>`; `ps -a --filter label=<k=v> -q`.
- shape retry: `Create` allocates with `net.Listen("tcp", "127.0.0.1:0")` + close unless `Spec.HostPort` is nonzero; on failure whose stderr matches an allocation marker ("address already in use", "port is already allocated", "port allocation", "bind:") it retries exactly once with a freshly allocated port and returns the second failure's stderr in the error. No retry for any other stderr shape (missing image, name clash).
- shape inspect decode: docker shape into a local `nerdctlInspect` struct — Running from `State.Running`, HostPort from `NetworkSettings.Ports["8080/tcp"][0].HostPort` (atoi, malformed → 0), Labels from `Config.Labels`, Name with one leading `/` stripped, ID from `Id` (falling back to the requested id), Image = `Labels["com.blip.image"]`, never the sha `.Image`. Exit 1 + "no such object" in stderr → error wrapping `NotFound`.
- shape error idiom: every failure is `runtime: nerdctl <op>: <exec error>: <trimmed stderr>`, so the stderr text is what a caller and a log see; exec's exit status is kept for the inspect classification (`-1` when the command never produced one).
- decided: the job pins "exactly one retry with a fresh allocated port" but a create with a nonzero `Spec.HostPort` has no fresh port to pick. I read "honour the pinned port" as the stronger instruction and made the retry repeat the pinned argv once (a transient bind failure can clear); the unpinned path is the tested one and always gets a different port. Nothing in the frozen suite reaches the pinned-retry path, so no test constrains it.
- decided: the kernel can hand back the same ephemeral port immediately after a close, which would make the retry a no-op and break the frozen "the two -p ports must differ" pin. `allocateLoopbackPort(avoid)` therefore re-listens up to 8 times to skip the port just used and errors rather than emitting a duplicate.
- decided: pull sends stdout to the writer and stderr to both the writer and a capture buffer, because the job says "stdout+stderr → progress writer" while a failed pull must carry stderr. Two exec copier goroutines can then write the writer concurrently, so the writer is wrapped in a small mutex (`lockedWriter`) instead of relying on `exec`'s single-goroutine shortcut, which only applies when Stdout and Stderr are the same interface value.
- decided: `sort` for the key-sorted argv is local to nerdctl.go (`sortedKeys`); I did not reuse docker.go's `envList` because the CLI needs `k`, `k=v` pairs in two different renderings (env and labels) and sorting keys once keeps both deterministic.
