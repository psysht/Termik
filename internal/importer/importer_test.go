package importer

import (
	"testing"

	"termik/internal/db"
)

func TestParseSSHConfig(t *testing.T) {
	cfg := `
# Global defaults
Host *
    ServerAliveInterval 30

Host bastion
    HostName 203.0.113.10
    Port 2222
    User ops
    IdentityFile ~/.ssh/id_ed25519

Host app-prod
    HostName 10.0.1.50
    User deploy
    ProxyJump bastion
`
	items := ParseSSHConfig(cfg)
	if len(items) != 2 {
		t.Fatalf("expected 2 connections, got %d: %+v", len(items), items)
	}
	if items[0].Name != "bastion" || items[0].Host != "203.0.113.10" || items[0].Port != 2222 || items[0].Username != "ops" {
		t.Fatalf("unexpected bastion item: %+v", items[0])
	}
	if items[1].Name != "app-prod" || items[1].JumpAlias != "bastion" || items[1].Port != 22 {
		t.Fatalf("unexpected app-prod item: %+v", items[1])
	}
}

func TestParseMobaXtermSessions(t *testing.T) {
	mxt := `
[Bookmarks]
SubRep=
ImgNum=42
Web01=#109#0%192.168.1.10%22%root%%-1%-1%%%

[Bookmarks_1]
SubRep=Prod\Windows
ImgNum=41
DC01=#91#4%10.10.0.5%3389%Administrator%%-1%
VNC-Box=#129#5%10.10.0.9%5900%%%
`
	items := ParseMobaXtermSessions(mxt)
	if len(items) != 3 {
		t.Fatalf("expected 3 connections, got %d: %+v", len(items), items)
	}
	if items[0].Protocol != db.ProtocolSSH || items[0].Host != "192.168.1.10" || items[0].Username != "root" {
		t.Fatalf("unexpected item 0: %+v", items[0])
	}
	if items[1].Protocol != db.ProtocolRDP || items[1].Port != 3389 || items[1].FolderPath != "Импорт MobaXterm/Prod/Windows" {
		t.Fatalf("unexpected item 1: %+v", items[1])
	}
	if items[2].Protocol != db.ProtocolVNC || items[2].Port != 5900 {
		t.Fatalf("unexpected item 2: %+v", items[2])
	}
}
