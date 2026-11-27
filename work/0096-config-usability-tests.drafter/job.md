---
agent: drafter
files:
  - internal/search/search_test.go
---

# 0096 — freeze the /config usability pins (job 0091, task 1b)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 1b: the
review-0094 usability fix, a follow-on of accepted task 1. Review 0094
measured that a 2xx `{}` body decodes as a clean bill from `Config`
(version "", no engines, no error). The architect's pinned decision
(DESIGN §8, DECISIONS 2026-11-25, commit ddd9c68): a usable `/config`
response must carry the `engines` key as a non-null array; `Probe` is
unchanged (request-level ok stays, no body-usability check there). Before
any writer dispatches, the frozen acceptance for the fix must exist, and
every fact the cases assume must be measured through the real pipeline
(the 0063 lesson — measure, never assume).

Unlike task 1, the implementation already exists and is correct except
for the one defect these cases pin. Cases 1 and 2 below currently **pass
the wrong way** — `Config` returns nil error where the fix will make it
error — so after you write them they must fail for exactly that reason.
Cases 3 and 4 are regression guards for the fix (it must not over-reject)
and pass against today's code; their job is to stay green.

## Do

**Measure first, in scratch `/tmp/0096/`** (a scratch Go module with the
repo's `go.mod`/`go.sum` copied, plus `internal/egress` and
`internal/build` copied in so the probe uses the real egress client),
and report the measured facts the frozen cases assume:

- `Config` against a fake serving 200 `{}` today: nil error, zero-value
  `*InstanceConfig` — the defect being pinned, measured not assumed.
- `Config` against 200 `{"engines": null}` today: what exactly happens
  (json.Unmarshal into `rawInstanceConfig` — does a null slice field
  decode cleanly, leaving `Engines` nil, nil error?).
- `Config` against 200 with `engines` present and version, limiter,
  public_instance absent (e.g.
  `{"engines":[{"name":"brave","enabled":true}]}`): nil error,
  zero-value scalars, engines decoded in order — the shape the fix must
  not reject.
- `Config` against 200 `{"engines": []}`: nil error, zero engines —
  same.
- The M2 precedent, read not re-measured: `resultsValue` /
  `usableResults` in `internal/search/search.go` — the raw-object probe
  pattern (map[string]json.RawMessage, literal lowercase key, null
  rejected) the writer will mirror for `engines`. Note in your log that
  encoding/json matches struct fields case-insensitively, so a body
  spelling `{"Engines": []}` would decode into the struct — the raw
  probe is what enforces the literal spelling; the frozen case list
  does not pin the case-variant spelling, so do not add a pin for it
  (the case list is contract; report, never invent).

**Then write the frozen cases** into `internal/search/search_test.go`,
appending after the task-1b-relevant existing config tests
(`TestConfigDecode`, `TestConfigErrors`, `TestConfigAsleep`) in the
file's idiom — table-driven where the shape repeats, reusing the
existing helpers (`testutil.Start`, `s.Respond`, `onlyRequest`,
`asleep`) and never modifying existing cases. The frozen case list, by
name:

1. `config 200 body {}` (no `engines` key) → error (the CLI will map
   this to `config.unreadable` in task 3; here only: error, non-nil).
2. `config 200 {"engines": null}` → error.
3. `config 200 engines present, scalars absent` — body carries
   `engines` (at least two entries, one enabled one not, order
   distinguishable) and **no** `version`, `limiter`, `public_instance`
   keys → success, scalars zero-valued (`Version ""`, `Limiter false`,
   `PublicInstance false`), engines exactly as in the body in order.
4. `config 200 {"engines": []}` → success, zero engines.

Both error cases also record exactly one request to `/config`. The two
success cases are pure decode assertions (a recorded-request assertion
is optional there, the existing decode test already pins it).

For cases 1 and 2 the served body is hand-written JSON, not
`testutil.ConfigBody` — the point is the body lacks the key entirely;
for cases 3 and 4 likewise (`ConfigBody` always renders all four
scalars). Write the literals inline in the handler, in the
`TestConfigErrors` idiom.

Freeze honesty, this task's shape: after writing, run

    gofmt -l internal/search/search_test.go
    go test ./internal/search/ -count=1

and confirm: cases 1 and 2 fail for the intended reason (no error
returned), cases 3 and 4 pass, and every pre-existing case in the
package (the 21 task-1 pins and the M2 search pins) stays green. The
full suite is expected red only in `internal/search` and only on the
two new usability cases. Report the exact failure output for those two.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task 1b section: the
  engines-key rule, the three-scalar zero-value rule, `{"engines": []}`
  usable, Probe untouched.
- `internal/search/instance.go` — today's `Config`: the 2xx + JSON
  decode the fix extends, and its doc comment (which the writer also
  corrects — not your concern).
- `internal/search/search.go` — `resultsValue`/`usableResults`, the M2
  raw-object probe precedent.
- `internal/search/search_test.go` — the config test idioms
  (`TestConfigDecode`, `TestConfigErrors`, `TestConfigAsleep`,
  `onlyRequest`, `asleep`).
- `internal/testutil/testutil.go` — `Start`, `Respond`, `Requests`.
- DESIGN.md §8 — the `config.unreadable` line: "non-2xx, undecodable,
  or without `engines` as a non-null array".

## Done when

- The scratch probe has measured every fact above, reported in your log
  with the numbers/facts.
- `internal/search/search_test.go` carries all 4 cases in the file's
  existing idiom; no existing case modified.
- Your log lists: the measured facts, the freeze-honesty report (the
  two failing cases' exact failure text, everything else green), and
  any case-list point you found unsatisfiable or ambiguous (report it —
  do not relax or invent).

## Stop if

- A measured fact contradicts a frozen case (e.g. a null `engines`
  value makes Unmarshal itself error, so the null case cannot be
  distinguished from malformed JSON) → stop, name the measurement,
  write nothing.
- The case list needs a decision the job does not cover → report it in
  the log under Blocked; never invent contract.
