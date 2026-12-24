package backup

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"termik/internal/db"
	"termik/internal/vault"
)

const (
	FormatVersion = "termik-backup-v1"
	manifestName  = "manifest.json"
	dbEntryName   = "termik.db"
)

type Manifest struct {
	Format            string    `json:"format"`
	AppVersion        string    `json:"appVersion"`
	CreatedAt         time.Time `json:"createdAt"`
	DBSha256          string    `json:"dbSha256"`
	DBSizeBytes       int64     `json:"dbSizeBytes"`
	FoldersCount      int       `json:"foldersCount"`
	ConnectionsCount  int       `json:"connectionsCount"`
	TunnelsCount      int       `json:"tunnelsCount"`
	ProfilesCount     int       `json:"profilesCount"`
	SnippetsCount     int       `json:"snippetsCount"`
	KnownHostsCount   int       `json:"knownHostsCount"`
	HasBitwarden      bool      `json:"hasBitwarden"`
	EmbeddedKeysCount int       `json:"embeddedKeysCount"`
}

// Create generates a single-file portable .tmkbackup archive containing an atomic SQLite snapshot.
// If embedDiskKeys is true and v is unlocked, local SSH key files referenced by path are read,
// encrypted with the Vault DEK, and embedded inside the snapshot DB so the backup works seamlessly on another PC.
func Create(store *db.Store, v *vault.Vault, appVersion string, destFile string, embedDiskKeys bool) (*Manifest, error) {
	tmpDir, err := os.MkdirTemp("", "termik-backup-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	snapDBPath := filepath.Join(tmpDir, "termik.db")
	if err := store.VacuumInto(snapDBPath); err != nil {
		return nil, fmt.Errorf("не удалось создать снимок БД: %w", err)
	}

	embeddedKeys := 0
	if embedDiskKeys && v != nil && v.IsUnlocked() {
		n, err := embedKeyFilesIntoSnapshot(snapDBPath, v)
		if err != nil {
			return nil, fmt.Errorf("ошибка встраивания SSH-ключей: %w", err)
		}
		embeddedKeys = n
	}

	// Collect counts from the snapshot DB (and ensure WAL is merged/closed cleanly)
	manifest, err := collectManifest(snapDBPath, appVersion, embeddedKeys)
	if err != nil {
		return nil, err
	}

	dbBytes, err := os.ReadFile(snapDBPath)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(dbBytes)
	manifest.DBSha256 = hex.EncodeToString(sum[:])
	manifest.DBSizeBytes = int64(len(dbBytes))

	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(destFile), 0o755); err != nil {
		return nil, err
	}
	tmpZip := destFile + ".tmp"
	zf, err := os.OpenFile(tmpZip, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}

	zw := zip.NewWriter(zf)
	if w, err := zw.Create(manifestName); err != nil {
		_ = zw.Close()
		_ = zf.Close()
		_ = os.Remove(tmpZip)
		return nil, err
	} else if _, err := w.Write(manifestJSON); err != nil {
		_ = zw.Close()
		_ = zf.Close()
		_ = os.Remove(tmpZip)
		return nil, err
	}

	if w, err := zw.Create(dbEntryName); err != nil {
		_ = zw.Close()
		_ = zf.Close()
		_ = os.Remove(tmpZip)
		return nil, err
	} else if _, err := w.Write(dbBytes); err != nil {
		_ = zw.Close()
		_ = zf.Close()
		_ = os.Remove(tmpZip)
		return nil, err
	}

	if err := zw.Close(); err != nil {
		_ = zf.Close()
		_ = os.Remove(tmpZip)
		return nil, err
	}
	if err := zf.Close(); err != nil {
		_ = os.Remove(tmpZip)
		return nil, err
	}
	if err := os.Rename(tmpZip, destFile); err != nil {
		_ = os.Remove(tmpZip)
		return nil, err
	}
	return manifest, nil
}

