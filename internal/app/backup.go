package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termik/internal/backup"
)

type BackupSaveResult struct {
	FilePath string           `json:"filePath"`
	Manifest *backup.Manifest `json:"manifest"`
}

type BackupInspectResult struct {
	FilePath string           `json:"filePath"`
	Manifest *backup.Manifest `json:"manifest"`
}

// CreateFullBackupDialog exports a single portable .tmkbackup file containing everything
// (encrypted DB, master password vault, folders, connections, comments, profiles, tunnels, snippets, Vaultwarden config, and optional embedded SSH key files).
func (a *App) CreateFullBackupDialog(embedDiskKeys bool) (*BackupSaveResult, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	defaultName := fmt.Sprintf("termik-backup-%s.tmkbackup", time.Now().Format("2006-01-02"))
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Сохранить полный бэкап Termik",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "Бэкап Termik (*.tmkbackup)", Pattern: "*.tmkbackup"},
		},
	})
	if err != nil || savePath == "" {
		return nil, err
	}

	manifest, err := backup.Create(a.store, a.vault, AppVersion, savePath, embedDiskKeys)
	if err != nil {
		return nil, err
	}
	return &BackupSaveResult{
		FilePath: savePath,
		Manifest: manifest,
	}, nil
}

// InspectBackupDialog lets the user pick a .tmkbackup file and verifies its SHA-256 integrity before restore.
func (a *App) InspectBackupDialog() (*BackupInspectResult, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файл бэкапа Termik (.tmkbackup)",
		Filters: []runtime.FileFilter{
			{DisplayName: "Бэкап Termik (*.tmkbackup)", Pattern: "*.tmkbackup"},
			{DisplayName: "Все файлы (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || filePath == "" {
		return nil, err
	}
	manifest, err := backup.Inspect(filePath)
	if err != nil {
		return nil, err
	}
	return &BackupInspectResult{
		FilePath: filePath,
		Manifest: manifest,
	}, nil
}

// RestoreFullBackup replaces the local database with the verified snapshot from .tmkbackup,
// hot-reopens SQLite, and locks the vault so the user unlocks with the backup's Master Password.
func (a *App) RestoreFullBackup(filePath string) (*backup.Manifest, error) {
	if filePath == "" {
		return nil, errors.New("не указан файл бэкапа")
	}

	// Stop all active sessions before replacing the DB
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
	if a.vwClient != nil {
		a.vwClient.Clear()
	}
	if a.vault != nil {
		a.vault.Lock()
	}

	if err := a.store.Close(); err != nil {
		return nil, fmt.Errorf("не удалось закрыть текущую БД: %w", err)
	}

	manifest, err := backup.ExtractDB(filePath, a.paths.DBPath)
	if err != nil {
		// Reopen original DB on failure
		_ = a.store.Reopen(a.paths.DBPath)
		return nil, err
	}

	if err := a.store.Reopen(a.paths.DBPath); err != nil {
		return nil, fmt.Errorf("не удалось открыть восстановленную БД: %w", err)
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "vault:locked", true)
	}
	return manifest, nil
}
