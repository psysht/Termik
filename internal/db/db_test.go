package db

import (
	"path/filepath"
	"testing"
	"time"
)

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