// Inspect verifies the integrity (ZIP structure + SHA-256) of a .tmkbackup file and returns its manifest.
func Inspect(backupFile string) (*Manifest, error) {
	zr, err := zip.OpenReader(backupFile)
	if err != nil {
		return nil, fmt.Errorf("некорректный файл бэкапа: %w", err)
	}
	defer zr.Close()

	var manifestBytes []byte
	var dbFile *zip.File
	for _, f := range zr.File {
		switch f.Name {
		case manifestName:
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			manifestBytes, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return nil, err
			}
		case dbEntryName:
			dbFile = f
		}
	}

	if len(manifestBytes) == 0 || dbFile == nil {
		return nil, errors.New("архив не является корректным бэкапом Termik")
	}

	var m Manifest
	if err := json.Unmarshal(manifestBytes, &m); err != nil {
		return nil, fmt.Errorf("повреждён manifest.json: %w", err)
	}
	// Older backups used a product-specific key. Preserve its meaning on restore.
	var legacy struct {
		Old     bool  `json:"hasVaultwarden"`
		Current *bool `json:"hasBitwarden"`
	}
	if err := json.Unmarshal(manifestBytes, &legacy); err != nil {
		return nil, fmt.Errorf("повреждён manifest.json: %w", err)
	}
	if legacy.Current == nil {
		m.HasBitwarden = legacy.Old
	}
	if m.Format != FormatVersion {
		return nil, fmt.Errorf("неподдерживаемая версия формата бэкапа: %s", m.Format)
	}

	rc, err := dbFile.Open()
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, rc); err != nil {
		_ = rc.Close()
		return nil, err
	}
	_ = rc.Close()

	actualHash := hex.EncodeToString(h.Sum(nil))
	if m.DBSha256 != "" && actualHash != m.DBSha256 {
		return nil, errors.New("контрольная сумма SHA-256 не совпадает — файл бэкапа повреждён")
	}
	return &m, nil
}

// ExtractDB validates the backup file and atomically writes its termik.db to targetDBPath,
// saving a safety copy (<targetDBPath>.before-restore) if an existing DB is present.
func ExtractDB(backupFile, targetDBPath string) (*Manifest, error) {
	m, err := Inspect(backupFile)
	if err != nil {
		return nil, err
	}

	zr, err := zip.OpenReader(backupFile)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	var dbFile *zip.File
	for _, f := range zr.File {
		if f.Name == dbEntryName {
			dbFile = f
			break
		}
	}
	if dbFile == nil {
		return nil, errors.New("в бэкапе отсутствует файл базы данных")
	}

	if err := os.MkdirAll(filepath.Dir(targetDBPath), 0o700); err != nil {
		return nil, err
	}

	// Preserve safety backup of existing DB if present
	if _, statErr := os.Stat(targetDBPath); statErr == nil {
		safetyPath := targetDBPath + ".before-restore"
		_ = copyFile(targetDBPath, safetyPath)
	}
	// Remove stale WAL/SHM sidecar files before replacing DB
	_ = os.Remove(targetDBPath + "-wal")
	_ = os.Remove(targetDBPath + "-shm")

	tmpOut := targetDBPath + ".restoring"
	rc, err := dbFile.Open()
	if err != nil {
		return nil, err
	}
	out, err := os.OpenFile(tmpOut, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		_ = rc.Close()
		return nil, err
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		_ = rc.Close()
		_ = os.Remove(tmpOut)
		return nil, err
	}
	_ = rc.Close()
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpOut)
		return nil, err
	}

	if err := os.Rename(tmpOut, targetDBPath); err != nil {
		_ = os.Remove(tmpOut)
		return nil, fmt.Errorf("не удалось заменить файл БД: %w", err)
	}
	return m, nil
}

