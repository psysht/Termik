package vault

import (
	"path/filepath"
	"testing"

	"termik/internal/db"
)

func TestVaultLifecycle(t *testing.T) {
	tmp := t.TempDir()
	store, err := db.Open(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer store.Close()

	lockedEvents := 0
	v := New(store, func() { lockedEvents++ })

	if st := v.Status(); st.Initialized || st.Unlocked {
		t.Fatalf("expected uninitialized vault, got %+v", st)
	}

	if err := v.Setup("super-secret", 15); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if !v.IsUnlocked() {
		t.Fatal("expected unlocked after setup")
	}

	cipher, err := v.Encrypt([]byte("my-ssh-password"))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	plain, err := v.Decrypt(cipher)
	if err != nil || string(plain) != "my-ssh-password" {
		t.Fatalf("decrypt mismatch: %q, err=%v", plain, err)
	}

	v.Lock()
	if v.IsUnlocked() {
		t.Fatal("expected locked after Lock()")
	}
	if lockedEvents != 1 {
		t.Fatalf("expected 1 lock callback, got %d", lockedEvents)
	}
	if _, err := v.Decrypt(cipher); err != ErrLocked {
		t.Fatalf("expected ErrLocked, got %v", err)
	}

	if err := v.Unlock("wrong-password"); err != ErrInvalidPass {
		t.Fatalf("expected ErrInvalidPass, got %v", err)
	}
	if err := v.Unlock("super-secret"); err != nil {
		t.Fatalf("unlock: %v", err)
	}

	if err := v.ChangeMasterPassword("super-secret", "new-secret-2026"); err != nil {
		t.Fatalf("change password: %v", err)
	}

	// Ensure previously encrypted secrets still decrypt after master password rotation
	plain2, err := v.Decrypt(cipher)
	if err != nil || string(plain2) != "my-ssh-password" {
		t.Fatalf("decrypt after password change failed: %q, err=%v", plain2, err)
	}

	v.Lock()
	if err := v.Unlock("super-secret"); err != ErrInvalidPass {
		t.Fatalf("old password should fail, got %v", err)
	}
	if err := v.Unlock("new-secret-2026"); err != nil {
		t.Fatalf("new password should succeed, got %v", err)
	}
}
