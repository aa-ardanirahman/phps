package phps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func cmdDoctor(p *Printer, args []string) int {
	_ = args
	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}

	var findings []string
	add := func(s string) { findings = append(findings, s) }

	// PATH inspection
	pathEnv := os.Getenv("PATH")
	entries := strings.Split(pathEnv, ":")
	var phpsInPath []string
	sawShim := false
	shimFirst := false
	for _, dir := range entries {
		candidate := filepath.Join(dir, "php")
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			phpsInPath = append(phpsInPath, candidate)
			if dir == paths.ShimsDir {
				sawShim = true
				if len(phpsInPath) == 1 {
					shimFirst = true
				}
			}
		}
	}
	switch {
	case !sawShim:
		add(fmt.Sprintf("%s phps shim is not in PATH.\n  Add `eval \"$(phps shell-init zsh)\"` to ~/.zshrc and reload.", p.Red("✗")))
	case len(phpsInPath) > 1 && !shimFirst:
		msg := fmt.Sprintf("%s Multiple PHP binaries in PATH; shim is not first.\n  Found (in order):\n", p.Red("✗"))
		for _, c := range phpsInPath {
			msg += "    " + c + "\n"
		}
		msg += "  Fix: move " + paths.ShimsDir + " to the front of PATH in ~/.zshrc."
		add(msg)
	case len(phpsInPath) > 1:
		msg := fmt.Sprintf("%s Additional php binaries in PATH (after shim — harmless but noisy):\n    %s",
			p.Yellow("⚠"), strings.Join(phpsInPath[1:], "\n    "))
		add(msg)
	}

	// Active version sanity
	query, _ := ResolveActive(paths)
	if query == "" {
		add(fmt.Sprintf("%s No active PHP version configured. Run `phps init` or `phps use <version>`.", p.Red("✗")))
	} else {
		installs, _ := loadInstalls(paths)
		cfg, _ := LoadConfig(paths)
		var aliases map[string]string
		if cfg != nil {
			aliases = cfg.Aliases
		}
		if res, err := Resolve(query, installs, aliases); err == nil {
			if _, err := os.Stat(res.Picked.Path); err != nil {
				add(fmt.Sprintf("%s Active PHP `%s` resolves to a missing binary (%s).\n  Run `phps refresh` or `phps use <other>`.",
					p.Red("✗"), res.Picked.Alias, res.Picked.Path))
			}
		} else {
			add(fmt.Sprintf("%s Active version `%s` cannot be resolved: %s", p.Red("✗"), query, err))
		}
	}

	// Brew linked php while shim is active
	if sawShim {
		if _, err := os.Stat("/opt/homebrew/bin/php"); err == nil {
			add(fmt.Sprintf("%s Homebrew has `/opt/homebrew/bin/php` linked while the shim is active.\n  Run `brew unlink php` to let the shim own resolution.", p.Yellow("⚠")))
		}
	}

	if len(findings) == 0 {
		p.Outf("%s phps doctor — all checks passed.\n", p.Green("✓"))
		return ExitOK
	}
	p.Outf("phps doctor — %d finding(s)\n\n", len(findings))
	for _, f := range findings {
		p.Outf("%s\n\n", f)
	}
	return ExitGeneric
}
