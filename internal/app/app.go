package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	gossh "golang.org/x/crypto/ssh"

	"termik/internal/db"
	"termik/internal/logging"
	ftpproto "termik/internal/protocols/ftp"
	serialproto "termik/internal/protocols/serial"
	sftpproto "termik/internal/protocols/sftp"
	sshproto "termik/internal/protocols/ssh"
	tunnelproto "termik/internal/protocols/tunnel"
	vncproto "termik/internal/protocols/vnc"
	"termik/internal/storage"
	"termik/internal/tray"
	"termik/internal/updater"
	"termik/internal/vault"
	"termik/internal/vaultwarden"
)

var AppVersion = "0.7.1-beta"

type AppInfo struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	DataDir    string `json:"dataDir"`
	DBPath     string `json:"dbPath"`
	IsPortable bool   `json:"isPortable"`
}

type SaveConnectionRequest struct {
	Connection   db.Connection       `json:"connection"`
	Secret       db.ConnectionSecret `json:"secret"`
	UpdateSecret bool                `json:"updateSecret"`
}

type ConnectSSHRequest struct {
	ConnectionID     string `json:"connectionId"`
	OverridePassword string `json:"overridePassword"`
	Cols             int    `json:"cols"`
	Rows             int    `json:"rows"`
	// Quick connect fields (when ConnectionID is empty)
	Host           string      `json:"host"`
	Port           int         `json:"port"`
	Username       string      `json:"username"`
	AuthType       db.AuthType `json:"authType"`
	Password       string      `json:"password"`
	PrivateKey     string      `json:"privateKey"`
	PrivateKeyPath string      `json:"privateKeyPath"`
	Passphrase     string      `json:"passphrase"`
}

type TerminalDataEvent struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

type TerminalClosedEvent struct {
	SessionID string `json:"sessionId"`
	Reason    string `json:"reason"`
}

type App struct {
	ctx           context.Context
	paths         *storage.Paths
	store         *db.Store
	vault         *vault.Vault
	sshMgr        *sshproto.Manager
	sftpMgr       *sftpproto.Manager
	ftpMgr        *ftpproto.Manager
	tunnelMgr     *tunnelproto.Manager
	serialMgr     *serialproto.Manager
	vncMgr        *vncproto.Manager
	vwClient      *vaultwarden.Client
	sessLog       *logging.SessionLogger
	sysTray       *tray.Tray
	forceQuit     atomic.Bool
	scanMu        sync.Mutex
	scanCancel    context.CancelFunc
	updateMu      sync.Mutex
	updatePending *updater.Release
	updateCancel  context.CancelFunc
	updateStop    context.CancelFunc
	updateDone    chan struct{}
}

