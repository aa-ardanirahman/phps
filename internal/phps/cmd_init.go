package phps

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func cmdInit(p *Printer, args []string) int {
	_ = args
	p.Outf("Scanning for PHP installations...\n\n")
	installs, paths, err := freshDetect()
	if err != nil {
		return failGeneric(p, err)
	}
	if len(installs) == 0 {
		p.Outf("No PHP installations found.\n")
		p.Outf("Install PHP via Herd / Homebrew, or register a custom binary with `phps add <path>`,\nthen re-run `phps init`.\n")
		return ExitGeneric
	}

	p.Outf("Detected installations:\n")
	for i, inst := range installs {
		p.Outf("  %d. %-22s %-10s %s\n", i+1, inst.Alias, inst.Version, inst.Source)
	}
	p.Outf("\n")

	choice := 1
	if len(installs) > 1 {
		fmt.Fprint(p.Out, "Pick a default [1]: ")
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line != "" {
			fmt.Sscanf(line, "%d", &choice)
		}
		if choice < 1 || choice > len(installs) {
			p.Fail("invalid choice")
			return ExitGeneric
		}
	}
	picked := installs[choice-1]

	if err := paths.WriteVersion(picked.Alias); err != nil {
		return failGeneric(p, fmt.Errorf("writing global version: %w", err))
	}
	if err := installShims(paths); err != nil {
		return failGeneric(p, fmt.Errorf("installing shims: %w", err))
	}

	p.Outf("\n%s %s (%s)\n", p.Green("✓ Default set:"), picked.Alias, picked.Version)
	p.Outf("%s %s/{php,php-config,phpize,phpdbg,pear,pecl}\n",
		p.Green("✓ Shims installed:"), paths.ShimsDir)
	p.Outf("\nAdd this line to your ~/.zshrc (or ~/.bashrc):\n\n")
	p.Outf("  %s\n\n", p.Bold(`eval "$(phps shell-init zsh)"`))
	p.Outf("Then reload your shell:  %s\n", p.Dim("exec zsh"))
	return ExitOK
}

func installShims(paths *Paths) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	if err := os.MkdirAll(paths.ShimsDir, 0o755); err != nil {
		return err
	}
	for _, name := range []string{"php", "php-config", "phpize", "phpdbg", "pear", "pecl"} {
		link := filepath.Join(paths.ShimsDir, name)
		_ = os.Remove(link)
		if err := os.Symlink(exe, link); err != nil {
			return err
		}
	}
	return nil
}
