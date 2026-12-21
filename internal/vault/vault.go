package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"

	"termik/internal/db"
)

const (
	defaultKDFTime    uint32 = 3
	defaultKDFMemory  uint32 = 64 * 1024 // 64 MiB
	defaultKDFThreads uint8  = 4
	keyLen            uint32 = 32
	saltLen                  = 32
	checkPlaintext           = "termik-vault-check-v1"
)

var (
	ErrNotInitialized = errors.New("сейф ещё не инициализирован")
	ErrAlreadyInit    = errors.New("сейф уже настроен")
	ErrLocked         = errors.New("сейф заблокирован")
	ErrInvalidPass    = errors.New("неверный мастер-пароль")
	ErrWeakPassword   = errors.New("мастер-пароль должен содержать минимум 4 символа")
)

type Status struct {
	Initialized    bool `json:"initialized"`
	Unlocked       bool `json:"unlocked"`
	LockTimeoutMin int  `json:"lockTimeoutMin"`
}

type Vault struct {
	mu       sync.RWMutex
	store    *db.Store
	dek      []byte
	timeout  time.Duration
	timer    *time.Timer
	onLocked func()
}

func New(store *db.Store, onLocked func()) *Vault {
	v := &Vault{
		store:    store,
		timeout:  15 * time.Minute,
		onLocked: onLocked,
	}
	if meta, err := store.GetVaultMeta(); err == nil && meta.LockTimeoutMin >= 0 {
		v.timeout = time.Duration(meta.LockTimeoutMin) * time.Minute
	}
	return v
}

func (v *Vault) Status() Status {
	v.mu.RLock()
	defer v.mu.RUnlock()

	meta, err := v.store.GetVaultMeta()
	if err != nil {
		return Status{
			Initialized:    false,
			Unlocked:       false,
			LockTimeoutMin: 15,
		}
	}
	return Status{
		Initialized:    true,
		Unlocked:       len(v.dek) == int(keyLen),
		LockTimeoutMin: meta.LockTimeoutMin,
	}
}

func (v *Vault) IsUnlocked() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return len(v.dek) == int(keyLen)
}

func (v *Vault) Setup(masterPassword string, lockTimeoutMin int) error {
	if len(masterPassword) < 4 {
		return ErrWeakPassword
	}
	if lockTimeoutMin < 0 {
		lockTimeoutMin = 0
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	if _, err := v.store.GetVaultMeta(); err == nil {
		return ErrAlreadyInit
	}

	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return fmt.Errorf("generate salt: %w", err)
	}
	dek := make([]byte, keyLen)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return fmt.Errorf("generate dek: %w", err)
	}

	kek := argon2.IDKey([]byte(masterPassword), salt, defaultKDFTime, defaultKDFMemory, defaultKDFThreads, keyLen)
	defer zeroBytes(kek)

	encryptedDEK, err := encryptGCM(kek, dek)
	if err != nil {
		zeroBytes(dek)
		return err
	}
	checkCipher, err := encryptGCM(dek, []byte(checkPlaintext))
	if err != nil {
		zeroBytes(dek)
		return err
	}

	meta := &db.VaultMeta{
		KDFSalt:        salt,
		KDFTime:        defaultKDFTime,
		KDFMemory:      defaultKDFMemory,
		KDFThreads:     defaultKDFThreads,
		EncryptedDEK:   encryptedDEK,
		CheckCipher:    checkCipher,
		LockTimeoutMin: lockTimeoutMin,
	}
	if err := v.store.SaveVaultMeta(meta); err != nil {
		zeroBytes(dek)
		return err
	}

	v.dek = dek
	v.timeout = time.Duration(lockTimeoutMin) * time.Minute
	v.resetTimerLocked()
	return nil
}

