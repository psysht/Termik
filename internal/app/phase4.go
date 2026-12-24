package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termik/internal/bitwarden"
	"termik/internal/db"
	"termik/internal/vault"
)

type SaveProfileRequest struct {
	Profile      db.CredentialProfile `json:"profile"`
	Secret       db.ConnectionSecret  `json:"secret"`
	UpdateSecret bool                 `json:"updateSecret"`
}

type BitwardenConnectRequest struct {
	ServerURL      string `json:"serverUrl"`
	Mode           string `json:"mode"` // "api_key" | "password"
	Email          string `json:"email"`
	ClientID       string `json:"clientId"`
	ClientSecret   string `json:"clientSecret"`
	MasterPassword string `json:"masterPassword"`
	TwoFactorCode  string `json:"twoFactorCode"`
	SkipTLSVerify  bool   `json:"skipTlsVerify"`
}

// resolveCredentials resolves username, authType, and secrets from local vault, shared profile, Bitwarden, or runtime override.
func (a *App) resolveCredentials(conn *db.Connection, overridePassword string) (string, db.AuthType, db.ConnectionSecret, error) {
	switch conn.CredentialMode {
	case db.CredentialModeProfile:
		if conn.CredentialProfileID == "" {
			return "", "", db.ConnectionSecret{}, errors.New("не выбран общий профиль учётных данных")
		}
		prof, err := a.store.GetCredentialProfile(conn.CredentialProfileID)
		if err != nil {
			return "", "", db.ConnectionSecret{}, fmt.Errorf("профиль учётных данных не найден: %w", err)
		}
		if prof.SourceType == "bitwarden" {
			user, authType, sec, err := a.resolveFromBitwarden(prof.BitwardenItemID, prof.Username)
			if err != nil {
				return "", "", sec, err
			}
			if user == "" {
				user = conn.Username
			}
			return user, authType, sec, nil
		}

		var sec db.ConnectionSecret
		if len(prof.SecretEncrypted) > 0 {
			if !a.vault.IsUnlocked() {
				return "", "", sec, vault.ErrLocked
			}
			raw, err := a.vault.Decrypt(prof.SecretEncrypted)
			if err != nil {
				return "", "", sec, fmt.Errorf("не удалось расшифровать профиль «%s»: %w", prof.Name, err)
			}
			if err := json.Unmarshal(raw, &sec); err != nil {
				return "", "", sec, err
			}
		}
		user := prof.Username
		if user == "" {
			user = conn.Username
		}
		if overridePassword != "" {
			sec.Password = overridePassword
		}
		return user, prof.AuthType, sec, nil

	case db.CredentialBitwarden:
		return a.resolveFromBitwarden(conn.BitwardenItemID, conn.Username)

	default:
		sec, err := a.resolveSecret(conn, overridePassword)
		return conn.Username, conn.AuthType, sec, err
	}
}

func (a *App) resolveFromBitwarden(itemID, fallbackUser string) (string, db.AuthType, db.ConnectionSecret, error) {
	var sec db.ConnectionSecret
	if itemID == "" {
		return "", "", sec, errors.New("не выбрана запись Vaultwarden / Bitwarden для подключения")
	}
	if !a.bwClient.IsConnected() {
		if _, err := a.SyncBitwarden(); err != nil {
			return "", "", sec, fmt.Errorf("Vaultwarden / Bitwarden не синхронизирован: %w", err)
		}
	}
	item, ok := a.bwClient.GetItem(itemID)
	if !ok {
		// Try one refresh in case the item was newly added
		if _, err := a.SyncBitwarden(); err == nil {
			item, ok = a.bwClient.GetItem(itemID)
		}
	}
	if !ok {
		return "", "", sec, errors.New("запись Vaultwarden / Bitwarden не найдена (возможно, была удалена или изменена)")
	}

	user := fallbackUser
	if user == "" {
		user = item.Username
	}
	sec.Password = item.Password
	sec.PrivateKey = item.PrivateKey
	sec.Passphrase = item.Passphrase

	authType := db.AuthPassword
	if item.PrivateKey != "" {
		authType = db.AuthKey
	}
	return user, authType, sec, nil
}

