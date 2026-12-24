package vaultwarden

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// AuthConfig holds encrypted-at-rest Vaultwarden credentials (stored in vaultwarden_config.auth_encrypted).
type AuthConfig struct {
	ServerURL      string `json:"serverUrl"`
	Mode           string `json:"mode"` // "api_key" | "password"
	Email          string `json:"email"`
	ClientID       string `json:"clientId,omitempty"`
	ClientSecret   string `json:"clientSecret,omitempty"`
	MasterPassword string `json:"masterPassword"`
	TwoFactorCode  string `json:"twoFactorCode,omitempty"`
	SkipTLSVerify  bool   `json:"skipTlsVerify"`
	DeviceID       string `json:"deviceId"`
}

// ItemSummary is safe to send to frontend for selecting a Vaultwarden entry.
type ItemSummary struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Username         string              `json:"username"`
	URI              string              `json:"uri"`
	ItemType         int                 `json:"itemType"` // 1=Login, 2=Note, 5=SSH Key
	HasPassword      bool                `json:"hasPassword"`
	HasSSHKey        bool                `json:"hasSshKey"`
	OrganizationID   string              `json:"organizationId"`
	OrganizationName string              `json:"organizationName"`
	Collections      []CollectionSummary `json:"collections"`
}

type CollectionSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DecryptedItem stays strictly in Go memory and is never persisted to disk.
type DecryptedItem struct {
	ItemSummary
	Password   string
	PrivateKey string
	Passphrase string
	Notes      string
}

type Status struct {
	Configured    bool       `json:"configured"`
	Connected     bool       `json:"connected"`
	ServerURL     string     `json:"serverUrl"`
	Mode          string     `json:"mode"`
	Email         string     `json:"email"`
	SkipTLSVerify bool       `json:"skipTlsVerify"`
	ItemCount     int        `json:"itemCount"`
	LastSyncAt    *time.Time `json:"lastSyncAt"`
	LastError     string     `json:"lastError,omitempty"`
}

type Client struct {
	mu         sync.RWMutex
	items      map[string]DecryptedItem
	lastSyncAt *time.Time
	lastError  string
	connected  bool
}

func NewClient() *Client {
	return &Client{
		items: make(map[string]DecryptedItem),
	}
}

func (c *Client) Clear() {
	c.mu.Lock()
	c.items = make(map[string]DecryptedItem)
	c.connected = false
	c.lastError = ""
	c.mu.Unlock()
}

func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

func (c *Client) ItemCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

func (c *Client) LastSync() (*time.Time, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastSyncAt, c.lastError
}

