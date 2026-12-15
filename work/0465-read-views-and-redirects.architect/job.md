---
agent: architect
milestone: M26
files:
  - internal/cli/read.go
  - internal/cli/help.go
  - internal/cli/read_test.go
  - internal/read/model.go
  - internal/read/extract.go
  - internal/read/extract_test.go
  - internal/read/views.go
  - internal/read/rank.go
  - internal/read/slug.go
  - internal/read/fetch.go
  - internal/read/fetch_test.go
  - internal/egress/egress.go
  - internal/egress/site.go
  - internal/egress/egress_test.go
---

## Why

Make `read` return the data the caller selected under its per-URL budget,
and follow ordinary cross-site redirects without relaxing the address or
HTTPS checks. Keep stdout JSON, the one-object-per-URL envelope, extraction,
and existing proxy inputs, retry policy, and routing diagnostics.

The 2026-12-15 findings (`~/plans/blip/read-findings.md`, §§1–3, 5–6)
measured the installed CLI: on `go.dev/doc/`, ~6 KB of outline accompanied
97 chars of section content; at a 3000-char cap the section disappeared and
`--links` returned a partial URL. At one char the stub could persist even
without outline competition. Source at `b6e24a4` confirms that the output
budget is spent on the outline first and `cutLink` can slice the URL. The
same report found no recorded ranking use outside help/docs, tests, or
smokes. Removing it deliberately loses keyword passage lookup in long
headingless text; it has no replacement mode. The report also measured the
cross-site refusal on `golang.org` → `go.dev` and DOI resolver URLs; the
named-site limit is intentional today, not a broken destination check.
The owner also chose request-scoped URL credentials: today the CLI strips
userinfo from a caller's URL before fetching, but an explicit redirect URL
can set Basic auth through either `http.Client.Do` or the pooled hop path.
The same URL should authenticate on its own request in either case, not
supply credentials to a later redirect.

## Do

One milestone, two tasks. Upon explicit execution of job 0465, record the
approved future contract in DESIGN §§2, 7 and 11 and append DECISIONS entries
before first dispatch. Supersede the shared outline-first budget and the
named-site restriction without rewriting historical milestones or decisions.
The stdin BOM issue stays unassigned. Help is the in-repo agent contract;
the separately installed web skill still shows `--for` and needs a rollout
handoff, not a writer edit outside this repository or an automatic install.

### Task 1 — Remove ranking and make each view carry only its selected data

Delete `--for`, `ViewFor`, the ranking/passage code and `no_match`; no alias,
replacement, or bespoke deprecation path. Preserve shared Markdown helpers
still used by extraction/truncation (`firstLine` is used by `slug.go`).
Retire ranking-only tests; keep independent default, section, outline, link,
fence, and cap coverage from mixed cases. Remove the flag from both help
surfaces (one composed text), and describe view selection, keys, and budgets.
The three surviving views remain mutually exclusive; explicitly false
boolean flags select nothing and repeatable `--section` retains its semantics.

For each successful URL entry, retain the current common metadata keys and
values (`url`, `final_url`, `title`, `published`, `modified`, `lang`,
`content_type`, `extraction`, `needs_js`, `truncated`, and routing fields with
existing presence rules). The data keys are exactly:

| View | Data keys | Budget |
|---|---|---|
| Default | `content`, `chars` | Full budget to the current body cascade. |
| `--outline` | `outline` | Full budget to the existing whole-entry prefix; no marker prose. |
| `--section` | `sections`, `content`, `chars` | Only selected-section metadata draws first by the existing entry weights; the existing content cascade uses the remainder. |
| `--links` | `links` | Full budget to the longest document-order prefix of whole entries, weighted by label plus URL runes; do not clip either field or skip a non-fitting entry to include a later one. No marker prose. |

An applicable array is `[]` when empty, never `null` or absent. An
inapplicable data key is absent, not null, empty or zero. The internal
section model still drives headings and section lookup even when `outline`
isn't emitted. Keep the 20000 default (`0` selects it), per-URL rune budget
(not a JSON size limit), extraction/link filtering, metadata weights,
atomic headings and fences, and default/section omission text outside the
budget. `chars` still counts runes in emitted `content`, including markers.
`truncated` is true exactly when the selected data was cut or omitted by
the cap. On array-only views it is the sole omission signal; a selected
nonempty list that cannot fit any entry returns `[]`, `truncated: true`,
not a fetch or extraction error. Failure shape, classification, and exit
semantics are unchanged apart from the removed flag and ranking error.

