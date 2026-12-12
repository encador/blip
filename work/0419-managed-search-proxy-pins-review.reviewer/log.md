---
status: done
---
## State
Range: 53208b93f9b7a21a597caac33d7f3155d7761e7e..8beb81ccb975228810636bafde56cb5419cf9727
Blocked: -
## Work
- read: work/0419-managed-search-proxy-pins-review.reviewer/job.md, /tmp/0416/pi-reviewer-0419-lu_7ins8/diff.patch, internal/cli/cli_test.go, internal/cli/instance_test.go, internal/cli/search_test.go, internal/cli/doctor_test.go, internal/state/state_test.go, internal/cli/help.go, internal/instance/settings.yml
- limitation: internal/cli/instance_test.go:1762 (testCLIProxyWantInstalled) - the named files do not show runtime.Spec's mount fields or runtime.Fake's call/pull shape, so whether a read-only-bind assertion and a doctor no-pull assertion are expressible at the fake boundary is unjudgeable.
## Findings
- internal/cli/instance_test.go:2241 - "--proxy" is a prefix of "--proxies", so single-URL invalid cases accept an error naming the wrong selector and the required selector pin is unenforced.
- internal/cli/instance_test.go:2254 - forbidden markers are checked only in the decoded JSON message; a plain-text stderr warning echoing the invalid input passes, so the no-echo/redaction pin is incomplete.
## Uncovered
- material: BLIP_SEARCH_PROXIES=missing path, BLIP_SEARCH_PROXY=bad scheme with an explicit --url healthy fake (and the BLIP_SEARXNG_URL alias) for search and doctor: expect exit 0 with the fake's payload and no proxy validation; validating proxy env for explicit-URL commands would break the unchanged legacy/explicit instance URL contract.
- material: pool whose first endpoint is a local ephemeral TCP listener plus a second endpoint, then instance up --proxies: expect success with both URLs installed and zero accepted connections; the local-listener no-dial pin covers only a single environment URL, so file-mode dialing during configuration escapes.
- material: cold instance up --proxies, then read the recorded create spec: expect the settings.yml bind to be read-only with no other writable settings mount; no named test asserts the bind's read-only flag, so a writable bind letting the container rewrite the installed pool escapes.
- optional: --proxies "" together with a valid --proxy on cold up: expect exit 2 invalid_flag naming --proxies, empty stdout and no state/settings; falling through to the URL flag would violate winner-first precedence and "consult only the winner".
- optional: cold proxied create, then compare managed settings.yml bytes against the container's SEARXNG_SECRET: expect no occurrence of the secret in the 0644 settings; an implementation that also embeds it there leaks the separate credential.
