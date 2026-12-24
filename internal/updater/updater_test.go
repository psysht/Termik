package updater

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestSelectReleaseChannels(t *testing.T) {
	releases := []Release{{Tag: "v1.0.0"}, {Tag: "v1.1.0-beta.2", Prerelease: true}, {Tag: "v1.1.0-beta.10", Prerelease: true}, {Tag: "v9.0.0", Draft: true}}
	for _, tc := range []struct {
		current, want string
		newer         bool
	}{
		{"0.9.0", "v1.0.0", true}, {"1.0.0", "v1.0.0", false}, {"1.1.0-beta.2", "v1.1.0-beta.10", true}, {"1.1.0", "v1.0.0", false},
	} {
		r, err := Select(releases, tc.current)
		if err != nil || r.Tag != tc.want || r.Newer != tc.newer {
			t.Errorf("%s: release=%+v err=%v", tc.current, r, err)
		}
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDownloadVerifiesAndExtracts(t *testing.T) {
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	w, _ := z.Create("termik.exe")
	_, _ = w.Write(bytes.Repeat([]byte("x"), 50000))
	_ = z.Close()
	data := archive.Bytes()
	hash := sha256.Sum256(data)
	name := "Termik-v1.2.0-windows-amd64-portable.zip"
	base := repo + "/releases/download/v1.2.0/"
	r := &Release{Tag: "v1.2.0", Newer: true, Assets: []Asset{{Name: name, URL: base + name, Size: int64(len(data))}, {Name: "SHA256SUMS.txt", URL: base + "SHA256SUMS.txt"}}}
	original := client.Transport
	defer func() { client.Transport = original }()
	validHash := true
	client.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		body := data
		if strings.HasSuffix(req.URL.Path, "SHA256SUMS.txt") {
			value := fmt.Sprintf("%x", hash)
			if !validHash {
				value = strings.Repeat("0", 64)
			}
			body = []byte(value + "  " + name + "\n")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header), Request: req}, nil
	})
	dir, file, err := Download(context.Background(), r, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if info, e := os.Stat(file); e != nil || info.Size() != 50000 {
		t.Fatalf("extracted file: %v %v", info, e)
	}
	validHash = false
	if _, _, err = Download(context.Background(), r, true, nil); err == nil {
		t.Fatal("incorrect checksum accepted")
	}
	r.Assets[0].URL = "https://evil.example/Termik.zip"
	if _, _, err = Download(context.Background(), r, true, nil); err == nil {
		t.Fatal("untrusted URL accepted")
	}
}

func TestDownloadInstallerAndMissingSums(t *testing.T) {
	data := []byte("installer package")
	sum := sha256.Sum256(data)
	name := "Termik-v1.2.0-windows-amd64-setup.exe"
	base := repo + "/releases/download/v1.2.0/"
	r := &Release{Tag: "v1.2.0", Newer: true, Assets: []Asset{{Name: name, URL: base + name, Size: int64(len(data))}, {Name: "SHA256SUMS.txt", URL: base + "SHA256SUMS.txt"}}}
	original := client.Transport
	defer func() { client.Transport = original }()
	client.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		body := data
		if strings.HasSuffix(req.URL.Path, "SHA256SUMS.txt") {
			body = []byte(fmt.Sprintf("%x  %s\n", sum, name))
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header), Request: req}, nil
	})
	dir, file, err := Download(context.Background(), r, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	got, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("installer: %q, %v", got, err)
	}
	r.Assets = r.Assets[:1]
	if _, _, err = Download(context.Background(), r, false, nil); err == nil {
		t.Fatal("missing sums accepted")
	}
}
