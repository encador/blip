---
status: done
---
## State
Base: e12079d90e7ab74325396e0f7af7674577c400aa
Done: the two test files carry the eight frozen cases (cases 1,2,5,6,7-content,8 red today; 3,4,7-shell green); every fixture measured through the real pipeline twice — the repo's Extract/read pipeline via /tmp overlay probes, and the whole frozen suite re-run green against a scratch reference implementation of the contract (/tmp/0248/lint, never committed). Gate: `go build ./...` rc 0, `gofmt -l .` empty, all packages vet-clean and test-green **except** `internal/read`, whose test build fails on the fixed key the contract introduces: `doc.NeedsJS undefined (type *read.Document has no field or method NeedsJS)`. That build red is case 1/2/8's intended missing-key failure, named by the case list itself ("asserting `doc.NeedsJS == true`"); it disappears the moment the writer adds the field, and it is the one reason the job's "`go vet ./...` clean" line cannot hold on this draft.
Blocked: -
## Work
- read: work/0248-needs-js-cases.drafter/job.md — the task, case list, allowlist
- read: work/0221-m9-bounded-truths.architect/job.md — task 4, the contract
- read: work/0247-needs-js-returns.runner/job.md — the runner job
- read: internal/read/extract.go — buildExtraction's threshold block, plainBody, extractionFailure, articleMarkdown
- read: internal/read/model.go — Document (the new fixed key's home), the taxonomy codes
- read: internal/read/views.go, internal/read/slug.go — defaultPayload/joinParts/assemble (content composition the pins measure)
- read: internal/read/extract_test.go — pageResult, fetchErr, the existing needs_js/empty pins
- read: internal/cli/read_test.go — readPage, runCLI, decodeErr, decodeReadArray, the existing needs_js/empty/multi pins
- read: internal/cli/read.go — single-vs-multi payload, readFailure entry shape, exit mapping
- read: internal/cli/cli_test.go (runCLI, decodeErr), internal/read/fetch_test.go (fetchErr) — helper idioms
- read: DESIGN.md §7 (payload example, cap block, content types, extraction notes, taxonomy rows) and DECISIONS.md 2026-11-28 entries
- changed: internal/read/extract_test.go — added `needsJSArticlePage` (A/B fixture), `TestExtractNeedsJSReturnsContent` (case 1), `TestExtractNeedsJSCleanTwin` (case 2), `TestExtractNeedsJSShellPage` (case 3 shell guard); rewrote `TestExtractNeedsJSPlainTextThreshold` (case 8 correction: success + `NeedsJS` true + prose present, correction noted in the test comment). Existing loader (`TestExtractNeedsJS`) and empty (`TestExtractEmpty`) guards untouched.
- changed: internal/cli/read_test.go — added `needsJSArticlePage`, `TestReadNeedsJSReturnsContent` (1), `TestReadNeedsJSCleanTwin` (2), `TestReadNeedsJSShellExit` (3), `TestReadNeedsJSMultiMixed` (5), `TestReadNeedsJSKeyPresentAndFalse` (6), `TestReadNeedsJSPlaceholderShellStaysError` (7 shell side, 20 plain runes), `TestReadNeedsJSPlaceholderAboveCutReturns` (7 content side, 23 plain runes, chars pinned at the measured 24). Existing `TestReadNeedsJSExit` (loader) and `TestReadEmptyExit` (4) untouched.
- changed: work/0248-needs-js-cases.drafter/log.md — this log
- changed: /tmp/0248/{probe_test.go,cli_probe_test.go,lint/*} — overlay-only scratch, never in the tree

## Fixture lint: measured through the real pipeline

Probe 1, `internal/read` overlay (`go test ./internal/read -run TestProbeFixtures -overlay /tmp/0248/overlay.json`), package `read`, `read.Extract` on each fixture; "clean" = the script tag removed so today's pipeline yields the body:

- A/B article scripted → `needs_js: the page has almost no text; its content is built by scripts` (today's discard)
- A/B article clean → `plain=305 chars=311 outline=1 content="## Version 2.4\n\nThe scheduler … no longer clears the cache. … A dashboard chart shows the retry count.\n"` (305 plain runes, ~300 as the case line words it)
- shell-20 scripted → `needs_js` error; clean → `plain=20 chars=21 content="Waiting for the app.\n"` (exactly at the ≤20 cut)
- stub-23 scripted → `needs_js` error; clean → `plain=23 chars=24 content="All systems are normal.\n"` (one stub above the cut)
- shell page (`<article></article>` + script) → `needs_js`; clean twin → `empty: nothing extractable on the page`
- loader fixture (`<div id="root">Loading</div>` + script) → `needs_js`; clean twin → `plain=7 chars=8` (the job's measured 7)
- empty page, no script → `empty`
- link-heavy fixture (case 8) → `plain=311 chars=889 outline=0` (the case line estimated ~220 plain runes; measured 311 — still below the 500 threshold, so the contract flags it rather than erroring)

Probe 2, `internal/cli` overlay (`go test ./internal/cli -run TestProbeCLIReadNeedsJS -overlay /tmp/0248/cli_overlay.json`), the real `cli.Run` over `httptest` pages:

- scripted article → `exit=3 stderr={"error":{"code":"needs_js","message":"the page has almost no text; its content is built by scripts"}}`, stdout empty
- clean article → `exit=0`, one entry, `chars=311`, no `needs_js` key
- flagged + clean page, two URLs → `exit=0`, entry 0 `{url, error:{code:"needs_js",…}}`, entry 1 a document (`chars=226`, two outline entries)
- two ordinary pages → `exit=0`, two documents, no `needs_js` key
- shell-20 scripted → `exit=3` `needs_js`; stub-23 scripted → `exit=3` `needs_js`

Probe 3, contract-shaped reference implementation (`/tmp/0248/lint`: `model.go` with `NeedsJS bool \`json:"needs_js"\``, `extract.go` with the pinned shell rule — empty or ≤20 plain runes with scripts → `needs_js`, 21+ below 500 → returns flagged), overlaid onto the real packages:

- `go test ./internal/read -overlay /tmp/0248/lint_overlay.json` → `ok` (whole package, incl. the rewritten case 8)
- `go test ./internal/cli -overlay /tmp/0248/lint_overlay.json` → `ok` (whole package, incl. cases 1,2,5,6,7 and the green guards)
So every fixture is producible through the real pipeline with the facts its case line assumes.

## Measured status per case (today's tree)

1. `TestExtractNeedsJSReturnsContent` — RED: `internal/read` test build fails, `doc.NeedsJS undefined` (the fixed key is missing); the same fixture measured today at CLI level exits 3 `needs_js` with the false "built by scripts" message. Intended reason: the flag/return behaviour does not exist.
2. `TestExtractNeedsJSCleanTwin` — RED: same build failure at extract level; CLI twin `TestReadNeedsJSCleanTwin` fails `read_test.go:218: needs_js <nil>, want false on a page that carries no script` (the clean page returns exit 0 today, key absent). Intended reason: missing key.
3. `TestExtractNeedsJSShellPage` + `TestExtractNeedsJS` (loader) + `TestReadNeedsJSShellExit` + `TestReadNeedsJSExit` — GREEN (exit 3 `needs_js` / taxonomy code, measured).
4. `TestExtractEmpty` — GREEN, the fixture/assertion already pinned exactly this case (`empty`, no script); left unchanged.
5. `TestReadNeedsJSMultiMixed` — RED: `read_test.go:276: needs_js <nil>, want true for the flagged article` — today the array is `[{url,error:{code:needs_js}}, document]` at exit 0, so the flagged URL is a failure entry, not a flagged document. Intended reason: wrong classification/entry shape.
6. `TestReadNeedsJSKeyPresentAndFalse` — RED: `read_test.go:307: the needs_js key must be present on a single-URL entry`. Intended reason: missing key.
7. `TestReadNeedsJSPlaceholderShellStaysError` — GREEN (20 plain runes → exit 3 `needs_js`). `TestReadNeedsJSPlaceholderAboveCutReturns` — RED: `read_test.go:365: read: exit code 3, want 0 for a 23-plain-rune scripted stub`. Intended reason: wrong exit/classification.
8. `TestExtractNeedsJSPlainTextThreshold` (rewritten) — RED: `internal/read` build fails on `doc.NeedsJS`; measured fixture `plain=311 chars=889`. Pin correction recorded in the test comment: the old `needs_js`-error expectation is replaced by exit-path success with `needs_js: true` and the prose present, forced by the 2026-11-28 user decision.

## Commands run

- `go build ./...` → BUILD-OK
- `gofmt -l .` → no hits
- `go vet ./...` → red only on `internal/read_test`: `internal/read/extract_test.go:166:10: doc.NeedsJS undefined` (plus 184, 585); every other package vet-clean (`go vet` over all packages except `internal/read` → no output)
- `go test ./... -count=1` → FAIL only `internal/cli` (the five intended cases above) and `internal/read` (build, intended); config, egress, instance, runtime, search, state green
- `go test ./internal/cli -run 'TestReadNeedsJS|TestReadEmptyExit|TestReadSingle|TestReadMulti' -v` → cases 3,4 and 7-shell PASS; 1,2,5,6,7-content FAIL with the messages above
- overlay lint runs as quoted under "Fixture lint" → all green against the contract-shaped reference
