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
