package storage

import (
	"os"
	"path/filepath"
	"strings"
)

// InstalledMarkerFile forces Termik to store user data in %APPDATA%\Termik
// when present next to termik.exe (created by the Windows installer).
const InstalledMarkerFile = ".installed"

// Paths describes resolved runtime storage locations for Termik.
type Paths struct {
	DataDir    string
	DBPath     string
	LogsDir    string
	IsPortable bool
}

// Resolve determines where Termik stores its database and logs.
// By default it uses ./data next to the executable (or workspace root in dev mode).
// If the installation marker (.installed / unins000.exe) is present or the directory
// is not writable (e.g. C:\Program Files\Termik), it uses %APPDATA%\Termik.
func Resolve() (*Paths, error) {
	baseDir := resolveBaseDir()
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = os.TempDir()
	}
	return ResolveWithDirs(baseDir, cfgDir)
}

// ResolveWithDirs resolves storage paths using explicit base and user-config directories.
func ResolveWithDirs(baseDir, userConfigDir string) (*Paths, error) {
	if !isInstalledDir(baseDir) {
		portableDir := filepath.Join(baseDir, "data")
		if ensureWritableDir(portableDir) {
			logsDir := filepath.Join(portableDir, "logs")
			_ = os.MkdirAll(logsDir, 0o700)
			return &Paths{
				DataDir:    portableDir,
				DBPath:     filepath.Join(portableDir, "termik.db"),
				LogsDir:    logsDir,
				IsPortable: true,
			}, nil
		}
	}

	fallbackDir := filepath.Join(userConfigDir, "Termik")
	if err := os.MkdirAll(fallbackDir, 0o700); err != nil {
		return nil, err
	}
	logsDir := filepath.Join(fallbackDir, "logs")
	_ = os.MkdirAll(logsDir, 0o700)

	return &Paths{
		DataDir:    fallbackDir,
		DBPath:     filepath.Join(fallbackDir, "termik.db"),
		LogsDir:    logsDir,
		IsPortable: false,
	}, nil
}

func isInstalledDir(baseDir string) bool {
	markers := []string{
		InstalledMarkerFile,
		"unins000.exe",
		"uninstall.exe",
	}
	for _, name := range markers {
		if info, err := os.Stat(filepath.Join(baseDir, name)); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func resolveBaseDir() string {
	// In development (wails dev / go run), keep data in project root if wails.json is present.
	if cwd, err := os.Getwd(); err == nil {
		if _, err := os.Stat(filepath.Join(cwd, "wails.json")); err == nil {
			return cwd
		}
	}

	exePath, err := os.Executable()
	if err != nil {
		if cwd, cerr := os.Getwd(); cerr == nil {
			return cwd
		}
		return "."
	}
	exeDir := filepath.Dir(exePath)

	// If launched via `go run`, executable lives inside temp dir; prefer cwd.
	tmpDir := strings.ToLower(os.TempDir())
	if strings.HasPrefix(strings.ToLower(exeDir), tmpDir) {
		if cwd, cerr := os.Getwd(); cerr == nil {
			return cwd
		}
	}
	return exeDir
}

func ensureWritableDir(dir string) bool {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false
	}
	probe := filepath.Join(dir, ".write_test")
	f, err := os.OpenFile(probe, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return false
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return true
}
