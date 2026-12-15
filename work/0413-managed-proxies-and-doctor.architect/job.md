---
agent: architect
milestone: M22
files:
  - internal/cli/cli.go
  - internal/cli/doctor.go
  - internal/cli/instance.go
  - internal/cli/read.go
  - internal/cli/help.go
  - internal/cli/cli_test.go
  - internal/cli/instance_test.go
  - internal/cli/search_test.go
  - internal/cli/doctor_test.go
  - internal/cli/read_test.go
  - internal/instance/instance.go
  - internal/instance/instance_test.go
  - internal/instance/settings.yml
  - internal/state/state.go
  - internal/state/state_test.go
  - internal/proxyconfig/config.go
  - internal/egress/site.go
  - internal/read/fetch.go
  - internal/read/model.go
  - internal/read/fetch_test.go
---

## Why

This draft replaces blocked [job 0412](../0412-managed-proxy-pool.architect/job.md). The earlier smoke prescribed an engine-restricted doctor command, but its JSON preflight was not restricted. Keep the existing enabled-engine probe behavior, remove the two engine-selection flags, and authorize the enabled managed engine set during the smoke.

Add opt-in SOCKS5 routing for both managed search and `read` without coupling their egress. A single endpoint needs no file. A pool uses a plain text file that can be shared or separate. Stock SearXNG rotates the pool provisioned at creation; `read` draws once per invocation. Managed instance output identifies the installed proxy source, not the pool contents. A proxied read must retain destination and redirect checks, and proxy configuration must not change managed lifecycle, instance-facing HTTP, or default direct behaviour.

## Do

For live checks, the runner and any delegated testers use the external, read-only pool at `~/plans/blip/proxies.txt` and consult `~/plans/blip/proxies-report.md` for dated evidence and route prerequisites. Do not repeat the discovery sweep. Keep both files and all temporary copies outside the repository; never stage them or reproduce the provider identity, endpoints, exit addresses or raw configuration in source, docs, fixtures, job files, logs or commits. Sanitise recorded evidence to counts, assertions and failure classes. The ordinary test suite must be hermetic: generate synthetic local endpoints at test time and never depend on the external file or network.

### Task 1 — Keep only the enabled-engine doctor probe

Contract:

- Remove `doctor --engines` and `doctor --all-engines` and their selection/validation paths. They are ordinary unknown flags (exit 2 `invalid_flag`, no HTTP), with or without `--probe`. Do not keep hidden aliases. Remove them from doctor help and usage text; `doctor --probe` remains the only online switch.
- Keep today's default probe path: direct `/healthz`, `/config`, the existing JSON preflight, then one probe for each enabled engine reported by `/config`, in response order. For managed URLs this is the enabled engine set from Blip's SearXNG settings; for user-managed URLs it is that instance's own enabled set. Do not hard-code a second allowlist or change the managed engine set. Preserve the full engine name on requests and for failure matching, including names that collide after display truncation. Preserve probe budgets, output schema, diagnostics and exit meanings. Offline `doctor` stays unchanged and sends no engine traffic.

Cases (local package-boundary fixtures):

1. Each removed flag with and without `--probe` fails as an unknown flag with exit 2, empty stdout and zero HTTP. Composed and command-specific help still agree and list only `--probe` as the online option.
2. A healthy managed fixture and a user-managed fixture advertise enabled and disabled engines. Assert health/config/preflight order, only enabled engines probed in advertised order, and existing per-engine diagnostics, result count and exit semantics. Keep existing failure, bounded response and full-name/display-cap coverage for the retained default path. Retire assertions specific to the removed selection modes, not unrelated probe or state behavior.
3. An ordinary offline diagnosis still contacts only `/healthz` and has no probe-only fields.

Source scope: `internal/cli/{cli,doctor,help}.go`. Test scope: existing `internal/cli/{cli,doctor}_test.go`.

Task acceptance: `task check` plus the cases above. The managed live check runs with Task 2.

### Task 2 — Provision the managed search proxy and record its source

Shared input contract (also used by Task 3):

