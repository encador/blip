---
status: done
---
## State
Range: 2cb3dea8f05cb54ecd5c75318889c9fba7aa961a..42cddae8c347c7a08f29ec2c094a3cdbf947b700
Verdict: not clean - two findings change behaviour the frozen cases do not pin (see Findings); the acceptance gate was not run (reviewer has no shell), hunks judged by reading.
Blocked: -
## Work
- read: /tmp/0258/diff.patch
- read: work/0258-guard-creds-review.reviewer/job.md, work/0258-guard-creds-review.reviewer/log.md
- read: work/0221-m9-bounded-truths.architect/job.md (task 5 contract)
- read: internal/egress/site.go (full)
- read: internal/read/fetch.go (full)
- read: internal/cli/read.go (full)
- read: internal/read/extract.go:516-540 (document URL field)
- read: internal/egress/egress_test.go:296-575
- read: internal/read/fetch_test.go:1-130, 1066-1215
- read: internal/cli/read_test.go:1540-1640
- read (library, stdlib): /usr/lib/golang/src/net/http/client.go:245-260 (Authorization from URL userinfo), /usr/lib/golang/src/net/netip/netip.go:605-634 (IsGlobalUnicast), /usr/lib/golang/src/net/textproto/reader.go:540-572 (malformed MIME header line text)
- not opened: DESIGN.md (named in the job's Read list, excluded by the addendum); the contract pins used are the job's Measured facts and the architect task 5 text
## Findings
- internal/read/fetch.go:311 - the MIME-shape match `"Location: ` is case-sensitive, but textproto quotes the raw header line (reader.go:561-569), so a lowercase `location:` carrying DEL/NUL misses and returns unreachable (exit 4), not redirect_blocked (5); header names are case-insensitive.
- internal/cli/read.go:131 - StripUserinfo runs before Fetch, so the request no longer carries the URL's userinfo (fetch.go:149 builds it from u.String(); net/http client.go:253-258 turns userinfo into Authorization: Basic). A named target that needs basic auth now gets no credentials and fails as http_error; the patch's Do list and the frozen cases do not ask for this change.
- internal/read/fetch.go:276-281 - StripUserinfo re-renders the URL through url.String(), so a named URL with a non-ASCII or spaced path is echoed re-escaped (`…/Café` becomes `…/Caf%C3%A9` in the payload url, via extract.go:518); the pin is "the named URL with userinfo stripped".
- internal/cli/read.go:43 - the --allow-private help lists "(loopback, private, link-local, CGNAT, benchmarking, multicast)" and omits the 240/4 block with broadcast, 192.0.0.0/24, 192.88.99.0/24 and unspecified, which the guard also refuses; the agent-facing text is an incomplete statement of the set.
## Uncovered
- Location `http://attacker.invalid\x01/x` (control byte 0x01, not tab/DEL/NUL) on a 302 from a loopback server, read without --allow-private: expect redirect_blocked naming the referring URL; no test pins a byte beyond tab, DEL and NUL.
- Named URL → same-origin 302 to /hop2 → /hop2 answers 302 with Location carrying DEL: expect redirect_blocked whose Message names http://127.0.0.1:port/hop2 (the referring hop), not the named URL; exit 5 at the CLI. Only first-hop Location cases are pinned.
- `read http://100.128.0.1/` and `read http://198.20.0.1/` without --allow-private: expect a dial attempt (unreachable), not blocked_target; the set's edges just outside CGNAT and benchmarking are untested (only inside-set and 192.0.2.1 are).
- `read http://[::ffff:100.100.100.200]/` without --allow-private: expect blocked_target (exit 2); with --allow-private: expect a dial attempt, not blocked_target. The mapped form is pinned only for loopback.
- Named `http://user:sekret@127.0.0.1:port/start` → same-origin 302 whose Location is the absolute `http://user:sekret@127.0.0.1:port/hop2` → hop2 302 to /hop3: expect hop3's Referer and final_url free of "sekret". Credentials are tested only on the named URL, not on a credentialed Location.
