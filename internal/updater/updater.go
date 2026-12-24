package updater

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const repo = "https://github.com/psysht/Termik"
const API = "https://api.github.com/repos/psysht/Termik/releases?per_page=100"
const maxPackage = 200 << 20

type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}
type Release struct {
	Tag        string  `json:"tag_name"`
	URL        string  `json:"html_url"`
	Notes      string  `json:"body"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []Asset `json:"assets"`
	Newer      bool    `json:"newer"`
}

var client = &http.Client{Timeout: 4 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) >= 8 || req.URL.Scheme != "https" {
		return errors.New("небезопасное перенаправление")
	}
	h := strings.ToLower(req.URL.Hostname())
	if h != "github.com" && h != "release-assets.githubusercontent.com" && h != "objects.githubusercontent.com" {
		return errors.New("неизвестный сервер загрузки")
	}
	return nil
}}

func request(ctx context.Context, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Termik-updater")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub: HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func canonical(v string) string {
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	return v
}

func Select(releases []Release, current string) (*Release, error) {
	current = canonical(current)
	if !semver.IsValid(current) {
		return nil, errors.New("некорректная текущая версия")
	}
	allowPre := semver.Prerelease(current) != ""
	var best *Release
	for i := range releases {
		r := &releases[i]
		v := canonical(r.Tag)
		if r.Draft || !semver.IsValid(v) || (!allowPre && (r.Prerelease || semver.Prerelease(v) != "")) {
			continue
		}
		if best == nil || semver.Compare(v, canonical(best.Tag)) > 0 {
			best = r
		}
	}
	if best == nil {
		return nil, errors.New("подходящие релизы GitHub не найдены")
	}
	best.Newer = semver.Compare(canonical(best.Tag), current) > 0
	return best, nil
}

func Check(ctx context.Context, current string) (*Release, error) {
	resp, err := request(ctx, API)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var releases []Release
	if err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&releases); err != nil {
		return nil, err
	}
	return Select(releases, current)
}

func trustedAsset(a Asset, tag string) bool {
	u, err := url.Parse(a.URL)
	return err == nil && u.Scheme == "https" && u.Host == "github.com" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && u.EscapedPath() == "/psysht/Termik/releases/download/"+url.PathEscape(tag)+"/"+url.PathEscape(a.Name)
}

func asset(r *Release, name string) (Asset, error) {
	for _, a := range r.Assets {
		if a.Name == name && trustedAsset(a, r.Tag) {
			return a, nil
		}
	}
	return Asset{}, fmt.Errorf("в релизе отсутствует файл %s", name)
}

// Download verifies the package before returning its private staging directory.
func Download(ctx context.Context, r *Release, portable bool, progress func(int)) (string, string, error) {
	if !r.Newer || !semver.IsValid(r.Tag) {
		return "", "", errors.New("некорректная версия обновления")
	}
	suffix := "-windows-amd64-setup.exe"
	if portable {
		suffix = "-windows-amd64-portable.zip"
	}
	name := "Termik-" + r.Tag + suffix
	pkg, err := asset(r, name)
	if err != nil {
		return "", "", err
	}
	sums, err := asset(r, "SHA256SUMS.txt")
	if err != nil {
		return "", "", err
	}
	resp, err := request(ctx, sums.URL)
	if err != nil {
		return "", "", err
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	resp.Body.Close()
	if err != nil || len(data) > 65536 {
		return "", "", errors.New("не удалось прочитать контрольные суммы")
	}
	want := ""
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			if want != "" {
				return "", "", errors.New("повтор контрольной суммы")
			}
			want = fields[0]
		}
	}
	if b, e := hex.DecodeString(want); e != nil || len(b) != sha256.Size {
		return "", "", errors.New("контрольная сумма пакета отсутствует или некорректна")
	}
	if pkg.Size <= 0 || pkg.Size > maxPackage {
		return "", "", errors.New("некорректный размер пакета")
	}
	dir, err := os.MkdirTemp("", "termik-update-*")
	if err != nil {
		return "", "", err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", "", err
	}
	resp, err = request(ctx, pkg.URL)
	if err != nil {
		f.Close()
		return "", "", err
	}
	h := sha256.New()
	buf := make([]byte, 32768)
	var total int64
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			total += int64(n)
			if total > pkg.Size || total > maxPackage {
				err = errors.New("превышен размер пакета")
				break
			}
			if _, err = io.MultiWriter(f, h).Write(buf[:n]); err != nil {
				break
			}
			if progress != nil {
				progress(int(total * 95 / pkg.Size))
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			err = readErr
			break
		}
	}
	resp.Body.Close()
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", "", err
	}
	if total != pkg.Size || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return "", "", errors.New("размер или SHA-256 пакета не совпадает")
	}
	if portable {
		z, e := zip.OpenReader(path)
		if e != nil {
			return "", "", e
		}
		defer z.Close()
		var exe *zip.File
		for _, entry := range z.File {
			if entry.Name == "termik.exe" {
				if exe != nil {
					return "", "", errors.New("повтор termik.exe в архиве")
				}
				exe = entry
			}
		}
		if exe == nil || exe.UncompressedSize64 < 40960 || exe.UncompressedSize64 > maxPackage || !exe.Mode().IsRegular() {
			return "", "", errors.New("в архиве нет корректного termik.exe")
		}
		src, e := exe.Open()
		if e != nil {
			return "", "", e
		}
		defer src.Close()
		path = filepath.Join(dir, "termik.exe")
		dst, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return "", "", e
		}
		written, e := io.Copy(dst, io.LimitReader(src, maxPackage+1))
		ce := dst.Close()
		if e != nil {
			return "", "", e
		}
		if ce != nil {
			return "", "", ce
		}
		if written != int64(exe.UncompressedSize64) || written > maxPackage {
			return "", "", errors.New("некорректный размер termik.exe в архиве")
		}
	}
	if progress != nil {
		progress(100)
	}
	ok = true
	return dir, path, nil
}
