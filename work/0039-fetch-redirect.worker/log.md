---
status: done
---
## State
Done: read every input the job names, confirmed the one dependency question
(`golang.org/x/net/publicsuffix` for the eTLD+1 derivation) and confirmed the
frozen test expectations; stopped before writing any source. `files:` has not
been touched, so no build/test claim is made here.

Blocked: the job's `## Do` requires a change to a file the job's `files:`
and `## Do not` forbid writing, and both ways out are inventions:

- `## Do` says, for `internal/egress/site.go`: "Extend `Rule` with an
  unexported field for the derived domains; `Rule.Allows` keeps its
  exact-host behaviour unchanged when that field is empty". `Rule` and
  `Allows` are declared in `internal/egress/egress.go:18` and `:41`, not in
  `site.go`; a struct cannot gain a field from another file of the same
  package, and `Allows` cannot learn about the domain set without being
  edited (`Allows` compares `normaliseHost(allowed) == normaliseHost(host)`
  only, so `SiteRule("www.example.org").Allows("deep.example.org")` — the
  first assertion of `TestSiteRuleDomainMatch` — cannot pass with the current
  `Allows`).
- `files:` lists only `internal/egress/site.go`, `internal/read/fetch.go`,
  `go.mod`, `go.sum`, and `## Do not` opens with "No other file:
  `internal/egress/egress.go`'s existing constructors and exact-rule
  semantics are frozen". The write-scope rule I run under is the `files:`
  list, so `egress.go` is not writable by this run.

The two readings I considered, neither decided by the job:

1. `internal/egress/egress.go` may be edited minimally — add the unexported
   field to `Rule` and let `Allows` consult it after the exact-host loop
   (empty field ⇒ today's behaviour exactly, so `internal/search` is
   unaffected; every existing `Rule{...}` literal is keyed, so nothing else
   breaks). This matches `## Do` and the parent job
   `work/0038-read-core.architect/job.md`, which lists
   `internal/egress/egress.go` among task 1's files; it contradicts this
   job's `files:`/`## Do not`.
2. `egress.go` stays untouched and `SiteRule` returns a new rule type
   declared inside `site.go` (exact hosts + derived domains, its own
   `Allows`). The frozen tests only call `SiteRule(...).Allows(...)`, so they
   would go green, but `## Do` pins the signature `SiteRule(hosts ...string)
   Rule` and pins the mechanism ("Extend `Rule` … `Rule.Allows`"), so this
   is a different contract than the one written, not an implementation of it.

Question for the architect: may this task write `internal/egress/egress.go`
(reading 1 — add the unexported `Rule` field and extend `Rule.Allows`,
existing constructors and exact-rule semantics untouched), or is the site
rule meant to live in a new type inside `site.go` (reading 2 — which then
needs `## Do`'s signature/mechanism text amended)? Everything else in the
job is decided and implementable as written: `internal/read/fetch.go`'s
redirect/referer/hop-cap/body-cap/taxonomy rules, the post-resolution
`net.Dialer.Control` guard wrapping `ErrPrivate`, the `CheckRedirect`
precedent in `internal/search/search.go:159-162`, and the 5 s/30 s/5 MiB
constants. No `go.mod`/`go.sum` change is needed:
`golang.org/x/net v0.63.0` is already a direct requirement and the module
cache has `publicsuffix` (`go doc golang.org/x/net/publicsuffix.EffectiveTLDPlusOne`
resolves).

## Work
- read: `work/0039-fetch-redirect.worker/job.md` — the task.
- read: `internal/egress/site.go` — the stub being replaced; its doc
  comments pin `SiteRule`'s return type and the guard's placement.
- read: `internal/read/fetch.go` — the stub being replaced; its doc comments
  pin the exported shapes.
- read: `internal/egress/egress.go` — `Rule` (line 18), `Allows` (line 41),
  `normaliseHost` (line 27), `New`/`NewWithTimeout` (lines 56, 80),
  `NewRequest` (line 104). Read to locate `Rule`/`Allows`; this is what
  established the block, since `## Do`'s "extend `Rule`" targets this file.
- read: `internal/egress/egress_test.go` — the six frozen site cases
  (lines 249-330) and every existing `Rule{...}` literal (all keyed:
  lines 81, 86, 114, 120, 128, 141, 165), which is why a new unexported field
  would not break the existing package tests.
- read: `internal/read/fetch_test.go` — all eleven frozen fetch cases, incl.
  `TestFetchPrivateGuard`'s by-name case and `TestFetchFollowsAtMostFiveHops`'s
  `strings.Contains(rerr.Message, "6")`.
- read: `internal/search/search.go` — `Do`'s `CheckRedirect` →
  `http.ErrUseLastResponse` precedent (lines 159-162) and the egress client
  shape (`NewWithTimeout`, UA via `egress.NewRequest`).
- read: `go.mod` — confirms `golang.org/x/net v0.63.0` is a direct
  requirement (`publicsuffix` needs no manifest change).
- read (beyond `## Read`, to settle the write-scope question):
  `work/0038-read-core.architect/job.md` — the parent job; its task 1 lists
  `internal/egress/egress.go` among the files, which is the evidence that
  reading 1 may be the architect's intent. Also `DESIGN.md` §7 (redirect
  policy prose) and §11.3, and `DECISIONS.md`/`PLAN.md` (grep for
  `Rule|registrable|eTLD`) — none of them resolves the write-scope question.
- changed: `work/0039-fetch-redirect.worker/log.md` — this log.
- ran: `grep -rn "publicsuffix" …` -> only the doc comment in the stub, i.e.
  no code imports it yet.
- ran: `go doc golang.org/x/net/publicsuffix.EffectiveTLDPlusOne` ->
  `func EffectiveTLDPlusOne(domain string) (string, error)`, available at
  `golang.org/x/net v0.63.0`, so the `## Stop if` dependency condition does
  not trigger.
- ran: no build/vet/test run — the source is unmodified, so `## Done when`
  is not attempted and no pass is claimed.
