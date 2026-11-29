---
status: done
---
## State
Base: 49b10bf441405926b37d00c0a99151cd03c3ed86
Done: All three defects fixed in the two scoped files. The frozen table
`internal/read/TestFetchControlByteLocationRefused` is 9/9 PASS — the two
noCanon rows (`space-name-del`, `lower-space-nul`) now `redirect_blocked`
naming the referring URL, and the discriminator `other-header-del` still
`unreachable` with the transport message; `internal/cli/
TestReadPayloadURLNameVerbatim` green (payload url is the named spelling),
`TestReadStripsUserinfoFromPayload` and `TestReadRefusesPinnedNonPublicTarget`
still green. The full gate `go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1` exits 0 with every package ok. Only
internal/read/fetch.go, internal/cli/read.go and this log were written; no
test file touched, nothing committed.
Blocked: -
## Work
- read: work/0261-guard-creds-fix.writer/job.md
- read: work/0261-guard-creds-fix.writer/log.md (the stamped skeleton)
- read: work/0260-guard-creds-nocanon-pins.drafter/log.md - the measured
  shapes: noCanon name survives as written, `X-Where` discriminator is
  `unreachable` with `the request failed`
- read: work/0258-guard-creds-review.reviewer/log.md - the findings behind
  this round (case-sensitive MIME match, url.String() re-escaping, the
  incomplete help set)
- read: internal/read/fetch.go (full) - isBadLocationError, strippedURLName,
  StripUserinfo and the Fetch error branches
- read: internal/read/fetch_test.go:1130-1300 - the frozen table and its
  three raw-line helpers (read-only; not modified)
- read: internal/cli/read.go (full) - readUsageText and the pflag help string
- read: internal/cli/read_test.go:1540-1660 - beyond the job's Read list, to
  see the exact frozen expectations for the verbatim payload url and to
  confirm the userinfo-stripped `url`/`final_url` pins still hold after
  routing StripUserinfo's no-userinfo path to the raw string
- read: DESIGN.md §7 (read flags table, redirect policy) and §11.3 (the
  refused set: loopback, RFC1918/ULA, link-local, CGNAT 100.64/10,
  benchmarking 198.18/15, 192.0.0.0/24, 192.88.99.0/24, 240/4 with
  broadcast, all multicast, IPv4-mapped unmapped) - to make the help text
  self-contained and truthful for the whole set
- read: /usr/lib/golang/src/net/textproto/reader.go:505-585 - beyond the
  Read list, to confirm the malformed-line text is `%q` of the raw key:value
  slice with the key canonicalized by canonicalMIMEHeaderKey only when it is
  valid, so only the noCanon (space-before-colon) path keeps the name as
  written
- changed: internal/read/fetch.go - `isBadLocationError` now matches the
  MIME-error prefix via a new `isMalformedLocationLine`, which cuts the
  quoted line at its first colon and compares the name to `location`
  case-insensitively after trimming noCanon's spaces/tabs; a malformed
  non-Location line (`X-Where: …`) still falls through to `unreachable`
- changed: internal/read/fetch.go - `StripUserinfo` returns raw verbatim when
  `u.User == nil`, so a non-ASCII path is not re-escaped by `url.String()`;
  the userinfo-bearing and unparseable paths are unchanged, and the comment
  now says why
- changed: internal/cli/read.go - `--allow-private` help in both the usage
  block and the flag help now reads "permit loopback, private, link-local
  and other non-public targets (shared-address, benchmarking, reserved and
  multicast ranges)" - self-contained, no DESIGN §11.3 citation, and it
  covers CGNAT/shared, benchmarking, 192.0.0.0/24 + 192.88.99.0/24 + 240/4
  with broadcast (reserved) and multicast
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused
  -count=1` (baseline, before the change) -> FAIL only `space-name-del` and
  `lower-space-nul` (`code "unreachable", want "redirect_blocked"`)
- ran: `go test ./internal/cli/ -run
  'TestReadPayloadURLNameVerbatim|TestReadStripsUserinfoFromPayload|TestReadRefusesPinnedNonPublicTarget'
  -count=1` (baseline) -> FAIL only `TestReadPayloadURLNameVerbatim`
  (`url http://127.0.0.1:PORT/Caf%C3%A9-Menu, want the named URL verbatim`)
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused
  -v -count=1` -> 9/9 subtests PASS, `ok`
- ran: the same cli selection `-v -count=1` -> all three pass, including
  both `TestReadStripsUserinfoFromPayload` subtests
- ran: `go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test
  ./... -count=1` -> exit 0; build/vet silent, `gofmt -l .` no hits, every
  package ok (cli, config, egress, instance, read, runtime, search, state)
- ran: `go run . read --help` -> the one-line usage block renders the new
  text (checked by eye)
- ran: `find . -newer work/0261-guard-creds-fix.writer/job.md -type f -not
  -path './work/*'` -> only `internal/cli/read.go` and
  `internal/read/fetch.go`
