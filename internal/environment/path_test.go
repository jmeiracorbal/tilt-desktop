package environment

import (
	"strings"
	"testing"
)

func TestMacOSPath(t *testing.T) {
	got := macOSPath("/custom/bin::.:relative:/usr/bin:/custom/bin", "/Users/test user")
	want := "/custom/bin:/usr/bin:/opt/homebrew/bin:/opt/homebrew/sbin:/usr/local/bin:/usr/local/sbin:/Users/test user/.docker/bin:/bin:/usr/sbin:/sbin"
	if got != want {
		t.Fatalf("PATH = %q; want %q", got, want)
	}
	if again := macOSPath(got, "/Users/test user"); again != got {
		t.Fatalf("PATH is not idempotent: %q", again)
	}
}

func TestMacOSPathWithoutInheritedPath(t *testing.T) {
	got := macOSPath("", "/Users/test")
	for _, dir := range strings.Split(got, ":") {
		if !strings.HasPrefix(dir, "/") {
			t.Fatalf("unsafe PATH directory %q", dir)
		}
	}
	if !strings.Contains(got, "/opt/homebrew/bin") || !strings.Contains(got, "/Users/test/.docker/bin") {
		t.Fatalf("missing required standard directory: %q", got)
	}
}