- Both commands take `--proxy URL` and `--proxies FILE`. Precedence: `--proxies FILE` > `--proxy URL` > pool-file environment setting > single-URL environment setting > no proxy. Only the winner is consulted or validated; flags win over environment settings. A blank environment setting is unset; an explicitly blank winning flag is invalid. No global flag or legacy alias. Keep help precedence.
- A pool is a regular plain-text file of at most 1 MiB, one endpoint per line. Trim whitespace around entries, skip blank lines, preserve remaining spelling and order, and require at least one entry. No comments, sections or stdin input. A single endpoint uses the same validation after trimming.
- Accept unauthenticated `socks5://` and `socks5h://` endpoints with a hostname or IP and an explicit numeric port in 1–65535. Reject userinfo, path, query, fragment, and internal whitespace or control characters. Invalid selected input is exit 2 `invalid_flag`. Identify the selected flag or environment name and, for bad entries, the line number, without echoing invalid proxy input or errors that embed it. No discovery, credentials, endpoint reachability check at configuration time, or automatic health policy.

Managed search contract:

- Use `BLIP_SEARCH_PROXIES` for the file and `BLIP_SEARCH_PROXY` for the single URL. Both flags belong to `instance up`; `instance down` rejects the flags and ignores the environment settings. Help documents the file format, precedence, rotation scope and deliberate refresh.
- On cold creation, read and validate a selected file before printing starting progress, writing settings, pulling, creating, or sending readiness HTTP. The existing read-only state/runtime checks and lock are allowed before reading the file. Omission gives today's embedded settings byte for byte. A nonempty pool, or a single URL represented as a one-entry list, supplies stock `outgoing.proxies` under `all://`. Preserve the embedded defaults and safely serialize the applied URLs. Keep the `0644` read-only bind and separate `SEARXNG_SECRET`. No new dependencies, managed files, image requirements, or SearXNG changes.
- Only `proxy_file` (absolute, lexically cleaned source path) or `proxy_url` (single validated URL) is added to `instance.json`, never both and never the pool contents. Omit both in no-proxy mode. A successful `instance up` summary identifies the installed source as `proxy_file=...` or `proxy_url=...`, safely escaped on the single status line; it never prints a pool's URLs. Offline and online `doctor` report the same fields in the existing `instance` record, without reading the file or claiming to verify proxy reachability. Keep output unchanged for non-proxy instances.
- The generated `settings.yml` is the installed configuration: for file mode it contains the applied list for stock SearXNG. Verify its shape and current embedded defaults, the recorded source's consistency with the installed settings, and the actual bytes against the existing settings digest label. Bind the source to the installed bytes without adding pool contents or a digest to `instance.json` (for example, with safely escaped provenance in the generated file and deterministic validation of the generated suffix). Do not use the original pool file to validate managed state or reconstruct a running configuration. Existing no-proxy records remain valid; tampered settings or changed built-in settings still require deliberate refresh.
- `up` with no selected source or with the same selected source reuses a healthy running instance. Compare the recorded file path or single URL, not file contents. Never read the original pool file on reuse: edits, deletion or replacement at that path do not alter the installed configuration, the health decision, or reported source. An explicitly different source (including a different path, different single URL, or switching modes) fails with exit 5 `state_mismatch` and the existing `down`-then-`up` hint before readiness HTTP. Neither reuse nor refusal pulls, restarts, or rewrites anything. To adopt edits or clear/change a proxy, run `down`, then `up` with the desired input. No reload, watcher, automatic restart or change detection on the source file.
- Managed `search` and `doctor` independently validate the installed state, and refuse drift before HTTP. Unmanaged `--url`, image selection, readiness, teardown, ownership checks and existing instance-facing Blip egress are unchanged. No new retries or fallback.

Cases (use existing package-boundary fixtures):

