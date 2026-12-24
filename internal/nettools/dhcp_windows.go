//go:build windows

package nettools

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

func LocalDHCPLeases(ctx context.Context) ([]DHCPLease, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	const script = `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); $ErrorActionPreference='Stop'; $items = @(Get-CimInstance Win32_NetworkAdapterConfiguration -Filter 'IPEnabled=True' | Select-Object Description,DHCPEnabled,DHCPServer,IPAddress); ConvertTo-Json -InputObject $items -Depth 4 -Compress`
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	hideCmdWindow(cmd)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("не удалось получить DHCP-настройки Windows: %w", err)
	}
	leases, err := parseDHCPAdapters(output)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать DHCP-настройки Windows: %w", err)
	}
	return leases, nil
}
