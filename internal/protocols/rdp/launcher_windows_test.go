//go:build windows

package rdp

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/sys/windows/registry"
)

func TestRDPFileSigning(t *testing.T) {
	thumbprint := os.Getenv("TERMIK_TEST_SIGNING_CERT")
	if thumbprint == "" {
		t.Skip("temporary Windows signing certificate not configured")
	}
	content, err := buildRDPFile(Config{Password: "test password", EnableNLA: true}, "127.0.0.1:12345")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.rdp")
	if err = os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	var password string
	for _, line := range strings.Split(content, "\r\n") {
		if strings.HasPrefix(line, "password 51:b:") {
			password = line
		}
	}
	if err = signRDPFile(path, thumbprint); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 2 || data[0] != 0xff || data[1] != 0xfe || len(data)%2 != 0 {
		t.Fatal("signed RDP file is not UTF-16LE")
	}
	units := make([]uint16, (len(data)-2)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(data[2+i*2:])
	}
	signed := string(utf16.Decode(units))
	if password == "" || !strings.Contains(signed, password) {
		t.Error("password field was not preserved")
	}
	for _, want := range []string{"full address:s:127.0.0.1:12345", "authentication level:i:2", "signscope:s:", "signature:s:"} {
		if want == "" || !strings.Contains(signed, want) {
			t.Errorf("missing expected field %q", want)
		}
	}
}

func TestTrustSigningCertificateInIsolatedStore(t *testing.T) {
	thumb, subject := os.Getenv("TERMIK_TEST_SIGNING_CERT"), os.Getenv("TERMIK_TEST_CERT_SUBJECT")
	policyPath, storeName := os.Getenv("TERMIK_TEST_POLICY_PATH"), os.Getenv("TERMIK_TEST_STORE_NAME")
	if thumb == "" || subject == "" || policyPath == "" || storeName == "" {
		t.Skip("isolated trust test not configured")
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, policyPath, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	const existing = "sha256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if err = key.SetStringValue("TrustedCertThumbprints", existing); err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(trustScript, `Software\Policies\Microsoft\Windows NT\Terminal Services`, policyPath)
	script = strings.ReplaceAll(script, "'CN=Termik RDP Local'", fmt.Sprintf("'%s'", subject))
	script = strings.ReplaceAll(script, "::new('Root', 'CurrentUser')", fmt.Sprintf("::new('%s', 'CurrentUser')", storeName))
	failedAdd := strings.Replace(script, "$root.Add([Security.Cryptography.X509Certificates.X509Certificate2]::new($cert.RawData))", "$null = $cert.RawData", 1)
	if failedAdd == script {
		t.Fatal("failed to prepare missing root scenario")
	}
	if err = trustSigningCertificate(thumb, failedAdd); err == nil || !strings.Contains(err.Error(), "корневое хранилище") {
		t.Fatalf("missing root was not reported accurately: %v", err)
	}
	afterFailure, _, err := key.GetStringValue("TrustedCertThumbprints")
	if err != nil || afterFailure != existing {
		t.Fatal("policy changed after failed root addition")
	}
	if err = trustSigningCertificate(thumb, script); err != nil {
		t.Fatal(err)
	}
	first, _, err := key.GetStringValue("TrustedCertThumbprints")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first, existing+",sha256:") || len(strings.Split(first, ",")) != 2 {
		t.Fatalf("existing publisher not preserved: %q", first)
	}
	if err = trustSigningCertificate(thumb, script); err != nil {
		t.Fatal(err)
	}
	second, _, err := key.GetStringValue("TrustedCertThumbprints")
	if err != nil || second != first {
		t.Fatal("repeating trust changed the publisher list")
	}
	if err = key.SetDWordValue("TrustedCertThumbprints", 123); err != nil {
		t.Fatal(err)
	}
	if err = trustSigningCertificate(thumb, script); err == nil || !strings.Contains(err.Error(), "тип") {
		t.Fatalf("expected rejection of non-string policy, got %v", err)
	}
	value, _, err := key.GetIntegerValue("TrustedCertThumbprints")
	if err != nil || value != 123 {
		t.Fatal("unsupported policy value was changed")
	}
}

