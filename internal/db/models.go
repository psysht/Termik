package db

import (
	"encoding/json"
	"time"
)

type Protocol string

const (
	ProtocolSSH    Protocol = "ssh"
	ProtocolSFTP   Protocol = "sftp"
	ProtocolFTP    Protocol = "ftp"
	ProtocolVNC    Protocol = "vnc"
	ProtocolRDP    Protocol = "rdp"
	ProtocolSerial Protocol = "serial"
	ProtocolWeb    Protocol = "web"
)

type CredentialMode string

const (
	CredentialLocal       CredentialMode = "local"
	CredentialModeProfile CredentialMode = "profile"
	CredentialBitwarden   CredentialMode = "bitwarden"
	CredentialAsk         CredentialMode = "ask"
)

type AuthType string

const (
	AuthPassword AuthType = "password"
	AuthKey      AuthType = "key"
	AuthKeyFile  AuthType = "key_file"
)

type VaultMeta struct {
	ID             int       `json:"id"`
	KDFSalt        []byte    `json:"-"`
	KDFTime        uint32    `json:"kdfTime"`
	KDFMemory      uint32    `json:"kdfMemory"`
	KDFThreads     uint8     `json:"kdfThreads"`
	EncryptedDEK   []byte    `json:"-"`
	CheckCipher    []byte    `json:"-"`
	LockTimeoutMin int       `json:"lockTimeoutMin"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Folder struct {
	ID         string    `json:"id"`
	ParentID   string    `json:"parentId"`
	Name       string    `json:"name"`
	Color      string    `json:"color"`
	SortOrder  int       `json:"sortOrder"`
	IsExpanded bool      `json:"isExpanded"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// ConnectionSecret is serialized to JSON and encrypted with AES-256-GCM before storage.
type ConnectionSecret struct {
	Password       string `json:"password,omitempty"`
	PrivateKey     string `json:"privateKey,omitempty"`
	PrivateKeyPath string `json:"privateKeyPath,omitempty"`
	Passphrase     string `json:"passphrase,omitempty"`
}

type Connection struct {
	ID                  string         `json:"id"`
	FolderID            string         `json:"folderId"`
	Name                string         `json:"name"`
	Protocol            Protocol       `json:"protocol"`
	Host                string         `json:"host"`
	Port                int            `json:"port"`
	ConfigJSON          string         `json:"configJson"`
	CredentialMode      CredentialMode `json:"credentialMode"`
	CredentialProfileID string         `json:"credentialProfileId"`
	Username            string         `json:"username"`
	AuthType            AuthType       `json:"authType"`
	SecretEncrypted     []byte         `json:"-"`
	HasSecret           bool           `json:"hasSecret"`
	BitwardenItemID     string         `json:"bitwardenItemId"`
	JumpConnectionID    string         `json:"jumpConnectionId"`
	Comment             string         `json:"comment"`
	Tags                []string       `json:"tags"`
	Color               string         `json:"color"`
	IsFavorite          bool           `json:"isFavorite"`
	LastConnectedAt     *time.Time     `json:"lastConnectedAt"`
	SortOrder           int            `json:"sortOrder"`
	CreatedAt           time.Time      `json:"createdAt"`
	UpdatedAt           time.Time      `json:"updatedAt"`
}

// UnmarshalJSON accepts exports created before the Bitwarden naming migration.
func (c *Connection) UnmarshalJSON(data []byte) error {
	type alias Connection
	var payload struct {
		*alias
		LegacyItemID string `json:"vaultwardenItemId"`
	}
	payload.alias = (*alias)(c)
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	if c.BitwardenItemID == "" {
		c.BitwardenItemID = payload.LegacyItemID
	}
	if c.CredentialMode == "vaultwarden" {
		c.CredentialMode = CredentialBitwarden
	}
	return nil
}

type KnownHost struct {
	HostPort     string    `json:"hostPort"`
	KeyType      string    `json:"keyType"`
	Fingerprint  string    `json:"fingerprint"`
	PublicKeyB64 string    `json:"publicKeyB64"`
	FirstSeenAt  time.Time `json:"firstSeenAt"`
	LastSeenAt   time.Time `json:"lastSeenAt"`
}

type TunnelType string

const (
	TunnelLocal   TunnelType = "local"
	TunnelRemote  TunnelType = "remote"
	TunnelDynamic TunnelType = "dynamic"
)

type Tunnel struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	SSHConnectionID string     `json:"sshConnectionId"`
	TunnelType      TunnelType `json:"tunnelType"`
	LocalHost       string     `json:"localHost"`
	LocalPort       int        `json:"localPort"`
	RemoteHost      string     `json:"remoteHost"`
	RemotePort      int        `json:"remotePort"`
	AutoStart       bool       `json:"autoStart"`
	Comment         string     `json:"comment"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type CredentialProfile struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	SourceType      string    `json:"sourceType"` // "local" | "bitwarden"
	Username        string    `json:"username"`
	AuthType        AuthType  `json:"authType"`
	SecretEncrypted []byte    `json:"-"`
	HasSecret       bool      `json:"hasSecret"`
	BitwardenItemID string    `json:"bitwardenItemId"`
	Comment         string    `json:"comment"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type BitwardenConfigRecord struct {
	ServerURL     string     `json:"serverUrl"`
	Mode          string     `json:"mode"` // "api_key" | "password"
	AuthEncrypted []byte     `json:"-"`
	HasAuth       bool       `json:"hasAuth"`
	LastSyncAt    *time.Time `json:"lastSyncAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type Snippet struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Command   string    `json:"command"`
	Folder    string    `json:"folder"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AppSettings struct {
	Theme                string `json:"theme"`         // "system" | "dark" | "light"
	TerminalTheme        string `json:"terminalTheme"` // "auto" | "oneDark" | "dracula" | "nord" | "light"
	TerminalFontFamily   string `json:"terminalFontFamily"`
	TerminalFontSize     int    `json:"terminalFontSize"`
	CopyOnSelect         bool   `json:"copyOnSelect"`
	RightClickPaste      bool   `json:"rightClickPaste"`
	KeepAliveSec         int    `json:"keepAliveSec"`
	LockTimeoutMin       int    `json:"lockTimeoutMin"`
	SidebarWidth         int    `json:"sidebarWidth"`
	MinimizeToTray       bool   `json:"minimizeToTray"`
	AutoUpdateCheck      bool   `json:"autoUpdateCheck"`
	RDPSigningThumbprint string `json:"rdpSigningThumbprint"`
}

func DefaultAppSettings() AppSettings {
	return AppSettings{
		Theme:              "system",
		TerminalTheme:      "auto",
		TerminalFontFamily: "JetBrains Mono, Cascadia Code, Consolas, monospace",
		TerminalFontSize:   14,
		CopyOnSelect:       true,
		RightClickPaste:    true,
		KeepAliveSec:       30,
		LockTimeoutMin:     15,
		SidebarWidth:       292,
		MinimizeToTray:     true,
	}
}
