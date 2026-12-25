//go:build windows

package rdp

import (
	"errors"
	"strings"

	"golang.org/x/sys/windows"
)

func ListLocalDrives() ([]string, error) {
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetLogicalDrives")
	mask, _, callErr := proc.Call()
	if mask == 0 {
		return nil, callErr
	}
	drives := make([]string, 0)
	for i := 0; i < 26; i++ {
		if mask&(1<<i) != 0 {
			drives = append(drives, string(rune('A'+i))+":")
		}
	}
	return drives, nil
}

func driveRedirection(mode string, legacy bool, selected []string) (string, error) {
	switch mode {
	case "":
		if legacy {
			return "*", nil
		}
		return "", nil
	case "none":
		return "", nil
	case "all":
		return "*", nil
	case "selected":
		if len(selected) == 0 {
			return "", errors.New("не выбраны диски для перенаправления RDP")
		}
		seen := make(map[string]bool)
		drives := make([]string, 0, len(selected))
		for _, drive := range selected {
			drive = strings.ToUpper(drive)
			if len(drive) != 2 || drive[0] < 'A' || drive[0] > 'Z' || drive[1] != ':' {
				return "", errors.New("недопустимое имя диска RDP")
			}
			if !seen[drive] {
				seen[drive] = true
				drives = append(drives, drive+"\\")
			}
		}
		return strings.Join(drives, ";") + ";", nil
	default:
		return "", errors.New("неизвестный режим перенаправления дисков RDP")
	}
}
