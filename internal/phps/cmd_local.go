package phps

import (
	"os"
	"path/filepath"
)

func cmdLocal(p *Printer, args []string) int {
	if len(args) < 1 {
		p.Fail("usage: phps local <version|alias>")
		return ExitMisuse
	}
	cwd, err := os.Getwd()
	if err != nil {
		return failGeneric(p, err)
	}
	f := filepath.Join(cwd, ".php-version")
	if err := os.WriteFile(f, []byte(args[0]+"\n"), 0o644); err != nil {
		return failGeneric(p, err)
	}
	p.Outf("Wrote %s → %s\n", f, args[0])
	return ExitOK
}
