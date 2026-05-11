package main

import (
	"os"
	"path/filepath"

	"github.com/aa-ardanirahman/phps/internal/phps"
)

func main() {
	name := filepath.Base(os.Args[0])
	switch name {
	case "php", "php-config", "phpize", "phpdbg", "pear", "pecl":
		os.Exit(phps.RunShim(name, os.Args[1:]))
	default:
		os.Exit(phps.RunCLI(os.Args[1:]))
	}
}
