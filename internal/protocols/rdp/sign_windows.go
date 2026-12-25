//go:build windows

package rdp

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
)

//go:embed sign_windows.ps1
var signingScript string

//go:embed trust_windows.ps1
var trustScript string

//go:embed trust_machine_windows.ps1
var machineTrustScript string

//go:embed trust_elevate_windows.ps1
var elevateTrustScript string

var thumbprintPattern = regexp.MustCompile(`^[0-9A-F]{40}$`)

func signRDPFile(path, thumbprint string) error {
	thumbprint = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(thumbprint), " ", ""))
	if !thumbprintPattern.MatchString(thumbprint) {
		return errors.New("укажите отпечаток сертификата из 40 шестнадцатеричных символов")
	}
	defer os.Remove(path + ".sign.rdp")
	units := utf16.Encode([]rune(signingScript))
	encoded := make([]byte, len(units)*2)
	for i, v := range units {
		binary.LittleEndian.PutUint16(encoded[i*2:], v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "TERMIK_RDP_FILE="+path, "TERMIK_RDP_CERT="+thumbprint)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return errors.New("время ожидания подписи истекло")
		}
		return errors.New("проверьте сертификат подписи с закрытым ключом и доступность rdpsign.exe; политика доверия Windows не изменялась")
	}
	return nil
}

// CreateSigningCertificate creates a separate, non-exportable key for this Windows user.
// It deliberately does not install a trusted root or change RDP policies.
func CreateSigningCertificate() (string, error) {
	return createSigningCertificate("CN=Termik RDP Local")
}

func createSigningCertificate(subject string) (string, error) {
	const script = `$ErrorActionPreference = 'Stop'; $env:PSModulePath = Join-Path $env:SystemRoot 'System32\WindowsPowerShell\v1.0\Modules'; Import-Module Microsoft.PowerShell.Security; Import-Module PKI; $cert = New-SelfSignedCertificate -Type CodeSigningCert -Subject $env:TERMIK_CERT_SUBJECT -CertStoreLocation 'Cert:\CurrentUser\My' -KeyExportPolicy NonExportable -NotAfter (Get-Date).AddYears(2); [Console]::Write($cert.Thumbprint)`
	units := utf16.Encode([]rune(script))
	encoded := make([]byte, len(units)*2)
	for i, v := range units {
		binary.LittleEndian.PutUint16(encoded[i*2:], v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "TERMIK_CERT_SUBJECT="+subject)
	output, err := cmd.Output()
	if err != nil {
		return "", errors.New("не удалось создать сертификат в личном хранилище текущего пользователя Windows")
	}
	thumbprint := strings.ToUpper(strings.TrimSpace(string(output)))
	if !thumbprintPattern.MatchString(thumbprint) {
		return "", errors.New("не удалось получить отпечаток созданного сертификата")
	}
	return thumbprint, nil
}

func TrustSigningCertificate(thumbprint string) error {
	return trustSigningCertificate(thumbprint, trustScript)
}

// TrustSigningCertificateForComputer requests UAC and passes only the public certificate
// to the elevated process; the signing key remains in the original user's store.
func TrustSigningCertificateForComputer(thumbprint string) error {
	thumbprint = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(thumbprint), " ", ""))
	if !thumbprintPattern.MatchString(thumbprint) {
		return errors.New("укажите отпечаток сертификата Termik из 40 шестнадцатеричных символов")
	}
	encode := func(s string) string {
		units := utf16.Encode([]rune(s))
		data := make([]byte, len(units)*2)
		for i, v := range units {
			binary.LittleEndian.PutUint16(data[i*2:], v)
		}
		return base64.StdEncoding.EncodeToString(data)
	}
	launcher := strings.Replace(elevateTrustScript, "__TERMIK_HELPER__", encode(machineTrustScript), 1)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encode(launcher))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "TERMIK_RDP_CERT="+thumbprint)
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			switch exit.ExitCode() {
			case 10:
				return errors.New("сертификат Termik с доступным закрытым ключом не найден или срок его действия истёк")
			case 12:
				return errors.New("неподдерживаемый тип существующей политики доверенных издателей RDP")
			case 13:
				return errors.New("не удалось полностью отменить настройку доверия; проверьте корневое хранилище и политику RDP Windows")
			case 15, 16:
				return errors.New("Windows не разрешила настроить доверенное корневое хранилище компьютера")
			case 17:
				return errors.New("Windows не разрешила изменить политику доверенных издателей для компьютера")
			case 18:
				return errors.New("запрос прав администратора отменён")
			case 19:
				return errors.New("не удалось запустить настройку с правами администратора")
			}
		}
		return errors.New("не удалось настроить доверие для компьютера; проверьте права и политики Windows")
	}
	return nil
}

func trustSigningCertificate(thumbprint, script string) error {
	thumbprint = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(thumbprint), " ", ""))
	if !thumbprintPattern.MatchString(thumbprint) {
		return errors.New("укажите отпечаток сертификата Termik из 40 шестнадцатеричных символов")
	}
	units := utf16.Encode([]rune(script))
	encoded := make([]byte, len(units)*2)
	for i, v := range units {
		binary.LittleEndian.PutUint16(encoded[i*2:], v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "TERMIK_RDP_CERT="+thumbprint)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return errors.New("время ожидания истекло; проверьте хранилище сертификатов и политику RDP Windows")
		}
		if exit, ok := err.(*exec.ExitError); ok {
			switch exit.ExitCode() {
			case 10:
				return errors.New("сертификат Termik с доступным закрытым ключом не найден или срок его действия истёк")
			case 11:
				return errors.New("доверенные издатели RDP заданы политикой компьютера; обратитесь к администратору")
			case 12:
				return errors.New("неподдерживаемый тип существующей политики доверенных издателей RDP")
			case 13:
				return errors.New("не удалось полностью отменить настройку доверия; проверьте корневое хранилище и политику RDP Windows")
			case 15:
				return errors.New("Windows не разрешила открыть корневое хранилище текущего пользователя для записи")
			case 16:
				return errors.New("Windows не добавила сертификат в корневое хранилище текущего пользователя; проверьте запрос безопасности и ограничения Windows")
			case 17:
				return errors.New("Windows не сохранила политику доверенных издателей RDP; проверьте права и действующие политики")
			}
		}
		return errors.New("не удалось настроить доверие в Windows; проверьте права и политики безопасности")
	}
	return nil
}
