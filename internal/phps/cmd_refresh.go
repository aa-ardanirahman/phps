package phps

func cmdRefresh(p *Printer, args []string) int {
	_ = args
	installs, _, err := freshDetect()
	if err != nil {
		return failGeneric(p, err)
	}
	p.Outf("Detected %d installation(s).\n", len(installs))
	return ExitOK
}
