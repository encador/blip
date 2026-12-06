---
status: done
---
## State
Base: ee14a431bddcf1f08da93174b39d18a7dd78380e
Done: `flow.enforceSettingsMode` now compares the full mode (permissions plus setuid/setgid/sticky) against 0644, so an equal-bytes settings file carrying a special bit is chmodded to exactly 0644; the named sticky regression passes and the full gate is green with no gofmt hits.
Blocked: -
## Work
- read: work/0341-clear-settings-special-bits.writer/job.md - the task, its scope and its gate.
- read: internal/instance/instance.go (writeSettings and enforceSettingsMode around lines 475-520) - the scoped function and its caller, to keep ordering, error mapping and the no-rewrite/no-replace behaviour intact.
- read: internal/instance/instance_test.go - TestUpSettingsEqualBytesMode (4087-4172) and the assertion helpers it uses: testWriteFile (227), testCaptureFile (3640), testWantSameFile (3654), testWantExactMode (3675). Beyond `## Read` for the helpers: they define what "exactly 0644", "same file" and "mtime unchanged" mean, so the change could be checked against the real assertions rather than guessed.
- changed: internal/instance/instance.go - enforceSettingsMode's skip test is now `info.Mode()&(os.ModePerm|os.ModeSetuid|os.ModeSetgid|os.ModeSticky) == 0o644` instead of `info.Mode().Perm() == 0o644`, with a comment naming why Perm() was insufficient; chmod to 0o644 on the fallthrough clears the special bits in place, so inode, bytes and mtime are preserved and stat/chmod ordering and error returns are unchanged.
- ran: go test ./internal/instance/ -count=1 -run 'TestUpSettingsEqualBytesMode' -> before the change: FAIL on sticky_special_bit_cleared, "settings bind source at create mode trw-r--r-- (04000644), want exactly -rw-r--r-- (0644) including special bits"; after the change: PASS, all four subtests green.
- ran: gofmt -l internal/instance/instance.go -> no output.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> no build, vet or gofmt output; every package ok (instance 18.547s, cli 0.224s, config 0.007s, egress 0.820s, read 0.997s, runtime 0.047s, search 2.550s, state 0.002s).
