package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termik/internal/db"
	"termik/internal/importer"
	"termik/internal/vault"
)

type ImportResult struct {
	ImportedCount int `json:"importedCount"`
	FoldersCount  int `json:"foldersCount"`
}

// --- Snippets ---

func (a *App) ListSnippets() ([]db.Snippet, error) {
	return a.store.ListSnippets()
}

func (a *App) SaveSnippet(sn db.Snippet) (db.Snippet, error) {
	if strings.TrimSpace(sn.Title) == "" {
		return sn, errors.New("укажите название сниппета")
	}
	if strings.TrimSpace(sn.Command) == "" {
		return sn, errors.New("укажите команду")
	}
	if sn.ID == "" {
		sn.ID = uuid.NewString()
	}
	if err := a.store.SaveSnippet(&sn); err != nil {
		return sn, err
	}
	return sn, nil
}

func (a *App) DeleteSnippet(id string) error {
	return a.store.DeleteSnippet(id)
}

// --- Session Logging ---

func (a *App) StartSessionLog(sessionID, sessionTitle string) (string, error) {
	return a.sessLog.Start(sessionID, sessionTitle)
}

func (a *App) StopSessionLog(sessionID string) string {
	return a.sessLog.Stop(sessionID)
}

func (a *App) GetLogsDir() string {
	return a.paths.LogsDir
}

// --- Import / Export ---

func (a *App) ImportSSHConfigDialog() (*ImportResult, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	defaultDir := ""
	if home, err := os.UserHomeDir(); err == nil {
		sshDir := filepath.Join(home, ".ssh")
		if _, statErr := os.Stat(sshDir); statErr == nil {
			defaultDir = sshDir
		}
	}
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Выберите файл SSH config (~/.ssh/config)",
		DefaultDirectory: defaultDir,
		Filters: []runtime.FileFilter{
			{DisplayName: "SSH config (config, *.conf)", Pattern: "config;*.conf;*"},
			{DisplayName: "Все файлы (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || filePath == "" {
		return nil, err
	}
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	items := importer.ParseSSHConfig(string(raw))
	return a.persistImported(items)
}

func (a *App) ImportMobaXtermDialog() (*ImportResult, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файл сессий MobaXterm (.mxtsessions)",
		Filters: []runtime.FileFilter{
			{DisplayName: "MobaXterm Sessions (*.mxtsessions)", Pattern: "*.mxtsessions"},
			{DisplayName: "Все файлы (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || filePath == "" {
		return nil, err
	}
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	items := importer.ParseMobaXtermSessions(string(raw))
	return a.persistImported(items)
}

func (a *App) persistImported(items []importer.ImportedConnection) (*ImportResult, error) {
	if len(items) == 0 {
		return &ImportResult{}, nil
	}
	if !a.vault.IsUnlocked() {
		return nil, vault.ErrLocked
	}

	existingFolders, _ := a.store.ListFolders()
	folderByPath := make(map[string]string)
	// Map existing root folders by name for reuse
	for _, f := range existingFolders {
		if f.ParentID == "" {
			folderByPath[f.Name] = f.ID
		}
	}

	createdFolders := 0
	ensureFolderPath := func(pathStr string) (string, error) {
		if pathStr == "" {
			return "", nil
		}
		parts := strings.Split(pathStr, "/")
		parentID := ""
		accum := ""
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if accum == "" {
				accum = part
			} else {
				accum = accum + "/" + part
			}
			if id, ok := folderByPath[accum]; ok {
				parentID = id
				continue
			}
			f := &db.Folder{
				ID:         uuid.NewString(),
				ParentID:   parentID,
				Name:       part,
				IsExpanded: true,
			}
			if err := a.store.SaveFolder(f); err != nil {
				return "", err
			}
			folderByPath[accum] = f.ID
			parentID = f.ID
			createdFolders++
		}
		return parentID, nil
	}

	createdByName := make(map[string]string)
	pendingJumps := make([]struct {
		connID    string
		jumpAlias string
	}, 0)

	imported := 0
	for _, it := range items {
		folderID, err := ensureFolderPath(it.FolderPath)
		if err != nil {
			return nil, err
		}

		authType := db.AuthPassword
		var encSecret []byte
		if it.PrivateKeyPath != "" {
			authType = db.AuthKeyFile
			rawSec, _ := json.Marshal(db.ConnectionSecret{PrivateKeyPath: it.PrivateKeyPath})
			encSecret, err = a.vault.Encrypt(rawSec)
			if err != nil {
				return nil, err
			}
		}

		c := &db.Connection{
			ID:              uuid.NewString(),
			FolderID:        folderID,
			Name:            it.Name,
			Protocol:        it.Protocol,
			Host:            it.Host,
			Port:            it.Port,
			ConfigJSON:      "{}",
			CredentialMode:  db.CredentialLocal,
			Username:        it.Username,
			AuthType:        authType,
			SecretEncrypted: encSecret,
			HasSecret:       len(encSecret) > 0,
			Comment:         it.Comment,
			Tags:            []string{"импорт"},
		}
		if err := a.store.SaveConnection(c); err != nil {
			return nil, err
		}
		createdByName[it.Name] = c.ID
		if it.JumpAlias != "" {
			pendingJumps = append(pendingJumps, struct {
				connID    string
				jumpAlias string
			}{connID: c.ID, jumpAlias: it.JumpAlias})
		}
		imported++
	}

	// Link ProxyJump references when both bastion and target were imported
	for _, pj := range pendingJumps {
		if jumpID, ok := createdByName[pj.jumpAlias]; ok {
			if c, err := a.store.GetConnection(pj.connID); err == nil {
				c.JumpConnectionID = jumpID
				_ = a.store.SaveConnection(c)
			}
		}
	}

	return &ImportResult{
		ImportedCount: imported,
		FoldersCount:  createdFolders,
	}, nil
}

type exportPayload struct {
	Version     string          `json:"version"`
	Folders     []db.Folder     `json:"folders"`
	Connections []db.Connection `json:"connections"`
	Tunnels     []db.Tunnel     `json:"tunnels"`
	Snippets    []db.Snippet    `json:"snippets"`
}

// ExportStructureDialog exports folders, connections (without secrets), tunnels, and snippets to JSON.
func (a *App) ExportStructureDialog() (string, error) {
	if a.ctx == nil {
		return "", errors.New("контекст приложения не готов")
	}
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Экспорт структуры подключений (без паролей)",
		DefaultFilename: "termik-export.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || savePath == "" {
		return "", err
	}

	folders, _ := a.store.ListFolders()
	conns, _ := a.store.ListConnections()
	tunnels, _ := a.store.ListTunnels()
	snippets, _ := a.store.ListSnippets()

	payload := exportPayload{
		Version:     AppVersion,
		Folders:     folders,
		Connections: conns,
		Tunnels:     tunnels,
		Snippets:    snippets,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", fmt.Errorf("сериализация JSON: %w", err)
	}
	if err := os.WriteFile(savePath, data, 0o600); err != nil {
		return "", err
	}
	return savePath, nil
}

