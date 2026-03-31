package internals

import "fmt"
import "os"
import "syscall"

import "path/filepath"

import "gofs/types"

func ResolvePath(state *types.GoFSState, relPath string) (string, error) {
	whiteoutPath := filepath.Join(state.UpperDir, ".wh."+filepath.Base(relPath))
	// look into an alternative to using _ operator
	if _, err := os.Stat(whiteoutPath); err == nil {
		return "", syscall.ENOENT
	}
	upperPath := filepath.Join(state.UpperDir, relPath)
	if _, err := os.Stat(upperPath); err == nil {
		return upperPath, nil
	}

	lowerPath := filepath.Join(state.LowerDir, relPath)
	if _, err := os.Stat(lowerPath); err == nil {
		return lowerPath, nil
	}

	return "", syscall.ENOENT
}

