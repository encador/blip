---
status: done
---
## State
Base: 6083fee75fbd2c4e5f1a9048fd255cf42005f12e
Done: both allowed files corrected; focused runtime assertion red for the missing ImageDigest field, CLI package green; comments updated to match the asserted contract.
Blocked: -
## Work
- read: work/0368-correct-inspect-and-cli-fixtures.drafter/job.md, work/0368-correct-inspect-and-cli-fixtures.drafter/log.md
- read: internal/runtime/nerdctl_test.go (inspect fixture, TestNerdctlInspect), internal/runtime/runtime.go (Container, Inspect contract), internal/runtime/nerdctl.go (Inspect/ContainerDigest), internal/runtime/fake.go (Publish, Seed, Create port assignment)
- read: internal/cli/instance_test.go (testCLIHealthyBackend, testCLISeedBlip, testCLIStartHealthz, TestInstanceUpCLISuccess Publish idiom), internal/cli/search_test.go (TestInstanceSubcommandWithGlobalsBeforeWord, context only), internal/cli/instance.go (up flag/flow dispatch), internal/instance/instance.go (decide/recreate/pull/pin)
- changed: internal/runtime/nerdctl_test.go - inspect `.Image` sha hoisted to const inspectDigest, docker_shape want carries ImageDigest from it plus an explicit independent assertion; comment no longer claims .Image is never read
- changed: internal/cli/instance_test.go - testCLIHealthyBackend publishes the caller's healthz port through Fake.Publish so the dated fixture's migration create reaches that server, not the Fake's released-port recycling
- ran: go test ./internal/runtime/ ./internal/cli/ -count=1 (before) -> both ok
- ran: go test ./internal/runtime/ -run TestNerdctlInspect -count=1 -v -> docker_shape FAIL, measured Container {ID:abc123 Name:blip-x Image:docker.io/searxng/searxng:2026.11.23-a7163d091 ImageDigest: Labels:map[com.blip.image:docker.io/searxng/searxng:2026.11.23-a7163d091 com.blip.searxng:1000] Running:true HostPort:9377}, want ImageDigest:sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a; no_such_object_is_NotFound and TestNerdctlInspectStopped PASS. Red is the missing-field reason.
- ran: go test ./internal/cli/ -count=1 -> ok (TestInstanceSubcommandWithGlobalsBeforeWord/valid_url_before_up green; measured stderr: dated label recreation, stopped/removed seeded-1, created replacement, started, exit 0 with the healthz server's URL line)
- ran (fixture lint, /tmp/0368/blip copy): decode inspectJSON through encoding/json -> id="abc123" name="blip-x" image="sha256:0b104e2e1117b0ca83a36f3ac6ecda7d9ee948ccea6ead74750a03e1b856229a" label="docker.io/searxng/searxng:2026.11.23-a7163d091" port="9377" running=true; matches every docker_shape expectation and the inspectDigest const.
- ran (fixture lint, /tmp/0368 copy): disabled Fake's released-port recycling and re-ran valid_url_before_up -> still green, migration replacement published the caller's healthz port, so the helper Publish is load-bearing and the test no longer depends on recycling.
- ran: go build ./... && go vet ./... && gofmt -l . -> clean (no output, exit 0)
- ran: go test ./... -count=1 -> runtime fails only TestNerdctlInspect/docker_shape (intended red); cli, search, state, read green; internal/instance fails unchanged from the base (reverted-my-edits copy in /tmp/0368/basecheck shows the same TestUpExplicitRecreateCancellationAfterPullKeepsContainer, TestUpDefaultPinFailureKeepsInstance, TestUpDefaultColdCreatedDigestMismatchFailsStart, TestUpDefaultCallerCancellationDuringReadinessKeepsContainer failures) - pre-existing candidate state, outside this job.
