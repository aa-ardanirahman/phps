package phps

import (
	"os"
	"strings"
)

func cmdList(p *Printer, args []string) int {
	_ = args
	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}
	installs, err := loadInstalls(paths)
	if err != nil {
		return failGeneric(p, err)
	}

	var activeAlias string
	if query, _ := ResolveActive(paths); query != "" {
		cfg, _ := LoadConfig(paths)
		var aliases map[string]string
		if cfg != nil {
			aliases = cfg.Aliases
		}
		if res, err := Resolve(query, installs, aliases); err == nil {
			activeAlias = res.Picked.Alias
		}
	}

	if p.JSON {
		if err := jsonEncode(p.Out, map[string]any{
			"active":        activeAlias,
			"installations": installs,
		}); err != nil {
			return failGeneric(p, err)
		}
		return ExitOK
	}

	if len(installs) == 0 {
		p.Outf("No PHP installations detected. Try `phps refresh` or `phps add <path>`.\n")
		return ExitOK
	}

	p.Outf("  %-22s %-10s %-10s %s\n",
		p.Bold("ALIAS"), p.Bold("VERSION"), p.Bold("SOURCE"), p.Bold("PATH"))
	home, _ := os.UserHomeDir()
	for _, inst := range installs {
		marker := " "
		if inst.Alias == activeAlias {
			marker = p.Green("*")
		}
		path := inst.Path
		if home != "" && strings.HasPrefix(path, home) {
			path = "~" + path[len(home):]
		}
		p.Outf("%s %-22s %-10s %-10s %s\n", marker, inst.Alias, inst.Version, inst.Source, path)
	}
	p.Outf("\n%s\n", p.Dim("* = active"))
	return ExitOK
}
