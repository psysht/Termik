package bitwarden

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/hkdf"
	"golang.org/x/crypto/pbkdf2"
)

const (
	KDFPBKDF2   = 0
	KDFArgon2id = 1
)

type SymmetricKey struct {
	EncKey []byte // 32 bytes
	MacKey []byte // 32 bytes
}

// DeriveMasterKey implements the Bitwarden/Vaultwarden KDF (PBKDF2-SHA256 or Argon2id).
func DeriveMasterKey(password, email string, kdfType, iterations, memoryMB, parallelism int) ([]byte, error) {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if kdfType == KDFArgon2id {
		if iterations <= 0 {
			iterations = 3
		}
		if memoryMB <= 0 {
			memoryMB = 64
		}
		if parallelism <= 0 {
			parallelism = 4
		}
		salt := sha256.Sum256([]byte(normEmail))
		return argon2.IDKey([]byte(password), salt[:], uint32(iterations), uint32(memoryMB*1024), uint8(parallelism), 32), nil
	}

	// Default: PBKDF2-HMAC-SHA256
	if iterations <= 0 {
		iterations = 600000
	}
	return pbkdf2.Key([]byte(password), []byte(normEmail), iterations, 32, sha256.New), nil
}

// DeriveMasterPasswordHash computes the authentication hash sent to /connect/token (password grant).
func DeriveMasterPasswordHash(masterKey []byte, password string) string {
	h := pbkdf2.Key(masterKey, []byte(password), 1, 32, sha256.New)
	return base64.StdEncoding.EncodeToString(h)
}

// StretchMasterKey expands a 32-byte master key into EncKey (32B) and MacKey (32B) using HKDF-Expand-SHA256.
func StretchMasterKey(masterKey []byte) (SymmetricKey, error) {
	encKey := make([]byte, 32)
	if _, err := io.ReadFull(hkdf.Expand(sha256.New, masterKey, []byte("enc")), encKey); err != nil {
		return SymmetricKey{}, err
	}
	macKey := make([]byte, 32)
	if _, err := io.ReadFull(hkdf.Expand(sha256.New, masterKey, []byte("mac")), macKey); err != nil {
		return SymmetricKey{}, err
	}
	return SymmetricKey{EncKey: encKey, MacKey: macKey}, nil
}

// DecryptCipherString decrypts Bitwarden CipherStrings (Type 0: AesCbc256_B64, Type 2: AesCbc256_HmacSha256_B64).
func DecryptCipherString(cipherStr string, key SymmetricKey) ([]byte, error) {
	if cipherStr == "" {
		return nil, nil
	}
	dotIdx := strings.IndexByte(cipherStr, '.')
	if dotIdx <= 0 {
		return nil, errors.New("некорректный формат CipherString")
	}
	encType, err := strconv.Atoi(cipherStr[:dotIdx])
	if err != nil {
		return nil, fmt.Errorf("некорректный тип шифрования: %w", err)
	}
	parts := strings.Split(cipherStr[dotIdx+1:], "|")

	switch encType {
	case 0: // AesCbc256_B64
		if len(parts) < 2 {
			return nil, errors.New("некорректный формат CipherString типа 0")
		}
		iv, err := base64.StdEncoding.DecodeString(parts[0])
		if err != nil {
			return nil, err
		}
		ct, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			return nil, err
		}
		return decryptAESCBC(key.EncKey, iv, ct)

	case 2: // AesCbc256_HmacSha256_B64
		if len(parts) < 3 {
			return nil, errors.New("некорректный формат CipherString типа 2")
		}
		iv, err := base64.StdEncoding.DecodeString(parts[0])
		if err != nil {
			return nil, err
		}
		ct, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			return nil, err
		}
		macBytes, err := base64.StdEncoding.DecodeString(parts[2])
		if err != nil {
			return nil, err
		}

		mac := hmac.New(sha256.New, key.MacKey)
		mac.Write(iv)
		mac.Write(ct)
		expected := mac.Sum(nil)
		if !hmac.Equal(macBytes, expected) {
			return nil, errors.New("ошибка проверки целостности HMAC (неверный мастер-пароль или повреждённые данные)")
		}
		return decryptAESCBC(key.EncKey, iv, ct)

	default:
		return nil, fmt.Errorf("неподдерживаемый тип шифрования Bitwarden: %d", encType)
	}
}

