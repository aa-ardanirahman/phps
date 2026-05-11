package phps

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Probe is a glob-based detection rule.
type Probe struct {
	Source string
	Glob   string
}

// DefaultProbes returns the macOS Phase-1 probes (PRD §6.1).
func DefaultProbes() []Probe {
	home, _ := os.UserHomeDir()
	return []Probe{
		{SourceHerd, filepath.Join(home, "Library/Application Support/Herd/bin/php*")},
		{SourceHomebrew, "/opt/homebrew/opt/php*/bin/php"},
		{SourceHomebrew, "/usr/local/opt/php*/bin/php"},
		{SourceSystem, "/usr/bin/php"},
	}
}

// DetectAll runs the probes and the manual sources, returning a deduped + sorted slice.
func DetectAll(probes []Probe, manual []ManualSource, ignore []string) ([]Installation, error) {
	resolveKey := func(p string) string {
		k := filepath.Clean(p)
		if real, err := filepath.EvalSymlinks(k); err == nil {
			return real
		}
		return k
	}

	ignoreSet := make(map[string]struct{})
	for _, ip := range ignore {
		ignoreSet[resolveKey(expandHome(ip))] = struct{}{}
	}

	seen := make(map[string]struct{})
	var out []Installation

	add := func(inst Installation) {
		key := resolveKey(inst.Path)
		if _, dup := seen[key]; dup {
			return
		}
		if _, ig := ignoreSet[key]; ig {
			return
		}
		seen[key] = struct{}{}
		out = append(out, inst)
	}

	for _, pr := range probes {
		matches, err := filepath.Glob(pr.Glob)
		if err != nil {
			continue
		}
		for _, m := range matches {
			if pr.Source == SourceHerd && filepath.Base(m) == "php" {
				// Herd's bare `php` is a wrapper script that itself selects a version
				// per project. Skip it; we want the real versioned binaries (php83, php84, ...).
				continue
			}
			if !isExecutable(m) {
				continue
			}
			ver, err := queryVersion(m)
			if err != nil {
				continue
			}
			add(Installation{
				Source:  pr.Source,
				Path:    m,
				Version: ver,
				Alias:   makeAlias(pr.Source, m, ver),
			})
		}
	}

	for _, ms := range manual {
		p := expandHome(ms.Path)
		if !isExecutable(p) {
			continue
		}
		ver, err := queryVersion(p)
		if err != nil {
			continue
		}
		add(Installation{
			Source:  SourceManual,
			Path:    p,
			Version: ver,
			Alias:   ms.Name,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Source != b.Source {
			return SourceRank(a.Source) < SourceRank(b.Source)
		}
		return CompareVersions(a.Version, b.Version) > 0
	})

	// Uniquify aliases — if two installs produced the same alias (same source +
	// same version, e.g. two manual builds of 8.3.6), suffix the later ones.
	counts := make(map[string]int)
	for i := range out {
		a := out[i].Alias
		counts[a]++
		if counts[a] > 1 {
			out[i].Alias = fmt.Sprintf("%s-%d", a, counts[a])
		}
	}
	return out, nil
}

func isExecutable(p string) bool {
	fi, err := os.Stat(p)
	if err != nil || fi.IsDir() {
		return false
	}
	return fi.Mode()&0o111 != 0
}

func queryVersion(bin string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-r", "echo PHP_VERSION;")
	var buf bytes.Buffer
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		return "", err
	}
	v := strings.TrimSpace(buf.String())
	if v == "" {
		return "", errors.New("empty version output")
	}
	return v, nil
}

var brewFormulaRe = regexp.MustCompile(`/opt/(php[^/]*)/`)

func makeAlias(source, path, version string) string {
	switch source {
	case SourceHerd:
		return "herd-" + version
	case SourceHomebrew:
		if m := brewFormulaRe.FindStringSubmatch(path); len(m) >= 2 {
			return "brew-" + m[1]
		}
		return "brew-" + version
	case SourceSystem:
		return "system"
	case SourceManual:
		return "manual-" + version
	}
	return strings.ToLower(source) + "-" + version
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		h, _ := os.UserHomeDir()
		return filepath.Join(h, p[2:])
	}
	return p
}
