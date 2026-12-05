package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

const ciphertextPrefix = "peace:v1:"

// GenerateKey returns a cryptographically random AES-256 key.
func GenerateKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

// ValidateKey reports whether key is a valid AES-256 key.
func ValidateKey(key []byte) error {
	if len(key) != 32 {
		return errors.New("encryption key must be exactly 32 bytes for AES-256")
	}
	return nil
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Encrypt protects plaintext with AES-256-GCM and returns a versioned,
// base64-encoded value containing the random nonce and authenticated ciphertext.
func Encrypt(plaintext string, key []byte) (string, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	encrypted := aead.Seal(nil, nonce, []byte(plaintext), []byte(ciphertextPrefix))
	payload := append(nonce, encrypted...)
	return ciphertextPrefix + base64.StdEncoding.EncodeToString(payload), nil
}

// Decrypt authenticates and decrypts a value produced by Encrypt.
func Decrypt(ciphertext string, key []byte) (string, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(ciphertext, ciphertextPrefix) {
		return "", errors.New("unsupported ciphertext format")
	}

	payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(ciphertext, ciphertextPrefix))
	if err != nil {
		return "", errors.New("invalid ciphertext encoding")
	}
	if len(payload) < aead.NonceSize()+aead.Overhead() {
		return "", errors.New("ciphertext is too short")
	}

	nonce, encrypted := payload[:aead.NonceSize()], payload[aead.NonceSize():]
	plaintext, err := aead.Open(nil, nonce, encrypted, []byte(ciphertextPrefix))
	if err != nil {
		return "", errors.New("ciphertext authentication failed")
	}
	return string(plaintext), nil
}
