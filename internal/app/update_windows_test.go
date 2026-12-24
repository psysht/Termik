//go:build windows

package app

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInstalledUpdateHelperLaunchesInstallerAndRestarts(t *testing.T) {
	root := filepath.Join(t.TempDir(), "проверка's папка")
	appDir, stage := filepath.Join(root, "Program Files", "Termik"), filepath.Join(root, "stage")
	if err := os.MkdirAll(appDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(stage, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "stub.go")
	stub := `package main
import ("encoding/json"; "os"; "path/filepath"; "strings")
func main() {
  if strings.EqualFold(filepath.Base(os.Args[0]), "setup.exe") {
    data, _ := json.Marshal(os.Args[1:]); _ = os.WriteFile(os.Getenv("TERMIK_TEST_SETUP_ARGS"), data, 0600)
  } else { _ = os.WriteFile(os.Getenv("TERMIK_TEST_RESTARTED"), []byte("started"), 0600) }
}`
	if err := os.WriteFile(source, []byte(stub), 0600); err != nil {
		t.Fatal(err)
	}
	staged, exe := filepath.Join(stage, "setup.exe"), filepath.Join(appDir, "termik.exe")
	build := exec.Command("go", "build", "-ldflags", "-H=windowsgui", "-o", staged, source)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build stub: %v: %s", err, output)
	}
	stubBytes, err := os.ReadFile(staged)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(exe, stubBytes, 0700); err != nil {
		t.Fatal(err)
	}
	argsPath, restartPath := filepath.Join(root, "setup-args.json"), filepath.Join(root, "restarted.txt")
	t.Setenv("TERMIK_TEST_SETUP_ARGS", argsPath)
	t.Setenv("TERMIK_TEST_RESTARTED", restartPath)
	script := updateScript(2147483647, exe, staged, stage, false, "/CURRENTUSER")
	// Avoid an interactive error dialog when running unattended tests.
	script = strings.Replace(script, `Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show(('Не удалось установить обновление Termik: ' + $_.Exception.Message),'Termik');`, `throw;`, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput(); err != nil {
		t.Fatalf("update helper: %v: %s", err, output)
	}
	data, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatalf("installer did not start: %v", err)
	}
	var args []string
	if err = json.Unmarshal(data, &args); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/CURRENTUSER", "/DIR=" + appDir} {
		found := false
		for _, arg := range args {
			if arg == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("installer argument %q not found in %q", want, args)
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(restartPath); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if _, err = os.Stat(restartPath); err != nil {
		t.Fatalf("application did not restart: %v", err)
	}
}

func TestPortableUpdateHelper(t *testing.T) {
	root := filepath.Join(t.TempDir(), "проверка's")
	stage := filepath.Join(root, "stage")
	if err := os.MkdirAll(stage, 0700); err != nil {
		t.Fatal(err)
	}
	appDir := filepath.Join(root, "portable")
	if err := os.MkdirAll(filepath.Join(appDir, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	exe, staged := filepath.Join(appDir, "termik.exe"), filepath.Join(stage, "new.exe")
	dataPath := filepath.Join(appDir, "data", "keep.txt")
	marker := filepath.Join(root, "started.txt")
	if err := os.WriteFile(exe, []byte("old executable"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dataPath, []byte("user data"), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "stub.go")
	if err := os.WriteFile(source, []byte(`package main
import "os"
func main(){ _ = os.WriteFile(os.Getenv("TERMIK_UPDATE_TEST_MARKER"), []byte("started"), 0600) }`), 0600); err != nil {
		t.Fatal(err)
	}
	build := exec.Command("go", "build", "-ldflags", "-H=windowsgui", "-o", staged, source)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build stub: %v: %s", err, output)
	}
	t.Setenv("TERMIK_UPDATE_TEST_MARKER", marker)
	script := updateScript(2147483647, exe, staged, stage, true, "")
	// Avoid an interactive error dialog when running unattended tests.
	script = strings.Replace(script, `Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show(('Не удалось установить обновление Termik: ' + $_.Exception.Message),'Termik');`, `throw;`, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update helper: %v: %s", err, output)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("updated program did not start: %v", err)
	}
	if data, err := os.ReadFile(dataPath); err != nil || string(data) != "user data" {
		t.Fatalf("user data: %q, %v", data, err)
	}
	if matches, _ := filepath.Glob(exe + ".update-*.old"); len(matches) != 0 {
		t.Fatalf("old executable remains: %v", matches)
	}
}

func TestPortableUpdateHelperRestoresOnFailure(t *testing.T) {
	root := t.TempDir()
	stage := filepath.Join(root, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	exe, staged := filepath.Join(root, "termik.exe"), filepath.Join(stage, "broken.exe")
	if err := os.WriteFile(exe, []byte("old executable"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, []byte("not an executable"), 0600); err != nil {
		t.Fatal(err)
	}
	script := updateScript(2147483647, exe, staged, stage, true, "")
	script = strings.Replace(script, `Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show(('Не удалось установить обновление Termik: ' + $_.Exception.Message),'Termik');`, `throw;`, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Run(); err == nil {
		t.Fatal("invalid executable was accepted")
	}
	data, err := os.ReadFile(exe)
	if err != nil || string(data) != "old executable" {
		t.Fatalf("original not restored: %q, %v", data, err)
	}
}

func TestInstallerHelperSyntax(t *testing.T) {
	script := updateScript(123, `C:\Program Files\Termik's\termik.exe`, `C:\Temp\setup.exe`, `C:\Temp\update`, false, "/ALLUSERS")
	path := filepath.Join(t.TempDir(), "script.ps1")
	if err := os.WriteFile(path, append([]byte{0xef, 0xbb, 0xbf}, []byte(script)...), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TERMIK_UPDATE_TEST_SCRIPT", path)
	command := `$tokens = $null; $errors = $null; [System.Management.Automation.Language.Parser]::ParseFile($env:TERMIK_UPDATE_TEST_SCRIPT, [ref]$tokens, [ref]$errors) | Out-Null; if ($errors.Count -ne 0) { $errors | Out-String | Write-Error; exit 1 }`
	if output, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command).CombinedOutput(); err != nil {
		t.Fatalf("PowerShell syntax: %v: %s", err, output)
	}
}
