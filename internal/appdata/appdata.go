package appdata

import (
	"os"
	"path/filepath"
)

const appName = "RootlessTune"

// Dir returns the per-user config/state directory, e.g.
// %AppData%\RootlessTune on Windows.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appName), nil
}

// CacheDir returns the per-user cache directory, e.g.
// %LocalAppData%\RootlessTune on Windows.
func CacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appName), nil
}
