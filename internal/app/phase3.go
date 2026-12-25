package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	gossh "golang.org/x/crypto/ssh"

	"termik/internal/db"
	ftpproto "termik/internal/protocols/ftp"
	rdpproto "termik/internal/protocols/rdp"
	sftpproto "termik/internal/protocols/sftp"
	vncproto "termik/internal/protocols/vnc"
)

// --- FTP / FTPS ---

type ftpConnConfig struct {
	TLSMode       string `json:"tlsMode"` // "none" | "explicit" | "implicit"
	SkipTLSVerify bool   `json:"skipTlsVerify"`
}

func (a *App) ConnectFTP(connectionID, overridePassword string) (string, error) {
	conn, err := a.store.GetConnection(connectionID)
	if err != nil {
		return "", fmt.Errorf("подключение не найдено: %w", err)
	}
	user, _, sec, err := a.resolveCredentials(conn, overridePassword)
	if err != nil {
		return "", err
	}
	var fc ftpConnConfig
	if conn.ConfigJSON != "" {
		_ = json.Unmarshal([]byte(conn.ConfigJSON), &fc)
	}

	id, err := a.ftpMgr.Connect(ftpproto.ConnectConfig{
		Host:          conn.Host,
		Port:          conn.Port,
		Username:      user,
		Password:      sec.Password,
		TLSMode:       fc.TLSMode,
		SkipTLSVerify: fc.SkipTLSVerify,
	})
	if err != nil {
		return "", err
	}
	_ = a.store.TouchConnectionLastUsed(conn.ID)
	return id, nil
}

func (a *App) CloseFTP(ftpID string) {
	a.ftpMgr.Close(ftpID)
}

func (a *App) FTPListDir(ftpID, remotePath string) (*sftpproto.ListResult, error) {
	a.vault.Touch()
	return a.ftpMgr.ListDir(ftpID, remotePath)
}

func (a *App) FTPMkdir(ftpID, remotePath string) error {
	a.vault.Touch()
	return a.ftpMgr.Mkdir(ftpID, remotePath)
}

func (a *App) FTPRename(ftpID, oldPath, newPath string) error {
	a.vault.Touch()
	return a.ftpMgr.Rename(ftpID, oldPath, newPath)
}

func (a *App) FTPDelete(ftpID, remotePath string, isDir bool) error {
	a.vault.Touch()
	return a.ftpMgr.Delete(ftpID, remotePath, isDir)
}

func (a *App) FTPReadTextFile(ftpID, remotePath string) (string, error) {
	a.vault.Touch()
	return a.ftpMgr.ReadTextFile(ftpID, remotePath)
}

func (a *App) FTPWriteTextFile(ftpID, remotePath, content string) error {
	a.vault.Touch()
	return a.ftpMgr.WriteTextFile(ftpID, remotePath, content)
}

func (a *App) FTPDownloadDialog(ftpID, remotePath string) (string, error) {
	if a.ctx == nil {
		return "", errors.New("контекст приложения не готов")
	}
	localPath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Сохранить файл",
		DefaultFilename: path.Base(remotePath),
	})
	if err != nil {
		return "", err
	}
	if localPath == "" {
		return "", nil
	}
	if err := a.ftpMgr.DownloadFile(ftpID, remotePath, localPath); err != nil {
		return "", err
	}
	return localPath, nil
}

func (a *App) FTPUploadDialog(ftpID, remoteDir string) ([]string, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	files, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файлы для загрузки на FTP-сервер",
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return []string{}, nil
	}
	uploaded := make([]string, 0, len(files))
	for _, localPath := range files {
		if err := a.ftpMgr.UploadFile(ftpID, localPath, remoteDir); err != nil {
			return uploaded, fmt.Errorf("файл %s: %w", filepath.Base(localPath), err)
		}
		uploaded = append(uploaded, filepath.Base(localPath))
	}
	return uploaded, nil
}

// --- VNC ---

func (a *App) ConnectVNC(connectionID, overridePassword string) (*vncproto.SessionInfo, error) {
	conn, err := a.store.GetConnection(connectionID)
	if err != nil {
		return nil, fmt.Errorf("подключение не найдено: %w", err)
	}
	_, _, sec, err := a.resolveCredentials(conn, overridePassword)
	if err != nil {
		return nil, err
	}

	var sshClient *gossh.Client
	var cleanupSSH func()
	if conn.JumpConnectionID != "" {
		sshClient, cleanupSSH, err = a.dialSSHByConnectionID(a.ctx, conn.JumpConnectionID, "")
		if err != nil {
			return nil, fmt.Errorf("SSH-туннель для VNC: %w", err)
		}
	}

	info, err := a.vncMgr.Open(conn.Host, conn.Port, sec.Password, sshClient, cleanupSSH)
	if err != nil {
		return nil, err
	}
	_ = a.store.TouchConnectionLastUsed(conn.ID)
	return info, nil
}