| Fixture and action | Expected outcome |
|---|---|
| Check `read --help` and top-level `--help`; pass `--for query` and `--for=query` against a request counter. | Help contains no ranking or retired flag and states the new contract; both flag spellings return exit 2 `invalid_flag`, empty stdout and no fetch. The read section remains identical in the composed help. |
| Use a heading-heavy article with a small leading section, a short later target, and a retained main-content link. Choose a cap below the old outline weight but enough for the requested leading Markdown, selected section metadata plus Markdown, or at least one whole link, respectively. | Default returns usable Markdown, section returns the addressed data, links returns the intact link. No outline key or outline-driven omission text in any. Pin exact view key presence/absence and common metadata in decoded JSON. Compare measured old/new behavior on the same fixture before fixing expectations. |
| Use ATX Markdown with headings and a headingless text control. Check normal and 1-rune `--outline`, false `--outline`, and true-flag conflicts. | Explicit outline exposes the expected IDs/order and only `outline` data; no-fit is `[]` with `truncated: true`, no headings is `[]` with `truncated: false`. False acts like default, or like the other selected view if combined. True conflicts still fail with exit 2 before network. |
| Use a retained non-ASCII link label and stable resolved destination; fit one exactly, stop before a second, and make the first too expensive with a cheaper later entry. Also test a page with no links. | Complete entries and rune weights; no partially clipped entries, no skip-ahead; JSON `[]` and `truncated: true` when the first doesn't fit, `[]` and `truncated: false` for no links. No `content`/`chars` in any links output. |
| Request multiple sections by id and exact title out of order with a repeat; include missing and tiny-cap cases, plus default body and section fence truncation. | Existing document order, deduplication, matching, all-or-nothing `no_section`, metadata-first selected-section cap, and marker/rune rules survive. A section list emptied by the cap still serializes as `[]`; no outline. Existing default/section fence and heading atomicity still holds. |
| Read a success plus a failing URL, then an all-failed batch and a single failure. | Ordered array on multi-URL calls, exit 0 or 7 as before; errors have no success data or metadata beyond the existing failure shape and routing fields. Single failure stays stderr JSON with empty stdout. |

**Source edit scope:** `internal/cli/{help,read}.go`,
`internal/read/{extract,model,rank,slug,views}.go`.
**Test edit scope:** `internal/cli/read_test.go`, `internal/read/extract_test.go`.
No fetch, shared transport, proxy resolution, or stdin changes.

**Acceptance:** `task check` and the boundary cases above. Independent
built-candidate smoke: the heading-heavy fixture in all four views,
empty or cap-exhausted arrays, a mixed batch, and unknown `--for` with no
fetch. Run only on a disposable loopback HTTP fixture, using explicit
`--allow-private --no-proxy` on fetching calls and no user proxy inputs.
Record candidate identity, exact key presence, exit/stream split, and
request counts where relevant. Bound each CLI call with
`timeout --foreground 5s` and the controlled run to five minutes.

### Task 2 — Follow cross-site redirects with the existing hop and safety limits

Remove `read`'s registrable-domain/exact-host redirect allowlist and its
now-unused site-rule helpers. Retain upfront validation of **all** named
URLs. Reuse manual hop handling and the existing guarded transports; do
not weaken search's fixed-origin authority enforcement. No flag or new
redirect setting. Both direct and SOCKS `read` may follow a different
host or registrable domain on a valid HTTP(S) hop. There is one limit of
five followed redirects per URL across all sites and proxy attempts; the
sixth target is not contacted. Keep the 30 s chain and 5 s connect bounds,
normal TLS verification, HTTP→HTTPS upgrades, refusal of HTTPS→HTTP,
non-HTTP(S) and malformed redirects, unchanged status for a response with
no Location, and `Referer` only on same-origin hops.

Use the caller's supplied URL (positional or stdin) for the request,
including its explicit userinfo. Use the existing URL-to-Basic-auth
behavior for direct, single-proxy, and pooled attempts. Resolve a redirect
against the previous URL without its userinfo so a relative Location
cannot inherit it. On every redirected GET, use only the userinfo
explicitly present in that Location, if any, even on a same-origin hop.
A retry of the same hop keeps that hop's own credentials. Keep userinfo
out of Blip's `url`/`final_url` fields, diagnostics and `Referer`; do not
change the rendering of the rest of the URL. No authentication mode or
HTTP/TLS policy change beyond the stated redirect rules. Help should say
credentials apply to the URL's request, aren't passed to later hops, and
are not encrypted on plain HTTP.

Resolve the destination locally and
apply the existing address guard on every destination; with no
`--allow-private`, a refused address is `blocked_target` (exit 2, no target
connect or SOCKS CONNECT and no pool rotation). With `--allow-private`,
that check is waived for named and redirected destinations, including a
cross-site hop; no other check is waived. Preserve search and all other
fetch, proxy, and output contracts (including not replaying earlier hops).
Update composed read help to state these rules and the meaning of `final_url`.

