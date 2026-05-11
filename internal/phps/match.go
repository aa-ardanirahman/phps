package phps

import (
	"fmt"
	"strings"
)

// MatchResult is one result of resolving a version query.
type MatchResult struct {
	Picked    Installation
	Ambiguous bool           // multiple installs matched the same query
	Others    []Installation // remaining matches when Ambiguous
}

// Resolve picks an installation matching the query.
// Query forms: alias ("herd-8.3.6"), exact version ("8.3.6"),
// major.minor ("8.3"), major ("8"), or a user-defined alias from config.
func Resolve(query string, installs []Installation, aliases map[string]string) (*MatchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("empty version query")
	}
	if v, ok := aliases[q]; ok {
		q = v
	}

	for _, inst := range installs {
		if inst.Alias == q {
			return &MatchResult{Picked: inst}, nil
		}
	}

	var matches []Installation
	for _, inst := range installs {
		if versionMatches(inst.Version, q) {
			matches = append(matches, inst)
		}
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no installation matches %q", query)
	}
	return &MatchResult{
		Picked:    matches[0],
		Ambiguous: len(matches) > 1,
		Others:    matches[1:],
	}, nil
}

// versionMatches: "8" matches "8.*.*"; "8.3" matches "8.3.*"; "8.3.6" → exact.
func versionMatches(installed, query string) bool {
	iparts := strings.Split(installed, ".")
	qparts := strings.Split(query, ".")
	if len(qparts) > 3 {
		return false
	}
	for i, qp := range qparts {
		if i >= len(iparts) {
			return false
		}
		if atoiPrefix(iparts[i]) != atoiPrefix(qp) {
			return false
		}
	}
	return true
}

// CompareVersions compares semver-like strings (handles trailing tags like 8.4.0RC1).
func CompareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseVersion(s string) [3]int {
	var out [3]int
	parts := strings.SplitN(s, ".", 3)
	for i, p := range parts {
		if i >= 3 {
			break
		}
		out[i] = atoiPrefix(p)
	}
	return out
}

func atoiPrefix(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
