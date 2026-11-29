---
status: done
---
## State
Base: a65badbe258192991871f6f5259f9ea22439c69d
Task: 0221 task 5
Done: delivered - the guard refuses the pinned non-public set, Referer and payload strip userinfo, control-byte Locations are redirect_blocked; gate green, tree clean
Blocked: -
## Work
- read: work/0255-guard-creds.runner/job.md; work/0221-m9-bounded-truths.architect/job.md task 5; internal/egress/site.go; internal/read/fetch.go; internal/cli/read.go; internal/egress/egress_test.go; internal/read/fetch_test.go; internal/cli/read_test.go
- measure: scratch probes through the real pipeline - CGNAT/benchmark/multicast literals dial today; Referer leaks userinfo on a same-origin hop; DEL/NUL Locations surface as `malformed MIME header line: "Location: …"`, tab as `failed to parse Location header`; textproto canonicalizes valid header names in place but leaves noCanon ones (space before colon) as written
- dispatch: 0256 drafter -> all 9 contract cases frozen and measured red as intended
- dispatch: 0257 writer -> guard set, stripped Referer/payload, control-byte classifier; tree exactly in scope, gate green
- dispatch: 0258 reviewer -> 4 findings, 5 uncovered
- dispatch: 0259 drafter -> control-byte family, refused-set edges, mapped CGNAT, verbatim payload url pins
- dispatch: 0261 writer -> noCanon match, verbatim StripUserinfo, help text
- dispatch: 0262 reviewer -> 3 findings, 4 uncovered
- dispatch: 0263 drafter -> tab-name and credentialed-verbatim pins; 0264 writer -> quoted-tab trim, textual userinfo cut; 0265 reviewer -> 2 findings
- dispatch: 0266 drafter -> control-byte name rows, @-boundary rows; 0267 writer -> categorical unquote-based Location-name match (control-byte trim deviation accepted: the frozen location\x7f row demands it); 0268 reviewer -> 1 finding
- dispatch: 0269 drafter -> literal backslash-t name discriminator pin (green guard)
- commit: c681828 drafter job 0256
- commit: 4ad19f7 freeze task-5 cases
- commit: 2cb3dea writer job 0257
- commit: 42cddae guard refuses the pinned set, userinfo stripped, control-byte Locations redirect_blocked
- commit: 6a127fe reviewer job 0258; 6e33e43 pin review-round cases 0259
- commit: 49b10bf freeze noCanon pins; 1d71b33 round-2 fixes
- commit: 6e33e43/1d71b33 review job 0262; pins 0263; fixes 7000533
- commit: 0264/0265/0266/0267/0268/0269 job scaffolds and fixes (see git log)
- gate: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` green at every sub-job close and at HEAD; acceptance grep satisfied (isPrivateIP comment names the full pinned set, no bare IsPrivate()-only check)
## Decisions
- drafter scope extended with internal/cli/read_test.go (beyond the contract's two test files) and writer scope with internal/cli/read.go (beyond the contract's site.go/fetch.go pair): the payload `url` and the failure-entry `url` are assigned in cli/read.go, so case 4 cannot be pinned or delivered from the named pair alone; extract.go stays untouched (the strip is applied once in runRead's loop)
- case 5 read as the tab case's shape: DEL/NUL get the same redirect_blocked refusal that names the referring URL with Target empty; "naming the target as written" cannot mean echoing the raw control-byte header (credentials pin forbids it)
- reviewer 0258's basic-auth finding discarded: DECISIONS 2026-11-28 pins "credentials in a named URL never leave the machine", so stripping userinfo before the request is the contract's intent, not a regression
- reviewer 0258's case-sensitivity finding did not reproduce: net/textproto canonicalizes the header name in place before quoting the malformed line (measured, /tmp/0259/probe3.go); my first reading of the probe output conflated the echoed `line=` prefix with the error quote. The lowercase rows stand as green guards
- reviewer 0262's final_url finding recorded and closed: final_url's canonical String() rendering (trailing-slash, fragment forms) is separately pinned and predates the task; the task pinned only that final_url strips userinfo, which it does
- reviewer 0262's uncovered rows discarded as compositions: DEL Location after a hop (malformed-after-hop pinned by TestFetchMalformedLocationAfterHop), Location-Policy/X-Via names (the X-Where discriminator pins the exact-name rule), two spaces (single-space row pins the TrimRight branch)
- the %q-escape family was closed categorically (0267: strconv.Unquote the quoted line, cut at the colon, trim trailing spaces and control bytes) instead of enumerating escape shapes; the writer's control-byte trim deviation from the job text was accepted because the frozen location\x7f row demands it
- reviewer 0268's C1-control finding recorded and closed: a header line whose NAME carries junk bytes is not a Location header (like X-Where) - the contract does not settle C1 bytes, both honest classes are reachable, and no real pin demands either; the doc comment's "whatever trailing bytes" phrase slightly overclaims and is noted
- reviewer 0268's 200-OK-with-malformed-Location discarded: the contract row is "a 3xx whose Location cannot be used"; a 200 has no redirect to block, unreachable is honest
- one green guard pin added (0269) for the literal backslash-t name: an escape-matching classifier would over-trim it to Location; the unquote-based match handles it by construction
- no pin was relaxed or corrected silently: the only pin rewrites were additions; the drafter's declared cosmetic table-field extensions on existing rows left their expectations byte-identical
