---
status: done
---
## State
Range: cda94f5e309b46902046e1eeb64711d440a8198f..573f91da86ea1d636e6b5a31e142b68c707f3aa3
Blocked: -
## Work
- read: work/0098-config-usability-review.reviewer/job.md
- read: work/0098-config-usability-review.reviewer/log.md
- read: /tmp/0098/diff.patch
- read: internal/search/instance.go (whole file)
- read: internal/search/search.go (whole file; resultsValue/usableResults, Do)
- read: internal/testutil/testutil.go (ConfigBody region, lines 200-270)
- read: internal/search/search_test.go (TestConfigDecode..TestConfigUsabilityDecode region, lines 800-1060; grep of test names)
- read: internal/egress/egress.go (NewWithTimeout, NewRequest)
- read: work/0096-config-usability-tests.drafter/log.md
- grep: /usr/lib/golang/src/net/http/transport.go:2953-2956 and client.go:749, 1006 (timeoutError, Is method)
- grep: /usr/lib/golang/src/encoding/json/decode.go:471, 694, 702, 812, 906-907 (RawMessage/null, map key set, fold fallback)
- note: no shell run; all probe facts below are from pinned source reads, not executed.

## Findings
- internal/testutil/testutil.go:227-229 - ConfigBody's doc lists limiter's `botdetection` under "per-engine extras"; in the rendering code (testutil.go:236) it is a key of the top-level `limiter` object, not of each engine entry. Comment-only; no assertion depends on it.

## Uncovered
- Body `{"Engines":[{"name":"brave","enabled":true}]}` at 200 -> Config errors, one /config request. No pin covers the case-variant spelling; the literal-key probe (instance.go:129, map exact-key lookup per decode.go:812) is the only guard.
- Body `{"version":"2024.11.1+5f1c2d9","limiter":{"enabled":true},"public_instance":true,"engines":null}` at 200 -> Config errors (present scalars must not rescue a null engines key). Frozen null case has no scalars.
- Body `{"engines":` + newline + spaces + `null` + newline + `}` at 200 -> Config errors (whitespace around null; mirrors search_test.go:676 for Do's results, which has no Config counterpart).
- Body `null` (top-level) at 200 -> Config errors, not a zero-value success: json decode.go:906-907 zeroes the map with no error, so fields["engines"] is absent (instance.go:129). Today's code returns a clean empty config here.
- Handler answers 302 with Location to a second path on the same test server serving `200 {"engines": []}` -> Config errors, exactly one /config request recorded (2xx gate at instance.go:112 precedes the body probe; the 3xx case is not pinned for Config, TestConfigErrors covers 404 only).
