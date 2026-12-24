//go:build windows

package rdp

import (
	"strings"
	"testing"
)

func TestBuildRDPFileWithDPAPI(t *testing.T) {
	content, err := buildRDPFile(Config{
		Host:              "10.0.0.25",
		Port:              3389,
		Username:          "admin",
		Domain:            "CORP",
		Password:          "SuperSecret123!",
		FullScreen:        true,
		RedirectClipboard: true,
		EnableNLA:         true,
	}, "10.0.0.25:3389")
	if err != nil {
		t.Fatalf("buildRDPFile failed: %v", err)
	}
	if !strings.Contains(content, "full address:s:10.0.0.25:3389") {
		t.Fatalf("missing full address in:\n%s", content)
	}
	if !strings.Contains(content, "username:s:CORP\\admin") {
		t.Fatalf("missing domain username in:\n%s", content)
	}
	if !strings.Contains(content, "password 51:b:") {
		t.Fatalf("missing DPAPI password 51 in:\n%s", content)
	}
	if strings.Contains(content, "SuperSecret123!") {
		t.Fatal("plaintext password leaked into .rdp file")
	}
}

func TestBuildRDPDisplayAudioAndCertificateSettings(t *testing.T) {
	for _, tc := range []struct {
		name               string
		audio              int
		ignoreCertificate  bool
		wantAudio          string
		wantAuthentication string
	}{
		{"local sound and warning", 0, false, "audiomode:i:0", "authentication level:i:2"},
		{"remote sound and no verification", 1, true, "audiomode:i:1", "authentication level:i:0"},
		{"no sound", 2, false, "audiomode:i:2", "authentication level:i:2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content, err := buildRDPFile(Config{FullScreen: false, Width: 1440, Height: 900, UseAllMonitors: true, AudioMode: tc.audio, IgnoreCertWarning: tc.ignoreCertificate}, "example.test:3389")
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"screen mode id:i:1", "desktopwidth:i:1440", "desktopheight:i:900", "use multimon:i:1", tc.wantAudio, tc.wantAuthentication} {
				if !strings.Contains(content, want+"\r\n") {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}
