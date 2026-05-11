package phps

import (
	"fmt"
	"strings"
)

func cmdRemove(p *Printer, args []string) int {
	if len(args) < 1 {
		p.Fail("usage: phps remove <name>")
		return ExitMisuse
	}
	name := args[0]
	if strings.HasPrefix(name, "herd-") {
		p.Fail("Herd entries are managed by Herd. Hide via ignore in config, or uninstall via Herd.")
		return ExitMisuse
	}

	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}
	cfg, err := LoadConfig(paths)
	if err != nil {
		return failGeneric(p, err)
	}

	for i, m := range cfg.Manual {
		if m.Name == name {
			cfg.Manual = append(cfg.Manual[:i], cfg.Manual[i+1:]...)
			if err := SaveConfig(paths, cfg); err != nil {
				return failGeneric(p, err)
			}
			installs, _ := DetectAll(DefaultProbes(), cfg.Manual, cfg.Ignore)
			_ = paths.WriteCache(&Cache{Installations: installs})
			p.Outf("Removed manual entry %q.\n", name)
			return ExitOK
		}
	}

	cache, _ := paths.ReadCache()
	if cache == nil {
		return failGeneric(p, fmt.Errorf("no cached installations; run 'phps refresh' first"))
	}
	var targetPath string
	for _, inst := range cache.Installations {
		if inst.Alias == name {
			targetPath = inst.Path
			break
		}
	}
	if targetPath == "" {
		return failGeneric(p, fmt.Errorf("no such alias %q", name))
	}
	cfg.Ignore = append(cfg.Ignore, targetPath)
	if err := SaveConfig(paths, cfg); err != nil {
		return failGeneric(p, err)
	}
	installs, _ := DetectAll(DefaultProbes(), cfg.Manual, cfg.Ignore)
	_ = paths.WriteCache(&Cache{Installations: installs})
	p.Outf("Hidden %q (added to ignore list).\n", name)
	return ExitOK
}
