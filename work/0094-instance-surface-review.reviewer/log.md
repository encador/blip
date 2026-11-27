---
status: done
---
## State
Range: a5001a8e918bf0ad1e5436f15c74b3b6a7785f15..c2d35a4e2ad16bf15358cbf45f7a84fb6fe43186
Blocked: -
## Work
- read: work/0094-instance-surface-review.reviewer/job.md
- read: /tmp/0094/diff.patch
- read: work/0094-instance-surface-review.reviewer/log.md
- read: internal/search/instance.go
- read: internal/search/search.go
- read: internal/egress/egress.go
- read: internal/testutil/testutil.go
- read: internal/search/search_test.go
- read: work/0092-instance-surface-tests.drafter/log.md
- read: /usr/lib/golang/VERSION (go1.27.3)
- grep: /usr/lib/golang/src/net/http/{transport,client}.go for the Client.Timeout error and timeoutError.Is (transport.go:2956, client.go:749)
- not opened: DESIGN.md §8 and work/0091 job. The job's Read list names them, but the addendum forbids them; the contract was judged from the job's own restatement.
## Findings
- internal/search/instance.go:255 - transportMessage maps the client's own 20 s total expiry to "context deadline exceeded". net/http's Client.Timeout error is a timeoutError whose Is(context.DeadlineExceeded) is true (transport.go:2956, client.go:749), so the probe's text for a budget expiry is the caller-ctx text. The comment's rule "every other transport error keeps the message" is broken.
- internal/search/instance.go:186-203 - Probe reports OK true for any 2xx JSON. Bodies `{}`, `null`, `{"query":"x"}` and `{"results":null}` give OK true, Results 0. search.Do rejects the same bodies as unreachable (TestNonSearchJSON200IsUnreachable, TestResultsNullIsUnreachable). `{"Results":[…]}` is counted through encoding/json's case-insensitive match, which Do rejects (TestResultsKeyIsCaseSensitive). The usability check (resultsValue) is not mirrored.
- internal/search/instance.go:121-134 - Config accepts a 2xx `null` or `{}` body as success with an empty InstanceConfig and nil error. json.Unmarshal of null returns nil, and the doc comment says an unusable body is an error. No frozen case pins this, while Do's analogous null is pinned.
- internal/testutil/testutil.go:65-67 - a Respond override shadows every later RespondSearch, RespondHealthz and RespondConfig, because pathHandler is consulted only when s.handler is nil. Before the patch RespondSearch called Respond, so Respond then RespondSearch replaced the override; now the canned /search is silently ignored. No frozen case orders them this way.
## Uncovered
- Probe("brave") against a 200 `{}` (or `null`) /search body: OK false with a non-empty Error, per search.Do's usability rule. Frozen cases pin that rule for Do only, not Probe.
- RespondSearch with unresponsive `[["google","Suspended: too many requests"]]`, then Probe("brave"): OK true, Error "", Results 1. Frozen case 9 covers only the probed engine being listed.
- Respond(302 with an external Location), then Healthz: false, and Config: error. Each records exactly one request, to /healthz and /config. Frozen 302 coverage is for Probe only.
- Base s.URL+"/searx/" with RespondHealthz, RespondConfig and RespondSearch installed: Healthz true, Config decodes, Probe OK. Recorded paths are /searx/healthz, /searx/config and /searx/search. Frozen TestBaseWithPathPrefix covers Do only.
- Healthz("ftp://127.0.0.1:1") is false with no request. Config("http://") is an error. Probe("http://", "brave") gives Error "search: base URL has no host" and no request. No frozen case covers base validation on the instance surface.