func New() (*App, error) {
	paths, err := storage.Resolve()
	if err != nil {
		return nil, fmt.Errorf("resolve storage paths: %w", err)
	}
	store, err := db.Open(paths.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	a := &App{
		paths: paths,
		store: store,
	}

	a.vwClient = vaultwarden.NewClient()
	a.sessLog = logging.NewSessionLogger(paths.LogsDir)

	a.vault = vault.New(store, func() {
		a.vwClient.Clear()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "vault:locked", true)
			runtime.EventsEmit(a.ctx, "vaultwarden:status", a.GetVaultwardenStatus())
		}
	})

	a.sshMgr = sshproto.NewManager(store, sshproto.Callbacks{
		OnData: func(sessionID string, dataBase64 string) {
			if a.sessLog.IsRecording(sessionID) {
				if raw, err := base64.StdEncoding.DecodeString(dataBase64); err == nil {
					a.sessLog.Write(sessionID, raw)
				}
			}
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "terminal:data", TerminalDataEvent{
					SessionID: sessionID,
					Data:      dataBase64,
				})
			}
		},
		OnClosed: func(sessionID string, reason string) {
			a.sessLog.Stop(sessionID)
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "terminal:closed", TerminalClosedEvent{
					SessionID: sessionID,
					Reason:    reason,
				})
			}
		},
		OnHostKeyPrompt: func(prompt sshproto.HostKeyPrompt) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "ssh:hostkey", prompt)
			}
		},
	})

	a.sftpMgr = sftpproto.NewManager(func(p sftpproto.TransferProgress) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "transfer:progress", p)
		}
	})

	a.ftpMgr = ftpproto.NewManager(func(p sftpproto.TransferProgress) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "transfer:progress", p)
		}
	})

	a.vncMgr = vncproto.NewManager()

	a.tunnelMgr = tunnelproto.NewManager(
		func(ctx context.Context, sshConnID string) (*gossh.Client, func(), error) {
			return a.dialSSHByConnectionID(ctx, sshConnID, "")
		},
		func(st tunnelproto.RuntimeState) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "tunnel:status", st)
			}
		},
	)

	a.serialMgr = serialproto.NewManager(serialproto.Callbacks{
		OnData: func(sessionID string, dataBase64 string) {
			if a.sessLog.IsRecording(sessionID) {
				if raw, err := base64.StdEncoding.DecodeString(dataBase64); err == nil {
					a.sessLog.Write(sessionID, raw)
				}
			}
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "terminal:data", TerminalDataEvent{
					SessionID: sessionID,
					Data:      dataBase64,
				})
			}
		},
		OnClosed: func(sessionID string, reason string) {
			a.sessLog.Stop(sessionID)
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "terminal:closed", TerminalClosedEvent{
					SessionID: sessionID,
					Reason:    reason,
				})
			}
		},
	})

	return a, nil
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if s, err := a.store.GetAppSettings(); err == nil {
		a.applyWindowTheme(s.Theme)
	}

	// Native OS Drag & Drop file paths forwarded to active SFTP/FTP pane
	runtime.OnFileDrop(ctx, func(x, y int, paths []string) {
		if len(paths) > 0 {
			runtime.EventsEmit(ctx, "files:dropped", paths)
		}
	})

	// Start Windows System Tray
	a.sysTray = tray.Start("Termik", tray.Callbacks{
		OnShow: func() {
			a.ShowWindow()
		},
		OnLock: func() {
			a.vault.Lock()
		},
		OnQuit: func() {
			a.forceQuit.Store(true)
			runtime.Quit(ctx)
		},
		OnUpdate: func() {
			a.ShowWindow()
			runtime.EventsEmit(ctx, "update:open", true)
		},
	})
	updateCtx, cancel := context.WithCancel(ctx)
	a.updateStop = cancel
	a.updateDone = make(chan struct{})
	go func() { defer close(a.updateDone); a.updateScheduler(updateCtx) }()
}

// SingleInstanceID returns a deterministic UUID tied to the active database path,
// preventing duplicate instances on the same vault while allowing separate portable copies.
func (a *App) SingleInstanceID() string {
	norm := strings.ToLower(filepath.Clean(a.paths.DBPath))
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("termik:"+norm)).String()
}

// ShowWindow brings the main Termik window to the foreground (e.g. from tray or second instance launch).
func (a *App) ShowWindow() {
	if a.ctx != nil {
		runtime.WindowShow(a.ctx)
		runtime.WindowUnminimise(a.ctx)
	}
}

func (a *App) BeforeClose(ctx context.Context) bool {
	if a.forceQuit.Load() {
		return false
	}
	if s, err := a.store.GetAppSettings(); err == nil && s.MinimizeToTray {
		runtime.WindowHide(ctx)
		return true
	}
	return false
}

func (a *App) applyWindowTheme(theme string) {
	if a.ctx == nil {
		return
	}
	switch theme {
	case "light":
		runtime.WindowSetLightTheme(a.ctx)
		runtime.WindowSetBackgroundColour(a.ctx, 248, 250, 252, 255)
	case "dark":
		runtime.WindowSetDarkTheme(a.ctx)
		runtime.WindowSetBackgroundColour(a.ctx, 15, 17, 23, 255)
	default:
		runtime.WindowSetSystemDefaultTheme(a.ctx)
	}
}

