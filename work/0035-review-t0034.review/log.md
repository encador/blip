---
status: done
---
## State
Range: not stated in job; patch read from /tmp/0034/diff.patch
Blocked: -
## Work
- read: work/0035-review-t0034.review/job.md
- read: /tmp/0034/diff.patch
- read: DESIGN.md (lines 58-87, §3; plus a grep for encoding terms)
- read: internal/cli/cli.go
- read: internal/cli/search.go
- grep only (not full read): internal/cli/search_test.go, internal/cli/cli_test.go, internal/cli/config_test.go
## Findings
- internal/cli/cli.go:77 - failAs keeps a text fallback `fmt.Fprintf(stderr, "blip: %s\n", message)` on the json.Marshal error branch, so the error path still has a `blip: <message>` text branch, which DESIGN §3 says must not survive. It is unreachable in practice (marshalling a struct of two strings does not fail), so this is a literal contract miss, not a live output break.
## Uncovered
- search with upstream 302 and no Location header (external bang, empty target): expect exit 2, code external_bang, stderr message exactly "external bang redirect (status 302) not followed". search_test.go:603-605 checks only the code, so the status-only message text is unpinned.
- search against an instance returning 403 (format refused): expect exit 5, code format_refused, message "instance <base> refused format=json: enable search.formats: [html, json] in settings.yml". search_test.go:452-456 checks only the code and exit.
- search against an instance returning 500: expect exit 4, code http_error, message "instance <base> returned HTTP 500". search_test.go:471-475 checks only the code and exit.
- search where the envelope's unresponsive_engines is [[], ["brave","Suspended: too many requests"]]: expect exit 0, stdout the envelope, and stderr exactly one line "blip: unresponsive engine brave: Suspended: too many requests" (the empty entry emits nothing). No frozen case sends an empty entry.
