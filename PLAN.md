# blip — milestone map

One row per milestone. A milestone closes when its full suite and acceptance
pass and the closing commit is made; the contract lives in `DESIGN.md`.
Acceptance everywhere includes `go build ./...` and `go vet ./...` being clean.

| id | milestone | scope | status |
|---|---|---|---|
| M1 | Skeleton & configuration | CLI dispatch, `--help`/`--version`, config precedence, egress client | done |
| M2 | `search` | full search command per DESIGN §6 | done |
| M3 | `read` core | fetch, redirect policy, extraction, truncation, multi-URL per DESIGN §7 | done |
| M4 | `read` views | `--outline`, `--section`, `--for`, `--links` per DESIGN §7 | done |
| M5 | `doctor` | offline diagnosis + `--probe` per DESIGN §8 | done |
| M6 | `instance up\|down` | runtime backends, settings provisioning, state, lock per DESIGN §9–10 | done |
| M7 | Single managed runtime | drop docker/podman and `--runtime`; nerdctl-only detection, Fake wire flip per DESIGN §9 (2026-11-27) | done |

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
`instance.json` contents (the state record's five keys: url,
container_id, backend, version, started_at — the record has no port
field; restated 2026-11-25), `/healthz` reachability; unreachable → 4;
state inconsistency (`state.invalid`) → 5; no engine traffic offline;
findings are the payload — stdout JSON on failing diagnoses too, never
the stderr error object, save the shared unconfigured flow (nothing
configured, no state file → 4 `no_url` hint, no payload); `--probe` —
`/config` fields (`version`, `limiter` (the `enabled` bool),
`public_instance`, `engines` present only with `--probe`), probe order
`/healthz` → `/config` → name validation → format=json preflight
(`q=blip-doctor`; 403 → `problems:[{code:"settings.formats"}]` and the
probe aborts, `engines: []`) → per-engine probes
(`q=blip-doctor&engines=<name>`, ok/results/error/latency, 20 s budget,
`/config` order, 0 results is data not failure), `--engines` selection
from the full list (unknown name → 2 after `/config`), `--all-engines`
including disabled (both without `--probe` → 2); `config.unreadable` /
`search.unavailable` problems; exit 5 when problems found or an engine
failed, 4 unreachable wins over problems; output JSON shape per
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

## M7 — single managed runtime

nerdctl-only per DESIGN §9 (2026-11-27): `internal/runtime` loses
docker.go and the socket-detection machinery; `Detect` is a
parameterless PATH lookup; the `--runtime` flag is removed from
`up`/`down` (any value is an unknown flag, exit 2); the Fake's
default listing becomes nerdctl's short-id wire.

Cases: Detect PATH-stripped → `no_runtime` naming nerdctl and
suggesting `--url`; a planted nerdctl shim is detected and never
executed, `DOCKER_HOST` with a live listener ignored; `--runtime`
unknown-flag refusal on both commands; every existing instance flow
pin re-measured with the Fake's short-id default (full recorded /
short listed → 0; short recorded of a stored full id → 0; a
non-prefix short id → 5 stands); help texts carry no `--runtime`.

Acceptance: `go build ./...` + `go vet ./...` + `gofmt -l .` +
`go test ./... -count=1`; greps: no `newEngineClient` /
`PortBindings` / `dockerCandidates` / `podmanCandidates` /
`DOCKER_HOST` / `podman.sock` / `--runtime` under `internal/`;
live smoke on nerdctl with podman's socket deliberately active:
up → search → doctor → down → idempotent up.
