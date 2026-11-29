---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The review of the absolute-cap implementation (job 0177) returned
four findings and five uncovered cases. The runner's triage: the
findings are real cascade defects (measured), and the five uncovered
cases are in-scope contract corners. This job transcribes them into
the same test file, extending the job-0175 pins. Two of the five
uncovered corners may already behave correctly — measure each one
first and, if the measured output already matches the expected
outcome, pin it as a regression case that must stay green; if it
does not, pin the expected outcome (it will fail for its intended
reason).

## Do

Append to `internal/read/extract_test.go`, in the job-0175 section's
idioms (helpers, `markerMatch`, `checkCapBound`, measured sizes in
comments). One test per case, named after it. Measure every fixture
through the real pipeline before pinning (`/tmp/0178-abs-cap-review-pins/`
scratch); the frozen pins' values must be the measured ones.

From the findings (each pin names the defect it forbids):

1. `exact-at-joinedwidth-cap` — a headingless body of exactly
   cap runes (probe: 400 `w` runes against a 400-char cap; the body's
   joined content is 401 runes with its terminator, so the cascade
   runs but nothing is dropped or cut). Expected: `truncated:false`,
   no marker, the body whole (the one-newline terminator overshoot
   is the runner's accepted exception — pin `truncated:false`, no
   `…` in content, and content starting with the full body). Today
   the code returns `truncated:true` with no marker: the pin fails on
   `truncated:true`.
2. `oversize-fence-atomic` — a headingless body that is ONE fenced
   code block alone over the cap (probe: `<pre><code>` of ~1700
   chars against a 400-char cap). Expected: the fence is atomic —
   never cut inside — so the whole block drops and the content is
   just the marker counting it: `… 1 paragraphs omitted (C chars)`
   with C the measured block size, `truncated:true`, and the content
   carries no fence line at all (no unbalanced ``` ever emitted).
   Today the code cuts mid-fence: the pin fails on the unbalanced
   fence. Add a second variant with a section: a short preamble, a
   section whose body is one oversize fence — heading line kept,
   fence dropped whole and counted, no fence lines in the content.
3. `four-backtick-fence-atomic` — a section whose markdown carries a
   four-backtick fence (html2md's answer to an embedded triple-
   backtick fence — the project's AGENTS.md trap) containing an inner
   ``` line and a blank line, over the cap. Build the fixture so the
   pipeline really emits the ````-run (measure it; construct the HTML
   so html2md renders the outer fence with the longer run). The
   cascade must treat the whole ````…```` block as one atomic
   paragraph: whatever the cap keeps, the emitted content either
   carries the complete outer fence or none of it — never an
   unbalanced or split one. Pin the measured kept/dropped split and
   assert the fence integrity explicitly.

From the uncovered cases (measure each; pin measured values):

4. `links-url-exactly-at-cap` — `--links` on `linksCapPage` (five
   41-rune links) with cap 21: the first link's URL is 21 runes, so
   its text cannot fit. Expected: one entry, empty text, the URL
   whole, content carrying `… 4 links omitted (164 chars)` and
   `… 20 chars omitted`, `truncated:true`.
5. `preamble-oversize-heading-section` — the default view: a
   100-rune preamble paragraph, then a section whose heading line
   alone is 138 runes, cap 200 (preamble + heading = 240 over the
   cap). Expected: the preamble kept whole, the section dropped
   whole and counted (`… 1 sections omitted (138 chars)`),
   `truncated:true`, no bare heading emitted.
6. `section-view-line-and-paragraph-cut` — `--section` with one
   matched section: heading line, then a first paragraph of three
   hard-broken lines (`<br>` breaks), then a second paragraph; cap
   admits exactly the heading plus the first two lines. Expected:
   heading + the first two lines kept, `… 1 paragraphs omitted
   (N chars)` and `… T chars omitted` as separate trailing marker
   lines (the composed form, whole-item line first), `truncated:true`.
   Pin the exact measured N and T.
7. `for-view-oversize-passage-cut` — `--for` on `forTiesPage` with
   cap 40: the top passage (68 runes) is cut within, never kept
   whole. Expected: `sections[0]` is `first` with `Chars` the cut
   length, content the `## First` heading line plus the measured
   cut runes, then `… 1 passages omitted (68 chars)` and the
   tail-cut marker, `truncated:true`.
8. `links-url-alone-over-cap` — `--links` on `longTextLinkPage`
   (60-rune text, 23-rune URL) with cap 10: the URL alone exceeds
   the cap. Expected: one entry with empty text and the URL
   rune-cut at the cap (measure the exact 10 runes), content just
   the tail-cut marker counting the rest, `truncated:true`.

Cases 4, 5, 7 and 8 may already pass — measure, and pin whatever
the measurement shows against the expected outcome above; a mismatch
between the measured output and the expected outcome is a finding,
not a reason to change the expectation: stop with the case name and
both outputs in `Blocked:`.

## Read

- `work/0177-abs-cap-review.reviewer/log.md` - the findings and
  uncovered cases this job transcribes
- `internal/read/extract_test.go` - the job-0175 pins and helpers
- `internal/read/slug.go`, `internal/read/views.go` - the
  implementation under pin
- `AGENTS.md` (project root) - the html2md fence trap
- `DESIGN.md` §7 cap block, view-payload block - the contract

## Done when

- the file compiles and every new case runs
- each case either fails for its intended reason or is a measured
  regression pin, recorded in your log
- your log is `status: done`

## Stop if

- a fixture cannot produce the shape a case needs through the real
  pipeline
- the measured output of a covered corner contradicts the expected
  outcome above
