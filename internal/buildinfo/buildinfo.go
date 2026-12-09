// Package buildinfo holds the release a binary was built from.
package buildinfo

// Version is the release in VERSION. The Dockerfile sets it with
// -ldflags "-X github.com/Ulzuhan/statusdrop/internal/buildinfo.Version=X.Y.Z";
// a plain go build leaves "dev".
var Version = "dev"

// UserAgent is what StatusDrop sends on probes and webhooks.
func UserAgent() string {
	return "StatusDrop/" + Version + " (+https://github.com/Ulzuhan/statusdrop)"
}
