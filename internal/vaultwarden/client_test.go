package vaultwarden

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVaultwardenCryptoAndSyncEndToEnd(t *testing.T) {
	email := "admin@example.ru"
	masterPass := "MyVaultMaster2026!"

	// Prepare keys exactly like a real Vaultwarden server would store them
	masterKey, err := DeriveMasterKey(masterPass, email, KDFArgon2id, 2, 16, 2)
	if err != nil {
		t.Fatalf("derive master key: %v", err)
	}
	stretched, err := StretchMasterKey(masterKey)
	if err != nil {
		t.Fatalf("stretch: %v", err)
	}

	rawVaultKey := make([]byte, 64)
	_, _ = rand.Read(rawVaultKey)
	vaultKey := SymmetricKey{EncKey: rawVaultKey[:32], MacKey: rawVaultKey[32:64]}

	protectedKey, err := EncryptCipherStringType2(rawVaultKey, stretched)
	if err != nil {
		t.Fatalf("encrypt vault key: %v", err)
	}

	encName, _ := EncryptCipherStringType2([]byte("Prod SSH Server"), vaultKey)
	encUser, _ := EncryptCipherStringType2([]byte("deploy"), vaultKey)
	encPass, _ := EncryptCipherStringType2([]byte("s3cr3t-ssh-pass"), vaultKey)
	encURI, _ := EncryptCipherStringType2([]byte("ssh://10.0.0.5"), vaultKey)
	encFieldName, _ := EncryptCipherStringType2([]byte("passphrase"), vaultKey)
	encFieldVal, _ := EncryptCipherStringType2([]byte("key-pass-99"), vaultKey)

	// Start mock Vaultwarden HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/identity/accounts/prelogin", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"kdf":            KDFArgon2id,
			"kdfIterations":  2,
			"kdfMemory":      16,
			"kdfParallelism": 2,
		})
	})
	mux.HandleFunc("/identity/connect/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.FormValue("client_id") != "user.test" {
			http.Error(w, "invalid_client", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":   "mock-jwt-token",
			"Key":            protectedKey,
			"Kdf":            KDFArgon2id,
			"KdfIterations":  2,
			"KdfMemory":      16,
			"KdfParallelism": 2,
		})
	})
	mux.HandleFunc("/api/sync", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mock-jwt-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"profile": map[string]any{
				"email": email,
				"key":   protectedKey,
			},
			"ciphers": []any{
				map[string]any{
					"id":   "item-123",
					"type": 1,
					"name": encName,
					"login": map[string]any{
						"username": encUser,
						"password": encPass,
						"uris":     []any{map[string]any{"uri": encURI}},
					},
					"fields": []any{
						map[string]any{"name": encFieldName, "value": encFieldVal, "type": 1},
					},
				},
			},
		})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := NewClient()
	count, err := client.Sync(context.Background(), AuthConfig{
		ServerURL:      srv.URL,
		Mode:           "api_key",
		Email:          email,
		ClientID:       "user.test",
		ClientSecret:   "secret-xyz",
		MasterPassword: masterPass,
	})
	if err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 item, got %d", count)
	}

	item, ok := client.GetItem("item-123")
	if !ok {
		t.Fatal("item-123 not found")
	}
	if item.Name != "Prod SSH Server" || item.Username != "deploy" || item.Password != "s3cr3t-ssh-pass" || item.Passphrase != "key-pass-99" {
		t.Fatalf("unexpected decrypted item: %+v", item)
	}

	// Verify HMAC tamper rejection
	tampered := encPass[:len(encPass)-2] + "AA"
	if _, err := DecryptCipherString(tampered, vaultKey); err == nil {
		t.Fatal("expected HMAC verification error on tampered ciphertext")
	}
}
