package phps

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Paths bundles the on-disk locations phps uses.
type Paths struct {
	Root        string // ~/.phps
	ShimsDir    string // ~/.phps/shims
	VersionFile string // ~/.phps/version
	CacheFile   string // ~/.phps/cache.json
	LockFile    string // ~/.phps/.lock
	ConfigFile  string // ~/.config/phps/config.json
}

func DefaultPaths() (*Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	root := filepath.Join(home, ".phps")
	return &Paths{
		Root:        root,
		ShimsDir:    filepath.Join(root, "shims"),
		VersionFile: filepath.Join(root, "version"),
		CacheFile:   filepath.Join(root, "cache.json"),
		LockFile:    filepath.Join(root, ".lock"),
		ConfigFile:  filepath.Join(home, ".config", "phps", "config.json"),
	}, nil
}

func (p *Paths) EnsureDirs() error {
	for _, d := range []string{p.Root, p.ShimsDir, filepath.Dir(p.ConfigFile)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// ReadVersion returns the global version pointer (contents of ~/.phps/version).
// Returns "" if not set (no file).
func (p *Paths) ReadVersion() (string, error) {
	b, err := os.ReadFile(p.VersionFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// WriteVersion writes the global version pointer atomically.
func (p *Paths) WriteVersion(v string) error {
	if err := os.MkdirAll(p.Root, 0o755); err != nil {
		return err
	}
	return atomicWrite(p.VersionFile, []byte(v+"\n"), 0o644)
}

func (p *Paths) ReadCache() (*Cache, error) {
	b, err := os.ReadFile(p.CacheFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var c Cache
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (p *Paths) WriteCache(c *Cache) error {
	c.UpdatedAt = time.Now()
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(p.CacheFile, b, 0o644)
}

func atomicWrite(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
