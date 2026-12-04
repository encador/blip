---
agent: architect
milestone: M14
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
  - internal/search/instance.go
  - internal/search/search_test.go
  - internal/cli/doctor.go
  - internal/cli/doctor_test.go
---

## Why

M14 only: fix the remaining `PLAN.md` open issue, `doctor --probe`
using a display prefix as engine identity. A fresh CLI at `fa5103e`
against a disposable loopback fixture reproduced it. `/config` served
an enabled engine A and a disabled engine B, both 501 runes long and
sharing the same 500-rune prefix. Every per-engine response listed
only full A as unresponsive. The default probe sent the prefix and
reported exit 0 with A healthy; `--all-engines` sent it twice and
reported both healthy. Naming either full engine exited 2 after
`/config`, whereas naming the prefix selected both and exited 0.

`search.Config` caps `InstanceEngine.Name` during decode, and doctor
uses that same field for selection, request construction, and display.
`search.Probe` already compares the requested name to the upstream
unresponsive entry by exact equality. Fix the identity at its source
and keep the cap at the output boundary.

## Do

On approval, add M14 as open in `PLAN.md` and move only the doctor
identity issue from Open Issues into its milestone scope. Before
runner dispatch, clarify DESIGN §8: names from `/config` keep their
full decoded value throughout selection, request construction, and
failure matching; the first-500-rune cap applies to the JSON echo, not
identity. Document that display names can coincide and are not
necessarily valid `--engines` values. Append the reason and measured
evidence to `DECISIONS.md`.

### Task 1 — Separate doctor probe identity from display

Writer: `internal/search/instance.go`, `internal/cli/doctor.go`.
Drafter: `internal/search/search_test.go`, `internal/cli/doctor_test.go`.
Use the existing package-boundary fixtures and CLI harness. No new
flags, fields, dependencies, or changes to ordinary `blip search`.

- `search.Config` returns the exact decoded name in `InstanceEngine.Name`,
  retaining `/config` order and `Enabled`. Do not truncate, normalize,
  collapse, or otherwise use a display value as identity. Keep `/config`
  usability checks and the 8 MiB response-body cap.
- Doctor uses the full `/config` name for default, all, and named
  selection and for each `engines` query value. Keep the existing
  CLI parsing and trimming of `--engines` values; compare each parsed
  and trimmed value to the exact decoded candidate name. An unknown
  name fails after `/config` and before preflight, even when it equals
  a known candidate's displayed prefix. Named selection still wins
  over `--all-engines` and includes disabled candidates.
- Keep exact response matching against the full requested name. Cap
  each emitted `engines[].name` to its first 500 Unicode runes with no
  marker; preserving two rows with the same display name is intentional.
  Keep the `engines[].error` cap, null-on-success convention, envelope,
  exit taxonomy, probe order, budgets, and offline behavior unchanged.

Search package cases (revise the two superseded `Config` assertions in
place; retain the existing uncapped `Probe` matching and error-cap pins):

| Fixture and action | Expected |
|---|---|
| Existing single long name filling a valid `/config` body of exactly 8 MiB; call `search.Config` | Decode succeeds and returns the complete name. Over-cap refusal is unchanged. |
| Existing ordered `/config` fixture: enabled 501-rune name followed by disabled `brave`; call `search.Config` | Both full names and enabled bits survive unchanged in body order. |

CLI fixture: `prefix = strings.Repeat("é", 500)`, A is `prefix + "A"`
(enabled), B is `prefix + "B"` (disabled), in that order in `/config`.
The prefix is not an advertised name. `/healthz` answers 204; preflight
answers 200 with `results: []` and no failures. Every per-engine reply
answers 200 with `results: []` and one unresponsive entry `[A, reason]`,
where `reason` is 501 copies of `界`. Use the same reply even on B's
request so B succeeds only if matching uses its exact identity.

| Action | Expected after `/healthz` then `/config` |
|---|---|
| `doctor --probe` | Preflight, then exactly full A. Exit 5; one enabled, failed row with capped name and reason. |
| `doctor --probe --all-engines` | Preflight, then full A and full B in order. Exit 5; two rows with identical capped names, A enabled and failed, B disabled and healthy. |
| `doctor --probe --engines <full A>` | Preflight, then exactly full A. Exit 5 with the same row as default (apart from latency). |
| `doctor --probe --all-engines --engines <full B>` | Preflight, then exactly full B. Exit 0 with one disabled, healthy row. |
| `doctor --probe --engines <prefix>` | No `/search` request of any kind; exit 2, empty stdout, one `invalid_flag` stderr object naming the supplied value. |

For the diagnosis rows, compare decoded query values, including
`q=blip-doctor`, `format=json`, and the absence of `engines` on preflight.
Assert payload `ok`, reachability, empty `problems`, zero result counts,
exact 500-rune prefixes for displayed names and the failed row's reason,
null errors on success, and empty stderr. Keep the existing short-name,
flag-trimming, and invalid-config controls green.

## Read

DESIGN §8, the M14 section of PLAN, and the scoped search/doctor
source and tests. `internal/testutil` is read-only fixture material.

## Done when

At task and milestone close, run the project gate as written:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with no formatter hits.

Also build a fresh CLI and run the five CLI rows above against the
specified loopback fixture. Prerequisites: permission to bind an
ephemeral IPv4 loopback port, Python 3 or equivalent local HTTP server,
and writable scratch. Use `--url` with the fixture base, disposable
HOME and XDG state/config/runtime directories, and unset
`BLIP_SEARXNG_URL` and `SEARXNG_URL`. No real SearXNG, container,
or public network. Use a finite per-invocation watchdog and check
request traces, decoded stdout/stderr, and exit status. Record the
outcome and clean up the server and scratch. Close M14 only after
architect verification of both the gate and CLI smoke.

## Stop if

The cases require a new identity field on the CLI, a change to flag
syntax, body or time budgets, upstream configuration, or another
contract outside scope. Report the measured blocker; do not relax
the checks or disambiguate capped display names by changing the JSON.
