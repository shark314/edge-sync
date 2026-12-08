// Package version identifies this module build.
package version

// Module is the canonical module path.
const Module = "github.com/shark314/edge-sync"

// String returns the pre-release module label until release-please tags a version.
func String() string {
	return "0.0.0"
}
