package phps

import (
	"fmt"
	"path/filepath"
)

func cmdAdd(p *Printer, args []string) int {
	var path, name string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--name" && i+1 < len(args) {
			name = args[i+1]
			i++
			continue
		}
		if path == "" {
			path = a
		}
	}
	if path == "" {
		p.Fail("usage: phps add <path> [--name <alias>]")
		return ExitMisuse
	}
	absPath, err := filepath.Abs(expandHome(path))
	if err != nil {
		return failGeneric(p, err)
	}
	if !isExecutable(absPath) {
		return failGeneric(p, fmt.Errorf("%s is not an executable file", absPath))
	}
	ver, err := queryVersion(absPath)
	if err != nil {
		return failGeneric(p, fmt.Errorf("could not query version from %s: %w", absPath, err))
	}
	if name == "" {
		name = "manual-" + ver
	}
	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}
	cfg, err := LoadConfig(paths)
	if err != nil {
		return failGeneric(p, err)
	}
	for _, m := range cfg.Manual {
		if m.Name == name {
			return failGeneric(p, fmt.Errorf("alias %q is already registered; pass --name to choose another", name))
		}
	}
	cfg.Manual = append(cfg.Manual, ManualSource{Name: name, Path: absPath})
	if err := SaveConfig(paths, cfg); err != nil {
		return failGeneric(p, err)
	}
	installs, _ := DetectAll(DefaultProbes(), cfg.Manual, cfg.Ignore)
	_ = paths.WriteCache(&Cache{Installations: installs})
	p.Outf("Added: %s → %s (%s)\n", name, absPath, ver)
	return ExitOK
}
