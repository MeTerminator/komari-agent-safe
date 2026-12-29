package update

import (
	"runtime"
	"testing"
	"time"
)

func TestSafeUpdates(t *testing.T) {
	original := CurrentVersion
	t.Cleanup(func() { CurrentVersion = original })
	asset := expectedAssetName(runtime.GOOS, runtime.GOARCH)
	for _, tc := range []struct{ current, offered, want string }{
		{"1.2.60", "1.7-safe.1", "1.7-safe.1"},
		{"1.5.11-safe.1", "1.7-safe.1", "1.7-safe.1"},
		{"1.5.12", "1.7-safe.1", "1.7-safe.1"},
		{"1.7-safe.1", "1.7-safe.2", "1.7-safe.2"},
		{"1.7-safe.1", "1.7-safe.1", ""},
		{"1.7-safe.2", "1.7-safe.10", "1.7-safe.10"},
		{"1.7-safe.10", "1.7-safe.9", ""},
		{"1.7-safe.10", "1.8-safe.1", "1.8-safe.1"},
		{"1.7-safe.1", "1.5.13", ""},
		{"1.7-safe.1", "1.8-safe.01", ""},
		{"1.7-safe.1", "1.8-safe.0", ""},
		{"1.7-safe.1", "1.8-safe.1-rc", ""},
	} {
		t.Run(tc.current+"_"+tc.offered, func(t *testing.T) {
			CurrentVersion = tc.current
			var installed string
			err := runUpdateCheck(updateDeps{
				isContainer: func() bool { return false },
				list: func(owner, repo string) ([]githubRelease, error) {
					if owner+"/"+repo != "MeTerminator/komari-agent-safe" {
						t.Fatal("unexpected update repo")
					}
					return []githubRelease{
						testRelease("2.0-safe.1", true, false, time.Now(), asset),
						testRelease("2.0-safe.2", false, true, time.Now(), asset),
						testRelease("2.0-safe.3", false, false, time.Now(), "missing-platform"),
						testRelease("9.0.0", false, false, time.Now(), asset),
						testRelease(tc.offered, false, false, time.Now(), asset),
					}, nil
				},
				install: func(c releaseCandidate) error { installed = c.TagName; return nil },
			})
			if err != nil || installed != tc.want {
				t.Fatalf("installed %q, want %q, err %v", installed, tc.want, err)
			}
		})
	}
}
