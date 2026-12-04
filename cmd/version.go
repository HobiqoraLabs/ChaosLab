package cmd

import "runtime/debug"

// version is set at release build time with -ldflags "-X github.com/HobiqoraLabs/ChaosLab/cmd.version=vX.Y.Z".
var version string

// buildVersion returns the linked release version, the module version recorded
// by `go install module@version`, or "(devel)" for local source builds.
func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
