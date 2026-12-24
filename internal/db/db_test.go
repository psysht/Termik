package db

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrateLegacyPasswordManager(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	connection := &Connection{ID: "conn", Name: "Server", Host: "example.test", Port: 22, Protocol: ProtocolSSH, CredentialMode: CredentialBitwarden, BitwardenItemID: "item-1", AuthType: AuthPassword}
	if err = store.SaveConnection(connection); err != nil {
		t.Fatal(err)
	}
	profile := &CredentialProfile{ID: "profile", Name: "Profile", SourceType: "bitwarden", BitwardenItemID: "item-2", AuthType: AuthPassword}
	if err = store.SaveCredentialProfile(profile); err != nil {
		t.Fatal(err)
	}
	if err = store.SaveBitwardenConfig(&BitwardenConfigRecord{ServerURL: "https://vault.example.test", Mode: "api_key", AuthEncrypted: []byte{1, 2, 3, 4}}); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`UPDATE connections SET credential_mode='vaultwarden'`,
		`UPDATE credential_profiles SET source_type='vaultwarden'`,
		`ALTER TABLE connections RENAME COLUMN bitwarden_item_id TO vaultwarden_item_id`,
		`ALTER TABLE credential_profiles RENAME COLUMN bitwarden_item_id TO vaultwarden_item_id`,
		`ALTER TABLE bitwarden_config RENAME TO vaultwarden_config`,
		`DELETE FROM schema_migrations WHERE version=2`,
	} {
		if _, err = store.db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.GetConnection("conn")
	if err != nil {
		t.Fatal(err)
	}
	if got.CredentialMode != CredentialBitwarden || got.BitwardenItemID != "item-1" {
		t.Fatalf("connection not migrated: %+v", got)
	}
	gotProfile, err := store.GetCredentialProfile("profile")
	if err != nil {
		t.Fatal(err)
	}
	if gotProfile.SourceType != "bitwarden" || gotProfile.BitwardenItemID != "item-2" {
		t.Fatal("profile not migrated")
	}
	cfg, err := store.GetBitwardenConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ServerURL != "https://vault.example.test" || !bytes.Equal(cfg.AuthEncrypted, []byte{1, 2, 3, 4}) {
		t.Fatal("manager configuration not preserved")
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(path)
	if err != nil {
		t.Fatalf("migration must be idempotent: %v", err)
	}
	defer store.Close()
}

func TestReadLegacyConnectionJSON(t *testing.T) {
	var c Connection
	if err := json.Unmarshal([]byte(`{"credentialMode":"vaultwarden","vaultwardenItemId":"old-id"}`), &c); err != nil {
		t.Fatal(err)
	}
	if c.CredentialMode != CredentialBitwarden || c.BitwardenItemID != "old-id" {
		t.Fatalf("legacy export not converted: %+v", c)
	}
	var current Connection
	if err := json.Unmarshal([]byte(`{"name":"Server","credentialMode":"bitwarden","bitwardenItemId":"new-id"}`), &current); err != nil {
		t.Fatal(err)
	}
	if current.Name != "Server" || current.CredentialMode != CredentialBitwarden || current.BitwardenItemID != "new-id" {
		t.Fatalf("current connection not decoded: %+v", current)
	}
}

func TestMigrationRejectsConflictingColumnsWithoutChangingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conflict.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.db.Exec(`ALTER TABLE connections ADD COLUMN vaultwarden_item_id TEXT NOT NULL DEFAULT ''`); err != nil {
		t.Fatal(err)
	}
	if _, err = store.db.Exec(`ALTER TABLE bitwarden_config RENAME TO vaultwarden_config`); err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(path); err == nil {
		t.Fatal("conflicting columns should stop migration")
	}
	// Opening directly avoids running the migration again and verifies the rename was rolled back.
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var count int
	if err = raw.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='vaultwarden_config'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy table was changed: count=%d, err=%v", count, err)
	}
}

func TestUpdateCheckTimePersists(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	last, err := store.UpdateLastCheck()
	if err != nil || !last.IsZero() {
		t.Fatalf("initial: %v %v", last, err)
	}
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err = store.SetUpdateLastCheck(want); err != nil {
		t.Fatal(err)
	}
	last, err = store.UpdateLastCheck()
	if err != nil || !last.Equal(want) {
		t.Fatalf("stored: %v %v", last, err)
	}
}

func TestFoldersAndConnectionsCRUD(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "termik.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	f := &Folder{ID: "f1", Name: "Продакшн", Color: "#3b82f6", IsExpanded: true}
	if err := store.SaveFolder(f); err != nil {
		t.Fatalf("save folder: %v", err)
	}

	c := &Connection{
		ID:             "c1",
		FolderID:       "f1",
		Name:           "Web-01",
		Protocol:       ProtocolSSH,
		Host:           "10.0.0.10",
		Port:           22,
		CredentialMode: CredentialLocal,
		Username:       "root",
		AuthType:       AuthPassword,
		Comment:        "Перезапуск nginx: systemctl reload nginx",
		Tags:           []string{"prod", "web"},
		IsFavorite:     true,
	}
	if err := store.SaveConnection(c); err != nil {
		t.Fatalf("save conn: %v", err)
	}

	got, err := store.GetConnection("c1")
	if err != nil {
		t.Fatalf("get conn: %v", err)
	}
	if got.Comment != c.Comment || len(got.Tags) != 2 || !got.IsFavorite {
		t.Fatalf("unexpected conn: %+v", got)
	}

	if err := store.UpdateConnectionComment("c1", "Обновлённый комментарий"); err != nil {
		t.Fatalf("update comment: %v", err)
	}
	got2, err := store.GetConnection("c1")
	if err != nil || got2.Comment != "Обновлённый комментарий" {
		t.Fatalf("expected updated comment, got %+v, err=%v", got2, err)
	}

	// Deleting folder should move connection to root, not delete it
	if err := store.DeleteFolder("f1"); err != nil {
		t.Fatalf("delete folder: %v", err)
	}
	got3, err := store.GetConnection("c1")
	if err != nil || got3.FolderID != "" {
		t.Fatalf("expected conn moved to root, got %+v, err=%v", got3, err)
	}

	tun := &Tunnel{
		ID:              "t1",
		Name:            "Prod DB",
		SSHConnectionID: "c1",
		TunnelType:      TunnelLocal,
		LocalHost:       "127.0.0.1",
		LocalPort:       5432,
		RemoteHost:      "10.0.0.5",
		RemotePort:      5432,
		AutoStart:       true,
		Comment:         "Postgres",
	}
	if err := store.SaveTunnel(tun); err != nil {
		t.Fatalf("save tunnel: %v", err)
	}
	tuns, err := store.ListTunnels()
	if err != nil || len(tuns) != 1 || !tuns[0].AutoStart {
		t.Fatalf("list tunnels unexpected: %+v, err=%v", tuns, err)
	}
	if err := store.DeleteTunnel("t1"); err != nil {
		t.Fatalf("delete tunnel: %v", err)
	}
}
