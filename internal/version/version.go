// Package version holds build metadata stamped at link time.
package version

// BuildTime is set with -ldflags "-X example.com/devloop/internal/version.BuildTime=...".
var BuildTime = "unknown"