func embedKeyFilesIntoSnapshot(snapDBPath string, v *vault.Vault) (int, error) {
	snapStore, err := db.Open(snapDBPath)
	if err != nil {
		return 0, err
	}
	defer snapStore.Close()

	embedded := 0

	conns, err := snapStore.ListConnections()
	if err == nil {
		for _, c := range conns {
			if c.AuthType != db.AuthKeyFile || len(c.SecretEncrypted) == 0 {
				continue
			}
			raw, err := v.Decrypt(c.SecretEncrypted)
			if err != nil {
				continue
			}
			var sec db.ConnectionSecret
			if json.Unmarshal(raw, &sec) != nil || sec.PrivateKeyPath == "" {
				continue
			}
			keyBytes, err := os.ReadFile(sec.PrivateKeyPath)
			if err != nil || len(keyBytes) == 0 {
				continue
			}
			sec.PrivateKey = string(keyBytes)
			sec.PrivateKeyPath = ""
			updatedRaw, err := json.Marshal(sec)
			if err != nil {
				continue
			}
			enc, err := v.Encrypt(updatedRaw)
			if err != nil {
				continue
			}
			c.AuthType = db.AuthKey
			c.SecretEncrypted = enc
			if err := snapStore.SaveConnection(&c); err == nil {
				embedded++
			}
		}
	}

	profiles, err := snapStore.ListCredentialProfiles()
	if err == nil {
		for _, p := range profiles {
			if p.SourceType != "local" || p.AuthType != db.AuthKeyFile || len(p.SecretEncrypted) == 0 {
				continue
			}
			raw, err := v.Decrypt(p.SecretEncrypted)
			if err != nil {
				continue
			}
			var sec db.ConnectionSecret
			if json.Unmarshal(raw, &sec) != nil || sec.PrivateKeyPath == "" {
				continue
			}
			keyBytes, err := os.ReadFile(sec.PrivateKeyPath)
			if err != nil || len(keyBytes) == 0 {
				continue
			}
			sec.PrivateKey = string(keyBytes)
			sec.PrivateKeyPath = ""
			updatedRaw, err := json.Marshal(sec)
			if err != nil {
				continue
			}
			enc, err := v.Encrypt(updatedRaw)
			if err != nil {
				continue
			}
			p.AuthType = db.AuthKey
			p.SecretEncrypted = enc
			if err := snapStore.SaveCredentialProfile(&p); err == nil {
				embedded++
			}
		}
	}

	// Re-compact snapshot to merge WAL back into single file
	compactPath := snapDBPath + ".compact"
	if err := snapStore.VacuumInto(compactPath); err != nil {
		return embedded, err
	}
	_ = snapStore.Close()
	_ = os.Remove(snapDBPath + "-wal")
	_ = os.Remove(snapDBPath + "-shm")
	if err := os.Rename(compactPath, snapDBPath); err != nil {
		return embedded, err
	}
	return embedded, nil
}

func collectManifest(snapDBPath, appVersion string, embeddedKeys int) (*Manifest, error) {
	s, err := db.Open(snapDBPath)
	if err != nil {
		return nil, err
	}
	folders, _ := s.ListFolders()
	conns, _ := s.ListConnections()
	tunnels, _ := s.ListTunnels()
	profiles, _ := s.ListCredentialProfiles()
	snippets, _ := s.ListSnippets()
	hosts, _ := s.ListKnownHosts()
	_, bwErr := s.GetBitwardenConfig()
	_ = s.Close()
	_ = os.Remove(snapDBPath + "-wal")
	_ = os.Remove(snapDBPath + "-shm")

	return &Manifest{
		Format:            FormatVersion,
		AppVersion:        appVersion,
		CreatedAt:         time.Now().UTC(),
		FoldersCount:      len(folders),
		ConnectionsCount:  len(conns),
		TunnelsCount:      len(tunnels),
		ProfilesCount:     len(profiles),
		SnippetsCount:     len(snippets),
		KnownHostsCount:   len(hosts),
		HasBitwarden:      bwErr == nil,
		EmbeddedKeysCount: embeddedKeys,
	}, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
