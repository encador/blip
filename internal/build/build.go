package build

// Build information, overridden at release-build time via
//
//	-ldflags "-X github.com/encador/blip/internal/build.Version=… \
//	          -X github.com/encador/blip/internal/build.Commit=… \
//	          -X github.com/encador/blip/internal/build.Date=…"
//
// Development builds leave all three at "dev".
var (
	Version = "dev"
	Commit  = "dev"
	Date    = "dev"
)
