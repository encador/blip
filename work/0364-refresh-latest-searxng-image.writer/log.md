---
status: done
---
## State
Base: 8a11b82077a5cb44ed5ba4bdfe85717f7271e458
Done: M16 task 1 implemented in the five allowed files; the exact project gate and the named cases are green. Nothing committed.
Blocked: -
## Work
- read: work/0364-refresh-latest-searxng-image.writer/job.md - the task and its acceptance.
- read: work/0360-latest-searxng-image.architect/job.md - the full task 1 contract and measured nerdctl facts.
- read: internal/instance/instance.go - the Up decision table, pull/recreate/cold-start paths.
- read: internal/runtime/{runtime,nerdctl,fake}.go - the backend surface, create argv and Fake seam.
- read: internal/cli/help.go - the merged instance flags block.
- read: internal/instance/instance_test.go - the frozen M16 cases and PATH-nerdctl fixture; read because the case shapes (argv order, alias, labels, failure tables) define the implementation details.
- read: internal/runtime/nerdctl_test.go - frozen immutable-create argv case.
- read: internal/cli/{cli,instance}_test.go and internal/cli/search_test.go - frozen help facts and existing CLI default-image reuse case; read because the gate runs them and the Fake/keep-old-ref contract had to remain compatible.
- changed: internal/instance/instance.go - default is `docker.io/searxng/searxng:latest`; implicit or exact explicit latest refreshes once after every ownership/state/running-URL guard, validates a canonical local `sha256:`+64-lowercase-hex digest, compares the container's actual image digest separately from the selected label, keeps label/state version at `:latest`, and creates from `repo@digest`. Recreate pins `tag <latest> <repo>@<digest>` and verifies it before stop/remove; cold start pins before create; reuse never tags. Added an optional `runtime.ImageBackend` lookup so frozen wrappers that implement only the old `Backend` surface still compile; a succeeded pull commits recreate mutations to the bounded cancellation-detached context so an expired readiness deadline cannot strand a half-replaced instance, while the readiness poll still honours the caller.
- changed: internal/runtime/runtime.go - documented the separate actual-image identity, added the optional `ImageBackend` surface and a safe unwrap for decorators embedding only `Backend`.
- changed: internal/runtime/nerdctl.go - `ResolveDigest` uses `image inspect --mode=native --format '{{.Image.Target.Digest}}' <ref>`; `ContainerDigest` reads docker-shape container inspect `.Image`; `Tag` registers the exact alias; create emits the separate `--pull never` pair only for a resolved immutable image whose selected-ref label differs (preserving explicit dated/digest argv).
- changed: internal/runtime/fake.go - models pulled/resolved local digests, aliases, container actual digests, and reuse of a removed same-name container's port so the pre-M16 CLI healthy-default case remains a valid fake-runtime contract under migration.
- changed: internal/cli/help.go - instance flags block documents the `:latest` default, `--image` override, one pull per eligible up, healthy/unchanged-settings reuse, and that `down` rejects the flag; no text outside the block changed.
- ran: go build ./... -> ok
- ran: go vet ./... -> no findings
- ran: gofmt -l . -> no output
- ran: go test ./... -count=1 -> all packages ok (instance 20.6s, cli, runtime, read, search, egress, config, state)
- ran: go test ./internal/instance -run 'TestUp(Default|ExplicitRefs)' -count=1 -> ok
- ran: go test ./internal/runtime -run TestNerdctlCreateImmutableRefPinsNoPull -count=1 -> ok
- ran: go test ./internal/cli -run TestHelpInstanceDescribesLatestDefaultAndRefresh -count=1 -> ok
