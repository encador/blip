---
status: done
---
## State
Range: ee14a431bddcf1f08da93174b39d18a7dd78380e..d8ab2f606e35d38018e465594ac8e59def7a9a66
Blocked: -
## Work
- read: /tmp/pi-reviewer-0342-iyce_nlt/diff.patch (one hunk: internal/instance/instance.go, enforceSettingsMode mask compare)
- read: internal/instance/instance.go (writeSettings, enforceSettingsMode, writeSettingsOrFail, coldStart, coldStartAfterPull, recreate, decide)
- read: internal/instance/instance_test.go lines 1-1459 (header, helpers, cases 1-12), 3630-3700 (testWantSameFile, testWantExactMode, testFile), 4080-4170 (TestUpSettingsEqualBytesMode)
- limitation: the Go stdlib mapping in os.Chmod (syscallMode, ModeSetuid/ModeSetgid/ModeSticky to S_ISUID/S_ISGID/S_ISVTX) is judged from knowledge, not from opened source. The claim that Chmod(0644) clears sticky/setuid/setgid rests on that, and the frozen sticky case at 4097 is the evidence the job cites.
- limitation: I did not run the gate or the tests (no shell, by design). Judgement of the test outcome is from reading only.
- limitation: the rest of instance_test.go (lines 1460-4411 outside the read ranges) was not opened; the uncovered cases below are judged against the named cases I did read.
## Findings
- none
## Uncovered
- Equal embedded bytes at mode 04644 (setuid), cold start, aged mtime: expect create's bind source at exact 0644 (no setuid), same inode, bytes unchanged, mtime unchanged. Only the sticky variant (TestUpSettingsEqualBytesMode, "sticky special bit cleared") is exercised; setuid and setgid share the mask and chmod path but no case pins them.
- Equal embedded bytes at mode 02644 (setgid), stale-settings-label recreate: expect pull, stop and remove each still see the file at 02644 untouched, and create sees exact 0644. The sticky case has recreate=false, so the recreate path never sees a special bit on equal bytes.
- Equal embedded bytes at mode 01644 (sticky), stale-settings-label recreate: expect the file at pull, stop and remove still 01644 with identical inode and mtime; create sees exact 0644. Same gap as above for sticky specifically (the sticky case is cold-start only).
- Differing bytes (for example "use_default_settings: false\n") at mode 01644: expect the write-then-chmod path to leave the file at exact 0644 at create, with the embedded bytes and a moved mtime. TestUpSettingsCompare checks only 0644 seeded files, so the special bit never meets the rewrite path.
