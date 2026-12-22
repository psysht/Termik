package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveWithDirs_PortableByDefault(t *testing.T) {
	baseDir := t.TempDir()
	cfgDir := t.TempDir()

	paths, err := ResolveWithDirs(baseDir, cfgDir)
	if err != nil {
		t.Fatalf("ResolveWithDirs failed: %v", err)
	}
	if !paths.IsPortable {
		t.Fatalf("expected IsPortable=true, got false")
	}
	wantDB := filepath.Join(baseDir, "data", "termik.db")
	if paths.DBPath != wantDB {
		t.Fatalf("expected DBPath=%q, got %q", wantDB, paths.DBPath)
	}
	if _, err := os.Stat(paths.LogsDir); err != nil {
		t.Fatalf("expected LogsDir %q to exist: %v", paths.LogsDir, err)
	}
}

func TestResolveWithDirs_InstalledMarkerForcesAppData(t *testing.T) {
	baseDir := t.TempDir()
	cfgDir := t.TempDir()

	marker := filepath.Join(baseDir, InstalledMarkerFile)
	if err := os.WriteFile(marker, []byte("installed\n"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	paths, err := ResolveWithDirs(baseDir, cfgDir)
	if err != nil {
		t.Fatalf("ResolveWithDirs failed: %v", err)
	}
	if paths.IsPortable {
		t.Fatalf("expected IsPortable=false when %s is present", InstalledMarkerFile)
	}
	wantDB := filepath.Join(cfgDir, "Termik", "termik.db")
	if paths.DBPath != wantDB {
		t.Fatalf("expected DBPath=%q, got %q", wantDB, paths.DBPath)
	}
	// Ensure ./data was not created inside the application directory even though baseDir is writable.
	if _, err := os.Stat(filepath.Join(baseDir, "data")); !os.IsNotExist(err) {
		t.Fatalf("expected portable ./data NOT to be created in installed mode")
	}
}

func TestResolveWithDirs_UninstallerExeForcesAppData(t *testing.T) {
	baseDir := t.TempDir()
	cfgDir := t.TempDir()

	unins := filepath.Join(baseDir, "unins000.exe")
	if err := os.WriteFile(unins, []byte("stub"), 0o644); err != nil {
		t.Fatalf("write unins000.exe: %v", err)
	}

	paths, err := ResolveWithDirs(baseDir, cfgDir)
	if err != nil {
		t.Fatalf("ResolveWithDirs failed: %v", err)
	}
	if paths.IsPortable {
		t.Fatalf("expected IsPortable=false when unins000.exe is present")
	}
}