func (a *App) Shutdown(ctx context.Context) {
	if a.updateStop != nil {
		a.updateStop()
		<-a.updateDone
	}
	a.CancelUpdate()
	a.CancelSubnetScan()
	if a.sysTray != nil {
		a.sysTray.Stop()
	}
	if a.tunnelMgr != nil {
		a.tunnelMgr.StopAll()
	}
	if a.vncMgr != nil {
		a.vncMgr.CloseAll()
	}
	if a.ftpMgr != nil {
		a.ftpMgr.CloseAll()
	}
	if a.sftpMgr != nil {
		a.sftpMgr.CloseAll()
	}
	if a.serialMgr != nil {
		a.serialMgr.CloseAll()
	}
	if a.sshMgr != nil {
		a.sshMgr.CloseAll()
	}
	if a.sessLog != nil {
		a.sessLog.CloseAll()
	}
	if a.vault != nil {
		a.vault.Lock()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
}

// --- App Info & Settings ---

func (a *App) GetAppInfo() AppInfo {
	return AppInfo{
		Name:       "Termik",
		Version:    AppVersion,
		DataDir:    a.paths.DataDir,
		DBPath:     a.paths.DBPath,
		IsPortable: a.paths.IsPortable,
	}
}

func (a *App) GetSettings() (db.AppSettings, error) {
	return a.store.GetAppSettings()
}

func (a *App) SaveSettings(s db.AppSettings) error {
	if err := a.store.SaveAppSettings(s); err != nil {
		return err
	}
	a.applyWindowTheme(s.Theme)
	if a.vault.Status().Initialized {
		_ = a.vault.SetLockTimeout(s.LockTimeoutMin)
	}
	return nil
}

// --- Vault ---

func (a *App) GetVaultStatus() vault.Status {
	return a.vault.Status()
}

func (a *App) SetupVault(masterPassword string, lockTimeoutMin int) error {
	return a.vault.Setup(masterPassword, lockTimeoutMin)
}

func (a *App) UnlockVault(masterPassword string) error {
	return a.vault.Unlock(masterPassword)
}

func (a *App) LockVault() {
	a.vault.Lock()
}

func (a *App) TouchVault() {
	a.vault.Touch()
}

func (a *App) ChangeMasterPassword(oldPassword, newPassword string) error {
	return a.vault.ChangeMasterPassword(oldPassword, newPassword)
}

// --- Folders ---

func (a *App) ListFolders() ([]db.Folder, error) {
	return a.store.ListFolders()
}

func (a *App) SaveFolder(f db.Folder) (db.Folder, error) {
	if f.Name == "" {
		return f, errors.New("укажите название папки")
	}
	if f.ID == "" {
		f.ID = uuid.NewString()
		f.IsExpanded = true
	}
	if f.ParentID == f.ID {
		f.ParentID = ""
	}
	if err := a.store.SaveFolder(&f); err != nil {
		return f, err
	}
	return f, nil
}

func (a *App) SetFolderExpanded(id string, expanded bool) error {
	return a.store.SetFolderExpanded(id, expanded)
}

func (a *App) DeleteFolder(id string) error {
	return a.store.DeleteFolder(id)
}

// --- Connections ---

func (a *App) ListConnections() ([]db.Connection, error) {
	return a.store.ListConnections()
}

func (a *App) SaveConnection(req SaveConnectionRequest) (db.Connection, error) {
	c := req.Connection
	if c.Name == "" {
		return c, errors.New("укажите название подключения")
	}
	if c.Protocol == "" {
		c.Protocol = db.ProtocolSSH
	}
	if c.CredentialMode == "" {
		c.CredentialMode = db.CredentialLocal
	}
	if c.AuthType == "" {
		c.AuthType = db.AuthPassword
	}
	if c.ID == "" {
		c.ID = uuid.NewString()
	} else {
		// Preserve existing encrypted secret when not updating secrets
		if existing, err := a.store.GetConnection(c.ID); err == nil {
			c.SecretEncrypted = existing.SecretEncrypted
			c.LastConnectedAt = existing.LastConnectedAt
			c.CreatedAt = existing.CreatedAt
		}
	}

	if req.UpdateSecret {
		hasAny := req.Secret.Password != "" || req.Secret.PrivateKey != "" || req.Secret.PrivateKeyPath != "" || req.Secret.Passphrase != ""
		if hasAny {
			if !a.vault.IsUnlocked() {
				return c, vault.ErrLocked
			}
			raw, err := json.Marshal(req.Secret)
			if err != nil {
				return c, err
			}
			enc, err := a.vault.Encrypt(raw)
			if err != nil {
				return c, err
			}
			c.SecretEncrypted = enc
		} else {
			c.SecretEncrypted = nil
		}
	}

	c.HasSecret = len(c.SecretEncrypted) > 0
	if err := a.store.SaveConnection(&c); err != nil {
		return c, err
	}
	return c, nil
}

func (a *App) GetConnectionSecret(id string) (db.ConnectionSecret, error) {
	var sec db.ConnectionSecret
	if !a.vault.IsUnlocked() {
		return sec, vault.ErrLocked
	}
	c, err := a.store.GetConnection(id)
	if err != nil {
		return sec, err
	}
	if len(c.SecretEncrypted) == 0 {
		return sec, nil
	}
	raw, err := a.vault.Decrypt(c.SecretEncrypted)
	if err != nil {
		return sec, err
	}
	if err := json.Unmarshal(raw, &sec); err != nil {
		return sec, err
	}
	return sec, nil
}

func (a *App) UpdateConnectionComment(id, comment string) error {
	return a.store.UpdateConnectionComment(id, comment)
}

func (a *App) MoveConnection(id, folderID string) error {
	return a.store.UpdateConnectionFolder(id, folderID)
}

func (a *App) DuplicateConnection(id string) (db.Connection, error) {
	orig, err := a.store.GetConnection(id)
	if err != nil {
		return db.Connection{}, err
	}
	dup := *orig
	dup.ID = uuid.NewString()
	dup.Name = orig.Name + " (копия)"
	dup.LastConnectedAt = nil
	if err := a.store.SaveConnection(&dup); err != nil {
		return db.Connection{}, err
	}
	return dup, nil
}

func (a *App) DeleteConnection(id string) error {
	return a.store.DeleteConnection(id)
}

func (a *App) BrowsePrivateKeyFile() (string, error) {
	if a.ctx == nil {
		return "", errors.New("контекст приложения не готов")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файл приватного SSH-ключа",
		Filters: []runtime.FileFilter{
			{DisplayName: "SSH-ключи (*.pem, *.key, *.ppk, id_*)", Pattern: "*.pem;*.key;*.ppk;id_*;*"},
			{DisplayName: "Все файлы (*.*)", Pattern: "*.*"},
		},
	})
}

