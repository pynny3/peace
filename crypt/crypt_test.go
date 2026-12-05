package crypt

import (
	"strings"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	plaintext := "Peace encrypt/decrypt: こんにちは"

	ciphertext, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ciphertext, ciphertextPrefix) {
		t.Fatalf("ciphertext = %q, want prefix %q", ciphertext, ciphertextPrefix)
	}
	if strings.Contains(ciphertext, plaintext) {
		t.Fatal("ciphertext contains plaintext")
	}

	got, err := Decrypt(ciphertext, key)
	if err != nil {
		t.Fatal(err)
	}
	if got != plaintext {
		t.Fatalf("Decrypt() = %q, want %q", got, plaintext)
	}
}

func TestEncryptUsesRandomNonce(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	first, err := Encrypt("same plaintext", key)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Encrypt("same plaintext", key)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("Encrypt() returned identical ciphertexts for repeated plaintext")
	}
}

func TestDecryptRejectsTamperingAndWrongKey(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	ciphertext, err := Encrypt("secret", key)
	if err != nil {
		t.Fatal(err)
	}

	otherKey := []byte("abcdef0123456789abcdef0123456789")
	tampered := []byte(ciphertext)
	tamperedIndex := len(ciphertextPrefix)
	if tampered[tamperedIndex] == 'A' {
		tampered[tamperedIndex] = 'B'
	} else {
		tampered[tamperedIndex] = 'A'
	}
	for name, testCase := range map[string]struct {
		ciphertext string
		key        []byte
	}{
		"tampered": {
			ciphertext: string(tampered),
			key:        key,
		},
		"wrong key": {
			ciphertext: ciphertext,
			key:        otherKey,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Decrypt(testCase.ciphertext, testCase.key); err == nil {
				t.Fatal("Decrypt() succeeded, want authentication error")
			}
		})
	}
}

func TestEncryptAndDecryptRequireAES256Key(t *testing.T) {
	if _, err := Encrypt("secret", []byte("short")); err == nil {
		t.Fatal("Encrypt() error = nil, want key length error")
	}
	if _, err := Decrypt("peace:v1:invalid", []byte("short")); err == nil {
		t.Fatal("Decrypt() error = nil, want key length error")
	}
}

func TestGenerateKeyReturnsAES256Key(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	if len(key) != 32 {
		t.Fatalf("GenerateKey() returned %d bytes, want 32", len(key))
	}
	if err := ValidateKey(key); err != nil {
		t.Fatalf("generated key is invalid: %v", err)
	}
}
