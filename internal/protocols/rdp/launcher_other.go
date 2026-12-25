//go:build !windows

package rdp

import (
	"errors"

	gossh "golang.org/x/crypto/ssh"
)

type Config struct {
	Host               string   `json:"host"`
	Port               int      `json:"port"`
	Username           string   `json:"username"`
	Domain             string   `json:"domain"`
	Password           string   `json:"password"`
	FullScreen         bool     `json:"fullScreen"`
	Width              int      `json:"width"`
	Height             int      `json:"height"`
	UseAllMonitors     bool     `json:"useAllMonitors"`
	RedirectClipboard  bool     `json:"redirectClipboard"`
	RedirectDrives     bool     `json:"redirectDrives"`
	DriveMode          string   `json:"driveMode"`
	SelectedDrives     []string `json:"selectedDrives"`
	RedirectSmartCards bool     `json:"redirectSmartCards"`
	RedirectUSB        bool     `json:"redirectUsb"`
	IgnoreCertWarning  bool     `json:"ignoreCertWarning"`
	AudioMode          int      `json:"audioMode"`
	EnableNLA          bool     `json:"enableNla"`
	GatewayHost        string   `json:"gatewayHost"`
	SigningThumbprint  string   `json:"signingThumbprint"`
	RedirectPrinters   *bool    `json:"redirectPrinters"`
}

func Launch(cfg Config, sshClient *gossh.Client, cleanupSSH func()) (string, error) {
	if cleanupSSH != nil {
		cleanupSSH()
	}
	return "", errors.New("нативный RDP-лаунчер mstsc.exe доступен только на Windows")
}

func CreateSigningCertificate() (string, error) {
	return "", errors.New("создание сертификата RDP доступно только на Windows")
}

func TrustSigningCertificate(string) error {
	return errors.New("настройка доверия RDP доступна только на Windows")
}

func TrustSigningCertificateForComputer(string) error {
	return errors.New("настройка доверия RDP доступна только на Windows")
}

func ListLocalDrives() ([]string, error) {
	return nil, errors.New("список дисков RDP доступен только на Windows")
}