| Fixture and action | Expected outcome |
|---|---|
| Two different locally mapped synthetic sites on checked documentation addresses. A named HTTPS origin redirects to a second HTTPS origin, with a same-origin control hop; also exercise HTTP→HTTPS. Run direct and through a local SOCKS endpoint. | Success returns content and the actual `final_url`; both TLS host checks stay enabled. No `Referer` on origin changes; credential-free `Referer` on the same-origin control. The proxy sees checked numeric targets, with no direct fallback. |
| On trusted TLS fixtures, name a URL with sentinel credentials; it redirects to a relative, same-origin Location without userinfo and then to a different allowed origin with its own explicit, different credentials. Run direct, with a single proxy, and with a pool that has an alternate. | Only the first and last requests carry Basic auth, each with its own credentials. The relative GET has no Authorization even though it is same-origin. Its Referer, the final JSON URL fields, and diagnostics contain no userinfo. A refused or failed credentialed destination still reports a sanitized error. |
| Guarded synthetic origin redirects to a different hostname resolving to loopback, with a recording target; run direct and with a two-endpoint pool. Repeat with `--allow-private`. | Guarded: exit 2 `blocked_target`, no private listener hit or SOCKS CONNECT to it, no alternate contact. Opt-in: private target sees the request and produces content, with the same hop rules and correct routing metadata. |
| Five allowed hops alternating sites succeed; add a sixth and separately introduce a qualifying pooled failure on an intermediate hop. | Limit counts redirects, not sites or attempts: the sixth is exit 5 `redirect_blocked`, naming the refused target, with zero contacts to it; retry only the failed hop on the alternate and keep the same hop count. Earlier requests are not replayed, and the pool metadata reflects the actual rotation. |
| From the HTTPS fixture point to HTTP; separately use a non-HTTP(S) or malformed Location and a redirect status without Location. | Downgrade and unusable targets still return exit 5 `redirect_blocked` without contacting a target or advancing the pool; locationless 3xx keeps `http_error` and its existing status retry policy. Keep existing redaction and TLS verification coverage. |
| Keep boundary checks for shared egress authority refusal, private guard, and fixed-origin search's refusal to follow any redirect. | No weakening of search or the shared guarded dialer; remove old assertions specific to the retired `read` site rule, not the remaining controls. |

**Source edit scope:** `internal/read/fetch.go`,
`internal/egress/{egress,site}.go`, `internal/cli/{help,read}.go`.
**Test edit scope:** `internal/read/fetch_test.go`,
`internal/egress/egress_test.go`, `internal/cli/read_test.go`.
No dependency, proxy-config, search, or view changes.

**Acceptance:** `task check` and the boundary cases above. Independently
run the built candidate against a disposable, loopback-only network
namespace with no external route, synthetic origins, local DNS for the
checked and private destinations, recording SOCKS endpoints, and trusted
fixture certs for the named hosts. Use the M25 lab pattern; do not edit host
files, skip TLS verification, reach live sites, or use the user's pool.
Prove cross-site success direct and proxied, per-hop authentication and
redaction using sentinel credentials (record matches and absences, not
header values), before-connect private refusal with and without SOCKS and
successful opt-in, the flat five-hop limit, and downgrade refusal. Bound
each CLI invocation with
`timeout --foreground 35s` and the controlled run to ten minutes. Record
the exact candidate, exits/JSON, endpoint and per-path GET counts, relevant
headers, and expected versus observed results; remove fixtures on exit and
preserve failed evidence. Existing fetch/pool tests cover the remaining
retry and time bounds.

## Read

- `AGENTS.md`, PLAN M26, DESIGN §§2–4, 7 and 11; current rules past M25.
- Source and tests in each task's scope, and `internal/search/search.go`
  for the fixed-origin contract. The findings are evidence from the
  installed CLI, not the candidate's acceptance results.
- [M25 close log](../0449-pool-failover-contract.architect/log.md) for
  the isolated fixture pattern; prior scratch is not required.

## Done when

Each task has reviewed writer returns, a green project gate and independent
runtime evidence applicable to the delivered candidate. On integration at
milestone close rerun `task check` and both built-candidate smokes under
those prerequisites and limits. Record verification, mark M26 done, and
remove scratch in the closing commit. Do not install or edit out-of-repo
agent configuration as part of delivery.

## Stop if

A claimed regression cannot be reproduced for the intended reason, the
controlled prerequisites are unavailable, or the approved behavior cannot
be delivered and verified within scope. Do not relax address or TLS checks,
change proxy or search behavior, or substitute live services.
