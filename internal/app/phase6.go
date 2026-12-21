package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// --- WEB connections (admin panels / dashboards + optional auto SSH tunnel) ---

type webConnConfig struct {
	TunnelID string `json:"tunnelId"`
}

type WebLaunchResult struct {
	URL           string `json:"url"`
	Username      string `json:"username"`
	HasPassword   bool   `json:"hasPassword"`
	TunnelStarted bool   `json:"tunnelStarted"`
	TunnelName    string `json:"tunnelName"`
}

type WebCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *App) OpenWebConnection(connectionID string) (*WebLaunchResult, error) {
	conn, err := a.store.GetConnection(connectionID)
	if err != nil {
		return nil, fmt.Errorf("подключение не найдено: %w", err)
	}
	rawURL := strings.TrimSpace(conn.Host)
	if rawURL == "" {
		return nil, errors.New("не указан URL веб-ресурса")
	}
	if !strings.HasPrefix(strings.ToLower(rawURL), "http://") && !strings.HasPrefix(strings.ToLower(rawURL), "https://") {
		rawURL = "https://" + rawURL
	}

	var wc webConnConfig
	if conn.ConfigJSON != "" {
		_ = json.Unmarshal([]byte(conn.ConfigJSON), &wc)
	}

	res := &WebLaunchResult{
		URL: rawURL,
	}

	// Auto-start linked SSH tunnel if configured and not yet active
	if wc.TunnelID != "" {
		if t, err := a.store.GetTunnel(wc.TunnelID); err == nil {
			res.TunnelName = t.Name
			isRunning := false
			for _, st := range a.tunnelMgr.ListStates() {
				if st.TunnelID == t.ID && st.Status == "active" {
					isRunning = true
					break
				}
			}
			if !isRunning {
				if err := a.tunnelMgr.Start(a.ctx, *t); err != nil {
					return nil, fmt.Errorf("не удалось запустить SSH-туннель «%s»: %w", t.Name, err)
				}
				res.TunnelStarted = true
			}
		}
	}

	// Check if credentials are available (without failing launch if ask/empty)
	if user, _, sec, err := a.resolveCredentials(conn, ""); err == nil {
		res.Username = user
		res.HasPassword = sec.Password != ""
	}

	if a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, rawURL)
	}
	_ = a.store.TouchConnectionLastUsed(conn.ID)
	return res, nil
}

func (a *App) GetWebCredentials(connectionID string) (*WebCredentials, error) {
	conn, err := a.store.GetConnection(connectionID)
	if err != nil {
		return nil, err
	}
	user, _, sec, err := a.resolveCredentials(conn, "")
	if err != nil {
		return nil, err
	}
	return &WebCredentials{
		Username: user,
		Password: sec.Password,
	}, nil
}

// --- Drag & Drop upload paths (from native Windows Explorer via Wails OnFileDrop) ---

func (a *App) SFTPUploadPaths(sftpID, remoteDir string, localPaths []string) ([]string, error) {
	a.vault.Touch()
	uploaded := make([]string, 0, len(localPaths))
	for _, localPath := range localPaths {
		if err := a.sftpMgr.UploadFile(sftpID, localPath, remoteDir); err != nil {
			return uploaded, fmt.Errorf("файл %s: %w", filepath.Base(localPath), err)
		}
		uploaded = append(uploaded, filepath.Base(localPath))
	}
	return uploaded, nil
}

func (a *App) FTPUploadPaths(ftpID, remoteDir string, localPaths []string) ([]string, error) {
	a.vault.Touch()
	uploaded := make([]string, 0, len(localPaths))
	for _, localPath := range localPaths {
		if err := a.ftpMgr.UploadFile(ftpID, localPath, remoteDir); err != nil {
			return uploaded, fmt.Errorf("файл %s: %w", filepath.Base(localPath), err)
		}
		uploaded = append(uploaded, filepath.Base(localPath))
	}
	return uploaded, nil
}

// --- Explicit app quit (bypasses MinimizeToTray) ---

func (a *App) QuitApp() {
	a.forceQuit.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}