func (a *App) CloseVNC(sessionID string) {
	a.vncMgr.Close(sessionID)
}

// --- RDP ---

type rdpConnConfig struct {
	Domain             string   `json:"domain"`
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
	SigningMode        string   `json:"signingMode"`
	RedirectPrinters   *bool    `json:"redirectPrinters"`
}

func resolveRDPSigning(rc rdpConnConfig, loadSettings func() (db.AppSettings, error)) (string, error) {
	switch rc.SigningMode {
	case "", "legacy":
		return rc.SigningThumbprint, nil
	case "none":
		return "", nil
	case "global":
		settings, err := loadSettings()
		if err != nil {
			return "", fmt.Errorf("не удалось прочитать общий сертификат RDP: %w", err)
		}
		if strings.TrimSpace(settings.RDPSigningThumbprint) == "" {
			return "", errors.New("общий сертификат RDP не настроен")
		}
		return settings.RDPSigningThumbprint, nil
	default:
		return "", errors.New("неизвестный режим подписи RDP")
	}
}

func (a *App) CreateRDPSigningCertificate() (string, error) {
	return rdpproto.CreateSigningCertificate()
}

func (a *App) ListRDPDrives() ([]string, error) { return rdpproto.ListLocalDrives() }

func (a *App) TrustRDPSigningCertificate(thumbprint string) error {
	return rdpproto.TrustSigningCertificate(thumbprint)
}

func (a *App) TrustRDPSigningCertificateForComputer(thumbprint string) error {
	return rdpproto.TrustSigningCertificateForComputer(thumbprint)
}

func (a *App) LaunchRDP(connectionID, overridePassword string) (string, error) {
	conn, err := a.store.GetConnection(connectionID)
	if err != nil {
		return "", fmt.Errorf("подключение не найдено: %w", err)
	}
	user, _, sec, err := a.resolveCredentials(conn, overridePassword)
	if err != nil {
		return "", err
	}

	rc := rdpConnConfig{
		FullScreen:         true,
		Width:              1600,
		Height:             900,
		RedirectClipboard:  true,
		RedirectSmartCards: true,
		IgnoreCertWarning:  true,
		EnableNLA:          true,
	}
	if conn.ConfigJSON != "" {
		_ = json.Unmarshal([]byte(conn.ConfigJSON), &rc)
	}
	signingThumbprint, err := resolveRDPSigning(rc, a.store.GetAppSettings)
	if err != nil {
		return "", err
	}

	var sshClient *gossh.Client
	var cleanupSSH func()
	if conn.JumpConnectionID != "" {
		sshClient, cleanupSSH, err = a.dialSSHByConnectionID(a.ctx, conn.JumpConnectionID, "")
		if err != nil {
			return "", fmt.Errorf("SSH-туннель для RDP: %w", err)
		}
	}

	msg, err := rdpproto.Launch(rdpproto.Config{
		Host:               conn.Host,
		Port:               conn.Port,
		Username:           user,
		Domain:             rc.Domain,
		Password:           sec.Password,
		FullScreen:         rc.FullScreen,
		Width:              rc.Width,
		Height:             rc.Height,
		UseAllMonitors:     rc.UseAllMonitors,
		RedirectClipboard:  rc.RedirectClipboard,
		RedirectDrives:     rc.RedirectDrives,
		DriveMode:          rc.DriveMode,
		SelectedDrives:     rc.SelectedDrives,
		RedirectSmartCards: rc.RedirectSmartCards,
		RedirectUSB:        rc.RedirectUSB,
		IgnoreCertWarning:  rc.IgnoreCertWarning,
		AudioMode:          rc.AudioMode,
		EnableNLA:          rc.EnableNLA,
		GatewayHost:        rc.GatewayHost,
		SigningThumbprint:  signingThumbprint,
		RedirectPrinters:   rc.RedirectPrinters,
	}, sshClient, cleanupSSH)
	if err != nil {
		return "", err
	}
	_ = a.store.TouchConnectionLastUsed(conn.ID)
	return msg, nil
}
