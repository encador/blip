---
status: done
---
## State
Range: 784120e56bb24d81257f8b778855b7edcfd590b4..0dcd0b6859d8e2bad69965844744855f9437400e
Blocked: -
## Work
- read: work/0489-review-read-redirect-help.reviewer/job.md, /tmp/pi-reviewer-0489-yuxm2qmz/diff.patch, internal/cli/help.go, internal/read/fetch.go, internal/cli/read.go, internal/cli/read_test.go, work/0489-review-read-redirect-help.reviewer/log.md
## Findings
- none
## Uncovered
- material: origin answers 302 with no Location header; read it directly with --allow-private; expect exit 5 error.code http_error, no redirect_blocked and no second request — the new locationless-status claim has no named-test pin, so a misclassification to redirect_blocked or unreachable escapes.
- material: --proxy SOCKS fixture with a public-class 192.0.2.1 origin (no --allow-private) redirecting to http://127.0.0.2:<port>/done; expect exit 2 blocked_target, no CONNECT to the private destination and no rotation — pinned guard refusals are named-URL only, so losing the guard on a redirect destination or routing it as redirect_blocked escapes.
- material: 302 Location carrying user:sekret@ to a /next that returns 503 on the first pool attempt and content on the alternate; expect exit 0 with Basic auth on both /next attempts, no Authorization on the origin hop, proxy_rotations 1, and no "sekret" in url, final_url or stderr — pins "survives retries" and userinfo-free fields/diagnostics on a credentialed redirect target.
- material: 302 with an unusable, credential-bearing Location (invalid host like http://user:sekret@%zz/); expect exit 5 redirect_blocked naming only the referring URL, no target or credential in the message and no destination request — the named tests pin the opposite renderable-target case, so echoing the raw header would not be caught.
- optional: http origin redirecting to the TLS fixture's https://localhost:<port>, run through the TLS child with absent roots then trusted roots; expect exit 4 unreachable with no HTTP request observed, then a trusted success — composes the help's "HTTPS upgrades allowed, normal TLS verification and no bypass" beyond the directly named https URL.
