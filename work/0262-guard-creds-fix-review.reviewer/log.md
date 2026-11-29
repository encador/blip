---
status: done
---
## State
Range: 49b10bf441405926b37d00c0a99151cd03c3ed86..1d71b3328d44b19cf1c3303ed12d858af8676fb0
Verdict: not clean - three findings (tab-before-colon classification; userinfo and non-ASCII path re-escaped in url; final_url re-escaped). Acceptance not run (reviewer has no shell); gofmt and vet judged by reading only.
Blocked: - (not judged from named evidence: whether the --allow-private help set "reserved and multicast ranges" covers every refused range needs internal/egress/site.go, not in the job's Read list)
## Work
- read: /tmp/0262/diff.patch
- read: work/0262-guard-creds-fix-review.reviewer/job.md, work/0262-guard-creds-fix-review.reviewer/log.md
- read: internal/read/fetch.go (full)
- read: internal/cli/read.go (full)
- read: work/0258-guard-creds-review.reviewer/log.md
- read: internal/read/fetch_test.go:1066-1300
- read: internal/cli/read_test.go:1540-1650
- read (stdlib): /usr/lib/golang/src/net/textproto/reader.go:520-650 and grep of canonicalMIMEHeaderKey/validHeaderFieldByte (lines 687-784)
- read (stdlib): /usr/lib/golang/src/net/url/url.go grep of EscapedPath/validEncoded/setPath (lines 667-706)
- read: go.mod (go directive only)
- not opened: work/0261-guard-creds-fix.writer/log.md and DESIGN.md (the job's Read list names them; the addendum excludes the writer's log and DESIGN.md, so the contract pins used are the job's Measured facts); internal/egress/site.go (outside the named list)
## Findings
- internal/read/fetch.go:341 - the name match trims " \t" but textproto quotes the malformed line with %q (reader.go readMIMEHeader, `malformed MIME header line: %q`), which renders a tab as the two characters `\t`; so `Location\t: <value>` keeps a name the match cannot equal to "location", and the response returns unreachable (exit 4) instead of redirect_blocked (exit 5), against the job's "modulo case and spacing" rule; the "\t" in TrimRight can never match
- internal/read/fetch.go:286 - StripUserinfo re-renders a URL that has userinfo through url.String(), which re-escapes a non-ASCII path (url.go EscapedPath falls back to escape(Path) when RawPath fails validEncoded); `http://user:x@127.0.0.1:P/Café-Menu` therefore yields payload url `…/Caf%C3%A9-Menu`, while the same URL without userinfo is echoed verbatim (fetch.go:283 returns raw); the pin is the named URL with userinfo stripped, i.e. `…/Café-Menu`
- internal/read/fetch.go:260 - finalURLName still goes through strippedURLName (re-render), so final_url of a non-ASCII-path URL is percent-encoded while url in the same payload entry is verbatim (read.go:131 feeds the verbatim name); finalURLName's own comment says final_url "reports the URL as it was named"; no frozen case pins it (TestReadStripsUserinfoFromPayload uses an ASCII page)
## Uncovered
- Named `http://127.0.0.1:P/start` → same-origin 302 to /hop2 → /hop2 answers 302 with `Location: http://attacker.invalid\x7f/x`: expect redirect_blocked whose Message names http://127.0.0.1:P/hop2 (the referring hop, fetch.go:161 uses the current u), exit 5 at the CLI; every frozen control-byte row serves only the first hop
- Upstream 302 with the raw line `Location-Policy : http://attacker.invalid\x7f/x`: expect unreachable ("the request failed"), exit 4; the name-prefix boundary (a longer name that starts with "Location") is untested, only X-Where is
- Upstream 302 with the raw line `X-Via: Location: http://attacker.invalid\x7f/x` (valid name, value mentioning "Location: "): expect unreachable; the classifier must read the name before the first colon, not the value text
- Upstream 302 with the raw line `Location  : http://attacker.invalid\x7f/x` (two spaces before the colon): expect redirect_blocked naming the referring URL; only the single-space noCanon form is pinned
