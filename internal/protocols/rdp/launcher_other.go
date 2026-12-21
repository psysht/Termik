//go:build !windows

package rdp

import (
	"errors"

	gossh "golang.org/x/crypto/ssh"
)

type Config struct {
	Host              string `json:"host"`
	Port              int    `json:"port"`
	Username          string `json:"username"`
	Domain            string `json:"domain"`
	Password          string `json:"password"`
	FullScreen        bool   `json:"fullScreen"`
	Width             int    `json:"width"`
	Height            int    `json:"height"`
	UseAllMonitors    bool   `json:"useAllMonitors"`
	RedirectClipboard  bool   `json:"redirectClipboard"`
	RedirectDrives     bool   `json:"redirectDrives"`
	RedirectSmartCards bool   `json:"redirectSmartCards"`
	RedirectUSB        bool   `json:"redirectUsb"`
	IgnoreCertWarning  bool   `json:"ignoreCertWarning"`
	AudioMode          int    `json:"audioMode"`
	EnableNLA          bool   `json:"enableNla"`
	GatewayHost        string `json:"gatewayHost"`
}

func Launch(cfg Config, sshClient *gossh.Client, cleanupSSH func()) (string, error) {
	if cleanupSSH != nil {
		cleanupSSH()
	}
	return "", errors.New("нативный RDP-лаунчер mstsc.exe доступен только на Windows")
}
