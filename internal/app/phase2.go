package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	gossh "golang.org/x/crypto/ssh"

	"termik/internal/db"
	serialproto "termik/internal/protocols/serial"
	sftpproto "termik/internal/protocols/sftp"
	sshproto "termik/internal/protocols/ssh"
	tunnelproto "termik/internal/protocols/tunnel"
)

func (a *App) dialSSHByConnectionID(ctx context.Context, connID, overridePassword string) (*gossh.Client, func(), error) {
	conn, err := a.store.GetConnection(connID)
	if err != nil {
		return nil, nil, fmt.Errorf("SSH-подключение не найдено: %w", err)
	}
	user, authType, sec, err := a.resolveCredentials(conn, overridePassword)
	if err != nil {
		return nil, nil, err
	}
	chain, err := a.resolveJumpChain(conn.JumpConnectionID, map[string]bool{conn.ID: true}, 0)
	if err != nil {
		return nil, nil, err
	}
	cfg := sshproto.ConnectConfig{
		Host:           conn.Host,
		Port:           conn.Port,
		Username:       user,
		AuthType:       authType,
		Password:       sec.Password,
		PrivateKey:     sec.PrivateKey,
		PrivateKeyPath: sec.PrivateKeyPath,
		Passphrase:     sec.Passphrase,
		JumpChain:      chain,
	}
	return a.sshMgr.DialTransport(ctx, cfg)
}

// --- SFTP ---

func (a *App) OpenSFTPForSSH(sshSessionID string) (string, error) {
	client, err := a.sshMgr.GetClient(sshSessionID)
	if err != nil {
		return "", err
	}
	return a.sftpMgr.OpenAttached(client)
}

func (a *App) ConnectSFTP(connectionID, overridePassword string) (string, error) {
	client, cleanup, err := a.dialSSHByConnectionID(a.ctx, connectionID, overridePassword)
	if err != nil {
		return "", err
	}
	_ = a.store.TouchConnectionLastUsed(connectionID)
	return a.sftpMgr.OpenStandalone(client, cleanup)
}

func (a *App) CloseSFTP(sftpID string) {
	a.sftpMgr.Close(sftpID)
}

func (a *App) SFTPListDir(sftpID, remotePath string) (*sftpproto.ListResult, error) {
	a.vault.Touch()
	return a.sftpMgr.ListDir(sftpID, remotePath)
}

func (a *App) SFTPMkdir(sftpID, remotePath string) error {
	a.vault.Touch()
	return a.sftpMgr.Mkdir(sftpID, remotePath)
}

func (a *App) SFTPRename(sftpID, oldPath, newPath string) error {
	a.vault.Touch()
	return a.sftpMgr.Rename(sftpID, oldPath, newPath)
}

func (a *App) SFTPDelete(sftpID, remotePath string) error {
	a.vault.Touch()
	return a.sftpMgr.Delete(sftpID, remotePath)
}

func (a *App) SFTPChmod(sftpID, remotePath, modeOctal string) error {
	a.vault.Touch()
	clean := strings.TrimSpace(modeOctal)
	val, err := strconv.ParseUint(clean, 8, 32)
	if err != nil {
		return fmt.Errorf("некорректные права (ожидается восьмеричное число, например 0644 или 755): %w", err)
	}
	return a.sftpMgr.Chmod(sftpID, remotePath, uint32(val))
}

func (a *App) SFTPReadTextFile(sftpID, remotePath string) (string, error) {
	a.vault.Touch()
	return a.sftpMgr.ReadTextFile(sftpID, remotePath)
}

func (a *App) SFTPWriteTextFile(sftpID, remotePath, content string) error {
	a.vault.Touch()
	return a.sftpMgr.WriteTextFile(sftpID, remotePath, content)
}

func (a *App) SFTPDownloadDialog(sftpID, remotePath string) (string, error) {
	if a.ctx == nil {
		return "", errors.New("контекст приложения не готов")
	}
	defaultName := path.Base(remotePath)
	localPath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Сохранить файл",
		DefaultFilename: defaultName,
	})
	if err != nil {
		return "", err
	}
	if localPath == "" {
		return "", nil
	}
	if err := a.sftpMgr.DownloadFile(sftpID, remotePath, localPath); err != nil {
		return "", err
	}
	return localPath, nil
}

