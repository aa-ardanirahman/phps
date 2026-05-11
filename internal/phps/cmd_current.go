package phps

func cmdCurrent(p *Printer, args []string) int {
	_ = args
	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}
	query, src := ResolveActive(paths)
	if query == "" {
		if p.JSON {
			_ = jsonEncode(p.Out, map[string]any{"active": nil})
			return ExitNoConfig
		}
		p.Fail("no PHP version configured. Run 'phps init' or 'phps use <version>'.")
		return ExitNoConfig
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

	if p.JSON {
		if err := jsonEncode(p.Out, map[string]any{
			"active":  res.Picked.Alias,
			"version": res.Picked.Version,
			"source":  res.Picked.Source,
			"path":    res.Picked.Path,
			"set_by":  src,
		}); err != nil {
			return failGeneric(p, err)
		}
		return ExitOK
	}
	p.Outf("Active:   %s (%s)\n", res.Picked.Alias, res.Picked.Version)
	p.Outf("Source:   %s\n", res.Picked.Source)
	p.Outf("Resolved: %s\n", res.Picked.Path)
	p.Outf("Set by:   %s\n", src)
	return ExitOK
}