// --- Known Hosts ---

func (a *App) ListKnownHosts() ([]db.KnownHost, error) {
	return a.store.ListKnownHosts()
}

func (a *App) DeleteKnownHost(hostPort string) error {
	return a.store.DeleteKnownHost(hostPort)
}

// --- SSH Sessions ---

func (a *App) ConnectSSH(req ConnectSSHRequest) (string, error) {
	settings, _ := a.store.GetAppSettings()
	keepAlive := settings.KeepAliveSec
	if keepAlive <= 0 {
		keepAlive = 30
	}

	var cfg sshproto.ConnectConfig
	cfg.Cols = req.Cols
	cfg.Rows = req.Rows
	cfg.KeepAliveSec = keepAlive

	if req.ConnectionID == "" {
		// Quick connect
		cfg.Host = req.Host
		cfg.Port = req.Port
		cfg.Username = req.Username
		cfg.AuthType = req.AuthType
		cfg.Password = req.Password
		cfg.PrivateKey = req.PrivateKey
		cfg.PrivateKeyPath = req.PrivateKeyPath
		cfg.Passphrase = req.Passphrase
	} else {
		conn, err := a.store.GetConnection(req.ConnectionID)
		if err != nil {
			return "", fmt.Errorf("подключение не найдено: %w", err)
		}
		user, authType, sec, err := a.resolveCredentials(conn, req.OverridePassword)
		if err != nil {
			return "", err
		}
		chain, err := a.resolveJumpChain(conn.JumpConnectionID, map[string]bool{conn.ID: true}, 0)
		if err != nil {
			return "", err
		}

		cfg.Host = conn.Host
		cfg.Port = conn.Port
		cfg.Username = user
		cfg.AuthType = authType
		cfg.Password = sec.Password
		cfg.PrivateKey = sec.PrivateKey
		cfg.PrivateKeyPath = sec.PrivateKeyPath
		cfg.Passphrase = sec.Passphrase
		cfg.JumpChain = chain

		_ = a.store.TouchConnectionLastUsed(conn.ID)
	}

	return a.sshMgr.Connect(a.ctx, cfg)
}

