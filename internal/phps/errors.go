package phps

// Exit codes per PRD §6.9.
const (
	ExitOK          = 0
	ExitGeneric     = 1
	ExitMisuse      = 2
	ExitLockBusy    = 75 // tempfail
	ExitNoConfig    = 78 // config error
	ExitMissingBin  = 127
)
