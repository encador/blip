package build

import (
	"cmp"
	"runtime/debug"
)

// Build information, overridden at release-build time via
//
//	-ldflags "-X github.com/encador/blip/internal/build.Version=… \
//	          -X github.com/encador/blip/internal/build.Commit=… \
//	          -X github.com/encador/blip/internal/build.Date=…"
//
// Development builds leave all three empty so Resolve reports embedded
// build information when available.
var (
	Version = ""
	Commit  = ""
	Date    = ""
)

// Resolve returns the build version, commit, and date to report.
func Resolve(info *debug.BuildInfo) (version, commit, date string) {
	var embeddedVersion, embeddedCommit, embeddedDate string
	if info != nil {
		embeddedVersion = info.Main.Version
		if embeddedVersion == "(devel)" {
			embeddedVersion = ""
		}
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				embeddedCommit = setting.Value
			case "vcs.time":
				embeddedDate = setting.Value
			}
		}
	}
	return cmp.Or(Version, embeddedVersion, "unknown"),
		cmp.Or(Commit, embeddedCommit, "unknown"),
		cmp.Or(Date, embeddedDate, "unknown")
}
