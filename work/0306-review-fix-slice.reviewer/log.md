---
status: done
---
## State
Range: 214a6aa83e1e818c190eb73a61437a5edced47d7..3727fdaa6571977bb9f480897b03ae77dc8114d0
Blocked: -
## Work
- read: /tmp/0306/diff.patch
- read: work/0306-review-fix-slice.reviewer/log.md (opened at working; filled here)
- read: work/0306-review-fix-slice.reviewer/job.md
- read: internal/cli/help.go
- read: internal/read/fetch.go
- read: internal/read/extract.go
- read: internal/instance/settings.yml
- read: internal/cli/search_test.go (lines 1536-1686: bang-example contract)
- read: internal/cli/read_test.go (lines 2015-2065: exit-5 contract)
- grep: internal/cli/read_test.go test names and Location/status/start-tag mentions (no CLI test for http_error, redirect hop limit, bad Location, too_large, start-tag cap)
- not opened: read.go (exit mapping read.go:266 taken from the test comment only)

## Findings
- internal/cli/help.go (helpHeader, Exit codes row 5) - the global exit-5 row lists "refused format, unsupported media type, too large, blocked redirect" and omits http_error, which read emits (fetch.go CodeHTTPError) and which the patched read section now names; `blip --help` gives two different exit-5 causes lists. Pre-existing, not touched by the patch.

The two changed lines hold against the code:
- `:de !st` - settings.yml keep_only carries stackoverflow; search_test bangEngines maps st to stackoverflow; `!so` is not in the map. Resolves.
- read exit 5 - redirect_blocked (fetch.go refuseHop, hop limit, badLocationRefusal), unsupported_type (extract.go buildExtraction), http_error (fetch.go non-2xx final status), too_large (fetch.go bodyCap; extract.go guardStartTags). "refused or unreadable redirect" and "size or start-tag caps" are true; no cause named that read cannot emit (blocked_target is exit 2 per the header).
- The patch touches only internal/cli/help.go, two lines (hunks at 90 and 149). Nothing else.

## Uncovered
- Single URL `blip read <url>` where the fixture answers GET /missing with 404 and a short text/html body -> exit 5, stderr error.code http_error, stdout empty. No CLI test covers http_error's exit.
- Single URL whose fixture answers 302 with a Location header net/http refuses to parse (raw 0x7f byte in it) -> exit 5, error.code redirect_blocked, message does not echo the raw Location text.
- Single URL whose fixture answers 200 text/html with a body of 5 MiB + 1 byte -> exit 5, error.code too_large, no content on stdout.
- Fixture answers 200 text/html with 50001 `<p>` start tags -> exit 5 too_large; the same body served as text/plain -> exit 0 with content (passthrough skips the start-tag guard, so the help's "start-tag caps" wording applies to HTML only).
- Chain /h1 -> /h2 -> ... -> /h6 of same-host 302s, `blip read http://<host>/h1` -> exit 5, error.code redirect_blocked, message names hop 6 and "at most 5".
