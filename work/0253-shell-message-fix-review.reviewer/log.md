---
status: done
---
## State
Range: 7cfe994..e3dc811
Blocked: -
## Work
- read: work/0253-shell-message-fix-review.reviewer/job.md
- read: /tmp/0253/diff.patch
- read: internal/read/extract.go
- read: internal/read/extract_test.go
- read: work/0250-needs-js-review.reviewer/log.md
## Findings
- internal/read/extract.go:141 - the comment "only the empty branch above states script-built text as fact" is false: extractionFailure (extract.go, the no-article site) still returns the unhedged "its content is built by scripts" for a scripted page, so a future edit that trusts the comment could hedge or unhedge the wrong site. Behaviour is correct; the comment is not.
## Uncovered
- Scripted article whose body is exactly 21 plain runes, e.g. `<script src="/app.js"></script><body><article><p>Waiting for the apps.</p></article>` (measure the 21-rune count through Extract before pinning). Action: read. Expected: exit 0, needs_js true, content carries "Waiting for the apps.", no needs_js error. Pins the upper side of the shell cut the hedged message sits beside; no named test uses 21 runes.
- Same article as the pinned "Waiting for the app." (20 runes) but with no script src. Action: read. Expected: exit 0, needs_js false, content "Waiting for the app.", no error. Pins that the hedged shell message fires only on a page carrying a script src.
- Scripted page whose 20-rune body is "Waiting for the app." but whose only script is inline (`<script>render()</script>`, no src) in the head. Action: read. Expected: exit 0, needs_js false, content "Waiting for the app.", no error. Pins that the shell branch keys on src alone, so the hedged message is unreachable without a src.
