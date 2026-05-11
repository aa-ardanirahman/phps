package phps

import "strings"

func cmdUse(p *Printer, args []string) int {
	if len(args) < 1 {
		p.Fail("usage: phps use <version|alias>")
		return ExitMisuse
	}
	query := args[0]

	if strings.HasPrefix(query, "docker-") {
		p.Fail("Docker sources are listed only in v1; switching is planned for v3. Use a Herd or Brew install for now.")
		return ExitMisuse
	}

	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}
	installs, err := loadInstalls(paths)
	if err != nil {
		return failGeneric(p, err)
	}
	cfg, _ := LoadConfig(paths)
	var aliases map[string]string
	if cfg != nil {
		aliases = cfg.Aliases
	}
	res, err := Resolve(query, installs, aliases)
	if err != nil {
		return failGeneric(p, err)
	}

	prev, _ := paths.ReadVersion()
	if err := paths.WriteVersion(res.Picked.Alias); err != nil {
		return failGeneric(p, err)
	}

	if res.Ambiguous {
		p.Warn("%q matched multiple installations; using %s.", query, res.Picked.Alias)
		p.Errf("         pin precisely with `phps use <alias>` or set an alias in config.\n")
	}
	p.Outf("Switched: %s (%s)\n", res.Picked.Alias, res.Picked.Version)
	if prev != "" && prev != res.Picked.Alias {
		prevDisplay := prev
		if pres, err := Resolve(prev, installs, aliases); err == nil {
			prevDisplay = pres.Picked.Alias + " (" + pres.Picked.Version + ")"
		}
		p.Outf("Previous: %s\n", prevDisplay)
	}
	return ExitOK
}
