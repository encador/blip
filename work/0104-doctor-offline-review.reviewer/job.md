---
agent: reviewer
files: []
---

## Why

Review of the task 2 diff (architect job 0091, M5 doctor): `blip doctor`
offline — the new `internal/cli/doctor.go` and the doctor branch in
`internal/cli/cli.go` moved off the M1 stub — against the frozen
cases in `internal/cli/doctor_test.go` (job 0102, 19 cases) and the
doctor pins in `internal/cli/search_test.go`.

## Do

Read the patch at `/tmp/0104/diff.patch` (range `90152f469ee4e2f66175cd007d3bf77267b4cca6..b2ee7039d35b36ba2c79d9ad8aef7e5004e7e487`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

Contract the patch must satisfy (DESIGN §8 + the task 2 section of
`work/0091-m5-doctor.architect/job.md`): the flags in the search
idiom (`--probe`, `--engines` comma list, `--all-engines`, repeated
`--url`/`--help`/`--version`; help/version always text and winning
over URL validation; post-word `--url` replaces pre-word; a bad
passed `--url` exit 2 via the existing `checkURLFlag`); probe-set
flag errors without `--probe` exit 2; trimmed `--engines` values
with a blank-after-trim exit 2; positional args exit 2; the state
read PRECEDES the unconfigured decision — absence vs
unreadable/malformed/url-less vs a url that is not a usable http(s)
URL, all distinctions, the unusable state url never dialling;
resolution via `config.Resolve`; nothing resolved and no state problem
→ the shared exit-4 `no_url` hint on stderr, no payload, nothing
resolved and a state problem → payload with `url:null`,
`source:null`, exit 5; the single-line payload in the frozen field
order with nullable `url`/`source`, `instance` the five-key
`state.Instance` record as read (nil → null), `problems` never null
or omitted, the four probe-only keys absent offline; exits 0
healthy / 4 unreachable (wins over problems) / 5 problems; `--probe`
a transitional `not_implemented` stub whose message nothing freezes;
`search.Healthz` the only instance call; `search.Do`,
`internal/search` and `internal/testutil` untouched.

Two M1 pins in `internal/cli/search_test.go` constrain the patch
beyond the new cases: `doctor --url=garbage --help` must print text
containing "Commands" (so the doctor usage text carries a Commands
section), and the corrected `doctor honours a post-word --url` pin
(env names a healthy fake, the post-word `--url` names a closed
port → exit 4, the fake never asked).

Measured library output a corner's constructibility depends on
(job 0102's scratch probe, real state/config/search code and the
testutil fake): `state.Load` → `json.Marshal` reproduces
`"2026-11-25T10:30:00Z"` byte-identically (a trailing-zero fraction
would be trimmed); pflag's csv split parses `--engines ""` as zero
values (so the empty case needs a changed-but-empty rule) and
`--engines " a ,, b"` as `[" a ", "", " b"]`;
`config.Resolve` resolves a state url `"not a url"` (source
"state") and never dials; `search.Healthz` against a fake
`RespondHealthz(200)` makes exactly one `/healthz` request, against
`"not a url"` zero requests.

## Read

- `/tmp/0104/diff.patch` - the patch under review
- `internal/cli/doctor.go` - changed by the patch
- `internal/cli/cli.go` - changed by the patch
- `internal/cli/doctor_test.go` - the frozen contract, 19 cases
- `internal/cli/search_test.go` - the two doctor pins and the argument-flag idiom pins that must stay green


## Done when
