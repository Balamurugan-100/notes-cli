package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

func DeriveKey(password string) []byte {
	hash := sha256.Sum256([]byte(password))
	return hash[:]
}

var magic = []byte("ENC1")

func EncryptFile(path string, password string) error {
	plaintext, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}
	if IsEncrypted(path) {
		return nil
	}
	block, err := aes.NewCipher(DeriveKey(password))
	if err != nil {
		return fmt.Errorf("creating cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("creating GCM: %w", err)
	}
	// deterministic nonce derived from plaintext hash so same plaintext
	// produces same ciphertext. This avoids spurious git conflicts where
	// re-encrypting unchanged files with a random nonce would otherwise
	// make every file appear modified on every sync.
	h := sha256.Sum256(plaintext)
	nonce := make([]byte, gcm.NonceSize())
	copy(nonce, h[:gcm.NonceSize()])
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)
	out := make([]byte, 0, len(magic)+len(nonce)+len(ciphertext))
	out = append(out, magic...)
	out = append(out, nonce...)
	out = append(out, ciphertext...)
	return os.WriteFile(path, out, 0644)
}

func IsEncrypted(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, len(magic))
	_, err = f.Read(buf)
	return err == nil && bytes.Equal(buf, magic)
}

func DecryptFile(path string, password string) error {
	ciphertext, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}
	if !IsEncrypted(path) {
		return nil
	}
	block, err := aes.NewCipher(DeriveKey(password))
	if err != nil {
		return fmt.Errorf("creating cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("creating GCM: %w", err)
	}
	nonceSize := gcm.NonceSize()
	ciphertext = ciphertext[len(magic):]
	if len(ciphertext) < nonceSize {
		return fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return fmt.Errorf("decrypting: %w", err)
	}
	return os.WriteFile(path, plaintext, 0644)
}

func EncryptDir(dir string, password string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		return EncryptFile(path, password)
	})
}

func DecryptDir(dir string, password string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		return DecryptFile(path, password)
	})
}

func PasswordPath(root string) string {
	return filepath.Join(root, ".secrets", "password")
}

func SavePassword(root, password string) error {
	path := PasswordPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(password), 0600)
}

func LoadPassword(root string) (string, error) {
	data, err := os.ReadFile(PasswordPath(root))
	if err != nil {
		return "", fmt.Errorf("no password found - run 'notes setup' first: %w", err)
	}
	return string(data), nil
}

func HasPassword(root string) bool {
	_, err := os.Stat(PasswordPath(root))
	return err == nil
}
