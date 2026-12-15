---
status: done
---
## State
Range: 6ff362bd02931609e9d84855c78c5b8fb0b78e0e..083c9a60714f15f14d05c92f6bf83a95be3db625
Blocked: -
## Work
- read: /tmp/pi-reviewer-0476-3jfue6vt/diff.patch
- read: work/0476-review-redirect-fetch-freeze.reviewer/job.md
- read: work/0476-review-redirect-fetch-freeze.reviewer/log.md
- read: internal/read/fetch_test.go
- read: internal/read/fetch.go
- read: internal/egress/site.go
- read: internal/egress/egress.go (NewBrowserRequest context)
- read: Taskfile.yml
- read: go.mod
## Findings
- none
## Uncovered
- material: internal/read/fetch_test.go:1361 - named http://192.0.2.1:48240/start through a 2-endpoint tunnel pool with allowPrivate=false, /start → http://127.0.0.1:48240/x; expect blocked_target, 0 rotations, ProxyURL = first endpoint, exactly one CONNECT (192.0.2.1) and no /x hit, so a guard error on a redirect hop can never be classified as rotatable; the guard-on-redirect tests use a single proxy and the pool terminal-refusal tests have no redirect.
- material: internal/read/fetch_test.go:2165 - named http://127.0.0.1:PORT/start with no credentials through a 2-endpoint pool, /start → http://user:pw@127.0.0.2:PORT/hop (cross-site explicit Location credentials), first /hop 503 then ok; expect Basic auth on both /hop attempts only, no Authorization or Referer on /start, stripped FinalURL, 1 rotation; pooled credentialed retries are only checked on same-host Location hops, so a cross-site retry that drops or leaks the Location credentials would escape.
- optional: internal/read/fetch_test.go:391 - direct https://127.0.0.1:PORT/start → https://127.0.0.2:PORT/target with TLS roots for both hosts; expect the hop followed, SNI of the second host and no downgrade refusal; direct HTTPS cross-site is otherwise only covered through an http→https upgrade and through SOCKS.
- optional: internal/read/fetch_test.go:316 - an explicit credentialed cross-site Location followed by a relative /after redirect; expect no Authorization on /after, stripped same-origin Referer and stripped FinalURL; relative no-inherit is only exercised on same-origin plain-HTTP hops.
