package services

import (
	"encoding/json"
	"io"
	"os"
	"time"
)

// A local operator publishes UTC epoch seconds by monitor ID using an atomic
// rename. The exclusive end may be shortened when a deployment finishes.
type deploymentWindow struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

const maxDeploymentSeconds = 90

// SetDeploymentFile configures the optional sidecar before Start.
func (p *Prober) SetDeploymentFile(path string) { p.deploymentFile = path }

// Only a failed probe that overlaps a bounded window can be excluded. Read
// errors, invalid data and stale windows always keep the real failure.
func (p *Prober) deploymentFailure(id string, started time.Time) bool {
	path := p.deploymentFile
	if path == "" {
		return false
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}

	// A very fast failure can race the operator publishing the start. Give
	// the local file watcher time to catch up without extending the probe.
	finished := p.now()
	if remaining := 2*time.Second - finished.Sub(started); remaining > 0 && remaining <= 2*time.Second {
		time.Sleep(remaining)
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	var windows map[string]deploymentWindow
	if err != nil || len(data) > limit || json.Unmarshal(data, &windows) != nil {
		return false
	}
	w := windows[id]
	return w.Start > 0 && w.End > w.Start && w.End-w.Start <= maxDeploymentSeconds &&
		started.Unix() < w.End && finished.Unix() >= w.Start
}