// --- Credential Profiles ---

func (a *App) ListCredentialProfiles() ([]db.CredentialProfile, error) {
	return a.store.ListCredentialProfiles()
}

func (a *App) SaveCredentialProfile(req SaveProfileRequest) (db.CredentialProfile, error) {
	p := req.Profile
	if strings.TrimSpace(p.Name) == "" {
		return p, errors.New("укажите название профиля")
	}
	if p.SourceType == "" {
		p.SourceType = "local"
	}
	if p.AuthType == "" {
		p.AuthType = db.AuthPassword
	}
	if p.ID == "" {
		p.ID = uuid.NewString()
	} else {
		if existing, err := a.store.GetCredentialProfile(p.ID); err == nil {
			p.SecretEncrypted = existing.SecretEncrypted
			p.CreatedAt = existing.CreatedAt
		}
	}

	if p.SourceType == "local" && req.UpdateSecret {
		hasAny := req.Secret.Password != "" || req.Secret.PrivateKey != "" || req.Secret.PrivateKeyPath != "" || req.Secret.Passphrase != ""
		if hasAny {
			if !a.vault.IsUnlocked() {
				return p, vault.ErrLocked
			}
			raw, err := json.Marshal(req.Secret)
			if err != nil {
				return p, err
			}
			enc, err := a.vault.Encrypt(raw)
			if err != nil {
				return p, err
			}
			p.SecretEncrypted = enc
		} else {
			p.SecretEncrypted = nil
		}
	}

	p.HasSecret = len(p.SecretEncrypted) > 0
	if err := a.store.SaveCredentialProfile(&p); err != nil {
		return p, err
	}
	return p, nil
}

func (a *App) DeleteCredentialProfile(id string) error {
	return a.store.DeleteCredentialProfile(id)
}

// --- Bitwarden API ---

func (a *App) GetBitwardenStatus() bitwarden.Status {
	rec, err := a.store.GetBitwardenConfig()
	lastSync, lastErr := a.bwClient.LastSync()
	if err != nil {
		return bitwarden.Status{
			Configured: false,
			Connected:  false,
		}
	}

	st := bitwarden.Status{
		Configured: true,
		Connected:  a.bwClient.IsConnected(),
		ServerURL:  rec.ServerURL,
		Mode:       rec.Mode,
		ItemCount:  a.bwClient.ItemCount(),
		LastSyncAt: lastSync,
		LastError:  lastErr,
	}
	if st.LastSyncAt == nil {
		st.LastSyncAt = rec.LastSyncAt
	}
	if a.vault.IsUnlocked() && len(rec.AuthEncrypted) > 0 {
		if raw, derr := a.vault.Decrypt(rec.AuthEncrypted); derr == nil {
			var authCfg bitwarden.AuthConfig
			if json.Unmarshal(raw, &authCfg) == nil {
				st.Email = authCfg.Email
				st.SkipTLSVerify = authCfg.SkipTLSVerify
			}
		}
	}
	return st
}

