package environment

import (
	"fmt"
	"os"
	"path"
	"runtime"
	"strings"
)

// ConfigureProcessPath supplies the standard macOS executable directories to
// both the desktop and its diagnostic CLI. Finder launches do not inherit the
// interactive shell's PATH. Preserve inherited absolute entries in order and
// use a single PATH for every probe and child process. Never source a shell.
func ConfigureProcessPath() error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("locate user home: %w", err)
	}
	if !path.IsAbs(home) {
		return fmt.Errorf("user home must be absolute: %q", home)
	}
	return os.Setenv("PATH", macOSPath(os.Getenv("PATH"), home))
}

func macOSPath(current, home string) string {
	dirs := append(strings.Split(current, ":"),
		"/opt/homebrew/bin", "/opt/homebrew/sbin",
		"/usr/local/bin", "/usr/local/sbin",
		path.Join(home, ".docker", "bin"),
		"/usr/bin", "/bin", "/usr/sbin", "/sbin",
	)
	seen := make(map[string]bool, len(dirs))
	result := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if !path.IsAbs(dir) || seen[dir] {
			continue
		}
		seen[dir] = true
		result = append(result, dir)
	}
	return strings.Join(result, ":")
}
