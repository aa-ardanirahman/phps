package phps

import (
	"os"
	"path/filepath"
	"strings"
)

// ResolveActive returns the active version query and a human-readable source.
// Order per PRD §6.3:
//  1. $PHPS_VERSION
//  2. .php-version walking up from cwd (stop at $HOME or root)
//  3. ~/.phps/version (global)
//  4. "", ""
func ResolveActive(paths *Paths) (query, source string) {
	if v := strings.TrimSpace(os.Getenv("PHPS_VERSION")); v != "" {
		return v, "env $PHPS_VERSION"
	}
	if cwd, err := os.Getwd(); err == nil {
		if v, src := findProjectVersion(cwd); v != "" {
			return v, src
		}
	}
	if v, err := paths.ReadVersion(); err == nil && v != "" {
		return v, paths.VersionFile + " (global)"
	}
	return "", ""
}

func findProjectVersion(cwd string) (string, string) {
	home, _ := os.UserHomeDir()
	homeAbs, _ := filepath.Abs(home)
	dir, _ := filepath.Abs(cwd)
	for {
		if dir == homeAbs {
			return "", ""
		}
		p := filepath.Join(dir, ".php-version")
		if data, err := os.ReadFile(p); err == nil {
			return strings.TrimSpace(string(data)), p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}
