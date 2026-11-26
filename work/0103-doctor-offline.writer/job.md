---
agent: writer
files:
  - internal/cli/doctor.go
  - internal/cli/cli.go
---

# 0103 — `blip doctor` offline

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 2 of 3: the
offline half of `blip doctor` per DESIGN §8 — the flags, the
state-file diagnosis, the single-line JSON payload, the exits. The
frozen acceptance is `internal/cli/doctor_test.go` (job 0102, 19
cases; plus one corrected M1 pin in `internal/cli/search_test.go`,
`doctor honours a post-word --url`). `internal/search` is frozen
as-is — `search.Healthz(ctx, base) bool` is the only instance call
this task makes; `search.Do`, `internal/testutil` and the 21 task-1
pins must stay green untouched.

## Do

Create `internal/cli/doctor.go` and change the doctor branch in
`internal/cli/cli.go` from the M1 stub (`runStubCommand`) to the new
`runDoctor`. The stub idiom stays for read and instance up|down.

**The flag surface**, copied from `runSearch`'s idiom
(`internal/cli/search.go`): the doctor command parses its own
interspersed flagset — `--probe` (bool), `--engines`
(`pflag.StringSlice`), `--all-engines` (bool), plus the repeated
globals `--url`, `--help`, `--version`; a parse error →
`fail(stderr, codeInvalidFlag, …)` exit 2. Then, in order:

1. `--help` → a `doctorUsage` text on stdout, always text, exit 0,
   naming `--probe`, `--engines`, `--all-engines` — **and containing
   the word `Commands`**: the M1 pin
   `TestStubCommandURLPrecedence`/"post-word bad url does not hide
   help" runs `doctor --url=garbage --help` and asserts the text
   contains "Commands", and it must stay green. `--version` →
   `writeVersion`, exit 0. Both win over any `--url`.
2. A post-word `--url` replaces the pre-word one (`fs.Changed("url")`
   → the search idiom); then `checkURLFlag` — a bad passed one is
   exit 2 `invalid_flag` (the existing helper, unchanged).
3. Probe-set argument rules: `--engines`/`--all-engines` changed
   without `--probe` → exit 2 `invalid_flag`; `--engines` values are
   trimmed and a blank-after-trim value → exit 2. **Measured fact
   (job 0102): `pflag.StringSlice` parses `--engines ""` as zero
   values**, so the empty case is a changed-but-empty list the
   command must reject by its own rule, not a per-value trim; and
   `--engines " a ,, b"` parses as `[" a ", "", " b"]`, the `""` being
   the blank the trim rule catches.
4. Positional args (`fs.Args()` non-empty) → exit 2 `invalid_flag`.
5. `--probe` parsed and argument-validated but its online flow is
   task 3's: a transitional `not_implemented` stub body (the M1
   idiom, `fail(stderr, codeNotImplemented, …)` exit 2). No frozen
   case covers its message or payload; task 3 replaces the stub
   wholesale. Place it after the argument rules and before any state
   read or resolution (your call if you differ — record it).

**The offline flow**, and note the one ordering the section is
explicit about: the state read PRECEDES the unconfigured decision.

1. Read the state file at `state.DefaultPath()`, distinguishing
   absence from unusability (`os.Stat` then `state.Load`):
   - absent → no problem, `instance` nil;
   - `state.Load` error (unreadable, malformed, no url) → one
     problem `{code:"state.invalid", message:…}` (message yours),
     `instance` nil;
   - loaded but `!usableHTTPURL(inst.URL)` (the existing helper in
     cli.go) → the same `state.invalid` problem, `instance` nil (a
     state url that is not a usable http(s) URL makes the file
     unusable, DESIGN §8's v1 definition), and **no dial**;
   - loaded and usable → `instance = &inst`, no problem.
2. Resolve: `base, source, ok := config.Resolve(flagURL)`.
   - `!ok` and no state problem → the shared instance-command hint:
     `failAs(stderr, exitNoConfig, codeNoURL, msgNoURL)`, exit 4, no
     payload (`requireInstance`'s flow — reuse it or inline it, but
     the hint text is the pinned `msgNoURL`).
   - `!ok` and a state problem → the payload with `url:null`,
     `source:null`, `reachable:false`, `instance:null`, the problem
     entry, exit 5.
   - `ok` → dial unless the state problem already decided `reachable:
     false` (the unusable state url): `reachable =
     usableHTTPURL(base) && search.Healthz(ctx, base)`. A resolved
     AND usable base is dialled even when a state problem exists
     (say a `--url` flag with a malformed file): the payload carries
     both the diagnosis and the dial's answer. This combination is
     not frozen by a case; it is DESIGN §8's composition (findings
     are the payload; exit 4 unreachable wins over problems).
