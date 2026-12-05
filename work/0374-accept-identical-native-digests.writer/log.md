---
status: done
---
## State
Base: d9513baee62bbde78ecabd4f7982e1ac5cc3c3d3
Done: ResolveDigest now reduces the native target lookup to one digest only when every nonblank trimmed row agrees exactly, and fails closed with an actionable resolution error when the rows name distinct digests; empty answers still reach the caller's canonical-shape check. Native argv and VerifyAlias are untouched. The focused changed and guard cases are green and the full acceptance gate was run by me here (the runner's exact-gate and real-lifecycle reruns remain the runner's).
Blocked: -
## Work
- read: work/0374-accept-identical-native-digests.writer/job.md - the frozen task; scope is one file.
- read: internal/runtime/nerdctl.go - ResolveDigest (the change site) and VerifyAlias (must stay ambiguous on duplicate exact Name rows), plus invokeNerdctl/nerdctlError whose stderr-carrying behaviour the failure path inherits unchanged.
- read: internal/instance/instance.go (refreshImage, pin, validImageDigest) - beyond `## Read`, to confirm where the resolved string is validated: distinct-value errors surface as exit 4 pull_failed "resolve the local target of ...", and empty/malformed still fail validImageDigest as the job states.
- read: internal/instance/instance_test.go (both frozen tests in full) - to see that the duplicate row must still cost exactly one pull with no create/start/stop/remove/tag and no file rewrite, and that two different digests must fail pull_failed before any mutation.
- read: internal/runtime/nerdctl_test.go (TestNerdctlVerifyAlias) - guard case: duplicate exact Name rows must stay ambiguous; left untouched.
- read: internal/runtime/fake.go (ResolveDigest/Tag) - beyond `## Read`, to confirm the Fake is not implicated and needs no change.
- changed: internal/runtime/nerdctl.go - ResolveDigest walks the nonblank trimmed stdout rows, keeps one digest when they all agree, and returns `runtime: nerdctl image inspect <ref>: the native target lookup answered N different repository digests (a, b); the ref names no single local target` when they do not, so the ambiguity fails closed instead of being passed up as a two-line string that misfired as a malformed digest; added the `slices` import for the distinct-value collection; extended the function comment to state the measured duplicate-line behaviour. Command-failure stderr is still returned verbatim by invokeNerdctl, and VerifyAlias is byte-for-byte unchanged.
- ran: gofmt -l . && go build ./... && go vet ./... -> clean (no gofmt hits, no build or vet output)
- ran: go test ./internal/runtime/ -run 'TestNerdctlVerifyAlias|TestNerdctl' -count=1 -> ok github.com/encador/blip/internal/runtime 0.066s
- ran: go test ./internal/instance/ -run 'TestUpDefaultHealthyReusesAfterOneRefresh|TestUpDefaultRefreshFailureKeepsInstance' -count=1 -v -> PASS, including duplicate_identical_target_lines and local_target_two_different_digests
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> all packages ok (cli, config, egress, instance 49.964s, read, runtime, search, state), no gofmt hits