func (c *Client) ListSummaries() []ItemSummary {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]ItemSummary, 0, len(c.items))
	for _, it := range c.items {
		out = append(out, it.ItemSummary)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func (c *Client) GetItem(id string) (DecryptedItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	it, ok := c.items[id]
	return it, ok
}

func resolveEndpoints(serverURL string) (identityBase, apiBase string) {
	base := strings.TrimRight(strings.TrimSpace(serverURL), "/")
	lower := strings.ToLower(base)
	if lower == "https://vault.bitwarden.com" || lower == "https://bitwarden.com" {
		return "https://identity.bitwarden.com", "https://api.bitwarden.com"
	}
	if lower == "https://vault.bitwarden.eu" || lower == "https://bitwarden.eu" {
		return "https://identity.bitwarden.eu", "https://api.bitwarden.eu"
	}
	return base + "/identity", base + "/api"
}

type preloginResp struct {
	KDF            int `json:"kdf"`
	KDFIterations  int `json:"kdfIterations"`
	KDFMemory      int `json:"kdfMemory"`
	KDFParallelism int `json:"kdfParallelism"`
}

type tokenResp struct {
	AccessToken      string `json:"access_token"`
	Key              string `json:"Key"`
	KDF              int    `json:"Kdf"`
	KDFIterations    int    `json:"KdfIterations"`
	KDFMemory        int    `json:"KdfMemory"`
	KDFParallelism   int    `json:"KdfParallelism"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type syncResp struct {
	Profile struct {
		Email         string `json:"email"`
		Key           string `json:"key"`
		PrivateKey    string `json:"privateKey"`
		Organizations []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Key  string `json:"key"`
		} `json:"organizations"`
	} `json:"profile"`
	Collections []struct {
		ID             string `json:"id"`
		OrganizationID string `json:"organizationId"`
		Name           string `json:"name"`
	} `json:"collections"`
	Ciphers []struct {
		ID             string   `json:"id"`
		OrganizationID string   `json:"organizationId"`
		CollectionIDs  []string `json:"collectionIds"`
		Type           int      `json:"type"`
		Name           string   `json:"name"`
		Notes          string   `json:"notes"`
		DeletedDate    *string  `json:"deletedDate"`
		Login          *struct {
			Username string `json:"username"`
			Password string `json:"password"`
			URIs     []struct {
				URI string `json:"uri"`
			} `json:"uris"`
		} `json:"login"`
		SSHKey *struct {
			PrivateKey     string `json:"privateKey"`
			PublicKey      string `json:"publicKey"`
			KeyFingerprint string `json:"keyFingerprint"`
		} `json:"sshKey"`
		Fields []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
			Type  int    `json:"type"`
		} `json:"fields"`
	} `json:"ciphers"`
}

// Sync authenticates against Vaultwarden/Bitwarden, downloads /api/sync, and decrypts items into memory.
func (c *Client) Sync(ctx context.Context, cfg AuthConfig) (int, error) {
	if strings.TrimSpace(cfg.ServerURL) == "" {
		return 0, errors.New("укажите URL сервера Vaultwarden / Bitwarden")
	}
	if strings.TrimSpace(cfg.MasterPassword) == "" {
		return 0, errors.New("укажите мастер-пароль Vaultwarden / Bitwarden для расшифровки сейфа")
	}

	identityBase, apiBase := resolveEndpoints(cfg.ServerURL)
	httpClient := &http.Client{
		Timeout: 25 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.SkipTLSVerify},
		},
	}

	deviceID := cfg.DeviceID
	if deviceID == "" {
		deviceID = "termik-desktop-client"
	}

	// 1. Prelogin (to know KDF parameters if email is provided)
	kdfType, kdfIter, kdfMem, kdfPar := KDFPBKDF2, 600000, 64, 4
	if strings.TrimSpace(cfg.Email) != "" {
		if pl, err := fetchPrelogin(ctx, httpClient, identityBase, cfg.Email); err == nil {
			kdfType = pl.KDF
			kdfIter = pl.KDFIterations
			kdfMem = pl.KDFMemory
			kdfPar = pl.KDFParallelism
		}
	}

	// 2. Request OAuth token
	form := url.Values{}
	if cfg.Mode == "password" {
		if strings.TrimSpace(cfg.Email) == "" {
			return 0, errors.New("укажите email аккаунта Vaultwarden / Bitwarden")
		}
		masterKey, err := DeriveMasterKey(cfg.MasterPassword, cfg.Email, kdfType, kdfIter, kdfMem, kdfPar)
		if err != nil {
			return 0, err
		}
		form.Set("grant_type", "password")
		form.Set("username", strings.TrimSpace(cfg.Email))
		form.Set("password", DeriveMasterPasswordHash(masterKey, cfg.MasterPassword))
		form.Set("scope", "api offline_access")
		form.Set("client_id", "desktop")
		form.Set("deviceType", "6")
		form.Set("deviceIdentifier", deviceID)
		form.Set("deviceName", "Termik")
		if strings.TrimSpace(cfg.TwoFactorCode) != "" {
			form.Set("twoFactorToken", strings.TrimSpace(cfg.TwoFactorCode))
			form.Set("twoFactorProvider", "0")
			form.Set("twoFactorRemember", "1")
		}
	} else {
		if strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.ClientSecret) == "" {
			return 0, errors.New("укажите Client ID и Client Secret (ключи API Vaultwarden / Bitwarden)")
		}
		form.Set("grant_type", "client_credentials")
		form.Set("scope", "api")
		form.Set("client_id", strings.TrimSpace(cfg.ClientID))
		form.Set("client_secret", strings.TrimSpace(cfg.ClientSecret))
		form.Set("device_type", "21")
		form.Set("device_identifier", deviceID)
		form.Set("device_name", "Termik")
	}

	tokReq, err := http.NewRequestWithContext(ctx, http.MethodPost, identityBase+"/connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	tokHTTPResp, err := httpClient.Do(tokReq)
	if err != nil {
		c.setError(fmt.Sprintf("ошибка сети при подключении к Vaultwarden / Bitwarden: %v", err))
		return 0, fmt.Errorf("ошибка подключения к Vaultwarden / Bitwarden: %w", err)
	}
	defer tokHTTPResp.Body.Close()

	tokBody, _ := io.ReadAll(tokHTTPResp.Body)
	var tok tokenResp
	_ = json.Unmarshal(tokBody, &tok)
	if tokHTTPResp.StatusCode != http.StatusOK || tok.AccessToken == "" {
		msg := tok.ErrorDescription
		if msg == "" {
			msg = tok.Error
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", tokHTTPResp.StatusCode)
		}
		errMsg := fmt.Sprintf("авторизация Vaultwarden / Bitwarden отклонена: %s", msg)
		c.setError(errMsg)
		return 0, errors.New(errMsg)
	}

	if tok.KDFIterations > 0 {
		kdfType = tok.KDF
		kdfIter = tok.KDFIterations
		if tok.KDFMemory > 0 {
			kdfMem = tok.KDFMemory
		}
		if tok.KDFParallelism > 0 {
			kdfPar = tok.KDFParallelism
		}
	}

	// 3. Download /api/sync
	syncReq, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+"/sync?excludeDomains=true", nil)
	if err != nil {
		return 0, err
	}
	syncReq.Header.Set("Authorization", "Bearer "+tok.AccessToken)

	syncHTTPResp, err := httpClient.Do(syncReq)
	if err != nil {
		c.setError(err.Error())
		return 0, fmt.Errorf("ошибка запроса /api/sync: %w", err)
	}
	defer syncHTTPResp.Body.Close()

	if syncHTTPResp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("ошибка /api/sync: HTTP %d", syncHTTPResp.StatusCode)
		c.setError(errMsg)
		return 0, errors.New(errMsg)
	}

	var sr syncResp
	if err := json.NewDecoder(syncHTTPResp.Body).Decode(&sr); err != nil {
		c.setError(err.Error())
		return 0, fmt.Errorf("ошибка разбора ответа /api/sync: %w", err)
	}

	email := strings.TrimSpace(cfg.Email)
	if email == "" {
		email = sr.Profile.Email
	}
	if email == "" {
		return 0, errors.New("не удалось определить email аккаунта для расшифровки сейфа")
	}

	// Re-fetch prelogin if we didn't have email earlier
	if cfg.Email == "" && tok.KDFIterations == 0 {
		if pl, err := fetchPrelogin(ctx, httpClient, identityBase, email); err == nil {
			kdfType = pl.KDF
			kdfIter = pl.KDFIterations
			kdfMem = pl.KDFMemory
			kdfPar = pl.KDFParallelism
		}
	}

	// 4. Derive master key -> stretch -> decrypt symmetric vault key
	masterKey, err := DeriveMasterKey(cfg.MasterPassword, email, kdfType, kdfIter, kdfMem, kdfPar)
	if err != nil {
		return 0, err
	}
	stretched, err := StretchMasterKey(masterKey)
	if err != nil {
		return 0, err
	}

	protectedKey := sr.Profile.Key
	if protectedKey == "" {
		protectedKey = tok.Key
	}
	rawSymKey, err := DecryptCipherString(protectedKey, stretched)
	if err != nil {
		errMsg := fmt.Sprintf("не удалось расшифровать ключ сейфа Vaultwarden / Bitwarden (проверьте мастер-пароль и email): %v", err)
		c.setError(errMsg)
		return 0, errors.New(errMsg)
	}
	if len(rawSymKey) != 64 {
		return 0, fmt.Errorf("неожиданная длина ключа сейфа Vaultwarden / Bitwarden: %d", len(rawSymKey))
	}
	vaultKey := SymmetricKey{
		EncKey: rawSymKey[:32],
		MacKey: rawSymKey[32:64],
	}

	// Optional: decrypt organization keys via profile RSA private key
	orgKeys := make(map[string]SymmetricKey)
	if sr.Profile.PrivateKey != "" && len(sr.Profile.Organizations) > 0 {
		if privDER, err := DecryptCipherString(sr.Profile.PrivateKey, vaultKey); err == nil {
			if rsaPriv, err := ParsePKCS8RSAPrivateKey(privDER); err == nil {
				for _, org := range sr.Profile.Organizations {
					if org.Key != "" {
						if okKey, err := DecryptOrgKey(org.Key, rsaPriv); err == nil {
							orgKeys[org.ID] = okKey
						}
					}
				}
			}
		}
	}

	orgNames := make(map[string]string, len(sr.Profile.Organizations))
	for _, org := range sr.Profile.Organizations {
		orgNames[org.ID] = org.Name
	}
	collectionNames := make(map[string]CollectionSummary, len(sr.Collections))
	for _, collection := range sr.Collections {
		key, ok := orgKeys[collection.OrganizationID]
		if !ok {
			continue
		}
		name := DecryptString(collection.Name, key)
		if name != "" {
			collectionNames[collection.ID] = CollectionSummary{ID: collection.ID, Name: name}
		}
	}

	// 5. Decrypt ciphers (Login=1, SecureNote=2, SSHKey=5)
	decrypted := make(map[string]DecryptedItem)
	for _, cp := range sr.Ciphers {
		if cp.DeletedDate != nil && *cp.DeletedDate != "" {
			continue
		}
		if cp.Type != 1 && cp.Type != 2 && cp.Type != 5 {
			continue
		}

		itemKey := vaultKey
		if cp.OrganizationID != "" {
			okKey, ok := orgKeys[cp.OrganizationID]
			if !ok {
				continue
			}
			itemKey = okKey
		}

		name := DecryptString(cp.Name, itemKey)
		if name == "" {
			continue
		}
		collections := make([]CollectionSummary, 0, len(cp.CollectionIDs))
		for _, id := range cp.CollectionIDs {
			if collection, ok := collectionNames[id]; ok {
				collections = append(collections, collection)
			}
		}
		notes := DecryptString(cp.Notes, itemKey)

		var username, password, uri, privKey, passphrase string
		if cp.Login != nil {
			username = DecryptString(cp.Login.Username, itemKey)
			password = DecryptString(cp.Login.Password, itemKey)
			if len(cp.Login.URIs) > 0 {
				uri = DecryptString(cp.Login.URIs[0].URI, itemKey)
			}
		}
		if cp.SSHKey != nil {
			privKey = DecryptString(cp.SSHKey.PrivateKey, itemKey)
		}

		// Check custom fields for ssh_key / private_key / passphrase / username
		for _, f := range cp.Fields {
			fName := strings.ToLower(strings.TrimSpace(DecryptString(f.Name, itemKey)))
			fVal := DecryptString(f.Value, itemKey)
			switch fName {
			case "ssh_key", "private_key", "privatekey", "ssh-key":
				if privKey == "" {
					privKey = fVal
				}
			case "passphrase", "key_passphrase":
				if passphrase == "" {
					passphrase = fVal
				}
			case "username", "user", "login":
				if username == "" {
					username = fVal
				}
			}
		}

		// Also detect PEM private key pasted into notes
		if privKey == "" && strings.Contains(notes, "BEGIN ") && strings.Contains(notes, "PRIVATE KEY") {
			privKey = notes
		}

		decrypted[cp.ID] = DecryptedItem{
			ItemSummary: ItemSummary{
				ID:               cp.ID,
				Name:             name,
				Username:         username,
				URI:              uri,
				ItemType:         cp.Type,
				HasPassword:      password != "",
				HasSSHKey:        privKey != "",
				OrganizationID:   cp.OrganizationID,
				OrganizationName: orgNames[cp.OrganizationID],
				Collections:      collections,
			},
			Password:   password,
			PrivateKey: privKey,
			Passphrase: passphrase,
			Notes:      notes,
		}
	}

	now := time.Now().UTC()
	c.mu.Lock()
	c.items = decrypted
	c.lastSyncAt = &now
	c.lastError = ""
	c.connected = true
	c.mu.Unlock()

	return len(decrypted), nil
}

func (c *Client) setError(msg string) {
	c.mu.Lock()
	c.lastError = msg
	c.mu.Unlock()
}

func fetchPrelogin(ctx context.Context, hc *http.Client, identityBase, email string) (*preloginResp, error) {
	body, _ := json.Marshal(map[string]string{"email": strings.TrimSpace(email)})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, identityBase+"/accounts/prelogin", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prelogin HTTP %d", resp.StatusCode)
	}
	var out preloginResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Keep unused import check clean if rsa is used
var _ *rsa.PrivateKey
