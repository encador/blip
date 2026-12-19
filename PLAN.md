# blip — milestone map

One row per milestone. A milestone closes when the [project gate](AGENTS.md)
and its milestone-specific acceptance checks pass and the closing commit is made.
M23 delivered the redesign on `redesign`; M1–M22 are historical records of
the previous app, not requirements to retain. See
[DESIGN.md](DESIGN.md) for the redesign contract. The previous app is
recorded at `095a0bc`.

| id | milestone | scope | status |
|---|---|---|---|
| M1 | Skeleton & configuration | CLI dispatch, `--help`/`--version`, config precedence, egress client | done |
| M2 | `search` | full search command per DESIGN §6 | done |
| M3 | `read` core | fetch, redirect policy, extraction, truncation, multi-URL per DESIGN §7 | done |
| M4 | `read` views | `--outline`, `--section`, `--for`, `--links` per DESIGN §7 | done |
| M5 | `doctor` | offline diagnosis + `--probe` per DESIGN §8 | done |
| M6 | `instance up\|down` | runtime backends, settings provisioning, state, lock per DESIGN §9–10 | done |
| M7 | Single managed runtime | drop docker/podman and `--runtime`; nerdctl-only detection, Fake wire flip per DESIGN §9 (2026-11-27) | done |
| M8 | measured-defect fixes | absolute `--max-chars` cascade; content-type branch with `unsupported_type`; heading-wrapper unwrap; GFM tables and row chunking; browser-shaped read headers; six-key search envelope with hostless-URL drops; engine pruning to the measured green set per DESIGN §6–§8, §11, §13 (2026-11-27) | done |
| M9 | bounded output, truthful signals | the shared payload budget; verbatim passthrough with a markdown sniff; splitter fence truths; `needs_js` returns content; the §11.3 guard set and credential redaction; search/doctor bounds with an honest taxonomy; instance pull-first, backend compare, interruptible lock per the stress-test review and verification runs (2026-11-28, DESIGN §3, §6–§9, §11) | done |
| M10 | the help surface | one composed help document — sections are the only sources, `blip --help` the assembly, every spelling pinned byte-identical; the header carries the agent rules (bounding never `head`, stdout/stderr, exit table, config), every section its command's; `--version` top-level-only; the `unknown_command` hint per DESIGN §3 (2026-12-02, job 0287) | done |
| M11 | Read bounds and Markdown fences | eliminate quadratic cap fitting; one raw-line fence rule across sniffing, outlines, passage packing/ranking and truncation (DESIGN §7, job 0308) | done |
| M12 | CLI contract cleanup | document the shared `read --max-chars` budget and its omission-marker exception; enforce top-level-only `--version` (DESIGN §3, §7; job 0326) | done |
| M13 | Managed instance correctness | require the recorded running endpoint to match the published loopback URL, require direct readiness, and repair settings mode before create (DESIGN §9–10; job 0334) | done |
| M14 | Doctor probe identity | use full `/config` engine names for selection, requests, and failure matching; keep the display cap (DESIGN §8; job 0345) | done |
| M15 | Managed engine set | seven enabled engines for web, developer lookups and images; keep DuckDuckGo and Brave web enabled regardless of probe or search results (DESIGN §8, §10; job 0354) | done |
| M16 | Refresh the default managed image | pull SearXNG `:latest` on each eligible `instance up` and reuse healthy containers only if the pulled digest matches; preserve explicit overrides (DESIGN §9; job 0360) | done |
| M17 | Simplify managed image pulls | keep SearXNG `:latest`, pull only before create or replacement, and leave image identity and caching to nerdctl (DESIGN §9; job 0377) | done |
| M18 | Managed smoke setup and project check | Go helper for isolated rootless smoke runs, bounded cleanup, and a POSIX shell Go-gate wrapper (job 0385) | done |
| M19 | Simplify developer workflows | Taskfile for build, test and check; direct live verification on the Blip dev VM (job 0392) | done |
| M20 | Dev VM install task | Manually update the PATH binary using Go's install directory and best-effort teardown (job 0395) | done |
| M21 | Explicit managed instance lifecycle | Explicit teardown and creation; validate managed requests; document `task check` as the gate ([job 0399](work/0399-managed-instance-output.architect/job.md)) | done |
| M22 | Managed search and read proxies | Explicit SOCKS5 inputs and managed refresh; read destination checks and proxy reporting; enabled-only doctor probing ([job 0413](work/0413-managed-proxies-and-doctor.architect/job.md)) | done |
| M23 | Direct DuckDuckGo Lite | Stateless `search` and independent `read`; remove `doctor`, SearXNG, the managed instance, and associated code and tests ([job 0430](work/0430-ddg-lite.architect/job.md)) | done |
| M24 | Local search validation and SOCKS5 pool failover | Reject `site:` before proxy resolution; rotate a winning pool for `search` and `read` on network failures, SOCKS rejections, TLS verification failures, and any detected external error — terminal HTTP statuses, challenges, unexpected redirects, and unusable search pages; expose `proxy_url` and rotation counts on stdout payloads ([job 0443](work/0443-site-and-proxy-failover.architect/job.md)) | done |
| M25 | Pool failover repair and IDNA advisory | Enforce M24's transfer, read replay and endpoint deduplication rules; upgrade x/net to fix GO-2026-7051 ([job 0449](work/0449-pool-failover-contract.architect/job.md)) | done |
| M26 | Focused `read` output and cross-site redirects | Remove `--for`; emit only the selected view and never clip a link; follow cross-site redirects within the existing five-hop limit with per-request URL credentials, preserving the address guard and HTTPS ([job 0465](work/0465-read-views-and-redirects.architect/job.md)) | done |
| M27 | Search quote validation and bare help | Reject literal ASCII double quotes before proxy resolution, explain both search restrictions, and show complete help on bare `blip` ([job 0491](work/0491-reject-search-double-quotes.architect/job.md)) | done |
| M28 | Agent skill and help | Compact terminal-aware help indexes, useful command references, binary-owned guide, and explicit wrapper installation/removal with path reporting ([job 0500](work/0500-skill-and-help.architect/job.md)) | done |
| M29 | Read and skill output follow-ups | Interrupt pipe-fed commands, keep read/search streams clean, redact Referer fragments, distinguish read failures, preserve decoded text and report `full_chars`, and print skill management outcomes as plain text ([job 0511](work/0511-read-stress-followups.architect/job.md)) | done |
| M30 | Embedded build version | Report Go's embedded version, commit and timestamp in `--version`, with explicit overrides and honest missing values | done |

