package adb

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "adb.exe"
	}
	return "adb"
}

// FindADB looks for adb next to the executable, in the app data cache, and on
// PATH. It returns an empty string when nothing was found.
func FindADB(cacheDir string) string {
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, binaryName()),
			filepath.Join(dir, "platform-tools", binaryName()),
		)
	}
	if cacheDir != "" {
		candidates = append(candidates, filepath.Join(cacheDir, "platform-tools", binaryName()))
	}
	if p, err := exec.LookPath(binaryName()); err == nil {
		candidates = append(candidates, p)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

// PlatformToolsURL returns the official Google download URL for the current OS.
func PlatformToolsURL() string {
	switch runtime.GOOS {
	case "windows":
		return "https://dl.google.com/android/repository/platform-tools-latest-windows.zip"
	case "darwin":
		return "https://dl.google.com/android/repository/platform-tools-latest-darwin.zip"
	default:
		return "https://dl.google.com/android/repository/platform-tools-latest-linux.zip"
	}
}
