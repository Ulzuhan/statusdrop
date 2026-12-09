package buildinfo

import "testing"

func TestUserAgentCarriesTheVersion(t *testing.T) {
	saved := Version
	t.Cleanup(func() { Version = saved })
	Version = "1.2.3"
	if got, want := UserAgent(), "StatusDrop/1.2.3 (+https://github.com/Ulzuhan/statusdrop)"; got != want {
		t.Fatalf("UserAgent() = %q, want %q", got, want)
	}
}