## Open Issues

Confirmed issues not yet assigned to a milestone. Record what was observed,
link the evidence, and note any constraint a fix must preserve. An entry
neither schedules work nor authorizes a fix. Move it into milestone scope
when an approved job takes it on.

The IDNA advisory formerly tracked here was resolved in [M25](#m25--pool-failover-repair-and-idna-advisory).

- `read -` rejects a UTF-8 BOM at the very start of stdin as part of the
  first URL (`invalid_flag`, exit 2). Observed in the 2026-12-15
  `~/plans/blip/read-findings.md` §6 and consistent with `readNamedURLs`,
  which trims whitespace but not U+FEFF. A future fix should preserve the
  1 MiB byte cap, per-line validation, and existing positional URL rules.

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

## M8 — measured-defect fixes

The external measurement run (`~/plans/blip/defects.md`, 2026-11-27, every
row re-verified) diffed blip against `web`'s HTTP path. blip is the
replacement standing alone: no fix may assume `web` exists, and the
acceptance runs blip only, against the frozen numbers in the defects file.
Deliberate, kept (no change): strict cross-domain redirects (the refusal
names the target); no text view for HTML pages.

Tasks (DESIGN §6–§8, §11, §13, DECISIONS 2026-11-27):

1. the absolute cap (D1, D2) — whole items drop first, then the
   within-item cascade (paragraphs, lines, runes), mixed markers;
2. the content-type branch (D4, D5) — passthrough for non-HTML `text/*`
   and `application/json`, `text/markdown` feeds the section model,
   `unsupported_type` (exit 5) for everything else, PDFs refused;
3. the heading-wrapper unwrap (D3) — generic div/section unwrap before
   readability, no class names, no site list;
4. tables and row chunking (D6) — stock table plugin, minimal cell
   padding, `--for` rows as split units;
5. browser-shaped reads (D8, user decision) — headers only: the pinned
   Chrome UA and header set on every read hop, blip UA stays on
   instance-facing requests;
6. search envelope hygiene (D10, D11) — six-key results, hostless URLs
   dropped before limit slicing;
7. engine pruning and the doctor budget (D12, D13) — measurement-first:
   probe candidates live, prune to the green set, settings bytes
   re-pinned, §8 budget restated at the fold-in.

Cases: per task in `work/0173-m8-defects.architect/job.md` — every fixture
measured through the real pipeline before pinning.

Acceptance: the project gate at every task close and at the milestone
close; my closing run, blip alone, over the defects file's §6 corpus with
its frozen numbers as the bar: RFC/plain and raw-markdown URLs → newlines
preserved, no escapes, the markdown outline populated; the headingless
awesome list at `--max-chars 5000` → chars ≤ cap + marker,
`truncated:true`; the comparison table at `--max-chars 5000` → chars ≤
cap + marker (not 60 211); HN → multi-line body, `--for` passages, not
the page; the GitHub blob URL → `--outline` non-empty; the arXiv PDF →
exit 5 `unsupported_type`; `golang.org/doc/effective_go` → exit 5
`redirect_blocked` naming go.dev; npmjs and medium → 200 with content;
discord → 403 accepted; a search envelope → six-key results, no hostless
urls; `doctor --probe` live ≤ 25 s.

## M9 — bounded output, truthful signals

The design stress test (`~/plans/blip/stress-test.md`, 2026-11-27, every
row re-verified) and a two-run verification (2026-11-28, fixtures and
measured numbers frozen into the job) measured blip's contract against
its own pins: the output budget is not a bound (a 1-char request
carried 398 KB of arrays), the passthrough branch is not verbatim
(HTML charset sniffing on non-HTML bodies), the taxonomy guesses
(a deployment 302 is an "external bang"), the guard dials CGNAT and
cloud metadata, and the instance commands destroy before the step that
can fail and ignore SIGTERM on the lock.

Owner decisions (2026-11-28): the budget is **shared** — one number
for the whole payload, allocated navigation-first (outline first, main
field from the remainder); `needs_js` **returns content** with a flag,
the error only for shells (the flag is the escalation hint for the
planned chromedp browser path, a future version). Deliberate, kept and
recorded in DESIGN: setext headings, h1→level-2, `<base href>`, no
total read/probe deadlines.

Cases: per task in `work/0221-m9-bounded-truths.architect/job.md` —
every fixture measured through the real pipeline before pinning; the
stress report's reproduction commands and the verification runs'
measured numbers are the frozen bars.

Acceptance: the project gate at every task close and at the milestone
close; my closing run over the stress corpus: the 5000-heading fixture
bounded at `--max-chars 1` with an outline-omitted marker and
`truncated:true`; the 60-section page's outline whole at the default
cap; the needs_js A/B both returned, the scripted one flagged; the
text/plain markdown URL outlined; no fake or hidden sections on the
fence fixtures; the search mock rows answered by `unexpected_redirect`,
an honest 403, `invalid_response`, `too_large` with bounded RSS; a
clean `Referer` and stripped `url` on a credentialed hop; CGNAT and the
special-purpose ranges refused; the live instance smoke `up` →
`search` → `down` → idempotent `up`, a typo'd `--image` leaving the
healthy instance standing.

## M10 — the help surface

blip's only consumers are agents, and the usage rules they need lived
in per-machine AGENTS.md prose, not in blip. Measured at HEAD
`8fcd7ee` (2026-12-02, every command run): `blip read --help` prints
the global usage block with a flag list bolted on — no usage line, no
envelope semantics, no exit codes — bare `blip instance --help` does
the same; and the rules agents actually miss (bound output with the
tool's own flags, never `head`; `read`'s per-URL `error.code` entries
with exit 0 on partial success; the stdout/stderr split) appear in
none of the six help texts.

Owner decisions (2026-12-02): help becomes one composed document —
the sections are the only sources, `blip --help` assembles them at
print time; `blip <command> --help` prints its section. No `help`
subcommand and `--version` top-level only (the duplicate-surface
rule); the `unknown_command` message suggests `blip --help`. All
texts in one file, `internal/cli/help.go`; the AGENTS.md rewrite is
the user's own edit afterwards, out of scope.

Cases: per task in `work/0287-agent-help.architect/job.md` — the
surface task pins byte-identity across all spellings and
byte-embedding of each section in the composed document; the content
task pins one fact per case across the header and the five sections.

Acceptance: the project gate at every task close and the milestone
close; my closing run — the spelling sweep, the error paths, the
composed document read end to end with nothing left that only an
AGENTS.md teaches.

## M11 — Read bounds and Markdown fences

Repository audit at `cfc68b8` (2026-12-04): project gate and race suite
passed, but a 416,000-byte document with 32,000 short paragraphs took
11.5 s to return 55 content runes at cap 16. A 12,000-section document
took 7.65 s on the capped section path. The two fit loops reassemble
prefixes, doing quadratic work. Separately, the fence recognizers
disagree: a legal tilde info string with a backtick breaks the outline,
a delimiter followed by text ends a block early for `--for`, and a
four-space-indented delimiter causes truncation to drop subsequent prose.
All measured on the built CLI against disposable loopback responses.

Cases and acceptance: `work/0308-read-bounds-and-fences.architect/job.md`.
Keep the existing payload budget and bytes for cap fitting; pin the
named fence corrections through public extraction and the CLI. Project
gate, before/after public benchmarks, and a closing local CLI run: each
large fixture finishes in under 3 s with the specified output.

## M12 — CLI contract cleanup

Two CLI mismatches remained after M10–M11. The `read` section called
`--max-chars` a cap on the whole output, but DESIGN §7 defined a budget
shared by content and view metadata, excluding omission markers.
[Tester 0325, finding 2](work/0325-smoke-raw-line-fences.tester/log.md#findings)
measured 32 content runes at cap 5. The fallback parsers still accepted
`--version` after `instance` and unknown command words despite DESIGN §3;
on `a32c47e` those spellings printed version and exited 0, while
`instance up --version` correctly exited 2 `invalid_flag`.

Scope: help wording and argument dispatch only. Preserve the budget and
payload, help composition and routing, and `--url` precedence. Doctor
probe identity and the three managed-instance issues remain out of scope.

Cases and acceptance: [job 0326](work/0326-cli-contract-cleanup.architect/job.md).
Project gate plus a built-CLI argument sweep and a disposable loopback
read proving the documented marker overshoot is unchanged.

## M13 — Managed instance correctness

A built CLI at `5f0641d`, with a disposable nerdctl shim and loopback
server, reproduced all three `instance up` issues: a correct port let
it print a different host, scheme, path, query or fragment than the
endpoint it checked; a `/healthz` redirect to a 200 counted as ready;
and identical settings at 0600 stayed at 0600 through cold and
replacement creates.

For a running managed container, a noncanonical recorded URL is a
`state_mismatch`, not a state repair. Require a direct `/healthz` 2xx,
and ensure the settings bind source is 0644 before create without
rewriting identical bytes or touching the file under a running
container. Keep pull-first recreate, cleanup and the single URL line.
The doctor issue is out of scope.

Cases and acceptance: [job 0334](work/0334-managed-instance-correctness.architect/job.md).
Project gate and a built-CLI smoke using only an isolated nerdctl shim,
disposable state, and loopback HTTP. No real container or pull.

## M14 — Doctor probe identity

A loopback fixture at `fa5103e` advertised two 501-rune names with the
same 500-rune prefix. `doctor --probe` sent the prefix, missed the failure
entry keyed by the full name, and exited 0. `--all-engines` sent the
same prefix twice. Named selection rejected either full name and accepted
the prefix as both engines. `search.Config` clipped the names before doctor
could select them or send the requests.

Use full decoded names for selection, requests, and failure matching.
Keep the 500-rune JSON display cap and the existing payload, probe order,
bounds, and exit taxonomy.

Cases and acceptance: [job 0345](work/0345-doctor-probe-identity.architect/job.md).
Project gate and five built-CLI cases using a disposable loopback fixture.

## M15 — Managed engine set

Enable `google cse`, `google cse images`, `github`, `stackoverflow`,
`mdn`, `duckduckgo` (stock HTML endpoint), and `brave` (web). Keep
DuckDuckGo and Brave enabled regardless of probe or search results.

Cases and acceptance: [job 0354](work/0354-managed-engine-set.architect/job.md).
Project gate plus disposable managed recreation, live engine and CLI
checks, and cleanup on the pinned image.

## M16 — Refresh the default managed image

Replace the dated pin with the official `:latest`; pull it after ownership
and state checks even when reusing a healthy instance. Compare and create
by immutable digest, preserving the selected ref in state. Pull failures
leave the existing instance untouched. Explicit overrides keep their
previous behavior.

Cases and acceptance: [job 0360](work/0360-latest-searxng-image.architect/job.md).
Project gate, deterministic moved-tag coverage, and a disposable
Docker Hub refresh, migration, readiness, reuse and cleanup smoke.

## M17 — Simplify managed image pulls

Reverse M16's digest management, keep the official `:latest` default, and
let nerdctl manage image identity and caching. Pull only before create or
replacement. Reuse healthy instances with matching ref and settings; use
`down` then `up` for a deliberate refresh. Preserve M16's state format and
the pull-before-stop guarantee.

Cases and acceptance: [job 0377](work/0377-simplify-managed-image.architect/job.md).
Project gate and disposable M16 reuse without image operations followed by
a real pull, readiness, engine configuration and cleanup.

## M18 — Managed smoke setup and project check

In [runner 0378](work/0378-simplify-managed-image.runner/log.md), a fresh
containerd namespace alone first hit a subnet overlap, then a shared
`nerdctl0` bridge collision. Share the working setup with a fresh bridge,
unused subnet and separate IPAM directory, without touching existing user
networks. Ship the helper as a Go command and verify bounded cleanup on
setup failure and interruption. Add `scripts/check` to run the same Go
checks and fail on formatter hits. No change to Blip's runtime contract.

Cases and acceptance: [job 0385](work/0385-managed-smoke-cleanup.architect/job.md).
Project gate, controlled helper and wrapper failure cases, and a disposable
live run of Blip's default SearXNG image from Docker Hub.

## M19 — Simplify developer workflows

Replace M18's helper and shell wrapper with a Task v3 file for building
`bin/blip`, running uncached tests, and running the non-mutating project
check. Run approved live managed checks directly against the dev VM's
normal nerdctl setup and Blip state; these checks may stop an existing
managed Blip instance. No change to Blip's runtime contract.

Cases and acceptance: [job 0392](work/0392-simplify-dev-workflows.architect/job.md).
Project gate, Taskfile success and fail-fast checks, and direct live
readiness, reuse, and teardown with the default Docker Hub image.

## M20 — Dev VM install task

Add a manual `task install` to build Blip, attempt teardown without restarting
anything, copy the binary to Go's effective native install directory, and
print the installed path. Teardown failure warns without blocking the update.
This is a developer convenience, not a distribution path.

Cases and acceptance: [job 0395](work/0395-task-install.architect/job.md).
Project gate and disposable Taskfile install cases; no live mutation.

## M21 — Explicit managed instance lifecycle

[Architect job 0399](work/0399-managed-instance-output.architect/job.md)
records the approved cases and acceptance. The shipped contract is in
`DESIGN.md`. M21 addresses teardown scope and M17's retained files and
volume finding,
lifecycle output and raw pull chatter, and the duplicated gate invocation:

1. **Managed lifecycle.** Use the account home resolved by UID for the fixed
   `~/.local/state/blip/` directory. `up` and `down` lock that directory
   directly and fail immediately on contention, with no lockfile. `down`
   removes owned containers, their attributable anonymous volumes, and
   generated state files; it keeps the directory and the image cache. `up`
   creates from a clean slate or reports a healthy running instance, without
   automatic replacement. Normal lifecycle text goes to stdout regardless of
   capture; structured errors and warnings go to stderr. No bare URL payload.
2. **Managed clients.** `search` and `doctor` reject invalid managed state
   before HTTP and give the explicit `down` then `up` recovery hint. Flag/env
   URLs are user-managed even if equal to a recorded URL; don't apply managed
   validation or write local files on that route.
3. **Acceptance gate.** Document the existing `task check` as the invocation
   without changing the task's checks or when the gate is required.

The complete live scenario passed after Task 2 and at milestone close on
normal rootless dev-VM state; final teardown left the instance down. The
[M17 teardown finding](work/0384-explore-pull-on-create.tester/log.md)
did not establish ownership of historical orphaned volume directories;
M21 does not delete them.

## M23 — Direct DuckDuckGo Lite

Search has one fixed destination and no fallback. It returns up to ten
usable results as JSON and is direct without configuration. `search` and
`read` share `BLIP_PROXY` and `BLIP_PROXIES`, with per-command flag
overrides. `--no-proxy` forces the no-SOCKS route without changing host
routing or the VPN. Use `search -` for stdin, matching `read -`. There is no
compatibility surface or automatic teardown of old resources. A small search replaces
`doctor` as the live check. The known IDNA advisory below still applies to
existing read destination rules and remains outside M23.

Job 0430 has two tasks: (1) cut over to direct Lite search, share read's
existing Chrome-shaped request and guarded transport, remove the managed
stack, and simplify install; (2) add search SOCKS routing and shared proxy
defaults. Both use `task check` and controlled regression cases. Task 1
proves direct search, the reduced empty-page fixture and an install that
does not invoke the old binary, without live provider traffic. Local SOCKS
tests are mandatory in Task 2. At Task 2 and milestone close, try direct once
and sample up to three distinct proxies if `./proxies.txt` exists; otherwise
record the proxy skip. Recognized upstream challenges alone make the smoke
inconclusive, not blocking, if the controlled cases and gate pass. See job
0430 for exact acceptance.

Under job 0426, Task 1 stopped before implementation: the direct organic sample returned
10 usable results (HTTP/2 200), but the approved no-results sample returned
an HTTP/2 202 challenge, not no-results HTML. See the [architect log](work/0426-direct-ddg.architect/log.md)
and runner evidence on `task/0427-ddg-cutover` at `e916861`.
[Successor 0428](work/0428-ddg-saved-empty.architect/job.md) made one
additional direct no-results request. It also returned an HTTP/2 202
challenge, not empty-page HTML. No code landed. See the [architect log](work/0428-ddg-saved-empty.architect/log.md)
and runner evidence on `task/0429-ddg-cutover` at `10f1fa6`.

## M24 — Local search validation and SOCKS5 pool failover

Reject the `site:` operator locally and document it in search help. A winning
SOCKS5 pool allows one random initial choice and up to three distinct random
alternates per invocation, shared by every qualifying failure. Retry the
failed GET after a network failure reaching the proxy or making the request
through it, an explicit SOCKS CONNECT rejection, a TLS verification failure,
or any detected external error with a chance a different exit changes the
answer: terminal HTTP error statuses (including the search HTTP 202
challenge), search's unexpected redirects from the fixed origin, and any
200 search cannot use, recognized challenge form or unrecognized markup
alike — retrying an upstream markup change is accepted as a bounded cost.
Route-independent local refusals — the site rule, the private-address
guard, redirect refusals and local target DNS failures — stay terminal,
as do size bounds, unsupported content types, and extraction outcomes.
Both payloads expose debug routing: search's envelope gains `proxy_url`
like read's entries, and both commands add an always-present
`proxy_rotations` count; stderr error bodies stay unchanged. No direct
fallback or replay of earlier read hops. The [job](work/0443-site-and-proxy-failover.architect/job.md) defines
controlled acceptance without live provider traffic.

## M25 — Pool failover repair and IDNA advisory

[Job 0449](work/0449-pool-failover-contract.architect/job.md) repairs three
reproduced deviations from M24: gzip decoding failure without a wire
interruption must not rotate, read must surface a failed GET to the pool
before a same-endpoint HTTP replay, and IPv4-mapped aliases must not spend
an extra attempt. The existing rotation and destination rules stand.

**GO-2026-7051 fixed by x/net v0.64.0.**
[Runner 0416](work/0416-managed-search-proxies.runner/log.md) first recorded
the reachable call from `egress.normaliseHost` to `idna.Profile.ToASCII`;
the M24 close `9346718` still reported it. The M25 closing scan on
`079a83b` exited 0 with no findings, and the project gate and isolated CLI
checks preserved the existing hostname, site-rule and routing behavior.
See the [closing log](work/0449-pool-failover-contract.architect/log.md).

## M26 — Focused `read` output and cross-site redirects

[Job 0465](work/0465-read-views-and-redirects.architect/job.md) turns the
2026-12-15 `read` findings into two tasks. First, remove passage ranking and
stop unrelated view data from spending the caller's budget. Only explicit
`--outline` returns `outline`. Outline and links carry no body or marker
prose; `truncated` reports omissions, and links are never cut inside an
entry. Keep the JSON array, common metadata, and failure and proxy fields.

Second, follow cross-site HTTP(S) redirects under one five-hop limit per URL,
with no HTTPS downgrade. Check addresses on every hop unless explicitly
overridden by `--allow-private`; preserve same-origin-only `Referer`,
`final_url`, time limits, and the existing proxy and search rules. Honor
credentials in a supplied URL on that URL's request only. A redirect uses
only credentials explicitly supplied in its own Location, never the prior
URL's, and Blip's output and diagnostics still redact URL userinfo.
Closed after `task check`, both controlled candidate smokes and a clean
vulnerability scan on integration. See the [closing log](work/0465-read-views-and-redirects.architect/log.md).

## M27 — Search quote validation and bare help

[Job 0491](work/0491-reject-search-double-quotes.architect/job.md) rejects
literal ASCII double quotes anywhere in search input before proxy resolution.
Search help and both local syntax errors explain the `site:` and double-quote
restrictions; help shows which shell quoting reaches Blip. Bare `blip` prints
the same complete help as `blip --help`. Closed after `task check` and
27 bounded offline CLI checks on the integrated build; see the
[closing log](work/0491-reject-search-double-quotes.architect/log.md).

## M28 — Agent skill and help

[Job 0500](work/0500-skill-and-help.architect/job.md) replaces the composed
root help with a compact index, retains detailed command help, and puts the
agent workflow in `blip skill show`. `skill install` and `skill remove`
manage thin wrappers at the default shared and Claude Code paths, report
both outcomes, and leave foreign skills untouched. Interactive command
indexes color labels cyan; captured help, the guide, and JSON stay plain.
Closed after `task check` and 51 bounded offline candidate launches on
integration. See the [closing log](work/0500-skill-and-help.architect/log.md).

## M29 — Read and skill output follow-ups

[Job 0511](work/0511-read-stress-followups.architect/job.md) addresses S1–S6
in the 2026-12-17 stress report, adds one per-URL `full_chars` for reads
that return bodies, and makes explicit skill management output plain text.
S7, the existing BOM issue, a second rerun-budget field, and any JSON
compatibility mode for skill management are outside scope. Acceptance is
`task check` and the scoped disposable offline candidate checks in the job.

## M30 — Embedded build version

Use Go's embedded build information for `blip --version`, preserving explicit
linker overrides and the three-line output. Acceptance is `task check` and
bounded offline checkout builds with normal metadata, no VCS metadata, and
explicit overrides. All passed on integration at `c6db018`: the normal build
matched `go version -m`, the no-VCS build printed `unknown` for all fields, and
the override build honored all three explicit values. No release was installed
or published.
