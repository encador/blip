# blip — milestone map

One row per milestone. A milestone closes when its full suite and acceptance
pass and the closing commit is made; the contract lives in `DESIGN.md`.
Acceptance everywhere includes `go build ./...` and `go vet ./...` being clean.

| id | milestone | scope | status |
|---|---|---|---|
| M1 | Skeleton & configuration | CLI dispatch, `--help`/`--version`, config precedence, egress client | done |
| M2 | `search` | full search command per DESIGN §6 | done |
| M3 | `read` core | fetch, redirect policy, extraction, truncation, multi-URL per DESIGN §7 | done |
| M4 | `read` views | `--outline`, `--section`, `--for`, `--links` per DESIGN §7 | open |
| M5 | `doctor` | offline diagnosis + `--probe` per DESIGN §8 | open |
| M6 | `instance up\|down` | runtime backends, settings provisioning, state, lock per DESIGN §9–10 | open |

## M1 — Skeleton & configuration

`main.go` → `internal/cli` dispatch for all four commands (stubs for the
rest), `--help`/`--version` (always text), `internal/build` ldflags,
`internal/config` precedence, `internal/egress`.

Cases: flag > env (`BLIP_SEARXNG_URL`, alias `SEARXNG_URL`) > `instance.json`
> exit 4 with hint; TTY vs non-TTY encoding selection; egress dialer rejects
a host outside the call's rule and honours its own; transport has
`Proxy: nil`; every request carries `User-Agent: blip/<version>`.

Acceptance: `go build ./...`, `go test ./...`; `blip --version` prints
version/commit/date; `blip search x` with no URL configured exits 4 with the
hint naming both fixes.

## M2 — `search`

`internal/search` against the fake SearXNG in `internal/testutil`
(`/search`, `/config`, `/healthz`).

Cases: envelope shape (`schema`, `query`, `results` with the exact 7-key
result set, `unresponsive_engines` passthrough, `unknown_bangs`); sanitising
(HTML entities/tags stripped, ANSI/control stripped, 500-char snippet cap
with `truncated`); bang pass-through and typo detection (echoed-query
comparison → `unknown_bangs`, stderr warning, exit 0); `!!` bang → 302 →
exit 2 `external_bang` naming the target, redirect never followed;
`--limit`, `--time-range`, `--urls`, `--query -` (empty stdin → 2); query
≥ 500 chars → 2; zero results → 3; unreachable instance → 4; 403 html-only
instance → 5; JSON when piped, human when TTY.

Acceptance: `go test ./...`; plus a live smoke test against a local instance
(`search` returning the envelope, `--urls` piping into a later milestone).

## M3 — `read` core

`internal/read`: fetch, redirect policy, private-address guard, extraction
to the document model, markdown body, `--max-chars`, failure taxonomy,
multi-URL.

Cases: redirect hops followed only within the named site's registrable
domain (eTLD+1; IP literals exact; http→https only; ≤ 5 hops; `Referer`
same-origin only); refused hop → exit 5 `redirect_blocked` naming the
target; followed hops in `final_url`; private/link-local target refused
(exit 2 `blocked_target`) unless `--allow-private`, guard on every hop;
`too_large` at the 5 MiB body cap; `http_error`; `empty`; `needs_js`
threshold; extraction emits markdown with outline/sections/links in the
model; structural truncation (whole sections dropped, `… N sections omitted
(N chars)` marker, leading sections + outline on an oversize default);
array always (one object per URL, single URL included) with per-URL
`{url, error:{code,message}}` entries, exit 0 if ≥1 produced content, 7 if
none; single-URL failure keeps 3/4/5 on stderr; `-` from stdin,
empty stdin → 2; UA sent.

Acceptance: `go test ./...` against `httptest` servers; no request dials
outside the call's rule (egress assertion).

## M4 — `read` views

Cases: `--outline` (`[{id, level, title, chars}]`, content empty); section
ids slug + numeric suffix on duplicates, stable within a run; `--section` by
id and by heading text, repeatable, document-order output, all-or-nothing per
URL — an unmatched value → `no_section` (exit 3); `--for` BM25 over
≤900-char paragraph chunks, deterministic across runs, top 3 passages, an
all-zero query → `no_match` (exit 3); `--links` main-content only
(`{text, url}`); any two view flags together → exit 2; `--max-chars`
composes with every view by rounding down to whole items, `truncated: true`
plus a marker whenever the cap fired.

Acceptance: `go test ./...`; a live smoke — `--outline` on a public page,
then `--for <query>`, then `--section <an id from that outline>`, the agent
flow the views exist for.

## M5 — `doctor`

Cases: offline default — resolved URL + source (`flag|env|state`),
`instance.json` contents, `/healthz` reachability; unreachable → 4; state
inconsistency → 5; no engine traffic offline; `--probe` — `/config`
fields (`version`, `limiter`, `public_instance`, `engines` present only
with `--probe`), format=json preflight 403 →
`problems:[{code:"settings.formats"}]`, per-engine probe (ok, results,
error, latency) with 20 s budget, `--engines` narrowing, `--all-engines`
including disabled; exit 5 when problems found; output JSON shape per
DESIGN §8.

Acceptance: `go test ./...` against the fake SearXNG; a live `--probe` smoke
test against a local instance.

## M6 — `instance up|down`

`internal/runtime` (Docker Engine API, podman compat socket, nerdctl CLI,
fake) + `internal/instance` + `internal/state`.

Cases: detection order and none → 4; idempotent `up` on a healthy labelled
container → 0, URL on stdout only; adoption refusal (labelled container, no
state) → 5; each state/container disagreement → 5; label mismatch
(`com.blip.settings-sha256`, `com.blip.image`) → stop/remove/recreate;
single-run semantics (stopped container → recreate, never restarted);
settings written only when bytes differ, never under a running container;
0644; ephemeral loopback port; fresh `SEARXNG_SECRET` at create; readiness
poll 200 ms / 30 s ceiling; `instance.json` written atomically 0600;
`down` stop `-t 5`/rm/state delete/labelled sweep, already-gone tolerated;
`flock` mutual exclusion; nerdctl caveats (port allocated in Go, no `--rm`,
file bind mount not directory).

Acceptance: `go test ./...` with the fake runtime; live smoke on this machine
against nerdctl or podman: `up` → URL, `search` against it green, `down`
clean, `up` again idempotent.
