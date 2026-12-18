---
agent: writer
mode: source
files:
  - internal/read/fetch.go
  - internal/cli/read.go
  - internal/cli/help.go
---

## Why

The reviewed tests are frozen in `7e3d792` and fail for measured pre-fix behavior: same-origin Referer leaks the fragment; transport errors collapse to generic; gzip corruption is `unreachable`; exit 5 help lacks the new code. This is M29 Task 2 only.

## Do

- In `Fetch`, a same-origin Referer gets the prior URL minus `User`, `Fragment` and `RawFragment`, keeping path/query spelling; cross-origin no Referer. Keep `StripUserinfo` and final URL payload semantics distinct from Referer and error target rendering. No changes to address guard, redirect auth, hop limit, `doHop`, replay, or rotation decisions.
- Use fixed safe diagnostics only, describing the error class when the existing errors justify it. Match `errors.Is`/`As` with context cancellation/deadline, `net.Error.Timeout`, `*net.DNSError` / `egress.ErrTargetDNS`, `syscall.ECONNREFUSED`, and typed TLS evidence (at least `*tls.CertificateVerificationError`; other identifiable standard TLS types/sentinels if relevant). Body interrupted flag supplies transfer evidence; cancellation/timeout when explicitly known are more specific. Do not copy raw transport text or expand the existing unrelated malformed Location check. Keep the two existing generic fallbacks for unknown/ambiguous causes, redacted `targetName` and read error envelope.
- After the existing rotation decision, map known gzip decoder failures to `CodeInvalidResponse = "invalid_response"` and safe gzip decoding text: typed header/checksum errors (also typed deflate corruption where identifiable); for incomplete stream use `io.ErrUnexpectedEOF` only on the existing explicit/framed gzip path if the helper says no transfer interruption. In the transparent route `resp.Uncompressed` plus EOF-shaped ambiguous error retains generic `unreachable`. Plain short body shows interruption. An error alone is no reason to change decoder, Accept-Encoding, body caps, retry/rotation, or search; `internal/egress/site.go` read-only.
- Map new code to read exit 5 and document it in `read --help`; correct the closely related Referer fragment statement. Keep Task 3 help revisions out of scope.
- Run targeted tests and `task check`. New fixtures are loopback/local DNS-only. Prefer test commands under a disposable offline network context if available; do not change resolver/config on the host. No live CLI/provider traffic or installs. Scratch `/tmp/0518/0522`.

## Read

- `work/0511-read-stress-followups.architect/job.md` Task 2 and common smoke limits, `DESIGN.md` §7, `AGENTS.md`
- `internal/read/{fetch,fetch_test}.go`, `internal/egress/site.go`, `internal/cli/{read,help,read_test}.go`

## Done when

Only approved source paths and your log changed (no commits); frozen tests and gate pass. Report decisions, check outcomes, and any limitations.

## Stop if

Existing typed transport evidence or the approved source scope cannot implement required cases safely. Record evidence and preserve frozen tests.