1. Clean state: no input retains bytes, mode, hash and output; one single URL needs no file; a selected file with whitespace, blank lines and a bracketed IPv6 endpoint yields the ordered `all://` pool. Cover both flags set, both environment settings set, a single-URL flag against a pool environment setting, and a pool flag against the single-URL environment setting. Higher-precedence valid input must win even when lower-priority input is unusable. Verify mount, digest, record and startup status independently, including that a pool URL never appears in the record or status. No ambient proxy environment variable is passed in place of settings.
2. Invalid input: blank winning flag, missing/unreadable or non-regular file, oversized file, no entries, bad endpoint scheme, missing host/port, out-of-range port, forbidden URL components including userinfo. Assert usage failure, redaction, and no settings/state writes, create/pull, or HTTP. Cover help despite invalid environment input and `down` ignoring the environment on ordinary teardown but rejecting both flags.
3. With a proxied managed instance, reuse with no input and with the same selected path after editing or deleting the original file; require installed bytes, hash, state and container to stay unchanged, with no pull. Reuse an identical single URL. Refuse a different path even if its contents are identical, a different explicit URL, a source mode change, and a selected source against a legacy no-proxy record. Assert empty stdout and no readiness or mutation on refusal. Prove replacement of the installed list only after deliberate teardown and fresh creation; also cover clearing the pool by recreating without input.
4. With a recorded pool and a fake instance, managed `search` and `doctor` work even if the original file is absent or environment input differs. `doctor` exposes only the recorded path or single URL. Tamper independently with applied settings bytes, the digest label and recorded `proxy_file`/`proxy_url`; refuse before HTTP. Keep existing explicit URL and no-proxy cases green.

Source scope: `internal/proxyconfig/config.go`, `internal/cli/{instance,help}.go`, `internal/instance/{instance.go,settings.yml}`, `internal/state/state.go`. Test scope: existing `internal/cli/{cli,instance,search,doctor}_test.go`, `internal/instance/instance_test.go`, and `internal/state/state_test.go`.

Task acceptance: `task check`, the cases above, and the managed-search live scenario in Done when. One live run per task handoff is sufficient; do not have multiple agents run against managed state.

### Task 3 — Add explicit SOCKS5 routing to read

Contract:

- Apply the shared format and precedence: `blip read --proxies FILE` > `blip read --proxy URL` > `BLIP_READ_PROXIES` > `BLIP_READ_PROXY` > direct. Use Task 2's loader and validation. Invalid selected input does not start any fetch. Ignore `BLIP_SEARCH_PROXIES`, `BLIP_SEARCH_PROXY`, managed settings, and ambient proxy variables. Help describes both inputs and their precedence.
- If a pool wins, draw one entry uniformly at random per invocation. Use the chosen endpoint (or the single explicitly configured endpoint) for all target URLs and redirects in that invocation. No cross-invocation state, health tracking, automatic switching, or direct fallback after proxy failure. Keep existing URL result and exit semantics; normal proxy connection/handshake failure is `unreachable` for the affected URL(s).
- Add an optional `proxy_url` string to each object in the stdout array for a proxied invocation, including failed entries in a multi-URL run. It names the selected endpoint, not the source file, the full pool, a public exit IP, or proof a connection succeeded. Omit it for direct reads. Preserve the array and single-URL failure contract (empty stdout and the existing stderr error object); do not change error envelopes. Document the field in read help.
- The selected SOCKS endpoint is explicitly authorised infrastructure, not a fetch target; it can be private without `--allow-private`. For each destination connection, enforce the existing site rule, resolve locally, and pass only a checked IP literal to SOCKS (not the hostname). Apply the existing non-public address guard to candidate IPs unless `--allow-private` was requested; retain `blocked_target` when the resolved target is refused. If trying multiple eligible IPs, use only the chosen proxy and the existing dial budget. Preserve the original URL hostname for HTTP Host and TLS/SNI, normal certificate verification, HTTP/2 behavior, request headers, same-site/HTTPS redirect rules, bounds and output. Bound local DNS and the SOCKS handshake as part of the existing connect and chain budgets. Document that `read` always resolves target names locally, even for a `socks5h://` entry; SearXNG's scheme behavior is unchanged. Use the existing Go SOCKS dependency; no new dependencies.

Cases (controlled local HTTP/TLS and SOCKS fixtures, no public traffic):