// ExportSelectedConnectionsDialog exports only the chosen connections (and their parent folders) to JSON without secrets.
func (a *App) ExportSelectedConnectionsDialog(connectionIDs []string) (string, error) {
	if a.ctx == nil {
		return "", errors.New("контекст приложения не готов")
	}
	if len(connectionIDs) == 0 {
		return "", errors.New("выберите хотя бы одно подключение для экспорта")
	}

	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Экспорт выбранных подключений (без паролей)",
		DefaultFilename: "termik-connections.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || savePath == "" {
		return "", err
	}

	selected := make(map[string]bool, len(connectionIDs))
	for _, id := range connectionIDs {
		selected[id] = true
	}

	allConns, _ := a.store.ListConnections()
	allFolders, _ := a.store.ListFolders()
	folderByID := make(map[string]db.Folder, len(allFolders))
	for _, f := range allFolders {
		folderByID[f.ID] = f
	}

	neededFolders := make(map[string]bool)
	pickedConns := make([]db.Connection, 0, len(connectionIDs))
	for _, c := range allConns {
		if !selected[c.ID] {
			continue
		}
		c.HasSecret = false
		pickedConns = append(pickedConns, c)
		// Walk parent folder chain
		fid := c.FolderID
		for fid != "" && !neededFolders[fid] {
			neededFolders[fid] = true
			if f, ok := folderByID[fid]; ok {
				fid = f.ParentID
			} else {
				break
			}
		}
	}

	pickedFolders := make([]db.Folder, 0, len(neededFolders))
	for _, f := range allFolders {
		if neededFolders[f.ID] {
			pickedFolders = append(pickedFolders, f)
		}
	}

	payload := exportPayload{
		Version:     AppVersion,
		Folders:     pickedFolders,
		Connections: pickedConns,
		Tunnels:     []db.Tunnel{},
		Snippets:    []db.Snippet{},
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", fmt.Errorf("сериализация JSON: %w", err)
	}
	if err := os.WriteFile(savePath, data, 0o600); err != nil {
		return "", err
	}
	return savePath, nil
}

// ImportTermikJSONDialog imports connections/folders/snippets from a Termik JSON export file.
func (a *App) ImportTermikJSONDialog() (*ImportResult, error) {
	if a.ctx == nil {
		return nil, errors.New("контекст приложения не готов")
	}
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файл экспорта Termik (.json)",
		Filters: []runtime.FileFilter{
			{DisplayName: "Termik JSON (*.json)", Pattern: "*.json"},
			{DisplayName: "Все файлы (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || filePath == "" {
		return nil, err
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var payload exportPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("некорректный JSON-файл Termik: %w", err)
	}

	folderIDMap := make(map[string]string)
	foldersCreated := 0
	for _, f := range payload.Folders {
		newID := uuid.NewString()
		folderIDMap[f.ID] = newID
	}
	for _, f := range payload.Folders {
		nf := f
		nf.ID = folderIDMap[f.ID]
		if f.ParentID != "" {
			nf.ParentID = folderIDMap[f.ParentID]
		}
		nf.IsExpanded = true
		if err := a.store.SaveFolder(&nf); err == nil {
			foldersCreated++
		}
	}

	connIDMap := make(map[string]string)
	for _, c := range payload.Connections {
		connIDMap[c.ID] = uuid.NewString()
	}

	imported := 0
	for _, c := range payload.Connections {
		nc := c
		nc.ID = connIDMap[c.ID]
		if c.FolderID != "" {
			nc.FolderID = folderIDMap[c.FolderID]
		}
		if c.JumpConnectionID != "" {
			nc.JumpConnectionID = connIDMap[c.JumpConnectionID]
		}
		nc.SecretEncrypted = nil
		nc.HasSecret = false
		nc.LastConnectedAt = nil
		if err := a.store.SaveConnection(&nc); err == nil {
			imported++
		}
	}

	for _, sn := range payload.Snippets {
		ns := sn
		ns.ID = uuid.NewString()
		_ = a.store.SaveSnippet(&ns)
	}

	return &ImportResult{
		ImportedCount: imported,
		FoldersCount:  foldersCreated,
	}, nil
}
