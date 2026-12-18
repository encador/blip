---
agent: reviewer
files: []
---

## Why

Focused source-fix review. Prior built artifact had an extra Streams block that incorrectly implied every skill operation returns text, and `blip read --max-chars 8000 <url>` exited 2 in a syntax-only `/bin/sh -n -c` probe. This return touches only observable root/guide text. Runner measured full `task check` green after the patch; built candidate launch and syntax reproduction will be checked separately alongside PTY. No live traffic authorized; do not run example commands.

Settled root is a compact index: usage, three command labels, original global flags, command help/skill show pointers only. Guide is complete plain Markdown, with executable-style illustrative search and bounded read examples, rejected site/literal double-quote inputs vs permitted shell quoting, choosing a returned URL, outline then section and separate links, cap per URL not JSON bytes, truncated and final_url on successful entries, each entry's error even on exit 0, preserve exit status and distinguish streams, details in command help. Check the correction for truth, legal example syntax, and preservation of those facts. Source already implements all other skill/TTY behavior; prior review covered them and they are unchanged in the diff.

Review `7a78f0722c323dc894023d3ab284dfe4d507bd2e..ad9fd2150b1b5d5cbcd6b282d512182e9dfe3534` against the settled rules in this job.

Acceptance (context only): `task check and isolated built CLI smoke`


## Read

- `/tmp/pi-reviewer-0509-qnt62dn0/diff.patch` - patch
- `internal/cli/help.go` - source at review head
- `internal/cli/skill.go` - source at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