1. No-input reads remain direct. With distinct local endpoints or unusable lower-priority inputs, cover both flags, both environment settings, a URL flag versus a pool environment setting, and a pool flag versus a URL environment setting. A single URL flag or environment setting needs no file. Invalid selected input is exit 2 with no fetch; help ignores it. Neither search setting affects `read`.
2. A singleton and multi-entry file route via the supplied pool. For a multi-URL invocation, use destinations requiring independent connections and assert that just one eligible endpoint handles all requests and allowed redirects. Assert each stdout entry reports that same endpoint in `proxy_url`, including a failed entry, and that an explicit proxy is reported in a single successful result. A direct result omits the field; single-URL failures preserve the existing streams and error object. A test must accept either random choice; do not require consecutive invocations to differ. Verify numeric destination addresses at SOCKS and preserved origin name and certificate verification through an HTTPS fixture.
3. Proxied private literals and a hostname resolving privately are blocked by default, with no SOCKS CONNECT to them; `--allow-private` permits the same destinations through the explicit proxy. A private proxy itself is usable without that flag for public destinations. Forbidden redirect hops reach neither proxy nor target. Keep existing error codes and diagnostics.
4. With a reachable direct origin and a failing or stalled proxy, verify bounded failure and no direct request or alternate proxy. Keep single/multi failure and successful redirect/output behaviour green.

Source scope: `internal/cli/{read,help}.go`, `internal/proxyconfig/config.go`, `internal/egress/site.go`, `internal/read/{fetch,model}.go`. Test scope: existing `internal/cli/{cli,read}_test.go` and `internal/read/fetch_test.go`.

Task acceptance: `task check`, the controlled proxy routing and guard cases above, and the read live scenario in Done when.

## Read

- `AGENTS.md`, `DESIGN.md` §§3, 7–11, and the managed lifecycle and read egress decisions in `DECISIONS.md`.
- Read the CLI flag/help flow, create and structural validation, embedded settings and record, doctor payload and `read` fetch/site-client code and tests in the task scopes.
- [SearXNG outgoing settings](https://docs.searxng.org/admin/settings/settings_outgoing.html), especially `proxies` and its round-robin scope.

## Done when

- All three tasks are delivered and `task check` passes at milestone close, then the architect reruns the two live scenarios on the dedicated dev VM. Use the candidate `./bin/blip` built by the gate, the normal rootless runtime and network configuration, and the external pool identified above. The live checks are samples; they do not prove every endpoint or engine works, identify the public exit IP, or measure a reduction in throttling.
- Managed-search live scenario: This run may stop an existing managed instance. Make a private, disposable copy of the supplied file outside the repository; preserve the original. Use `timeout --foreground` (each `down`: 30 s, each cold `up`: 120 s, reuse/mismatch `up` and offline `doctor`: 40 s each, online `doctor --probe`: 190 s). After initial `down`, cold `up --proxies FILE` with the copy and verify readiness, the exact installed pool order privately, and path-only reporting in the record and summary. Run one `doctor --probe` against this managed instance with no engine filter. Require a usable, reachable diagnosis with an empty `problems` array and one outcome for each of the seven enabled managed engines, at least one `engines[].ok:true`, and no probe for an engine outside that set. Accept exit 0 with all engines successful or exit 5 solely for reported engine failures; do not require a result count or success from a specific engine. Record only counts and failure classes. Edit the copy to retain one entry. With neither search environment setting present, assert a bare `up` and `up --proxies FILE` reuse the same container/URL and leave settings and state unchanged. Require offline `doctor` to pass and report the path. Supplying the original path instead must fail with exit 5 and the deliberate refresh hint. Run `down` then `up --proxies FILE` and verify only the retained entry is installed. Attempt final `down` with the same binary even on failure and assert managed files and containers are gone; remove the temporary copy. Authorised services are the normal image pull, direct loopback, the supplied proxy pool, and the upstream services used by the seven configured engines for the JSON preflight and one probe per enabled engine.
- Read live scenario: Use the original external pool directly with `timeout --foreground 40s ./bin/blip read --proxies "$HOME/plans/blip/proxies.txt" https://example.com/ --max-chars 1000`; require exit 0 and nonempty extracted content. Check privately that its `proxy_url` is a member of the supplied pool; capture output outside the repository and report only the membership assertion, not the endpoint. This authorises one read of that public page over the supplied pool, not a sweep of the proxies. The controlled local cases, not this public result, prove the reported endpoint handled the request, IP checks were enforced, and no direct fallback occurred.

## Stop if

- Maintaining the managed drift checks, no-mutation lifecycle, or `read` egress checks would require changing the approved contract, or the external fixture, required live route, rootless prerequisites or cleanup are unavailable. Report a failed required check as failed or blocked with sanitised evidence; do not substitute endpoints, add runtime workarounds, or relax target checks.
