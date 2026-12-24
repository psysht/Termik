package db

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", dbPath)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	s := &Store{db: sqlDB}
	if err := s.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

// VacuumInto writes a consistent, compacted standalone snapshot of the database to destPath.
func (s *Store) VacuumInto(destPath string) error {
	_ = os.Remove(destPath)
	escaped := strings.ReplaceAll(destPath, "'", "''")
	_, err := s.db.Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped))
	return err
}

// Reopen closes the current handle (if open) and opens dbPath in place so all references to *Store stay valid.
func (s *Store) Reopen(dbPath string) error {
	if s.db != nil {
		_ = s.db.Close()
		s.db = nil
	}
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", dbPath)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("reopen sqlite: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("ping reopened sqlite: %w", err)
	}
	s.db = sqlDB
	return s.migrate()
}

func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version INTEGER PRIMARY KEY,
	applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS vault_meta (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	kdf_salt BLOB NOT NULL,
	kdf_time INTEGER NOT NULL,
	kdf_memory INTEGER NOT NULL,
	kdf_threads INTEGER NOT NULL,
	encrypted_dek BLOB NOT NULL,
	check_cipher BLOB NOT NULL,
	lock_timeout_min INTEGER NOT NULL DEFAULT 15,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS folders (
	id TEXT PRIMARY KEY,
	parent_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	color TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	is_expanded INTEGER NOT NULL DEFAULT 1,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credential_profiles (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	source_type TEXT NOT NULL DEFAULT 'local',
	username TEXT NOT NULL DEFAULT '',
	auth_type TEXT NOT NULL DEFAULT 'password',
	secret_encrypted BLOB,
	bitwarden_item_id TEXT NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS connections (
	id TEXT PRIMARY KEY,
	folder_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	protocol TEXT NOT NULL DEFAULT 'ssh',
	host TEXT NOT NULL DEFAULT '',
	port INTEGER NOT NULL DEFAULT 22,
	config_json TEXT NOT NULL DEFAULT '{}',
	credential_mode TEXT NOT NULL DEFAULT 'local',
	credential_profile_id TEXT NOT NULL DEFAULT '',
	username TEXT NOT NULL DEFAULT '',
	auth_type TEXT NOT NULL DEFAULT 'password',
	secret_encrypted BLOB,
	bitwarden_item_id TEXT NOT NULL DEFAULT '',
	jump_connection_id TEXT NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	tags_json TEXT NOT NULL DEFAULT '[]',
	color TEXT NOT NULL DEFAULT '',
	is_favorite INTEGER NOT NULL DEFAULT 0,
	last_connected_at DATETIME,
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_connections_folder ON connections(folder_id);
CREATE INDEX IF NOT EXISTS idx_connections_protocol ON connections(protocol);

CREATE TABLE IF NOT EXISTS tunnels (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	ssh_connection_id TEXT NOT NULL,
	tunnel_type TEXT NOT NULL DEFAULT 'local',
	local_host TEXT NOT NULL DEFAULT '127.0.0.1',
	local_port INTEGER NOT NULL DEFAULT 0,
	remote_host TEXT NOT NULL DEFAULT '',
	remote_port INTEGER NOT NULL DEFAULT 0,
	auto_start INTEGER NOT NULL DEFAULT 0,
	comment TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS known_hosts (
	host_port TEXT PRIMARY KEY,
	key_type TEXT NOT NULL,
	fingerprint TEXT NOT NULL,
	public_key_b64 TEXT NOT NULL,
	first_seen_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_seen_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS snippets (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	command TEXT NOT NULL,
	folder TEXT NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS bitwarden_config (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	server_url TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT 'api',
	auth_encrypted BLOB,
	last_sync_at DATETIME,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS app_settings (
	key TEXT PRIMARY KEY,
	value_json TEXT NOT NULL,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Rename legacy objects before creating the current schema. SQLite performs
	// these changes transactionally, preserving encrypted data and references.
	tableExists := func(name string) (bool, error) {
		var count int
		err := tx.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&count)
		return count != 0, err
	}
	oldConfig, err := tableExists("vaultwarden_config")
	if err != nil {
		return err
	}
	newConfig, err := tableExists("bitwarden_config")
	if err != nil {
		return err
	}
	if oldConfig && newConfig {
		return fmt.Errorf("найдены обе таблицы менеджера паролей; перенос остановлен без изменения данных")
	}
	if oldConfig {
		if _, err = tx.Exec(`ALTER TABLE vaultwarden_config RENAME TO bitwarden_config`); err != nil {
			return err
		}
	}
	for _, table := range []string{"connections", "credential_profiles"} {
		exists, e := tableExists(table)
		if e != nil {
			return e
		}
		if !exists {
			continue
		}
		var oldColumn, newColumn int
		if e = tx.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, "vaultwarden_item_id").Scan(&oldColumn); e != nil {
			return e
		}
		if e = tx.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, "bitwarden_item_id").Scan(&newColumn); e != nil {
			return e
		}
		if oldColumn != 0 && newColumn != 0 {
			return fmt.Errorf("в таблице %s найдены оба поля менеджера паролей; перенос остановлен", table)
		}
		if oldColumn != 0 {
			// Table names come only from the fixed list above.
			if _, e = tx.Exec(`ALTER TABLE ` + table + ` RENAME COLUMN vaultwarden_item_id TO bitwarden_item_id`); e != nil {
				return e
			}
		} else if newColumn == 0 {
			return fmt.Errorf("в таблице %s не найдено поле менеджера паролей", table)
		}
	}
	if _, err = tx.Exec(schema); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE connections SET credential_mode = 'bitwarden' WHERE credential_mode = 'vaultwarden'`); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE credential_profiles SET source_type = 'bitwarden' WHERE source_type = 'vaultwarden'`); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations (version) VALUES (1), (2)`); err != nil {
		return err
	}
	return tx.Commit()
}
