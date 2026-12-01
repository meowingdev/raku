package util

import (
	"os"
	"path/filepath"
)

func FindInitDir() string {
	cwd, err := os.Getwd()

	if err != nil {
		return ""
	}
	for depth := 0; depth <= 3; depth++ {
		initPath := filepath.Join(cwd, "init.raku")

		info, err := os.Stat(initPath)

		if !info.IsDir() {
			return initPath
		}

		if err != nil && !os.IsNotExist(err) {
			return ""
		}

		parent := filepath.Dir(cwd)

		if parent == cwd {
			break
		}
		cwd = parent

	}

	return "no raku project found"

}
