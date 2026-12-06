---
status: done
---
## State
Base: 07f51df4332f02bb1541fb04aa24194516b99123
Done: both M16 instance table extensions and the runtime VerifyAlias case are written and measured; the only red case is the duplicate-identical-lines healthy-reuse row, at its intended reason (unexpected pull_failed before any mutation); every other scope is green; build/vet/gofmt clean.
Blocked: -
## Work
- read: work/0373-pin-native-inspect-multiplicity.drafter/job.md
- read: work/0373-pin-native-inspect-multiplicity.drafter/log.md
- read: work/0372-review-refresh-fix.reviewer/log.md
- read: internal/instance/instance_test.go (M16 fixture/testStartNerdctl/write ~4532-5165, M16 cases ~5143-6082, helper testRunUp/testWantFailure/testWantOrder/testMutations/testWantSameFile)
- read: internal/runtime/nerdctl_test.go (whole file, harness ~55-190 and IMAGE cases ~194-888)
- read: internal/runtime/nerdctl.go (ResolveDigest/VerifyAlias/nerdctlImageRow/Tag, ~150-250)
- read: internal/instance/instance.go (pull/refreshImage/pin/createImage, ~400-520; ImageBackend cast sites via grep)
- read: internal/runtime/runtime.go (ImageBackend doc/cast, via grep only)
- changed: internal/instance/instance_test.go - added `resolveRaw` to the healthy-reuse table plus the "duplicate identical target lines" row (`testLatestDigest+"\n"+testLatestDigest`, implicit default) and wired it into the plan through useRaw; added the refresh-failure row "local target two different digests" (`testLatestDigest+"\n"+testMovedDigest`); no existing assertion touched.
- changed: internal/runtime/nerdctl_test.go - appended TestNerdctlVerifyAlias (case 14) reaching VerifyAlias through the public runtime.ImageBackend: exact unambiguous row (green), no row names the alias though the digest appears elsewhere, duplicate exact Name, malformed JSON line, matching Name with empty Digest (all error); every subtest pins the single `images --no-trunc --format '{{json .}}'` invocation.
- ran: go build ./... && go vet ./... && gofmt -l . -> clean (no output)
- ran: go test ./internal/runtime/ -run TestNerdctlVerifyAlias -count=1 -v -> 5/5 PASS (green baseline)
- ran: go test ./internal/instance/ -run TestUpDefaultRefreshFailureKeepsInstance -count=1 -v -> 5/5 PASS; new row green, pull_failed unchanged
- ran: go test ./internal/instance/ -run TestUpDefaultHealthyReusesAfterOneRefresh -count=1 -v -> implicit default PASS, explicit exact default PASS, duplicate_identical_target_lines FAIL: exit 4 `pull_failed`, message `resolve the local target of docker.io/searxng/searxng:latest: "sha256:0b10…229a\nsha256:0b10…229a" is not a canonical sha256 digest` — measured fixture output is the same canonical line twice, red for the missing duplicate-line handling, before any mutation
- ran: go test ./... -count=1 -> only internal/instance fails, only the duplicate_identical_target_lines subtest; all other packages and M16 cases pass
- ran: scratch copy at /tmp/0373-pin-native-inspect-multiplicity.drafter/repo with temporary t.Logf only (real tree keeps no logging): two-different-digests row measured message `…"sha256:0b10…229a\nsha256:1b2c…f001" is not a canonical sha256 digest` -> pull_failed; VerifyAlias rows measured: exact row -> nil err; digest under another Name -> `no row names docker.io/searxng/searxng@sha256:0b10…229a`; duplicate exact Name -> `2 rows name …`; truncated JSON -> `row 1 is not a JSON image row: unexpected end of JSON input`; exact Name empty Digest -> `the row naming … carries no digest`.
- note: moved-tag phase-two duplicate left out on purpose; it would flip a green lifecycle case red for the same reason the healthy-reuse duplicate row already pins, i.e. no distinct baseline.
