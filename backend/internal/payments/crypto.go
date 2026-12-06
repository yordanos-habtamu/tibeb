package payments

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// deriveKey derives a deterministic 32-byte AES-256 key from the configured master key string.
func deriveKey(masterKey string) []byte {
	sum := sha256.Sum256([]byte("tibeb-payment-vault-v1:" + masterKey))
	return sum[:]
}

// EncryptString encrypts plaintext with AES-256-GCM and returns a versioned base64 string.
func EncryptString(masterKey, plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	block, err := aes.NewCipher(deriveKey(masterKey))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return "v1:" + base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptString decrypts a value produced by EncryptString.
func DecryptString(masterKey, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	raw := strings.TrimPrefix(encoded, "v1:")
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(deriveKey(masterKey))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// EncryptSecrets serializes and encrypts GatewaySecrets using AES-256-GCM.
func EncryptSecrets(masterKey string, s GatewaySecrets) (string, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return EncryptString(masterKey, string(b))
}

// DecryptSecrets decrypts and unmarshals GatewaySecrets.
func DecryptSecrets(masterKey, encoded string) (GatewaySecrets, error) {
	var s GatewaySecrets
	if encoded == "" {
		return s, nil
	}
	plain, err := DecryptString(masterKey, encoded)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal([]byte(plain), &s); err != nil {
		return s, err
	}
	return s, nil
}

// MaskSecret returns a safe preview (e.g. "sk_l••••9a4f") so raw API keys are never exposed in Admin API responses.
func MaskSecret(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if len(v) <= 8 {
		return "••••••••"
	}
	return v[:4] + "••••" + v[len(v)-4:]
}
