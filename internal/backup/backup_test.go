package backup

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"termik/internal/db"
	"termik/internal/vault"
)

func TestInspectLegacyManifest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.tmkbackup")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	manifest, err := w.Create("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manifest.Write([]byte(`{"format":"termik-backup-v1","hasVaultwarden":true}`)); err != nil {
		t.Fatal(err)
	}
	dbFile, err := w.Create("termik.db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = dbFile.Write([]byte("fixture")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasBitwarden {
		t.Fatal("legacy manager flag lost")
	}
}

func TestRestoreLegacyPasswordManagerDatabase(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "old.db")
	store, err := db.Open(oldPath)
	if err != nil {
		t.Fatal(err)
	}
	connection := &db.Connection{ID: "conn", Name: "Server", Host: "example.test", Port: 22, Protocol: db.ProtocolSSH, CredentialMode: db.CredentialBitwarden, BitwardenItemID: "item-1", AuthType: db.AuthPassword}
	if err = store.SaveConnection(connection); err != nil {
		t.Fatal(err)
	}
	if err = store.SaveBitwardenConfig(&db.BitwardenConfigRecord{ServerURL: "https://vault.example.test", Mode: "api_key", AuthEncrypted: []byte{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", oldPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`UPDATE connections SET credential_mode='vaultwarden'`,
		`ALTER TABLE connections RENAME COLUMN bitwarden_item_id TO vaultwarden_item_id`,
		`ALTER TABLE credential_profiles RENAME COLUMN bitwarden_item_id TO vaultwarden_item_id`,
		`ALTER TABLE bitwarden_config RENAME TO vaultwarden_config`,
		`DELETE FROM schema_migrations WHERE version=2`,
	} {
		if _, err = raw.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	if err = raw.Close(); err != nil {
		t.Fatal(err)
	}
	database, err := os.ReadFile(oldPath)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "legacy.tmkbackup")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	manifest, err := w.Create("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = manifest.Write([]byte(`{"format":"termik-backup-v1","hasVaultwarden":true}`)); err != nil {
		t.Fatal(err)
	}
	entry, err := w.Create("termik.db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = entry.Write(database); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	restoredPath := filepath.Join(dir, "restored.db")
	result, err := ExtractDB(path, restoredPath)
	if err != nil {
		t.Fatal(err)
	}
	if !result.HasBitwarden {
		t.Fatal("legacy manager flag lost")
	}
	restored, err := db.Open(restoredPath)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	got, err := restored.GetConnection("conn")
	if err != nil {
		t.Fatal(err)
	}
	if got.CredentialMode != db.CredentialBitwarden || got.BitwardenItemID != "item-1" {
		t.Fatalf("connection not migrated: %+v", got)
	}
	cfg, err := restored.GetBitwardenConfig()
	if err != nil || len(cfg.AuthEncrypted) != 3 {
		t.Fatalf("manager configuration not preserved: %v", err)
	}
}

func TestCreateInspectAndRestoreBackupWithEmbeddedSSHKey(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "termik.db")
	store, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer store.Close()

	v := vault.New(store, nil)
	if err := v.Setup("MasterPass2026!", 15); err != nil {
		t.Fatalf("setup vault: %v", err)
	}

	// Create a fake local SSH key file on disk
	keyFile := filepath.Join(tmp, "id_ed25519")
	const fakeKeyContent = "-----BEGIN OPENSSH PRIVATE KEY-----\nFAKE-KEY-DATA\n-----END OPENSSH PRIVATE KEY-----"
	if err := os.WriteFile(keyFile, []byte(fakeKeyContent), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}

	rawSec, _ := json.Marshal(db.ConnectionSecret{PrivateKeyPath: keyFile, Passphrase: "kp"})
	encSec, err := v.Encrypt(rawSec)
	if err != nil {
		t.Fatalf("encrypt secret: %v", err)
	}

	if err := store.SaveFolder(&db.Folder{ID: "f1", Name: "Серверы", IsExpanded: true}); err != nil {
		t.Fatalf("save folder: %v", err)
	}
	if err := store.SaveConnection(&db.Connection{
		ID:              "c1",
		FolderID:        "f1",
		Name:            "Prod SSH",
		Protocol:        db.ProtocolSSH,
		Host:            "10.0.0.5",
		Port:            22,
		Username:        "deploy",
		CredentialMode:  db.CredentialLocal,
		AuthType:        db.AuthKeyFile,
		SecretEncrypted: encSec,
		Comment:         "Важный сервер",
	}); err != nil {
		t.Fatalf("save conn: %v", err)
	}

	// Create single-file portable backup with embedded disk keys
	backupFile := filepath.Join(tmp, "portable.tmkbackup")
	m, err := Create(store, v, "1.0.0", backupFile, true)
	if err != nil {
		t.Fatalf("Create backup failed: %v", err)
	}
	if m.FoldersCount != 1 || m.ConnectionsCount != 1 || m.EmbeddedKeysCount != 1 {
		t.Fatalf("unexpected manifest counts: %+v", m)
	}

	// Delete the original key file from disk to simulate moving to a brand-new PC!
	_ = os.Remove(keyFile)

	// Restore onto a brand-new DB path
	restoredDBPath := filepath.Join(tmp, "pc2", "termik.db")
	rm, err := ExtractDB(backupFile, restoredDBPath)
	if err != nil {
		t.Fatalf("ExtractDB failed: %v", err)
	}
	if rm.DBSha256 != m.DBSha256 {
		t.Fatalf("hash mismatch: %s vs %s", rm.DBSha256, m.DBSha256)
	}

	// Open restored DB, unlock with original master password, verify embedded SSH key!
	store2, err := db.Open(restoredDBPath)
	if err != nil {
		t.Fatalf("open restored db: %v", err)
	}
	defer store2.Close()

	v2 := vault.New(store2, nil)
	if err := v2.Unlock("MasterPass2026!"); err != nil {
		t.Fatalf("unlock restored vault failed: %v", err)
	}

	cRestored, err := store2.GetConnection("c1")
	if err != nil {
		t.Fatalf("get restored conn: %v", err)
	}
	if cRestored.AuthType != db.AuthKey || cRestored.Comment != "Важный сервер" {
		t.Fatalf("expected embedded AuthKey and preserved comment, got %+v", cRestored)
	}
	plainSec, err := v2.Decrypt(cRestored.SecretEncrypted)
	if err != nil {
		t.Fatalf("decrypt restored secret: %v", err)
	}
	var sec db.ConnectionSecret
	if err := json.Unmarshal(plainSec, &sec); err != nil {
		t.Fatalf("unmarshal secret: %v", err)
	}
	if sec.PrivateKey != fakeKeyContent || sec.Passphrase != "kp" {
		t.Fatalf("embedded SSH key mismatch: %+v", sec)
	}
}