func (v *Vault) Unlock(masterPassword string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	meta, err := v.store.GetVaultMeta()
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return ErrNotInitialized
		}
		return err
	}

	kek := argon2.IDKey([]byte(masterPassword), meta.KDFSalt, meta.KDFTime, meta.KDFMemory, meta.KDFThreads, keyLen)
	defer zeroBytes(kek)

	dek, err := decryptGCM(kek, meta.EncryptedDEK)
	if err != nil {
		return ErrInvalidPass
	}
	check, err := decryptGCM(dek, meta.CheckCipher)
	if err != nil || string(check) != checkPlaintext {
		zeroBytes(dek)
		return ErrInvalidPass
	}

	zeroBytes(v.dek)
	v.dek = dek
	v.timeout = time.Duration(meta.LockTimeoutMin) * time.Minute
	v.resetTimerLocked()
	return nil
}

func (v *Vault) Lock() {
	v.mu.Lock()
	wasUnlocked := len(v.dek) > 0
	zeroBytes(v.dek)
	v.dek = nil
	if v.timer != nil {
		v.timer.Stop()
		v.timer = nil
	}
	cb := v.onLocked
	v.mu.Unlock()

	if wasUnlocked && cb != nil {
		cb()
	}
}

func (v *Vault) ChangeMasterPassword(oldPassword, newPassword string) error {
	if len(newPassword) < 4 {
		return ErrWeakPassword
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	meta, err := v.store.GetVaultMeta()
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return ErrNotInitialized
		}
		return err
	}

	oldKEK := argon2.IDKey([]byte(oldPassword), meta.KDFSalt, meta.KDFTime, meta.KDFMemory, meta.KDFThreads, keyLen)
	defer zeroBytes(oldKEK)

	dek, err := decryptGCM(oldKEK, meta.EncryptedDEK)
	if err != nil {
		return ErrInvalidPass
	}
	check, err := decryptGCM(dek, meta.CheckCipher)
	if err != nil || string(check) != checkPlaintext {
		zeroBytes(dek)
		return ErrInvalidPass
	}

	newSalt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, newSalt); err != nil {
		zeroBytes(dek)
		return err
	}
	newKEK := argon2.IDKey([]byte(newPassword), newSalt, defaultKDFTime, defaultKDFMemory, defaultKDFThreads, keyLen)
	defer zeroBytes(newKEK)

	newEncryptedDEK, err := encryptGCM(newKEK, dek)
	if err != nil {
		zeroBytes(dek)
		return err
	}

	meta.KDFSalt = newSalt
	meta.KDFTime = defaultKDFTime
	meta.KDFMemory = defaultKDFMemory
	meta.KDFThreads = defaultKDFThreads
	meta.EncryptedDEK = newEncryptedDEK

	if err := v.store.SaveVaultMeta(meta); err != nil {
		zeroBytes(dek)
		return err
	}

	zeroBytes(v.dek)
	v.dek = dek
	v.resetTimerLocked()
	return nil
}

func (v *Vault) SetLockTimeout(minutes int) error {
	if minutes < 0 {
		minutes = 0
	}
	v.mu.Lock()
	defer v.mu.Unlock()

	if err := v.store.UpdateVaultLockTimeout(minutes); err != nil {
		return err
	}
	v.timeout = time.Duration(minutes) * time.Minute
	if len(v.dek) > 0 {
		v.resetTimerLocked()
	}
	return nil
}

func (v *Vault) Touch() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.dek) > 0 {
		v.resetTimerLocked()
	}
}

func (v *Vault) Encrypt(plaintext []byte) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.dek) != int(keyLen) {
		return nil, ErrLocked
	}
	v.resetTimerLocked()
	return encryptGCM(v.dek, plaintext)
}

func (v *Vault) Decrypt(ciphertext []byte) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.dek) != int(keyLen) {
		return nil, ErrLocked
	}
	v.resetTimerLocked()
	return decryptGCM(v.dek, ciphertext)
}

func (v *Vault) resetTimerLocked() {
	if v.timer != nil {
		v.timer.Stop()
		v.timer = nil
	}
	if v.timeout <= 0 {
		return
	}
	v.timer = time.AfterFunc(v.timeout, func() {
		v.Lock()
	})
}

func encryptGCM(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decryptGCM(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(ciphertext) < ns {
		return nil, errors.New("ciphertext too short")
	}
	nonce, body := ciphertext[:ns], ciphertext[ns:]
	return gcm.Open(nil, nonce, body, nil)
}

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
