package phps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// RunShim is the hot path: invoked as `php`, `phpize`, etc. via symlink.
func RunShim(toolName string, args []string) int {
	paths, err := DefaultPaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "phps: %s\n", err)
		return ExitGeneric
	}

	query, _ := ResolveActive(paths)
	if query == "" {
		fmt.Fprintln(os.Stderr, "phps: no PHP version configured.")
		fmt.Fprintln(os.Stderr, "      Run 'phps init' for interactive setup, or 'phps use <version>'.")
		return ExitNoConfig
	}

	cache, _ := paths.ReadCache()
	if cache == nil || len(cache.Installations) == 0 {
		fmt.Fprintln(os.Stderr, "phps: no detected PHP installations. Run 'phps refresh' or 'phps init'.")
		return ExitNoConfig
	}

	cfg, _ := LoadConfig(paths)
	var aliases map[string]string
	if cfg != nil {
		aliases = cfg.Aliases
	}
	res, err := Resolve(query, cache.Installations, aliases)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phps: %s\n", err)
		return ExitGeneric
	}

	binPath := companionPath(res.Picked.Path, toolName)
	if _, err := os.Stat(binPath); err != nil {
		fmt.Fprintf(os.Stderr, "phps: active PHP '%s' resolves to a missing binary (%s).\n",
			res.Picked.Alias, binPath)
		fmt.Fprintln(os.Stderr, "      Run 'phps refresh' or 'phps use <other>'.")
		return ExitMissingBin
	}

	argv := append([]string{binPath}, args...)
	if err := syscall.Exec(binPath, argv, os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "phps: failed to exec %s: %s\n", binPath, err)
		return ExitGeneric
	}
	return 0
}

// companionPath returns the path to a companion binary in the same bin/ as `php`.
// Handles Herd's "phpNN" naming (php83, phpize83, etc.).
func companionPath(phpPath, tool string) string {
	if tool == "php" {
		return phpPath
	}
	dir := filepath.Dir(phpPath)
	base := filepath.Base(phpPath)
	if strings.HasPrefix(base, "php") && base != "php" {
		suffix := base[len("php"):]
		candidate := filepath.Join(dir, tool+suffix)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return filepath.Join(dir, tool)
}
