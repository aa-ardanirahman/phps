package phps

import (
	"fmt"
	"io"
	"os"
)

// Printer centralizes stdout/stderr/color handling.
type Printer struct {
	Out     io.Writer
	Err     io.Writer
	Quiet   bool
	NoColor bool
	JSON    bool
}

func NewPrinter() *Printer {
	return &Printer{
		Out:     os.Stdout,
		Err:     os.Stderr,
		NoColor: noColorRequested(),
	}
}

func noColorRequested() bool {
	if os.Getenv("NO_COLOR") != "" {
		return true
	}
	// non-tty stdout → no color by default
	if fi, err := os.Stdout.Stat(); err == nil {
		return (fi.Mode() & os.ModeCharDevice) == 0
	}
	return false
}

func (p *Printer) color(code, s string) string {
	if p.NoColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p *Printer) Bold(s string) string   { return p.color("1", s) }
func (p *Printer) Dim(s string) string    { return p.color("2", s) }
func (p *Printer) Red(s string) string    { return p.color("31", s) }
func (p *Printer) Green(s string) string  { return p.color("32", s) }
func (p *Printer) Yellow(s string) string { return p.color("33", s) }
func (p *Printer) Cyan(s string) string   { return p.color("36", s) }

func (p *Printer) Outf(format string, a ...any) {
	if p.Quiet {
		return
	}
	fmt.Fprintf(p.Out, format, a...)
}

func (p *Printer) Errf(format string, a ...any) {
	fmt.Fprintf(p.Err, format, a...)
}

func (p *Printer) Warn(format string, a ...any) {
	fmt.Fprint(p.Err, p.Yellow("warning: "))
	fmt.Fprintf(p.Err, format, a...)
	if len(format) == 0 || format[len(format)-1] != '\n' {
		fmt.Fprintln(p.Err)
	}
}

func (p *Printer) Fail(format string, a ...any) {
	fmt.Fprint(p.Err, p.Red("phps: "))
	fmt.Fprintf(p.Err, format, a...)
	if len(format) == 0 || format[len(format)-1] != '\n' {
		fmt.Fprintln(p.Err)
	}
}
