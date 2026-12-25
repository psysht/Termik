//go:build windows

package rdp

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/google/uuid"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/sys/windows"
)

type Config struct {
	Host               string   `json:"host"`
	Port               int      `json:"port"`
	Username           string   `json:"username"`
	Domain             string   `json:"domain"`
	Password           string   `json:"password"`
	FullScreen         bool     `json:"fullScreen"`
	Width              int      `json:"width"`
	Height             int      `json:"height"`
	UseAllMonitors     bool     `json:"useAllMonitors"`
	RedirectClipboard  bool     `json:"redirectClipboard"`
	RedirectDrives     bool     `json:"redirectDrives"`
	DriveMode          string   `json:"driveMode"`
	SelectedDrives     []string `json:"selectedDrives"`
	RedirectSmartCards bool     `json:"redirectSmartCards"`
	RedirectUSB        bool     `json:"redirectUsb"`
	IgnoreCertWarning  bool     `json:"ignoreCertWarning"`
	AudioMode          int      `json:"audioMode"` // 0=local, 1=remote, 2=none
	EnableNLA          bool     `json:"enableNla"`
	GatewayHost        string   `json:"gatewayHost"`
	SigningThumbprint  string   `json:"signingThumbprint"`
	RedirectPrinters   *bool    `json:"redirectPrinters"`
}

// Launch opens Windows native mstsc.exe with a temporary .rdp file.
// If sshClient is non-nil, a temporary local TCP tunnel is opened through SSH until mstsc exits.
func Launch(cfg Config, sshClient *gossh.Client, cleanupSSH func()) (string, error) {
	if cfg.Host == "" {
		if cleanupSSH != nil {
			cleanupSSH()
		}
		return "", errors.New("не указан RDP-хост")
	}
	port := cfg.Port
	if port <= 0 {
		port = 3389
	}

	targetAddr := net.JoinHostPort(cfg.Host, strconv.Itoa(port))
	connectAddr := targetAddr

	var ln net.Listener
	if sshClient != nil {
		var err error
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			if cleanupSSH != nil {
				cleanupSSH()
			}
			return "", fmt.Errorf("не удалось открыть локальный порт для RDP-туннеля: %w", err)
		}
		localPort := ln.Addr().(*net.TCPAddr).Port
		connectAddr = fmt.Sprintf("127.0.0.1:%d", localPort)

		go serveRDPTunnel(ln, sshClient, targetAddr)
	}

	rdpContent, err := buildRDPFile(cfg, connectAddr)
	if err != nil {
		if ln != nil {
			_ = ln.Close()
		}
		if cleanupSSH != nil {
			cleanupSSH()
		}
		return "", err
	}

	tmpPath := filepath.Join(os.TempDir(), fmt.Sprintf("termik-%s.rdp", uuid.NewString()))
	if err := os.WriteFile(tmpPath, []byte(rdpContent), 0o600); err != nil {
		if ln != nil {
			_ = ln.Close()
		}
		if cleanupSSH != nil {
			cleanupSSH()
		}
		return "", fmt.Errorf("не удалось создать временный .rdp файл: %w", err)
	}
	if cfg.SigningThumbprint != "" {
		if err := signRDPFile(tmpPath, cfg.SigningThumbprint); err != nil {
			_ = os.Remove(tmpPath)
			if ln != nil {
				_ = ln.Close()
			}
			if cleanupSSH != nil {
				cleanupSSH()
			}
			return "", fmt.Errorf("не удалось подписать RDP-файл: %w", err)
		}
	}

	cmd := exec.Command("mstsc.exe", tmpPath)
	if err := cmd.Start(); err != nil {
		_ = os.Remove(tmpPath)
		if ln != nil {
			_ = ln.Close()
		}
		if cleanupSSH != nil {
			cleanupSSH()
		}
		return "", fmt.Errorf("не удалось запустить mstsc.exe: %w", err)
	}

	// Clean up temporary .rdp file and optional SSH tunnel after mstsc exits
	go func() {
		// Give mstsc a moment to read the .rdp file, then wait for process exit
		_ = cmd.Wait()
		_ = os.Remove(tmpPath)
		if ln != nil {
			_ = ln.Close()
		}
		if cleanupSSH != nil {
			cleanupSSH()
		}
	}()

	// Also delete the .rdp file after 15 seconds even while mstsc stays open so credentials don't linger on disk
	go func() {
		time.Sleep(15 * time.Second)
		_ = os.Remove(tmpPath)
	}()

	if sshClient != nil {
		return fmt.Sprintf("Запущен mstsc.exe через SSH-туннель (%s → %s)", connectAddr, targetAddr), nil
	}
	return fmt.Sprintf("Запущен mstsc.exe (%s)", connectAddr), nil
}

