package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

// --- Vault Meta ---

func (s *Store) GetVaultMeta() (*VaultMeta, error) {
	row := s.db.QueryRow(`
		SELECT id, kdf_salt, kdf_time, kdf_memory, kdf_threads,
		       encrypted_dek, check_cipher, lock_timeout_min, created_at, updated_at
		FROM vault_meta WHERE id = 1
	`)
	var m VaultMeta
	err := row.Scan(
		&m.ID, &m.KDFSalt, &m.KDFTime, &m.KDFMemory, &m.KDFThreads,
		&m.EncryptedDEK, &m.CheckCipher, &m.LockTimeoutMin, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) SaveVaultMeta(m *VaultMeta) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO vault_meta (
			id, kdf_salt, kdf_time, kdf_memory, kdf_threads,
			encrypted_dek, check_cipher, lock_timeout_min, created_at, updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			kdf_salt = excluded.kdf_salt,
			kdf_time = excluded.kdf_time,
			kdf_memory = excluded.kdf_memory,
			kdf_threads = excluded.kdf_threads,
			encrypted_dek = excluded.encrypted_dek,
			check_cipher = excluded.check_cipher,
			lock_timeout_min = excluded.lock_timeout_min,
			updated_at = excluded.updated_at
	`, m.KDFSalt, m.KDFTime, m.KDFMemory, m.KDFThreads,
		m.EncryptedDEK, m.CheckCipher, m.LockTimeoutMin, now, now)
	return err
}

func (s *Store) UpdateVaultLockTimeout(minutes int) error {
	_, err := s.db.Exec(`UPDATE vault_meta SET lock_timeout_min = ?, updated_at = ? WHERE id = 1`, minutes, time.Now().UTC())
	return err
}

// --- Folders ---

func (s *Store) ListFolders() ([]Folder, error) {
	rows, err := s.db.Query(`
		SELECT id, parent_id, name, color, sort_order, is_expanded, created_at, updated_at
		FROM folders
		ORDER BY sort_order ASC, name COLLATE NOCASE ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	folders := make([]Folder, 0)
	for rows.Next() {
		var f Folder
		var expanded int
		if err := rows.Scan(&f.ID, &f.ParentID, &f.Name, &f.Color, &f.SortOrder, &expanded, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		f.IsExpanded = expanded != 0
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

func (s *Store) SaveFolder(f *Folder) error {
	now := time.Now().UTC()
	if f.CreatedAt.IsZero() {
		f.CreatedAt = now
	}
	f.UpdatedAt = now
	expanded := 0
	if f.IsExpanded {
		expanded = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO folders (id, parent_id, name, color, sort_order, is_expanded, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			parent_id = excluded.parent_id,
			name = excluded.name,
			color = excluded.color,
			sort_order = excluded.sort_order,
			is_expanded = excluded.is_expanded,
			updated_at = excluded.updated_at
	`, f.ID, f.ParentID, f.Name, f.Color, f.SortOrder, expanded, f.CreatedAt, f.UpdatedAt)
	return err
}

func (s *Store) SetFolderExpanded(id string, expanded bool) error {
	val := 0
	if expanded {
		val = 1
	}
	_, err := s.db.Exec(`UPDATE folders SET is_expanded = ?, updated_at = ? WHERE id = ?`, val, time.Now().UTC(), id)
	return err
}

func (s *Store) DeleteFolder(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Move child folders and connections to parent (or root) instead of losing user data.
	var parentID string
	if err := tx.QueryRow(`SELECT parent_id FROM folders WHERE id = ?`, id).Scan(&parentID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if _, err := tx.Exec(`UPDATE folders SET parent_id = ? WHERE parent_id = ?`, parentID, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE connections SET folder_id = ? WHERE folder_id = ?`, parentID, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM folders WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Connections ---

func (s *Store) ListConnections() ([]Connection, error) {
	rows, err := s.db.Query(`
		SELECT id, folder_id, name, protocol, host, port, config_json,
		       credential_mode, credential_profile_id, username, auth_type,
		       secret_encrypted, vaultwarden_item_id, jump_connection_id,
		       comment, tags_json, color, is_favorite, last_connected_at,
		       sort_order, created_at, updated_at
		FROM connections
		ORDER BY is_favorite DESC, sort_order ASC, name COLLATE NOCASE ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Connection, 0)
	for rows.Next() {
		c, err := scanConnection(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *c)
	}
	return list, rows.Err()
}

func (s *Store) GetConnection(id string) (*Connection, error) {
	row := s.db.QueryRow(`
		SELECT id, folder_id, name, protocol, host, port, config_json,
		       credential_mode, credential_profile_id, username, auth_type,
		       secret_encrypted, vaultwarden_item_id, jump_connection_id,
		       comment, tags_json, color, is_favorite, last_connected_at,
		       sort_order, created_at, updated_at
		FROM connections WHERE id = ?
	`, id)
	c, err := scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (s *Store) SaveConnection(c *Connection) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now

	if c.ConfigJSON == "" {
		c.ConfigJSON = "{}"
	}
	tagsBytes, err := json.Marshal(c.Tags)
	if err != nil || c.Tags == nil {
		tagsBytes = []byte("[]")
	}
	fav := 0
	if c.IsFavorite {
		fav = 1
	}

	_, err = s.db.Exec(`
		INSERT INTO connections (
			id, folder_id, name, protocol, host, port, config_json,
			credential_mode, credential_profile_id, username, auth_type,
			secret_encrypted, vaultwarden_item_id, jump_connection_id,
			comment, tags_json, color, is_favorite, last_connected_at,
			sort_order, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			folder_id = excluded.folder_id,
			name = excluded.name,
			protocol = excluded.protocol,
			host = excluded.host,
			port = excluded.port,
			config_json = excluded.config_json,
			credential_mode = excluded.credential_mode,
			credential_profile_id = excluded.credential_profile_id,
			username = excluded.username,
			auth_type = excluded.auth_type,
			secret_encrypted = excluded.secret_encrypted,
			vaultwarden_item_id = excluded.vaultwarden_item_id,
			jump_connection_id = excluded.jump_connection_id,
			comment = excluded.comment,
			tags_json = excluded.tags_json,
			color = excluded.color,
			is_favorite = excluded.is_favorite,
			sort_order = excluded.sort_order,
			updated_at = excluded.updated_at
	`, c.ID, c.FolderID, c.Name, c.Protocol, c.Host, c.Port, c.ConfigJSON,
		c.CredentialMode, c.CredentialProfileID, c.Username, c.AuthType,
		c.SecretEncrypted, c.VaultwardenItemID, c.JumpConnectionID,
		c.Comment, string(tagsBytes), c.Color, fav, c.LastConnectedAt,
		c.SortOrder, c.CreatedAt, c.UpdatedAt)
	return err
}

func (s *Store) UpdateConnectionComment(id, comment string) error {
	_, err := s.db.Exec(`UPDATE connections SET comment = ?, updated_at = ? WHERE id = ?`, comment, time.Now().UTC(), id)
	return err
}

func (s *Store) UpdateConnectionFolder(id, folderID string) error {
	_, err := s.db.Exec(`UPDATE connections SET folder_id = ?, updated_at = ? WHERE id = ?`, folderID, time.Now().UTC(), id)
	return err
}

func (s *Store) TouchConnectionLastUsed(id string) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`UPDATE connections SET last_connected_at = ? WHERE id = ?`, now, id)
	return err
}

func (s *Store) DeleteConnection(id string) error {
	_, err := s.db.Exec(`DELETE FROM connections WHERE id = ?`, id)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanConnection(row scanner) (*Connection, error) {
	var c Connection
	var tagsJSON string
	var fav int
	var lastConn sql.NullTime
	err := row.Scan(
		&c.ID, &c.FolderID, &c.Name, &c.Protocol, &c.Host, &c.Port, &c.ConfigJSON,
		&c.CredentialMode, &c.CredentialProfileID, &c.Username, &c.AuthType,
		&c.SecretEncrypted, &c.VaultwardenItemID, &c.JumpConnectionID,
		&c.Comment, &tagsJSON, &c.Color, &fav, &lastConn,
		&c.SortOrder, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.HasSecret = len(c.SecretEncrypted) > 0
	c.IsFavorite = fav != 0
	if lastConn.Valid {
		t := lastConn.Time
		c.LastConnectedAt = &t
	}
	if err := json.Unmarshal([]byte(tagsJSON), &c.Tags); err != nil || c.Tags == nil {
		c.Tags = []string{}
	}
	return &c, nil
}

// --- Known Hosts ---

func (s *Store) GetKnownHost(hostPort string) (*KnownHost, error) {
	row := s.db.QueryRow(`
		SELECT host_port, key_type, fingerprint, public_key_b64, first_seen_at, last_seen_at
		FROM known_hosts WHERE host_port = ?
	`, hostPort)
	var kh KnownHost
	err := row.Scan(&kh.HostPort, &kh.KeyType, &kh.Fingerprint, &kh.PublicKeyB64, &kh.FirstSeenAt, &kh.LastSeenAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &kh, nil
}

func (s *Store) SaveKnownHost(kh *KnownHost) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO known_hosts (host_port, key_type, fingerprint, public_key_b64, first_seen_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(host_port) DO UPDATE SET
			key_type = excluded.key_type,
			fingerprint = excluded.fingerprint,
			public_key_b64 = excluded.public_key_b64,
			last_seen_at = excluded.last_seen_at
	`, kh.HostPort, kh.KeyType, kh.Fingerprint, kh.PublicKeyB64, now, now)
	return err
}

func (s *Store) ListKnownHosts() ([]KnownHost, error) {
	rows, err := s.db.Query(`
		SELECT host_port, key_type, fingerprint, public_key_b64, first_seen_at, last_seen_at
		FROM known_hosts ORDER BY host_port ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]KnownHost, 0)
	for rows.Next() {
		var kh KnownHost
		if err := rows.Scan(&kh.HostPort, &kh.KeyType, &kh.Fingerprint, &kh.PublicKeyB64, &kh.FirstSeenAt, &kh.LastSeenAt); err != nil {
			return nil, err
		}
		list = append(list, kh)
	}
	return list, rows.Err()
}

func (s *Store) DeleteKnownHost(hostPort string) error {
	_, err := s.db.Exec(`DELETE FROM known_hosts WHERE host_port = ?`, hostPort)
	return err
}

// --- Tunnels ---

func (s *Store) ListTunnels() ([]Tunnel, error) {
	rows, err := s.db.Query(`
		SELECT id, name, ssh_connection_id, tunnel_type, local_host, local_port,
		       remote_host, remote_port, auto_start, comment, created_at, updated_at
		FROM tunnels
		ORDER BY name COLLATE NOCASE ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Tunnel, 0)
	for rows.Next() {
		var t Tunnel
		var autoStart int
		if err := rows.Scan(
			&t.ID, &t.Name, &t.SSHConnectionID, &t.TunnelType,
			&t.LocalHost, &t.LocalPort, &t.RemoteHost, &t.RemotePort,
			&autoStart, &t.Comment, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		t.AutoStart = autoStart != 0
		list = append(list, t)
	}
	return list, rows.Err()
}

func (s *Store) GetTunnel(id string) (*Tunnel, error) {
	row := s.db.QueryRow(`
		SELECT id, name, ssh_connection_id, tunnel_type, local_host, local_port,
		       remote_host, remote_port, auto_start, comment, created_at, updated_at
		FROM tunnels WHERE id = ?
	`, id)
	var t Tunnel
	var autoStart int
	err := row.Scan(
		&t.ID, &t.Name, &t.SSHConnectionID, &t.TunnelType,
		&t.LocalHost, &t.LocalPort, &t.RemoteHost, &t.RemotePort,
		&autoStart, &t.Comment, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.AutoStart = autoStart != 0
	return &t, nil
}

func (s *Store) SaveTunnel(t *Tunnel) error {
	now := time.Now().UTC()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	if t.LocalHost == "" {
		t.LocalHost = "127.0.0.1"
	}
	autoStart := 0
	if t.AutoStart {
		autoStart = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO tunnels (
			id, name, ssh_connection_id, tunnel_type, local_host, local_port,
			remote_host, remote_port, auto_start, comment, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			ssh_connection_id = excluded.ssh_connection_id,
			tunnel_type = excluded.tunnel_type,
			local_host = excluded.local_host,
			local_port = excluded.local_port,
			remote_host = excluded.remote_host,
			remote_port = excluded.remote_port,
			auto_start = excluded.auto_start,
			comment = excluded.comment,
			updated_at = excluded.updated_at
	`, t.ID, t.Name, t.SSHConnectionID, t.TunnelType, t.LocalHost, t.LocalPort,
		t.RemoteHost, t.RemotePort, autoStart, t.Comment, t.CreatedAt, t.UpdatedAt)
	return err
}

func (s *Store) DeleteTunnel(id string) error {
	_, err := s.db.Exec(`DELETE FROM tunnels WHERE id = ?`, id)
	return err
}

// --- Credential Profiles ---

func (s *Store) ListCredentialProfiles() ([]CredentialProfile, error) {
	rows, err := s.db.Query(`
		SELECT id, name, source_type, username, auth_type, secret_encrypted,
		       vaultwarden_item_id, comment, created_at, updated_at
		FROM credential_profiles
		ORDER BY name COLLATE NOCASE ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CredentialProfile, 0)
	for rows.Next() {
		var p CredentialProfile
		if err := rows.Scan(
			&p.ID, &p.Name, &p.SourceType, &p.Username, &p.AuthType,
			&p.SecretEncrypted, &p.VaultwardenItemID, &p.Comment,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.HasSecret = len(p.SecretEncrypted) > 0
		list = append(list, p)
	}
	return list, rows.Err()
}

func (s *Store) GetCredentialProfile(id string) (*CredentialProfile, error) {
	row := s.db.QueryRow(`
		SELECT id, name, source_type, username, auth_type, secret_encrypted,
		       vaultwarden_item_id, comment, created_at, updated_at
		FROM credential_profiles WHERE id = ?
	`, id)
	var p CredentialProfile
	err := row.Scan(
		&p.ID, &p.Name, &p.SourceType, &p.Username, &p.AuthType,
		&p.SecretEncrypted, &p.VaultwardenItemID, &p.Comment,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.HasSecret = len(p.SecretEncrypted) > 0
	return &p, nil
}

func (s *Store) SaveCredentialProfile(p *CredentialProfile) error {
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	if p.SourceType == "" {
		p.SourceType = "local"
	}
	if p.AuthType == "" {
		p.AuthType = AuthPassword
	}
	_, err := s.db.Exec(`
		INSERT INTO credential_profiles (
			id, name, source_type, username, auth_type, secret_encrypted,
			vaultwarden_item_id, comment, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			source_type = excluded.source_type,
			username = excluded.username,
			auth_type = excluded.auth_type,
			secret_encrypted = excluded.secret_encrypted,
			vaultwarden_item_id = excluded.vaultwarden_item_id,
			comment = excluded.comment,
			updated_at = excluded.updated_at
	`, p.ID, p.Name, p.SourceType, p.Username, p.AuthType, p.SecretEncrypted,
		p.VaultwardenItemID, p.Comment, p.CreatedAt, p.UpdatedAt)
	return err
}

func (s *Store) DeleteCredentialProfile(id string) error {
	_, err := s.db.Exec(`DELETE FROM credential_profiles WHERE id = ?`, id)
	return err
}

// --- Vaultwarden Config ---

func (s *Store) GetVaultwardenConfig() (*VaultwardenConfigRecord, error) {
	row := s.db.QueryRow(`
		SELECT server_url, mode, auth_encrypted, last_sync_at, updated_at
		FROM vaultwarden_config WHERE id = 1
	`)
	var cfg VaultwardenConfigRecord
	var lastSync sql.NullTime
	err := row.Scan(&cfg.ServerURL, &cfg.Mode, &cfg.AuthEncrypted, &lastSync, &cfg.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if lastSync.Valid {
		t := lastSync.Time
		cfg.LastSyncAt = &t
	}
	cfg.HasAuth = len(cfg.AuthEncrypted) > 0
	return &cfg, nil
}

func (s *Store) SaveVaultwardenConfig(cfg *VaultwardenConfigRecord) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		INSERT INTO vaultwarden_config (id, server_url, mode, auth_encrypted, last_sync_at, updated_at)
		VALUES (1, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			server_url = excluded.server_url,
			mode = excluded.mode,
			auth_encrypted = excluded.auth_encrypted,
			last_sync_at = excluded.last_sync_at,
			updated_at = excluded.updated_at
	`, cfg.ServerURL, cfg.Mode, cfg.AuthEncrypted, cfg.LastSyncAt, now)
	return err
}

func (s *Store) DeleteVaultwardenConfig() error {
	_, err := s.db.Exec(`DELETE FROM vaultwarden_config WHERE id = 1`)
	return err
}

// --- Snippets ---

func (s *Store) ListSnippets() ([]Snippet, error) {
	rows, err := s.db.Query(`
		SELECT id, title, command, folder, comment, created_at, updated_at
		FROM snippets
		ORDER BY folder COLLATE NOCASE ASC, title COLLATE NOCASE ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Snippet, 0)
	for rows.Next() {
		var sn Snippet
		if err := rows.Scan(&sn.ID, &sn.Title, &sn.Command, &sn.Folder, &sn.Comment, &sn.CreatedAt, &sn.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, sn)
	}
	return list, rows.Err()
}

func (s *Store) SaveSnippet(sn *Snippet) error {
	now := time.Now().UTC()
	if sn.CreatedAt.IsZero() {
		sn.CreatedAt = now
	}
	sn.UpdatedAt = now
	_, err := s.db.Exec(`
		INSERT INTO snippets (id, title, command, folder, comment, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			command = excluded.command,
			folder = excluded.folder,
			comment = excluded.comment,
			updated_at = excluded.updated_at
	`, sn.ID, sn.Title, sn.Command, sn.Folder, sn.Comment, sn.CreatedAt, sn.UpdatedAt)
	return err
}

func (s *Store) DeleteSnippet(id string) error {
	_, err := s.db.Exec(`DELETE FROM snippets WHERE id = ?`, id)
	return err
}

// --- Settings ---

func (s *Store) GetAppSettings() (AppSettings, error) {
	settings := DefaultAppSettings()
	var val string
	err := s.db.QueryRow(`SELECT value_json FROM app_settings WHERE key = 'app'`).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal([]byte(val), &settings); err != nil {
		return DefaultAppSettings(), nil
	}
	return settings, nil
}

func (s *Store) SaveAppSettings(settings AppSettings) error {
	b, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		INSERT INTO app_settings (key, value_json, updated_at)
		VALUES ('app', ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value_json = excluded.value_json,
			updated_at = excluded.updated_at
	`, string(b), time.Now().UTC())
	return err
}

func (s *Store) UpdateLastCheck() (time.Time, error) {
	var val string
	err := s.db.QueryRow(`SELECT value_json FROM app_settings WHERE key = 'update_last_check'`).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, val)
}

func (s *Store) SetUpdateLastCheck(t time.Time) error {
	_, err := s.db.Exec(`INSERT INTO app_settings (key, value_json, updated_at) VALUES ('update_last_check', ?, ?) ON CONFLICT(key) DO UPDATE SET value_json=excluded.value_json, updated_at=excluded.updated_at`, t.UTC().Format(time.RFC3339), t.UTC())
	return err
}
