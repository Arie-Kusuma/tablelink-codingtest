package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"golang.org/x/crypto/scrypt"
)

const (
	keyLen   = 32 // 256 bits
	saltLen  = 16
	nonceLen = 12
	// scrypt parameters; tune as needed
	scryptN = 1 << 15
	scryptR = 8
	scryptP = 1
)

// deriveKey derives a key from the password and salt using scrypt
func deriveKey(password string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, keyLen)
}

// EncryptAES256GCM encrypts plaintext with the given secret (password).
// Returns a base64 string which encodes salt || nonce || ciphertext.
func EncryptAES256GCM(secret string, plaintext []byte) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", err
	}

	key, err := deriveKey(secret, salt)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aesgcm.Seal(nil, nonce, plaintext, nil)

	// Combine salt + nonce + ciphertext
	combined := make([]byte, 0, saltLen+nonceLen+len(ciphertext))
	combined = append(combined, salt...)
	combined = append(combined, nonce...)
	combined = append(combined, ciphertext...)

	encoded := base64.RawStdEncoding.EncodeToString(combined)
	return encoded, nil
}

// DecryptAES256GCM decrypts the base64 encoded string produced by EncryptAES256GCM.
// It expects salt || nonce || ciphertext in the data.
func DecryptAES256GCM(secret string, dataB64 string) ([]byte, error) {
	combined, err := base64.RawStdEncoding.DecodeString(dataB64)
	if err != nil {
		return nil, err
	}

	if len(combined) < saltLen+nonceLen {
		return nil, fmt.Errorf("data too short")
	}

	salt := combined[:saltLen]
	nonce := combined[saltLen : saltLen+nonceLen]
	ciphertext := combined[saltLen+nonceLen:]

	key, err := deriveKey(secret, salt)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
