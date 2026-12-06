---
agent: architect
milestone: M15
files:
  - PLAN.md
  - DESIGN.md
  - DECISIONS.md
  - internal/instance/settings.yml
  - internal/instance/instance_test.go
---

## Why

M15 only: keep a small default set for web, developer lookups, and images.
DuckDuckGo and Brave web must remain enabled regardless of probe or
search results.

## Do

On approval, add M15 as open in `PLAN.md`. Before dispatch, update DESIGN
§8 and §10 and append to `DECISIONS.md` with the exact allow-list and enablement
rules below. Keep the M8 measurements identifiable as historical. Apply the
25 s live acceptance budget to the five core probes; the full default probe
still tests all enabled engines and reports failures under the same exit
rules as before. Preserve the historical milestone and decision entries.

### Task 1 — Ship and verify the seven-engine set

Writer: `internal/instance/settings.yml`. Drafter:
`internal/instance/instance_test.go`.

- Keep exactly `google cse`, `google cse images`, `github`, `stackoverflow`,
  `mdn`, `duckduckgo`, and `brave`, all enabled. Use local per-engine
  `disabled: false` overrides for `duckduckgo` and `brave`; let the rest
  inherit their stock settings. `brave` is now a web search engine, not a
  disabled dependency. `google cse images` is the sole image engine.
- The only DuckDuckGo engine is stock `duckduckgo` (`!ddg`), using
  `https://html.duckduckgo.com/html/`. Keep that stock endpoint. Do not
  include `duckduckgo web` (`!ddgw`), a custom Lite or No-AI entry, or
  `duckduckgo images`.
- Remove `superuser`, `askubuntu`, `mankier`, `brave.images`, `pexels`, and
  `wikicommons.images`.
- Core live checks cover `google cse`, `google cse images`, `github`,
  `stackoverflow`, and `mdn`. DuckDuckGo and Brave web upstream success is
  observational: log results, zero results, or failures without changing
  their enabled status. A broken configuration or CLI contract is not an
  upstream failure. Do not change network settings, the pinned image, or
  upstream access controls.
- Update the existing expected embedded bytes and exact keep-list assertions.
  Preserve the depth guards, settings mode, provisioning and label/digest
  tests, recreate tests, and existing search-help bang tests. No other
  setting, dependency, runtime or CLI changes; self-managed instances are
  unaffected.

| Fixture/action | Expected |
|---|---|
| Embedded settings; existing keep-list and provisioning cases | Exact seven names, no stock catch-all, explicit enablement overrides for `duckduckgo` and `brave`. Existing CLI boundary provisions the exact bytes with the matching SHA-256 label. |
| Healthy disposable managed instance started with a binary from the job base; run `instance up` with the candidate binary in the same isolated environment | Settings digest change triggers recreation: new container ID and matching settings digest. `/config` advertises exactly seven engines, all enabled. A second candidate `up` keeps the same candidate ID and URL. |
| Candidate: one isolated JSON `/search` query per core engine via `engines=<exact name>`: `google cse` → `nerdctl rootless`; `google cse images` → `red panda`; `github` → `nerdctl`; `stackoverflow` → `python string formatting`; `mdn` → `Array.prototype.map` | Each returns HTTP 2xx with usable JSON, at least one result attributed to that engine, and no unresponsive entry for it. |
| Candidate: one isolated JSON `/search` per web engine `duckduckgo` and `brave`, each with `nerdctl rootless` | Record HTTP status, result count and selected-engine attribution when available, and upstream failure reason when reported. Zero results or upstream failure do not block delivery. |
| Candidate: `doctor --probe --engines 'google cse,google cse images,github,stackoverflow,mdn'` | Exit 0, exact five core rows all enabled and `ok`, no problems, within 25 s wall time. |
| Candidate: default `doctor --probe` | Exact seven enabled rows and no call-level problems. Exit 0 if all rows are `ok`, otherwise exit 5 with failures confined to `duckduckgo` or `brave`. Preserve the distinction between a probe that reports `ok` and a real search that returns no results. Record duration and per-engine status. |
| Candidate: `search 'nerdctl rootless'`, `search '!gh nerdctl'`, `search '!images red panda'`, and `search ':de !st string formatting'` | First three exit 0 with nonempty results from the enabled web set, GitHub, and the sole image engine respectively; no unknown bangs. The Stack Overflow example consumes both language and engine tokens without a warning (exit 0, or 3 if no German hits); the isolated Stack Overflow query above must return hits. |
| `instance down` in the isolated environment | Candidate container and its state record are gone; existing user containers and state are untouched. |

## Read

`DESIGN.md` §8–10, the M15 section of `PLAN.md`, the M8 engine-selection
entry in `DECISIONS.md`, `internal/instance/{settings.yml,instance.go,instance_test.go}`,
`internal/runtime/nerdctl.go`, the `search --help` bang example coverage in
`internal/cli/search_test.go`, and the [pinned DuckDuckGo engine source](https://github.com/searxng/searxng/blob/a7163d091/searx/engines/duckduckgo.py).

## Done when

At task and milestone close run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with no formatter hits. Task and architect close both require the live
matrix above. Record the pinned image ref and digest, `/config` names
and enabled status, the real-query results, and doctor status and timing.

Live prerequisites: working rootless nerdctl/containerd with a disposable
namespace, the pinned `docker.io/searxng/searxng:2026.11.23-a7163d091`
image (available locally or via the registry), writable scratch and XDG
state/config directories, loopback port publishing, public search egress,
and a JSON client. Use a scratch namespace for all containers (a PATH
wrapper may pass `nerdctl --namespace <scratch>` for both CLI binaries),
disposable blip state/config, and explicit loopback URLs for probes and
searches; unset `BLIP_SEARXNG_URL` and `SEARXNG_URL`. Do not stop, reuse,
or sweep any existing user instance. Bound network calls and instance
invocations; allow up to 45 s for the full diagnostic. Clean up disposable
resources on exit.

## Stop if

The exact seven enabled engines cannot load on the pinned image, the core
or CLI acceptance fails, or enabling the requested engines requires any
change outside the scoped settings. Record the measured blocker; do not
swap engines or relax acceptance. A DuckDuckGo or Brave upstream failure
or zero results is not a stop condition and never disables the engine in
the shipped settings.