// DecryptString is a helper returning UTF-8 string or empty string if input is empty.
func DecryptString(cipherStr string, key SymmetricKey) string {
	if cipherStr == "" {
		return ""
	}
	b, err := DecryptCipherString(cipherStr, key)
	if err != nil {
		return ""
	}
	return string(b)
}

// EncryptCipherStringType2 encrypts plaintext as Bitwarden Type 2 (used in unit tests).
func EncryptCipherStringType2(plaintext []byte, key SymmetricKey) (string, error) {
	block, err := aes.NewCipher(key.EncKey)
	if err != nil {
		return "", err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	padded := pkcs7Pad(plaintext, aes.BlockSize)
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)

	mac := hmac.New(sha256.New, key.MacKey)
	mac.Write(iv)
	mac.Write(ct)
	sig := mac.Sum(nil)

	return fmt.Sprintf("2.%s|%s|%s",
		base64.StdEncoding.EncodeToString(iv),
		base64.StdEncoding.EncodeToString(ct),
		base64.StdEncoding.EncodeToString(sig),
	), nil
}

// DecryptOrgKey decrypts an RSA-OAEP encrypted organization symmetric key (types 3, 4, 5, 6).
func DecryptOrgKey(cipherStr string, rsaPriv *rsa.PrivateKey) (SymmetricKey, error) {
	if rsaPriv == nil {
		return SymmetricKey{}, errors.New("отсутствует приватный RSA-ключ профиля")
	}
	dotIdx := strings.IndexByte(cipherStr, '.')
	if dotIdx <= 0 {
		return SymmetricKey{}, errors.New("некорректный org key CipherString")
	}
	encType, err := strconv.Atoi(cipherStr[:dotIdx])
	if err != nil {
		return SymmetricKey{}, err
	}
	parts := strings.Split(cipherStr[dotIdx+1:], "|")
	ct, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return SymmetricKey{}, err
	}

	var raw []byte
	switch encType {
	case 4, 6: // Rsa2048_OaepSha1
		raw, err = rsa.DecryptOAEP(sha1.New(), rand.Reader, rsaPriv, ct, nil)
	case 3, 5: // Rsa2048_OaepSha256
		raw, err = rsa.DecryptOAEP(sha256.New(), rand.Reader, rsaPriv, ct, nil)
	default:
		return SymmetricKey{}, fmt.Errorf("неподдерживаемый RSA тип ключа: %d", encType)
	}
	if err != nil {
		return SymmetricKey{}, err
	}
	if len(raw) != 64 {
		return SymmetricKey{}, fmt.Errorf("ожидался 64-байтный ключ организации, получено %d", len(raw))
	}
	return SymmetricKey{EncKey: raw[:32], MacKey: raw[32:64]}, nil
}

func ParsePKCS8RSAPrivateKey(der []byte) (*rsa.PrivateKey, error) {
	k, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("приватный ключ не является RSA")
	}
	return rsaKey, nil
}

func decryptAESCBC(encKey, iv, ct []byte) ([]byte, error) {
	if len(iv) != aes.BlockSize {
		return nil, errors.New("некорректная длина IV")
	}
	if len(ct) == 0 || len(ct)%aes.BlockSize != 0 {
		return nil, errors.New("некорректная длина шифртекста")
	}
	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil, err
	}
	plain := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ct)
	return pkcs7Unpad(plain, aes.BlockSize)
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - (len(data) % blockSize)
	out := make([]byte, len(data)+pad)
	copy(out, data)
	for i := len(data); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("некорректный padding")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > blockSize || pad > len(data) {
		return nil, errors.New("некорректное значение PKCS7 padding")
	}
	for i := len(data) - pad; i < len(data); i++ {
		if int(data[i]) != pad {
			return nil, errors.New("повреждённый PKCS7 padding")
		}
	}
	return data[:len(data)-pad], nil
}
