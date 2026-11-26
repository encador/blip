---
agent: drafter
files:
  - internal/search/search_test.go
---

# 0099 — transcribe the review-0098 uncovered cases (job 0091, task 1b)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 1b, triage
of review 0098 (`work/0098-config-usability-review.reviewer/`): four
of the reviewer's five uncovered cases are in scope and become pins.
The fix (writer 0097, commit 573f91d) is already in the tree, so each
pin is expected **green** — a red one is a finding that names a fix
job, never a test to relax.

## Do

First measure each case through the real pipeline (scratch
`/tmp/0099/`, a scratch Go module with `go.mod`/`go.sum`,
`internal/egress`, `internal/build`, `internal/search` and
`internal/testutil` copied in, or a scratch test in the repo's own
`internal/search` if simpler — but nothing repo-side is written before
the measurements are in your log). Then write the pins into
`internal/search/search_test.go`, extending the `TestConfigUsability*`
section in the idiom the drafter 0096 established (table entries,
hand-written JSON bodies, `onlyRequest`), never modifying any existing
case.

The four cases, by name (the reviewer's wording, the contract's):

1. `{"Engines":[{"name":"brave","enabled":true}]}` at 200 → `Config`
   errors, one recorded request to `/config`. The case-variant spelling
   must not pass: the literal lowercase `engines` key is the usability
   rule, and encoding/json matches struct fields case-insensitively —
   the raw-object probe is the only guard (reviewer case 1, constructible
   per encoding/json decode.go:812 map exact-key lookup).
2. `{"version":"2024.11.1+5f1c2d9","limiter":{"enabled":true},
   "public_instance":true,"engines":null}` at 200 → error: present
   scalars must not rescue a null engines key (reviewer case 2).
3. `{"engines":  null }` (raw value ` null ` with surrounding
   whitespace) at 200 → error: mirrors Do's
   `TestWhitespaceAroundNullResultsIsUnreachable` for the new
   `usableEngines` trim (reviewer case 3).
4. `null` (top level, the whole body is JSON null) at 200 → error, not
   a zero-value success: json.Unmarshal of null into a map leaves the
   map nil with no error, so the engines key is absent (reviewer case
   4, constructible per encoding/json decode.go:906-907).

Cases 1, 2 and 4 sit in the errors table (`TestConfigUsabilityErrors`
idiom: error + `onlyRequest`); case 3 likewise errors — all four are
error assertions. If a measurement shows a case does **not** error
today, stop: write nothing, report the measurement under Blocked — that
case names a fix job, and no pin is relaxed.

A fifth reviewer case (302 to a same-server path serving a valid body)
was discarded at triage: 302→error-with-one-request is already pinned
for Config (`TestInstanceSurface302`), and the status gate fires
before any body handling, so the target's body is invisible to the
rule. Do not transcribe it.

## Read

- `work/0098-config-usability-review.reviewer/log.md` — the cases you
  transcribe, with their evidence.
- `internal/search/instance.go` — the implementation under pin:
  `Config`, `usableEngines`, the raw-object probe.
- `internal/search/search_test.go` — the `TestConfigUsability*`
  section you extend, and `TestWhitespaceAroundNullResultsIsUnreachable`
  (case 3's mirror).
- `work/0096-config-usability-tests.drafter/log.md` — the measured
  facts behind the original four pins.

## Done when

- Your log lists the measured result of each case through the real
  pipeline before any pin is written.
- `internal/search/search_test.go` carries the four new pins in the
  0096 idiom; no existing case modified.
- All four pins green and the full gate green, run as written:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.

## Stop if

- A measured case does not error today → stop, write nothing, report
  the measurement under Blocked (it names a fix job; no pin relaxed).
- The case list needs a decision this job does not cover → report it
  under Blocked; never invent contract.
