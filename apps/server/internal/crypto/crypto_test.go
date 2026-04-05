package crypto_test

import (
	"bytes"
	"testing"

	"github.com/mikekenway/strata/apps/server/internal/crypto"
)

var testMasterKey = []byte("0123456789abcdef0123456789abcdef")

func TestRoundtrip(t *testing.T) {
	enc := crypto.New(testMasterKey)
	plaintext := []byte("super secret value")
	envID := "env-123"

	ciphertext, err := enc.Encrypt(envID, plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	got, err := enc.Decrypt(envID, ciphertext)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}

	if !bytes.Equal(got, plaintext) {
		t.Fatalf("expected %q, got %q", plaintext, got)
	}
}

func TestDifferentEnvironmentsDifferentCiphertext(t *testing.T) {
	enc := crypto.New(testMasterKey)
	plaintext := []byte("same value")

	ct1, err := enc.Encrypt("env-a", plaintext)
	if err != nil {
		t.Fatalf("encrypt env-a: %v", err)
	}

	ct2, err := enc.Encrypt("env-b", plaintext)
	if err != nil {
		t.Fatalf("encrypt env-b: %v", err)
	}

	if bytes.Equal(ct1, ct2) {
		t.Fatal("expected different ciphertexts for different environments")
	}
}

func TestWrongEnvironmentDecryptFails(t *testing.T) {
	enc := crypto.New(testMasterKey)
	plaintext := []byte("secret")

	ciphertext, err := enc.Encrypt("env-correct", plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	_, err = enc.Decrypt("env-wrong", ciphertext)
	if err == nil {
		t.Fatal("expected decryption with wrong environment to fail")
	}
}

func TestTamperedCiphertextFails(t *testing.T) {
	enc := crypto.New(testMasterKey)
	plaintext := []byte("secret")
	envID := "env-123"

	ciphertext, err := enc.Encrypt(envID, plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	ciphertext[len(ciphertext)-1] ^= 0xff

	_, err = enc.Decrypt(envID, ciphertext)
	if err == nil {
		t.Fatal("expected decryption of tampered ciphertext to fail")
	}
}

func TestRandomNonce(t *testing.T) {
	enc := crypto.New(testMasterKey)
	plaintext := []byte("same input")
	envID := "env-123"

	ct1, err := enc.Encrypt(envID, plaintext)
	if err != nil {
		t.Fatalf("first encrypt: %v", err)
	}

	ct2, err := enc.Encrypt(envID, plaintext)
	if err != nil {
		t.Fatalf("second encrypt: %v", err)
	}

	if bytes.Equal(ct1, ct2) {
		t.Fatal("expected different ciphertexts due to random nonce")
	}
}
