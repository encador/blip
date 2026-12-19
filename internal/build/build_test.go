package build_test

import (
	"runtime/debug"
	"testing"

	"github.com/encador/blip/internal/build"
)

func vcsSettings(pairs ...string) []debug.BuildSetting {
	settings := make([]debug.BuildSetting, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		settings = append(settings, debug.BuildSetting{Key: pairs[i], Value: pairs[i+1]})
	}
	return settings
}

func TestResolve(t *testing.T) {
	const (
		dirtyPseudoVersion = "v0.0.0-20261219190352-2a27c64fb49f+dirty"
		revision           = "2a27c64fb49f9468ce10d9118f4270e83b87f81c"
		timestamp          = "2026-12-19T19:03:52Z"
	)
	tests := []struct {
		name           string
		info           *debug.BuildInfo
		commitOverride string
		wantVersion    string
		wantCommit     string
		wantDate       string
	}{
		{
			name:        "tagged version without VCS settings",
			info:        &debug.BuildInfo{Main: debug.Module{Version: "v1.0.0"}},
			wantVersion: "v1.0.0",
			wantCommit:  "unknown",
			wantDate:    "unknown",
		},
		{
			name: "dirty untagged pseudo-version",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: dirtyPseudoVersion},
				Settings: vcsSettings(
					"vcs.revision", revision,
					"vcs.time", timestamp,
					"vcs.modified", "true",
				),
			},
			wantVersion: dirtyPseudoVersion,
			wantCommit:  revision,
			wantDate:    timestamp,
		},
		{
			name:        "nil build info",
			info:        nil,
			wantVersion: "unknown",
			wantCommit:  "unknown",
			wantDate:    "unknown",
		},
		{
			name: "(devel) with revision and empty time",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "(devel)"},
				Settings: vcsSettings(
					"vcs.revision", revision,
					"vcs.time", "",
				),
			},
			wantVersion: "unknown",
			wantCommit:  revision,
			wantDate:    "unknown",
		},
		{
			name: "empty main version with time and empty revision",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: ""},
				Settings: vcsSettings(
					"vcs.revision", "",
					"vcs.time", timestamp,
				),
			},
			wantVersion: "unknown",
			wantCommit:  "unknown",
			wantDate:    timestamp,
		},
		{
			name: "commit override with prerelease version",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "v1.2.3-rc.1"},
				Settings: vcsSettings(
					"vcs.revision", "0123456789abcdef0123456789abcdef01234567",
					"vcs.time", timestamp,
				),
			},
			commitOverride: "fedcba9876543210fedcba9876543210fedcba98",
			wantVersion:    "v1.2.3-rc.1",
			wantCommit:     "fedcba9876543210fedcba9876543210fedcba98",
			wantDate:       timestamp,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.commitOverride != "" {
				original := build.Commit
				build.Commit = tc.commitOverride
				defer func() { build.Commit = original }()
			}
			version, commit, date := build.Resolve(tc.info)
			if version != tc.wantVersion {
				t.Errorf("version = %q, want %q", version, tc.wantVersion)
			}
			if commit != tc.wantCommit {
				t.Errorf("commit = %q, want %q", commit, tc.wantCommit)
			}
			if date != tc.wantDate {
				t.Errorf("date = %q, want %q", date, tc.wantDate)
			}
		})
	}
}
