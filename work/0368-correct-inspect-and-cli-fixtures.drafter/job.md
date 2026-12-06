---
agent: drafter
files:
  - internal/runtime/nerdctl_test.go
  - internal/cli/instance_test.go
---

## Why

The runtime Inspect fixture compares whole Container values and asserts the old empty ImageDigest incidentally. New contract exposes actual repository digest separate from the selected image label. An existing out-of-scope CLI parse test calls the in-scope testCLIHealthyBackend with a dated seeded fixture, defaulting to a migration that needs the fake to publish the test server's port.

## Do

Update TestNerdctlInspect/docker_shape to expect ImageDigest from its `.Image` JSON independently of Image as selected label; keep other assertions. This should red on restored old candidate because Inspect only sets label there. In the existing `testCLIHealthyBackend` helper publish the fixture's test HTTP port for a potential replacement using the existing Fake.Publish seam, not production Fake port recycling. That helper-only correction should stay green and preserves the out-of-scope CLI test's intent. Do not edit `search_test.go`. No commits or source changes.

## Read

- Relevant fixture methods/tests in allowed files, referenced TestInstanceSubcommandWithGlobalsBeforeWord from `internal/cli/search_test.go` for context only.

## Done when

Focused runtime assertion red for missing field; CLI parsing composition and existing CLI tests green. Document verification.

## Stop if

Another path needs a change outside this job's scope.
