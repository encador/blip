---
status: done
---
## State
Range: 4b069e9..c5a0a54
Blocked: -
## Work
- read: /tmp/0059/diff.patch
- read: internal/cli/read.go
- read: internal/cli/cli.go
- read: internal/cli/search.go
- read: internal/cli/read_test.go
- read: internal/cli/cli_test.go
- read: internal/cli/search_test.go
- read: internal/cli/config_test.go
## Findings
- none
## Uncovered
- Multi-URL with one malformed entry: `read --allow-private <live-url> "not a url"`. The patch (read.go, `fetcher, err := read.NewFetcher(...)` block) fails the whole call with exit 2 invalid_flag and empty stdout, so the live URL is never fetched and no per-entry error shape appears. Only the single-URL form is pinned (TestReadBadNamedURLRefused).
- Stdin with one line naming a dead target: `printf '<dead-url>\n' | read --allow-private -`. `single := len(urls) == 1` takes the single-URL path: stderr error object, exit 4, empty stdout, not the array / exit-7 shape. Not pinned.
- Multi-URL, all blocked: `read http://127.0.0.1:P1 http://127.0.0.1:P2` with no --allow-private. Both entries are blocked_target in one array and the exit is 7, not 2, because readExitCode is consulted only on the single-URL branch. Not pinned.
- `--max-chars 0`: exit 0 and output identical to the default run, since 0 is passed to Extract and the default applies. Only the negative value is pinned (TestReadBadMaxCharsRefused).
- Whitespace around a positional URL: `read --allow-private " <live-url> "`. readNamedURLs trims stdin lines but not positional args, so the padded positional goes to NewFetcher untrimmed while the same URL on a stdin line succeeds. Behaviour depends on NewFetcher; not pinned anywhere.
