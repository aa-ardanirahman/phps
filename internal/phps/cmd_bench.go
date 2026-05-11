package phps

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func cmdBench(p *Printer, args []string) int {
	_ = args
	paths, err := DefaultPaths()
	if err != nil {
		return failGeneric(p, err)
	}
	installs, err := loadInstalls(paths)
	if err != nil || len(installs) == 0 {
		return failGeneric(p, fmt.Errorf("no installations cached; run `phps refresh` first"))
	}
	direct := installs[0].Path
	shim := filepath.Join(paths.ShimsDir, "php")
	if _, err := os.Stat(shim); err != nil {
		return failGeneric(p, fmt.Errorf("shim not installed at %s; run `phps init`", shim))
	}

	const N = 50
	p.Outf("Benchmarking with %d invocations of `php --version`...\n\n", N)

	directDur := timeRuns(direct, "--version", N)
	shimDur := timeRuns(shim, "--version", N)
	per := func(d time.Duration) time.Duration { return d / N }

	p.Outf("Direct:    %v total, %v / invocation\n", directDur, per(directDur))
	p.Outf("Via shim:  %v total, %v / invocation\n", shimDur, per(shimDur))

	overhead := per(shimDur) - per(directDur)
	p.Outf("Overhead:  %v / invocation\n", overhead)
	if overhead > 15*time.Millisecond {
		p.Outf("\n%s overhead exceeds 15ms budget (PRD §8).\n", p.Yellow("⚠"))
	} else {
		p.Outf("\n%s within 15ms budget.\n", p.Green("✓"))
	}
	return ExitOK
}

func timeRuns(bin string, arg string, n int) time.Duration {
	start := time.Now()
	for i := 0; i < n; i++ {
		cmd := exec.Command(bin, arg)
		_ = cmd.Run()
	}
	return time.Since(start)
}
