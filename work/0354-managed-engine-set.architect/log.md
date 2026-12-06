---
status: done
---
## State
Base: e416ac42d184a8c51d9f2908ff47b1d02ccb4d0c
Integration: dev
Active: -
Done: Task 1 delivered by runner 0355; M15 acceptance verified on integration `0814c84`.
Remaining: -
Blocked: -
## Work
- Approved job 0354.
- Froze the M15 contract.
- Dispatched task 1 to runner 0355.
- Squashed task 1 onto integration.
- Passed the project gate with no formatter hits.
- Verified baseline recreation, exact mounted bytes and digest labels, and candidate idempotence on pinned image `sha256:a7fc607aa6723f5a8982105bcc5ffba4d1b9fc7c6922a31a88d6e4cba49ef12a`.
- Verified `/config` advertised the exact seven engines enabled, with `google cse images` the sole image engine.
- Measured attributed live hits for Google CSE (20), Google CSE Images (20), GitHub (30), Stack Overflow (10), and MDN (10), all HTTP 200 and responsive.
- Recorded DuckDuckGo CAPTCHA and Brave rate limiting on the closing real queries, both HTTP 200 with zero results and explicit unresponsive entries.
- Verified named core doctor exit 0 in 1.775 s and full doctor exit 5 in 1.594 s with only DuckDuckGo and Brave failing and no call-level problems.
- Verified the four required CLI searches, each exit 0 with 10 results and no unknown bangs.
- Removed the disposable instance, namespace and scratch while preserving the existing instance.
## Decisions
- Task 1 delivered: clean, scoped branch; runner gate and live matrix passed, with both requested web engines enabled despite upstream probe findings; no confirmed out-of-scope follow-up.
