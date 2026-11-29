---
status: working
---
## State
Base: ff9d0af1967e05c015c38defdf8cb8604b1017d1
Done: the five cases are pinned (case 1 RED for the message mismatch, cases 2-5 GREEN), every fixture measured through the real pipeline, the gate run: build clean, vet clean, gofmt clean, the only failing test in `go test ./... -count=1` is case 1. Commit left to the runner (this role writes no git).
Blocked: -
## Work
- read: work/0251-needs-js-review-pins.drafter/job.md — the task, the case list, the lint rule
- read: work/0251-needs-js-review-pins.drafter/log.md — the stamped header
- read: work/0250-needs-js-review.reviewer/log.md — the defect (extract.go:141 shell message) and the four uncovered cases
- read: work/0248-needs-js-cases.drafter/log.md — the fixture idioms, `needsJSArticlePage`, the probe/overlay lint method
- read: work/0221-m9-bounded-truths.architect/job.md — task 4, the frozen contract ("The message never claims script-built text for a body blip actually extracted")
- read: internal/read/extract.go — the empty branch (line 135) and the shell branch (line 141), `extractionFailure` (line 685), `plainBody`, `readPageMeta.hasScriptSrc`
- read: internal/read/extract_test.go — `pageResult`, `fetchErr`, `needsJSArticlePage`, the needs_js/empty pins at 141-230, the view helpers and `TestExtractViewTaxonomyFiresFirst`
- read: internal/cli/read_test.go — `readPage`, `runCLI`, `decodeErr`, `decodeReadArray`, the needs_js pins at 125-380, the view tests at 754-880
- read: internal/read/views.go — `View`/`ViewKind` and `ExtractView` (ViewSection takes ids in `Sections`)
- read: internal/read/model.go, internal/read/fetch_test.go, internal/cli/cli_test.go — `NeedsJS bool \`json:"needs_js"\``, `fetchErr`, `runCLI`/`decodeErr`
- changed: internal/read/extract_test.go — added `TestExtractNeedsJSShellMessageHedged` (case 1, hedged message pinned at extract level), `TestExtractNeedsJSShellEmptyMessageUnhedged` (case 2), `TestExtractNeedsJSFlagCarriesEveryView` (case 3, ExtractView under Outline/Links/Section); existing needs_js pins untouched
- changed: internal/cli/read_test.go — added `readPageType` (and `readPage` now delegates to it, same contract), `TestReadInlineScriptNeedsJSFalse` (case 5), `TestReadPassthroughNeedsJSKeyPresentAndFalse` (case 4)
- changed: work/0251-needs-js-review-pins.drafter/log.md — this log
- changed: /tmp/0251/{probe_test.go,cli_probe_test.go,overlay.json,cli_overlay.json,lint/extract.go,lint_overlay.json} — overlay-only scratch, never in the tree

## Fixture lint: measured through the real pipeline

Probe 1, `internal/read` overlay (`go test ./internal/read -run TestProbe0251Read -v -overlay /tmp/0251/overlay.json`), package `read`, real `read.Extract`/`read.ExtractView`:

- case 1 fixture (script src + `<article><p>Waiting for the app.</p></article>`) → `code="needs_js" message="the page has almost no text; its content is built by scripts"`; its clean twin → `content="Waiting for the app.\n" chars=21 needs_js=false`, i.e. **20 plain runes**, the inclusive shell cut. The page does carry an extracted body, so the unhedged claim is the defect.
- case 2 fixture (`<article></article>` + script src) → `code="needs_js" message="the page has almost no text; its content is built by scripts"` (no body at all — the pin holds today).
- case 3 fixture (`needsJSArticlePage(true)`) → outline entry `id="version-2-4" title="Version 2.4" level=2 chars=310`; `ViewOutline` → `needs_js=true content="" outline=1`; `ViewLinks` → `needs_js=true content=""` (empty links list present, the article carries no anchor); `ViewSection ["version-2-4"]` → `needs_js=true sections=1 content="## Version 2.4\n\n…"`; default view → `needs_js=true chars=311`, the 305 plain runes the 0248 log measured.

Probe 2, `internal/cli` overlay (`go test ./internal/cli -run TestProbe0251CLI -v -overlay /tmp/0251/cli_overlay.json`), the real `cli.Run` over `httptest`:

- case 4 fixture (`Content-Type: text/plain; charset=utf-8`, body `Release notes are plain text.`) → `exit=0`, payload `…"chars":30,"needs_js":false,"content":"Release notes are plain text.\n"…`, `content_type` echoed, `outline`/`links` empty lists.
- case 5 fixture (`<div id="root">Loading</div><script>render()</script>`) → `exit=0`, `"chars":8,"needs_js":false,"content":"Loading\n"` (7 plain runes) — no script src, so no flag and no shell error.

Probe 3, contract-shaped reference (`/tmp/0251/lint/extract.go`: the real file with only the shell branch's message hedged to "…; its content is likely built by scripts", the empty branch untouched), overlaid onto the real packages (`go test ./internal/read ./internal/cli -count=1 -overlay /tmp/0251/lint_overlay.json`) → `ok` both packages. So case 1's fixture is producible, its assertion is satisfied by exactly the one-line fix, and no existing pin depends on the unhedged shell message.

## Measured status per case (today's tree)

1. `TestExtractNeedsJSShellMessageHedged` — RED, intended reason: `extract_test.go:240: message "the page has almost no text; its content is built by scripts", want the hedged "the page has almost no text; its content is likely built by scripts" for a body blip did extract`. The fixture, the code (`needs_js`) and the extracted body (20 plain runes) are all measured; only the message wording is behind the contract.
2. `TestExtractNeedsJSShellEmptyMessageUnhedged` — GREEN: the empty branch's message is the unhedged one, measured.
3. `TestExtractNeedsJSFlagCarriesEveryView` — GREEN: `needs_js` true on the outline, links and section payloads, each beside its own measured view field.
4. `TestReadPassthroughNeedsJSKeyPresentAndFalse` — GREEN: exit 0, the key present and false, content verbatim.
5. `TestReadInlineScriptNeedsJSFalse` — GREEN: exit 0, the key present and false, `Loading\n` returned.

## Commands run

- `go test ./internal/read ./internal/cli -run 'TestExtractNeedsJS|TestExtractEmpty|TestReadNeedsJS|TestReadInlineScript|TestReadPassthrough' -count=1 -v` → the five new cases present: 1 FAIL (message mismatch above), 2-5 PASS; every pre-existing needs_js/empty pin still PASS
- `go test ./internal/read ./internal/cli -count=1 -overlay /tmp/0251/lint_overlay.json` → `ok` both (the hedged-message reference)
- `go build ./...` → BUILD-OK
- `go vet ./...` → no output, rc 0
- `gofmt -l .` → no hits
- `go test ./... -count=1` → FAIL only `internal/read`, exactly one test: `--- FAIL: TestExtractNeedsJSShellMessageHedged`; every other package ok (cli, config, egress, instance, runtime, search, state)
