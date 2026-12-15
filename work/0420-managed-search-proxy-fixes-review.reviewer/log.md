---
status: done
---
## State
Range: 73683650e601e9c293330c58dd4a6301bbc948d8..91424d1f1cb1d2f6ba0993472770886d39541f46
Blocked: -
## Work
- read: work/0420-managed-search-proxy-fixes-review.reviewer/job.md, /tmp/0416/pi-reviewer-0420-2wnlq7d7/diff.patch, internal/proxyconfig/config.go, internal/cli/help.go, internal/cli/instance_test.go, internal/runtime/nerdctl_test.go, internal/cli/config_test.go, internal/cli/search_test.go, /usr/lib/golang/src/os/error.go, /usr/lib/golang/src/internal/poll/fd.go, /usr/lib/golang/src/internal/poll/fd_poll_runtime.go, /usr/lib/golang/src/net/net.go, /usr/lib/golang/src/net/tcpsock.go
## Findings
- none
## Uncovered
- material: `--proxy socks5://bücher.example:1080` (non-ASCII U-label) on a cold `instance up` - must exit 2 invalid_flag naming --proxy with no settings/instance.json; no named case rejects a Unicode host, so restoring Unicode-to-IDNA conversion (the removed scan trace) would pass and install the U-label spelling.
- material: `--proxy socks5://xn--bcher-kva.example:1080` - up must exit 0 and record, status and settings carry that exact spelling; no case uses a hyphenated DNS label, so dropping '-' from the ASCII label check would reject legitimate IDNA A-labels.
- material: pool whose only line is `socks5://` + a 64-character label + `:1080` - `up --proxies <file>` must exit 2 invalid_flag naming line 1 with no installed state; no case pins the new 63/253 bounds, so removing them installs overlong hosts that cannot resolve.
- optional: start with a file source, then `up --proxies` a different existing pool whose only line is invalid - still exit 5 state_mismatch with the ordered refresh hint and unchanged state/settings, i.e. the different source is never read.
- optional: `--proxy` flag given the `testCLIProxyNoDial` listening URL (rather than the env) - up exits 0, records the exact URL, and the listener sees no queued connection, composing the no-dial pin with the flag-selected source.
