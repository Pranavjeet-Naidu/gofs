package internals

import (
	//"fmt"
 	"os"
 	"syscall"

 	"path/filepath"

 	"gofs/types"
)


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


func CopyToUpper(state *types.GoFSState, relPath string) error {
	lowerPath := filepath.Join(state.LowerDir, relPath)
	upperPath := filepath.Join(state.UpperDir, relPath)

	data, err := os.ReadFile(lowerPath)
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(upperPath), 0755)
	if err != nil {
		return err
	}

	return os.WriteFile(upperPath, data, 0644)
}
