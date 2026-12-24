//go:build windows

package app

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"

	"golang.org/x/sys/windows/registry"
)

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// The helper waits for Termik to exit before touching its executable.
func installedScope(dir string) (string, error) {
	const key = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\{8F9C3E51-6D42-4D9E-A3A5-7B2C18E4109A}_is1`
	for _, entry := range []struct {
		root  registry.Key
		scope string
	}{{registry.CURRENT_USER, "/CURRENTUSER"}, {registry.LOCAL_MACHINE, "/ALLUSERS"}} {
		k, err := registry.OpenKey(entry.root, key, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err != nil {
			continue
		}
		location, _, err := k.GetStringValue("InstallLocation")
		k.Close()
		if err == nil && strings.EqualFold(filepath.Clean(location), filepath.Clean(dir)) {
			return entry.scope, nil
		}
	}
	return "", fmt.Errorf("не удалось определить режим установки Termik; скачайте установщик вручную")
}

func updateScript(pid int, exe, staged, dir string, portable bool, scope string) string {
	script := fmt.Sprintf("$ErrorActionPreference='Stop'; $p=%d; $exe=%s; $stage=%s; $dir=%s; ", pid, psQuote(exe), psQuote(staged), psQuote(dir))
	script += `try { Wait-Process -Id $p -ErrorAction SilentlyContinue; `
	if portable {
		script += `$backup = $exe + '.update-' + [guid]::NewGuid().ToString('N') + '.old'; Move-Item -LiteralPath $exe -Destination $backup; $copied = $false; try { [System.IO.File]::Copy($stage, $exe, $false); $copied = $true; Start-Process -FilePath $exe } catch { if ($copied) { Remove-Item -LiteralPath $exe -Force }; if (-not (Test-Path -LiteralPath $exe)) { Move-Item -LiteralPath $backup -Destination $exe }; throw }; Remove-Item -LiteralPath $backup -Force -ErrorAction SilentlyContinue; `
	} else {
		// Keep the existing install mode and directory; UAC can still request consent.
		script += `$args = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',` + psQuote(scope) + `,('/DIR="' + [System.IO.Path]::GetDirectoryName($exe) + '"')); $setup = Start-Process -FilePath $stage -ArgumentList $args -Wait -PassThru; if ($setup.ExitCode -ne 0) { throw ('Код установщика: ' + $setup.ExitCode) }; Start-Process -FilePath $exe; `
	}
	script += `Remove-Item -LiteralPath $dir -Recurse -Force -ErrorAction SilentlyContinue } catch { Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show(('Не удалось установить обновление Termik: ' + $_.Exception.Message),'Termik'); if (Test-Path -LiteralPath $exe) { Start-Process -FilePath $exe -ErrorAction SilentlyContinue } }`
	return script
}

func launchUpdateAfterExit(exe, staged, dir string, portable bool, scope string) error {
	u := utf16.Encode([]rune(updateScript(os.Getpid(), exe, staged, dir, portable, scope)))
	bytes := make([]byte, len(u)*2)
	for i, c := range u {
		bytes[2*i] = byte(c)
		bytes[2*i+1] = byte(c >> 8)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-EncodedCommand", base64.StdEncoding.EncodeToString(bytes))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить обновление: %w", err)
	}
	return nil
}