func TestMachineTrustInIsolatedStore(t *testing.T) {
	thumb, subject := os.Getenv("TERMIK_TEST_SIGNING_CERT"), os.Getenv("TERMIK_TEST_CERT_SUBJECT")
	policyPath, storeName, publicCert := os.Getenv("TERMIK_TEST_POLICY_PATH"), os.Getenv("TERMIK_TEST_STORE_NAME"), os.Getenv("TERMIK_TEST_CERT_PUBLIC")
	if thumb == "" || subject == "" || policyPath == "" || storeName == "" || publicCert == "" {
		t.Skip("isolated machine trust test not configured")
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, policyPath, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	const existing = "sha256:BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	if err = key.SetStringValue("TrustedCertThumbprints", existing); err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(machineTrustScript, `Software\Policies\Microsoft\Windows NT\Terminal Services`, policyPath)
	script = strings.ReplaceAll(script, "'CN=Termik RDP Local'", fmt.Sprintf("'%s'", subject))
	script = strings.ReplaceAll(script, "::LocalMachine", "::CurrentUser")
	script = strings.ReplaceAll(script, "::new('Root', 'LocalMachine')", fmt.Sprintf("::new('%s', 'CurrentUser')", storeName))
	script = strings.ReplaceAll(script, "__TERMIK_PUBLIC_CERT__", publicCert)
	if err = trustSigningCertificate(thumb, script); err != nil {
		t.Fatal(err)
	}
	first, _, err := key.GetStringValue("TrustedCertThumbprints")
	if err != nil || !strings.HasPrefix(first, existing+",sha256:") || len(strings.Split(first, ",")) != 2 {
		t.Fatal("existing publisher not preserved")
	}
	if err = trustSigningCertificate(thumb, script); err != nil {
		t.Fatal(err)
	}
	second, _, err := key.GetStringValue("TrustedCertThumbprints")
	if err != nil || second != first {
		t.Fatal("repeating machine trust changed the publisher list")
	}
}

func TestCreateRDPSigningCertificate(t *testing.T) {
	subject := os.Getenv("TERMIK_TEST_CERT_SUBJECT")
	if subject == "" {
		t.Skip("temporary certificate creation not requested")
	}
	thumbprint, err := createSigningCertificate(subject)
	if err != nil {
		t.Fatal(err)
	}
	content, err := buildRDPFile(Config{Password: "test password"}, "127.0.0.1:12345")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.rdp")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := signRDPFile(path, thumbprint); err != nil {
		t.Fatalf("created certificate cannot sign: %v", err)
	}
}

func TestRDPFileSigningRejectsInvalidThumbprint(t *testing.T) {
	if err := signRDPFile(filepath.Join(t.TempDir(), "test.rdp"), "not-a-thumbprint"); err == nil {
		t.Fatal("expected invalid thumbprint to be rejected")
	}
}

func TestRDPFileSigningMissingCertificateKeepsOriginal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.rdp")
	original := []byte("full address:s:example.test:3389\r\n")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := signRDPFile(path, "0000000000000000000000000000000000000000"); err == nil {
		t.Fatal("expected missing certificate to fail")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(original) {
		t.Fatal("original RDP file was changed")
	}
	if _, err = os.Stat(path + ".sign.rdp"); !os.IsNotExist(err) {
		t.Fatal("temporary signing file was not removed")
	}
}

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

func TestPrinterRedirectionCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *bool
		want  string
	}{
		{"unspecified", nil, ""}, {"enabled", boolPtr(true), "redirectprinters:i:1\r\n"}, {"disabled", boolPtr(false), "redirectprinters:i:0\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content, err := buildRDPFile(Config{RedirectPrinters: tc.value}, "example.test:3389")
			if err != nil {
				t.Fatal(err)
			}
			if tc.value == nil && strings.Contains(content, "redirectprinters:") {
				t.Fatal("legacy configuration changed")
			}
			if tc.value != nil && !strings.Contains(content, tc.want) {
				t.Fatalf("missing %q", tc.want)
			}
		})
	}
}

func boolPtr(v bool) *bool { return &v }

func TestDriveRedirection(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		legacy     bool
		selected   []string
		want       string
		fail       bool
	}{
		{"legacy off", "", false, nil, "", false},
		{"legacy all", "", true, nil, "*", false},
		{"none", "none", true, nil, "", false},
		{"all", "all", false, nil, "*", false},
		{"selected", "selected", false, []string{"c:", "E:", "C:"}, "C:\\;E:\\;", false},
		{"empty", "selected", false, nil, "", true},
		{"injection", "selected", false, []string{"C:\r\nredirectprinters:i:1"}, "", true},
		{"unknown", "other", false, nil, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := driveRedirection(tc.mode, tc.legacy, tc.selected)
			if (err != nil) != tc.fail || got != tc.want {
				t.Fatalf("got %q, %v", got, err)
			}
			if err == nil {
				content, err := buildRDPFile(Config{DriveMode: tc.mode, RedirectDrives: tc.legacy, SelectedDrives: tc.selected}, "example.test:3389")
				if err != nil || !strings.Contains(content, "drivestoredirect:s:"+tc.want+"\r\n") {
					t.Fatal("incorrect RDP drive setting")
				}
			}
		})
	}
}

func TestListLocalDrives(t *testing.T) {
	drives, err := ListLocalDrives()
	if err != nil {
		t.Fatal(err)
	}
	if len(drives) == 0 {
		t.Fatal("Windows returned no logical drives")
	}
	for _, drive := range drives {
		if _, err := driveRedirection("selected", false, []string{drive}); err != nil {
			t.Fatalf("invalid drive %q: %v", drive, err)
		}
	}
}