func buildRDPFile(cfg Config, fullAddress string) (string, error) {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("full address:s:%s\r\n", fullAddress))

	user := cfg.Username
	if cfg.Domain != "" && user != "" && !strings.Contains(user, "\\") && !strings.Contains(user, "@") {
		user = cfg.Domain + "\\" + user
	}
	if user != "" {
		b.WriteString(fmt.Sprintf("username:s:%s\r\n", user))
	}

	if cfg.Password != "" {
		encHex, err := protectRDPPassword(cfg.Password)
		if err != nil {
			return "", fmt.Errorf("DPAPI шифрование пароля RDP: %w", err)
		}
		b.WriteString(fmt.Sprintf("password 51:b:%s\r\n", encHex))
		b.WriteString("prompt for credentials:i:0\r\n")
	} else {
		b.WriteString("prompt for credentials:i:1\r\n")
	}

	if cfg.FullScreen {
		b.WriteString("screen mode id:i:2\r\n")
	} else {
		b.WriteString("screen mode id:i:1\r\n")
		w := cfg.Width
		h := cfg.Height
		if w <= 0 {
			w = 1600
		}
		if h <= 0 {
			h = 900
		}
		b.WriteString(fmt.Sprintf("desktopwidth:i:%d\r\n", w))
		b.WriteString(fmt.Sprintf("desktopheight:i:%d\r\n", h))
	}

	if cfg.UseAllMonitors {
		b.WriteString("use multimon:i:1\r\n")
	} else {
		b.WriteString("use multimon:i:0\r\n")
	}

	b.WriteString("smart sizing:i:1\r\n")
	b.WriteString("dynamic resolution:i:1\r\n")

	if cfg.RedirectClipboard {
		b.WriteString("redirectclipboard:i:1\r\n")
	} else {
		b.WriteString("redirectclipboard:i:0\r\n")
	}
	if cfg.RedirectPrinters != nil {
		if *cfg.RedirectPrinters {
			b.WriteString("redirectprinters:i:1\r\n")
		} else {
			b.WriteString("redirectprinters:i:0\r\n")
		}
	}

	drives, err := driveRedirection(cfg.DriveMode, cfg.RedirectDrives, cfg.SelectedDrives)
	if err != nil {
		return "", err
	}
	b.WriteString("drivestoredirect:s:" + drives + "\r\n")

	if cfg.RedirectSmartCards {
		b.WriteString("redirectsmartcards:i:1\r\n")
	} else {
		b.WriteString("redirectsmartcards:i:0\r\n")
	}

	if cfg.RedirectUSB {
		b.WriteString("usbdevicestoredirect:s:*\r\n")
		b.WriteString("devicestoredirect:s:*\r\n")
	}

	b.WriteString(fmt.Sprintf("audiomode:i:%d\r\n", cfg.AudioMode))

	if cfg.EnableNLA {
		b.WriteString("enablecredsspsupport:i:1\r\n")
	} else {
		b.WriteString("enablecredsspsupport:i:0\r\n")
	}

	if cfg.GatewayHost != "" {
		b.WriteString(fmt.Sprintf("gatewayhostname:s:%s\r\n", cfg.GatewayHost))
		b.WriteString("gatewayusagemethod:i:1\r\n")
		b.WriteString("gatewayprofileusagemethod:i:1\r\n")
	}

	b.WriteString("negotiate security layer:i:1\r\n")
	if cfg.IgnoreCertWarning {
		b.WriteString("authentication level:i:0\r\n")
	} else {
		b.WriteString("authentication level:i:2\r\n")
	}
	return b.String(), nil
}

// protectRDPPassword encrypts UTF-16LE password bytes via Windows DPAPI CryptProtectData
// matching the exact format expected by mstsc.exe's `password 51:b:` field.
func protectRDPPassword(password string) (string, error) {
	u16 := utf16.Encode([]rune(password))
	raw := make([]byte, len(u16)*2)
	for i, v := range u16 {
		raw[i*2] = byte(v)
		raw[i*2+1] = byte(v >> 8)
	}

	var inBlob windows.DataBlob
	if len(raw) > 0 {
		inBlob.Data = &raw[0]
		inBlob.Size = uint32(len(raw))
	}
	var outBlob windows.DataBlob

	const cryptProtectUIForbidden = 0x1
	err := windows.CryptProtectData(&inBlob, nil, nil, 0, nil, cryptProtectUIForbidden, &outBlob)
	if err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.Data)))

	out := unsafe.Slice(outBlob.Data, outBlob.Size)
	return strings.ToUpper(hex.EncodeToString(out)), nil
}

func serveRDPTunnel(ln net.Listener, sshClient *gossh.Client, targetAddr string) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go func(local net.Conn) {
			defer local.Close()
			remote, err := sshClient.Dial("tcp", targetAddr)
			if err != nil {
				return
			}
			defer remote.Close()
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				_, _ = io.Copy(remote, local)
			}()
			go func() {
				defer wg.Done()
				_, _ = io.Copy(local, remote)
			}()
			wg.Wait()
		}(c)
	}
}
