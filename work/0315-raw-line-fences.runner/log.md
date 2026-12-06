---
status: done
---
## State
Base: 64fe49c90b22ff9f67f4c0ea1f9ac9bcd8c5660f
Task: 0308 task 2
Done: Task 2 delivered. All 21 added public cases/subtests green; final project gate, shared-recognizer source audit, required fresh loopback CLI smoke, and separate black-box exploration completed.
Blocked: -
## Work
- read: `work/0315-raw-line-fences.runner/{job,log}.md`, `work/0308-read-bounds-and-fences.architect/job.md` including Task 2, jobs `SKILL.md`, `AGENTS.md`, `DESIGN.md` §7, `DECISIONS.md` related rows and 2026-12-04, `internal/read/{slug,rank,extract}.go`, `work/0316-raw-line-fence-pins.drafter/job.md`.
- dispatch: 0316 drafter at `task/0315-raw-line-fences` / `7ad9369`; only dispatch records and this log dirty.
- read: `work/0316-raw-line-fence-pins.drafter/log.md`, added assertions in `internal/{read/extract,cli/read}_test.go` via diff, `/tmp/0315/freeze.log` diagnostics.
- dispatch: 0316 returned on unchanged branch/HEAD with only allowed paths dirty. Independent format-gated project run: build/vet/format passed; the eight API and four CLI red assertions failed for expected outline, marker-only, or `no_match` results, and nothing else failed. Reviewed the literals, cap, passage count and negative-control taxonomy against the contract.
- commit: `0692d8f` 0315 raw-line-fences: freeze public fence pins.
- read: `work/0317-share-raw-line-fences.writer/job.md`.
- dispatch: 0317 writer at `task/0315-raw-line-fences` / `0692d8f`; only its records and this log dirty.
- read: `work/0317-share-raw-line-fences.writer/log.md` and implementation diff in `internal/read/{extract,rank,slug}.go`.
- dispatch: 0317 returned on unchanged branch/HEAD with only allowed paths dirty. Independent format-gated project run passed all packages and all frozen pins. `rg` verified only `fenceOpen`/`fenceClose` in the named consumers with `plainBody` untouched.
- commit: `0d94937` 0315 raw-line-fences: share raw-line fence recognition (green candidate).
- read: `work/0318-review-raw-line-fences.reviewer/job.md`.
- dispatch: 0318 reviewer at `task/0315-raw-line-fences` / `0d94937`; only its records and this log dirty.
- read: `work/0318-review-raw-line-fences.reviewer/log.md`, `internal/read/extract_test.go` existing sniff controls; searched existing tests and both `firstLine` callers.
- dispatch: 0318 returned with branch/HEAD unchanged and only its records plus this log dirty. Reviewer did static review; runner built `7ad9369` from `git archive` and `0d94937` with `go build -o` under `/tmp/0315`, probed HTTP 200 plus declared type on loopback, subprocess timeout 5 s, decoded JSON.
- measured: base `text/plain` body `#\r\n## B\r\nbody\r\n` outline `[section b]`, candidate `[]`; candidate `--for fencedtoken` removes both CR bytes from a raw ` ```\r\r ` would-be closer at end of section body, thereby rendering a closer. Base plain-indented ordinary prose at cap 30 keeps the entire opening paragraph + 299-char tail paragraph marker; candidate rune-cuts it and adds a 2-char marker. Candidate also returns new leading indent for the same ordinary prose in ranking.
- measured review controls on candidate: four-space would-be closer inside a headed real fence and a headed unclosed real fence both rank the token inside hidden `## B` with sole outline `a`. A two-space valid fence after `Keep this.` at cap 50 drops whole with one-paragraph marker. Raw four-space markers in a list are not fences under this contract; an HTML `<ol><li>item<pre><code>alpha\n\nbeta\n</code></pre></li></ol>` with article prose rendered actual three-space delimiters, so that pipeline is not a counterexample.
- commit: `50e5b20` 0315 raw-line-fences: record review and measured triage.
- read: `work/0319-pin-fence-review-edges.drafter/job.md`.
- dispatch: 0319 drafter at `task/0315-raw-line-fences` / `50e5b20`; only its records and this log dirty.
- read: `work/0319-pin-fence-review-edges.drafter/log.md`, added assertions in `internal/read/extract_test.go`, `/tmp/0315/review-freeze.log` diagnostics.
- dispatch: 0319 returned with branch/HEAD unchanged and allowed paths only. Independent format-gated freeze: four expected failures (`CRLFPlainSniff`, `CRLFCloserFor`, `IndentedProseCap`, `IndentedProseFor`); all other checks passed, including `IndentedCloserInside` and `IndentedFenceCap`. Double-CR defect also existed on base, but must be fixed to satisfy the new raw-line rule. The exact 92-rune omission pin includes both valid delimiter indents, matching the atomic stored block.
- commit: `2c522f8` 0315 raw-line-fences: pin fence edges and trim regressions.
- read: `work/0320-fix-fence-edge-trimming.writer/job.md`.
- dispatch: 0320 writer at `task/0315-raw-line-fences` / `2c522f8`; only its records and this log dirty.
- read: `work/0320-fix-fence-edge-trimming.writer/log.md` and three-source fix diff.
- dispatch: 0320 returned with branch/HEAD unchanged and allowed paths only. Independent format-gated run passed; no frozen or other failures. Trim-only comparison with shared opener does not drive fence state; request fix review of that boundary and cap composition.
- commit: `c5cc14f` 0315 raw-line-fences: preserve fence bytes and prose trim.
- read: `work/0321-review-fence-edge-fix.reviewer/job.md`.
- dispatch: 0321 reviewer at `task/0315-raw-line-fences` / `c5cc14f`; only its records and this log dirty.
- read: `work/0321-review-fence-edge-fix.reviewer/log.md`.
- dispatch: 0321 returned with branch/HEAD unchanged and scoped records only. Static review limits: omitted unrelated slug functions and view plumbing; runner measured the reported behaviors with freshly built `c5cc14f` and saved base binaries on loopback.
- measured: valid CRLF closer is preserved byte-for-byte in uncapped default on both base and fix; ranked fix preserves the closer's CR while base stripped it. For `    Keep this opening paragraph.\n    ` + triple backticks + blank + `Tail text`, base ranking trims only the first prose line's indent, fix retains it. Cap 15 with four spaces + triple backticks + `long inline text ` ×8 + triple backticks emits an unindented triple-backtick run followed by `long inline` before markers on both base and fix, inventing a fence.
- commit: `1c97b7f` 0315 raw-line-fences: record cap composition review.
- read: `work/0322-pin-fence-trim-compositions.drafter/job.md`.
- dispatch: 0322 drafter at `task/0315-raw-line-fences` / `1c97b7f`; only its records and this log dirty.
- read: `work/0322-pin-fence-trim-compositions.drafter/log.md`, test additions in `internal/read/extract_test.go`, `/tmp/0315/composition-freeze.log` diagnostics.
- dispatch: 0322 returned with unchanged branch/HEAD and only allowed paths; its log remains `working`, so treated as interrupted, not proof of completion. Salvaged the in-scope tests after reviewing both assertions against the measured literals and running the independent format-gated freeze. Only `TestExtractForFenceMarkerProseTrim` and `TestExtractCapIndentedInlineSpanKeepsIndent` were red for expected first-line differences, all other checks green. Fixture starts with four spaces as shown by the literal and rune-prefix assertion.
- commit: `8c0bf23` 0315 raw-line-fences: pin mixed and clipped marker lines.
- read: `work/0323-preserve-marker-edge-only.writer/job.md`.
- dispatch: 0323 writer at `task/0315-raw-line-fences` / `8c0bf23`; only its records and this log dirty.
- read: `work/0323-preserve-marker-edge-only.writer/log.md` and three-source fix diff.
- dispatch: 0323 returned with branch/HEAD unchanged and allowed paths only; independent format-gated project run passed. Edge shape is used only for trim of the first content line; shared raw opener and closer still alone set fence state.
- commit: `cdc3a01` 0315 raw-line-fences: preserve only delimiter-shaped leading edges.
- read: `work/0324-review-marker-edge-fix.reviewer/job.md`.
- dispatch: 0324 reviewer at `task/0315-raw-line-fences` / `cdc3a01`; only its records and this log dirty.
- read: `work/0324-review-marker-edge-fix.reviewer/log.md`.
- dispatch: 0324 returned with branch/HEAD unchanged and scoped records only. Static-only review; runner will cover representative additional variants in smoke. No original failure survived any committed fix.
- commit: `da23cdf` 0315 raw-line-fences: close marker trim review. Built committed candidate with `go build -o /tmp/0315/blip .`.
- read: `work/0325-smoke-raw-line-fences.tester/job.md`.
- dispatch: 0325 tester at `task/0315-raw-line-fences` / `da23cdf`; only its records and this log dirty. Public CLI exploration is useful beyond scripted fixture replay (mixed delimiter forms and HTML rendering).
- read: `work/0325-smoke-raw-line-fences.tester/log.md`.
- dispatch: 0325 returned with branch/HEAD unchanged and only its scoped records plus this log dirty. Black-box variants covered mixed mark/run combinations, tabs/NBSP, CRs, snippets and labels, multibyte cap cuts, and one HTML `<pre>`/table page. No separate `--section`/`--links` live runs or external services/load runs (outside smoke); full package suite passed.
- smoke: Independently ran 28 calls of fresh `/tmp/0315/blip` built at `da23cdf` (plus same-fixture comparisons with `/tmp/0315/base-blip` built at `7ad9369`). Python `ThreadingHTTPServer` bound `127.0.0.1:0`, ready before invocation, sent HTTP 200 with declared `text/markdown`/`text/plain`, exact Task 2 literals and no redirect/compression. Used `read --allow-private` and the applicable view/cap flag, fresh paths and 5 s timeout per call; decoded the whole single-URL array, checked `chars == len(content)` in runes and empty stderr on success, empty stdout and JSON stderr on `no_match`. LF and CRLF default/outline/for IDs `opening, closing`, plain `opening`, the three positives each one passage with hidden heading and token. Long fixture kept all 1316 runes including the false closer and internal blank in one ranked passage; unfenced target exit 3 `no_match`. Cap 50 retained each literal spaces/tab marker and opening paragraph, outline empty and truncated true, 299-char tail omitted. Follow-up smoke confirmed bare-CRLF sniff, double-CR ranked suffix, 92-rune atomic two-space fence drop, mixed trimmed prose/literal marker, headingless cap-15 and cap-4 plus headed cap-61 clipped markers, and CRLF leading prose and valid closer byte retention in an isolated ranked passage. Server shut down.
- acceptance: final `go build ./... && go vet ./... && fmt="$(gofmt -l .)" && { [ -z "$fmt" ] || { printf '%s\n' "$fmt"; false; }; } && go test ./... -count=1` passed with no formatting output. `git diff --check` clean. `rg` audit of `internal/read/{extract,rank,slug}.go`: one opener and one closer decide fence state from raw input across sniff/sections/packing/scoring/cap; trim-only marker shape and hypothetical trimmed comparisons do not set fence state. The `plainBody` heuristic is unchanged. Only contracted source and test paths changed outside `work/`.
- cleanup: disposable smoke, baseline build and sub-job scratch removed after recording evidence; delivery commit records this log and tester records only.
## Decisions
- Preserve the `plainBody` prefix heuristic as-is: it measures `needs_js` only, does not track fence state, and is expressly excluded from the task.
- Tester triage: base vs final decoded payloads (ignoring the two URL fields) were identical for ordinary indented prose `# H\n\n    one two three four\n` at cap 28, and `# K\n\n    ` plus three backticks at cap 5. The former is the existing ordinary block trim, not a retained marker; the latter overshoots only by the uncharged omission note (DESIGN §7). Under `--for`, text shaped like a destination inside a fence is code and ranks; after a closer the ordinary link destination is excluded, confirmed in the same fixture. Passage metadata belongs under `sections` by DESIGN §7, not a new `passages` key. These are not defects; no new pins or fixes.
- Marker fix review triage: a rune cut of a span with legal fence indentation (0–3 spaces) can leave an apparent opener even when the original indentation is retained; this is the existing generic inline-span rune-cut behavior and does not strip indentation from a rejected indented marker. Do not broaden this task into protecting all partial inline spans from generic cap cuts. The four-space headed/cap-4/rank and CRLF-leading-prose variants compose existing pins; no separate tests for each. Verify representatives in smoke; the tiny rank variant may pack its tail in the same passage by design (900-char target).
- Fix review triage: retaining a valid closer's CR/spaces is allowed and avoids mutating delimiter data; no guarantee of CRLF normalization, and no additional pin for it. Mixed prose/marker blocks should still trim leading ordinary prose when it is not the marker itself; pin rank as representative, not a redundant mixed cap pin. Cap fallback on indented inline spans must keep indentation even when the complete trimmed line was not an opener; pin and fix it as a concrete composition of the inline-code and retained-marker requirements. Do not change generic nonindented inline-span rune cuts.
- Review triage: fix the measured bare-CRLF sniff regression, fence-edge CR loss, and ordinary-prose trim regressions, with pins. Keep existing table-row trimming: a `|` line cannot be a backtick/tilde marker, and table-row packing is explicitly preserved. No new list parser; use the four-space would-be closer plus an unclosed fence as one representative composition of already-tested indent/closer rules. A two-space oversized fence gets a green cap pin (fence atomicity at permitted indentation). The case 3 frozen assertion correctly tests trailing text; its message calls the four-character false closer shorter relative to the five-character real closer, not the reason it remains open; no functional issue.
