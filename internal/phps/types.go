package phps

import "time"

const (
	SourceManual   = "Manual"
	SourceHerd     = "Herd"
	SourceHomebrew = "Homebrew"
	SourceSystem   = "System"
)

// Source precedence per PRD §6.1 (lower number = higher priority).
var sourcePrecedence = map[string]int{
	SourceManual:   1,
	SourceHerd:     2,
	SourceHomebrew: 3,
	SourceSystem:   7,
}

// Installation represents one detected PHP install.
type Installation struct {
	Alias   string `json:"alias"`   // unique handle, e.g. "herd-8.3.6"
	Path    string `json:"path"`    // absolute path to the php binary
	Version string `json:"version"` // "8.3.6"
	Source  string `json:"source"`  // Source* constants
}

// Cache persists detection results between runs.
type Cache struct {
	UpdatedAt     time.Time      `json:"updated_at"`
	Installations []Installation `json:"installations"`
}

// SourceRank returns precedence; unknown sources sort last.
func SourceRank(src string) int {
	if r, ok := sourcePrecedence[src]; ok {
		return r
	}
	return 99
}