func (a *App) SFTPUploadDialog(sftpID, remoteDir string) ([]string, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	files, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файлы для загрузки на сервер",
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return []string{}, nil
	}
	uploaded := make([]string, 0, len(files))
	for _, localPath := range files {
		if err := a.sftpMgr.UploadFile(sftpID, localPath, remoteDir); err != nil {
			return uploaded, fmt.Errorf("файл %s: %w", filepath.Base(localPath), err)
		}
		uploaded = append(uploaded, filepath.Base(localPath))
	}
	return uploaded, nil
}

// --- SSH Tunnels ---

func (a *App) ListTunnels() ([]db.Tunnel, error) {
	return a.store.ListTunnels()
}

func (a *App) SaveTunnel(t db.Tunnel) (db.Tunnel, error) {
	if strings.TrimSpace(t.Name) == "" {
		return t, errors.New("укажите название туннеля")
	}
	if t.SSHConnectionID == "" {
		return t, errors.New("выберите SSH-сервер для туннеля")
	}
	if t.TunnelType == "" {
		t.TunnelType = db.TunnelLocal
	}
	if t.LocalHost == "" {
		t.LocalHost = "127.0.0.1"
	}
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if err := a.store.SaveTunnel(&t); err != nil {
		return t, err
	}
	return t, nil
}

func (a *App) DeleteTunnel(id string) error {
	a.tunnelMgr.Stop(id)
	return a.store.DeleteTunnel(id)
}

func (a *App) ListTunnelStates() []tunnelproto.RuntimeState {
	return a.tunnelMgr.ListStates()
}

func (a *App) StartTunnel(id string) error {
	t, err := a.store.GetTunnel(id)
	if err != nil {
		return err
	}
	return a.tunnelMgr.Start(a.ctx, *t)
}

func (a *App) StopTunnel(id string) {
	a.tunnelMgr.Stop(id)
}

func (a *App) AutoStartTunnels() {
	tunnels, err := a.store.ListTunnels()
	if err != nil {
		return
	}
	for _, t := range tunnels {
		if t.AutoStart {
			tc := t
			go func() {
				_ = a.tunnelMgr.Start(a.ctx, tc)
			}()
		}
	}
}

// --- Serial (COM) ---

type serialConnConfig struct {
	BaudRate   int    `json:"baudRate"`
	DataBits   int    `json:"dataBits"`
	Parity     string `json:"parity"`
	StopBits   string `json:"stopBits"`
	LocalEcho  bool   `json:"localEcho"`
	LineEnding string `json:"lineEnding"`
}

func (a *App) ListSerialPorts() ([]serialproto.PortInfo, error) {
	return a.serialMgr.ListPorts()
}

func (a *App) ConnectSerial(connectionID string) (string, error) {
	conn, err := a.store.GetConnection(connectionID)
	if err != nil {
		return "", fmt.Errorf("подключение не найдено: %w", err)
	}
	var sc serialConnConfig
	if conn.ConfigJSON != "" {
		_ = json.Unmarshal([]byte(conn.ConfigJSON), &sc)
	}
	baud := sc.BaudRate
	if baud <= 0 {
		baud = conn.Port
	}
	if baud <= 0 {
		baud = 115200
	}
	if sc.DataBits == 0 {
		sc.DataBits = 8
	}
	if sc.Parity == "" {
		sc.Parity = "none"
	}
	if sc.StopBits == "" {
		sc.StopBits = "1"
	}
	if sc.LineEnding == "" {
		sc.LineEnding = "crlf"
	}

	_ = a.store.TouchConnectionLastUsed(conn.ID)
	return a.serialMgr.Open(serialproto.OpenConfig{
		PortName:   conn.Host,
		BaudRate:   baud,
		DataBits:   sc.DataBits,
		Parity:     sc.Parity,
		StopBits:   sc.StopBits,
		LocalEcho:  sc.LocalEcho,
		LineEnding: sc.LineEnding,
	})
}

func (a *App) WriteSerial(sessionID, data string) error {
	a.vault.Touch()
	return a.serialMgr.Write(sessionID, data)
}

func (a *App) CloseSerial(sessionID string) {
	a.serialMgr.Close(sessionID)
}
