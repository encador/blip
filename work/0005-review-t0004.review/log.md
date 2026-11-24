---
status: done
---
## State
Range: b2a358f..8d0a5c6
Blocked: -
## Work
- read: /tmp/0004/diff.patch
- read: internal/config/config_test.go
- read: internal/state/state_test.go
- read: internal/cli/config_test.go
- read: internal/config/config.go
- read: internal/state/state.go
- read: internal/cli/cli.go
## Findings
- internal/cli/cli.go:196 - hasHTTPScheme checks only the scheme, so "http://", "http:" and "https:x" pass validation; they reach Resolve as source "flag" and search proceeds instead of failing invalid_flag (exit 2).
- internal/cli/cli.go:149 - `*url != ""` treats an explicitly empty `--url ""` as absent and silently falls through to env/state; a set-but-empty value (e.g. an unset shell variable) uses another instance with no error.
- internal/config/config.go:22 - BLIP_SEARXNG_URL and SEARXNG_URL (config.go:25) and the state URL (config.go:36) are accepted with no URL check, while --url is validated at cli.go:149; `BLIP_SEARXNG_URL=garbage blip search x` passes requireInstance, but `--url garbage` is rejected. Validation differs by source.
- internal/config/config.go:34 - every state.Load error (including permission denied or a directory at instance.json) collapses to not-configured, so the exit-4 hint says to run `blip instance up` although an instance record exists but is unreadable. Documented as intent in the Resolve comment; the hint is still misdirected.
## Uncovered
- `--url ""` with BLIP_SEARXNG_URL=http://env.example set, action `search x`: the empty flag is ignored and env is used silently; the test set does not say whether this should be exit 2 invalid_flag or the env instance.
- `--url garbage` with BLIP_SEARXNG_URL=http://env.example set, action `search x`: expected exit 2 invalid_flag, not resolution from env (validation runs before requireInstance); no test pairs a bad flag with a valid env.
- XDG_STATE_HOME unset, HOME set to a temp dir containing .local/state/blip/instance.json with a valid url, action `search x`: expected exit 2 not_implemented via source "state" from the DefaultPath fallback; every named config test sets XDG_STATE_HOME, so the fallback is never exercised.
- Nothing configured, action `doctor x` and `read x`: expected doctor exits 4 no_url (requireInstance applies) while read exits 2 not_implemented (exempt); only search is tested for both.
- XDG_STATE_HOME pointing at a dir where blip/instance.json is itself a directory, action `search x`: expected exit 4 no_url with the hint; the Load-error path through the CLI is untested (only the file-content malformed case is).