3. The payload, one single-line JSON object on stdout
   (`json.Marshal` + the `%s\n` idiom), struct field order frozen:
   `ok, url, source, reachable, instance, version, limiter,
   public_instance, problems, engines`.
   - `url` and `source` are **nullable, never omitted when the
     diagnosis exists** (pointers, no omitempty): the resolved values
     or null.
   - `instance` is `*state.Instance` — its own json tags give the
     five keys `url, container_id, backend, version, started_at`,
     and `time.Time` marshals RFC3339, which reproduces the frozen
     fixture's `"2026-11-25T10:30:00Z"` byte-identically (measured,
     job 0102). Nil → `null`.
   - `version`, `limiter`, `public_instance`, `engines` are
     probe-only, `omitempty`-absent offline entirely (declare them
     now with omitempty so task 3 only fills them, or leave them out
     and let task 3 add them — either, record which).
   - `problems` is `[{code, message}]`, never omitted, never null —
     an empty slice when there is no problem.
   - `ok = reachable && problems empty` offline.
4. Exit: 0 healthy; **4 unreachable, which wins over problems** (the
   payload carries both); 5 problems found; the exit-4 hint flow
   above when nothing is configured and no state problem exists.
   `exitNoConfig` (4) and `exitUpstream` (5) already exist in this
   package — reuse them or add a doctor-local constant, but do not
   renumber or rename the existing ones.

Thread the caller's ctx through to `search.Healthz` (the M1 pattern:
`Run` already passes `ctx` down; `runDoctor`'s signature is yours,
mirroring `runSearch`).

## Read

- `internal/cli/doctor_test.go` — the frozen acceptance, 19 cases;
  every case there is the contract.
- `internal/cli/search_test.go` — the corrected
  `doctor honours a post-word --url` pin, plus
  `TestStubCommandURLPrecedence` (the "Commands" constraint on
  doctorUsage) and the flag idioms' existing pins that must stay
  green.
- `internal/cli/cli.go` — `Run`'s doctor branch (the stub it leaves),
  `checkURLFlag`, `usableHTTPURL`, `requireInstance`, `fail`/`failAs`,
  `notImplemented`, the exit constants, `msgNoURL`.
- `internal/cli/search.go` — `runSearch`: the flagset idiom, the
  post-word `--url` precedence, the single-line payload idiom.
- `internal/search/instance.go` — `Healthz(ctx, base) bool`, the only
  instance call.
- `internal/config/config.go` — `Resolve` returns `(baseURL, source,
  ok)`; note it resolves a state url "not a url" — doctor, not
  Resolve, rejects it (measured, job 0102).
- `internal/state/state.go` — `Instance`'s five json keys, `Load`'s
  error cases, `DefaultPath`.
- `DESIGN.md` §8 — the payload semantics, the problem registry, the
  exit order.
- `work/0102-doctor-offline-tests.drafter/log.md` — the measured
  facts (started_at round trip, pflag csv split, Resolve against the
  fixtures).

## Done when

- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  green, tree clean apart from your two files.
- Every frozen case in `internal/cli/doctor_test.go` passes, and
  every pre-existing pin — including the two doctor pins in
  `search_test.go` — stays green.
- `search.Do`, `internal/search`, `internal/testutil` byte-untouched.
- Your log records: what you changed, the gate output, the decisions
  the job left open (the probe stub's placement and message, the
  problem message texts, omitempty shape), and anything you found
  unsatisfiable.

## Stop if

- A frozen case fails for a reason the flow above cannot satisfy →
  stop, name the case and the reason in your log; do not edit any
  test.
- You find yourself needing to touch a file outside `files:` → stop
  and report it.