func (a *App) resolveSecret(conn *db.Connection, overridePassword string) (db.ConnectionSecret, error) {
	var sec db.ConnectionSecret
	if len(conn.SecretEncrypted) > 0 {
		if !a.vault.IsUnlocked() {
			return sec, vault.ErrLocked
		}
		raw, err := a.vault.Decrypt(conn.SecretEncrypted)
		if err != nil {
			return sec, fmt.Errorf("не удалось расшифровать секрет: %w", err)
		}
		if err := json.Unmarshal(raw, &sec); err != nil {
			return sec, err
		}
	}
	if overridePassword != "" {
		sec.Password = overridePassword
	}
	return sec, nil
}

func (a *App) resolveJumpChain(jumpID string, visited map[string]bool, depth int) ([]sshproto.JumpHop, error) {
	if jumpID == "" {
		return nil, nil
	}
	if depth >= 5 {
		return nil, errors.New("превышена максимальная глубина цепочки ProxyJump (5)")
	}
	if visited[jumpID] {
		return nil, errors.New("обнаружен цикл в настройках ProxyJump")
	}
	visited[jumpID] = true

	jc, err := a.store.GetConnection(jumpID)
	if err != nil {
		return nil, fmt.Errorf("jump-хост не найден: %w", err)
	}
	user, authType, sec, err := a.resolveCredentials(jc, "")
	if err != nil {
		return nil, fmt.Errorf("jump-хост %s: %w", jc.Name, err)
	}

	outer, err := a.resolveJumpChain(jc.JumpConnectionID, visited, depth+1)
	if err != nil {
		return nil, err
	}
	hop := sshproto.JumpHop{
		Host:           jc.Host,
		Port:           jc.Port,
		Username:       user,
		AuthType:       authType,
		Password:       sec.Password,
		PrivateKey:     sec.PrivateKey,
		PrivateKeyPath: sec.PrivateKeyPath,
		Passphrase:     sec.Passphrase,
	}
	return append(outer, hop), nil
}

func (a *App) RespondHostKey(requestID string, trust bool) {
	a.sshMgr.RespondHostKey(requestID, trust)
}

func (a *App) WriteSSH(sessionID, data string) error {
	a.vault.Touch()
	return a.sshMgr.Write(sessionID, data)
}

func (a *App) ResizeSSH(sessionID string, cols, rows int) error {
	return a.sshMgr.Resize(sessionID, cols, rows)
}

func (a *App) CloseSSH(sessionID string) {
	a.sshMgr.Close(sessionID)
}
