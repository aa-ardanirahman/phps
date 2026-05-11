package phps

import "fmt"

func cmdShellInit(p *Printer, args []string) int {
	shell := "zsh"
	if len(args) > 0 {
		shell = args[0]
	}
	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}

	switch shell {
	case "zsh", "bash", "sh":
		fmt.Fprintf(p.Out, "export PATH=\"%s:$PATH\"\n", paths.ShimsDir)
	case "fish":
		fmt.Fprintf(p.Out, "set -gx PATH %s $PATH\n", paths.ShimsDir)
	default:
		p.Fail("unknown shell %q (supported: zsh, bash, fish)", shell)
		return ExitMisuse
	}
	return ExitOK
}
