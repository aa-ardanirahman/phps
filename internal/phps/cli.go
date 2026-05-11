package phps

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Version is set at build time via -ldflags or left at dev default.
var Version = "0.1.0-dev"

func RunCLI(args []string) int {
	p := NewPrinter()
	args = parseGlobalFlags(p, args)

	if len(args) == 0 {
		printUsage(p.Err)
		return ExitGeneric
	}
	cmd, rest := args[0], args[1:]

	switch cmd {
	case "init":
		return cmdInit(p, rest)
	case "list", "ls":
		return cmdList(p, rest)
	case "current", "which":
		return cmdCurrent(p, rest)
	case "use":
		return cmdUse(p, rest)
	case "local":
		return cmdLocal(p, rest)
	case "add":
		return cmdAdd(p, rest)
	case "remove", "rm":
		return cmdRemove(p, rest)
	case "doctor":
		return cmdDoctor(p, rest)
	case "refresh":
		return cmdRefresh(p, rest)
	case "shell-init":
		return cmdShellInit(p, rest)
	case "bench":
		return cmdBench(p, rest)
	case "version", "--version", "-V":
		fmt.Fprintln(p.Out, Version)
		return ExitOK
	case "help", "--help", "-h":
		printUsage(p.Out)
		return ExitOK
	default:
		fmt.Fprintf(p.Err, "phps: unknown command %q. Run 'phps help'.\n", cmd)
		return ExitMisuse
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `phps — PHP version switcher

USAGE:
  phps <command> [args]

COMMANDS:
  init              interactive first-run setup
  list, ls          list detected PHP installations
  current, which    show active PHP
  use <ver>         switch global active PHP
  local <ver>       pin .php-version in cwd
  add <path>        register a manual PHP binary
  remove <name>     unregister manual / hide detected
  doctor            diagnose PATH conflicts
  refresh           re-scan installations
  shell-init <sh>   print shell integration (zsh|bash|fish)
  bench             measure shim overhead

GLOBAL FLAGS:
  --json            machine-readable output
  --quiet, -q       suppress non-error output
  --no-color        disable ANSI colors (also respects NO_COLOR)
  --help, -h        show help`)
}

func parseGlobalFlags(p *Printer, args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		switch a {
		case "--json":
			p.JSON = true
		case "--quiet", "-q":
			p.Quiet = true
		case "--no-color":
			p.NoColor = true
		default:
			out = append(out, a)
		}
	}
	return out
}

// freshDetect runs detection and writes cache.
func freshDetect() ([]Installation, *Paths, error) {
	paths, err := DefaultPaths()
	if err != nil {
		return nil, nil, err
	}
	if err := paths.EnsureDirs(); err != nil {
		return nil, nil, err
	}
	cfg, err := LoadConfig(paths)
	if err != nil {
		return nil, paths, err
	}
	installs, err := DetectAll(DefaultProbes(), cfg.Manual, cfg.Ignore)
	if err != nil {
		return nil, paths, err
	}
	if err := paths.WriteCache(&Cache{Installations: installs}); err != nil {
		return installs, paths, err
	}
	return installs, paths, nil
}

// loadInstalls returns the cached installations, falling back to a fresh scan if missing.
func loadInstalls(paths *Paths) ([]Installation, error) {
	cache, err := paths.ReadCache()
	if err != nil {
		return nil, err
	}
	if cache != nil && len(cache.Installations) > 0 {
		return cache.Installations, nil
	}
	cfg, err := LoadConfig(paths)
	if err != nil {
		return nil, err
	}
	installs, err := DetectAll(DefaultProbes(), cfg.Manual, cfg.Ignore)
	if err != nil {
		return nil, err
	}
	_ = paths.WriteCache(&Cache{Installations: installs})
	return installs, nil
}

func jsonEncode(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// failGeneric is a small helper to emit a JSON error or human error and return generic exit.
func failGeneric(p *Printer, err error) int {
	if p.JSON {
		_ = jsonEncode(p.Out, map[string]any{"error": err.Error()})
	} else {
		fmt.Fprintf(os.Stderr, "phps: %s\n", err)
	}
	return ExitGeneric
}