func (a *App) ConnectBitwarden(req BitwardenConnectRequest) (bitwarden.Status, error) {
	if !a.vault.IsUnlocked() {
		return a.GetBitwardenStatus(), vault.ErrLocked
	}
	if strings.TrimSpace(req.ServerURL) == "" {
		return a.GetBitwardenStatus(), errors.New("укажите URL сервера Vaultwarden / Bitwarden")
	}

	mode := req.Mode
	if mode != "password" {
		mode = "api_key"
	}

	// Preserve stable device ID if already saved
	deviceID := uuid.NewString()
	var prevAuth bitwarden.AuthConfig
	if rec, err := a.store.GetBitwardenConfig(); err == nil && len(rec.AuthEncrypted) > 0 {
		if raw, derr := a.vault.Decrypt(rec.AuthEncrypted); derr == nil {
			if json.Unmarshal(raw, &prevAuth) == nil && prevAuth.DeviceID != "" {
				deviceID = prevAuth.DeviceID
			}
		}
	}

	authCfg := bitwarden.AuthConfig{
		ServerURL:      strings.TrimSpace(req.ServerURL),
		Mode:           mode,
		Email:          strings.TrimSpace(req.Email),
		ClientID:       strings.TrimSpace(req.ClientID),
		ClientSecret:   strings.TrimSpace(req.ClientSecret),
		MasterPassword: req.MasterPassword,
		TwoFactorCode:  strings.TrimSpace(req.TwoFactorCode),
		SkipTLSVerify:  req.SkipTLSVerify,
		DeviceID:       deviceID,
	}

	// Allow keeping previously saved secrets if left empty when re-saving URL/settings
	if authCfg.ClientID == "" {
		authCfg.ClientID = prevAuth.ClientID
	}
	if authCfg.ClientSecret == "" {
		authCfg.ClientSecret = prevAuth.ClientSecret
	}
	if authCfg.MasterPassword == "" {
		authCfg.MasterPassword = prevAuth.MasterPassword
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	if _, err := a.bwClient.Sync(ctx, authCfg); err != nil {
		st := a.GetBitwardenStatus()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "bitwarden:status", st)
		}
		return st, err
	}

	// Don't persist one-time TOTP code
	authCfg.TwoFactorCode = ""
	rawAuth, err := json.Marshal(authCfg)
	if err != nil {
		return a.GetBitwardenStatus(), err
	}
	encAuth, err := a.vault.Encrypt(rawAuth)
	if err != nil {
		return a.GetBitwardenStatus(), err
	}

	lastSync, _ := a.bwClient.LastSync()
	if err := a.store.SaveBitwardenConfig(&db.BitwardenConfigRecord{
		ServerURL:     authCfg.ServerURL,
		Mode:          authCfg.Mode,
		AuthEncrypted: encAuth,
		LastSyncAt:    lastSync,
	}); err != nil {
		return a.GetBitwardenStatus(), err
	}

	st := a.GetBitwardenStatus()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "bitwarden:status", st)
	}
	return st, nil
}

func (a *App) SyncBitwarden() (bitwarden.Status, error) {
	if !a.vault.IsUnlocked() {
		return a.GetBitwardenStatus(), vault.ErrLocked
	}
	rec, err := a.store.GetBitwardenConfig()
	if err != nil {
		return a.GetBitwardenStatus(), errors.New("Vaultwarden / Bitwarden ещё не настроен")
	}
	raw, err := a.vault.Decrypt(rec.AuthEncrypted)
	if err != nil {
		return a.GetBitwardenStatus(), fmt.Errorf("не удалось расшифровать настройки Vaultwarden / Bitwarden: %w", err)
	}
	var authCfg bitwarden.AuthConfig
	if err := json.Unmarshal(raw, &authCfg); err != nil {
		return a.GetBitwardenStatus(), err
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if _, err := a.bwClient.Sync(ctx, authCfg); err != nil {
		st := a.GetBitwardenStatus()
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "bitwarden:status", st)
		}
		return st, err
	}

	lastSync, _ := a.bwClient.LastSync()
	rec.LastSyncAt = lastSync
	_ = a.store.SaveBitwardenConfig(rec)

	st := a.GetBitwardenStatus()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "bitwarden:status", st)
	}
	return st, nil
}

func (a *App) DisconnectBitwarden() error {
	a.bwClient.Clear()
	if err := a.store.DeleteBitwardenConfig(); err != nil {
		return err
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "bitwarden:status", a.GetBitwardenStatus())
	}
	return nil
}

func (a *App) ListBitwardenItems() []bitwarden.ItemSummary {
	return a.bwClient.ListSummaries()
}
