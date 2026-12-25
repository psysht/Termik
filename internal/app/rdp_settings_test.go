package app

import (
	"errors"
	"testing"

	"termik/internal/db"
)

func TestResolveRDPSigningCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cfg    rdpConnConfig
		global string
		want   string
		fail   bool
	}{
		{"old unsigned", rdpConnConfig{}, "global", "", false},
		{"old signed", rdpConnConfig{SigningThumbprint: "old"}, "global", "old", false},
		{"legacy", rdpConnConfig{SigningMode: "legacy", SigningThumbprint: "old"}, "global", "old", false},
		{"disabled", rdpConnConfig{SigningMode: "none", SigningThumbprint: "old"}, "global", "", false},
		{"global", rdpConnConfig{SigningMode: "global", SigningThumbprint: "old"}, "global", "global", false},
		{"missing global", rdpConnConfig{SigningMode: "global"}, "", "", true},
		{"unknown mode", rdpConnConfig{SigningMode: "unexpected"}, "global", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveRDPSigning(tc.cfg, func() (db.AppSettings, error) { return db.AppSettings{RDPSigningThumbprint: tc.global}, nil })
			if (err != nil) != tc.fail || got != tc.want {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
	_, err := resolveRDPSigning(rdpConnConfig{SigningMode: "global"}, func() (db.AppSettings, error) { return db.AppSettings{}, errors.New("unavailable") })
	if err == nil {
		t.Fatal("settings read error was ignored")
	}
}
