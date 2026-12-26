// Package dependencies — 1-to-1 реализация yt_dlp/dependencies/Cryptodome.py:
// фасад AES поверх pure-Go internal/aes (crypto/aes + crypto/cipher) без внешних зависимостей.
package dependencies

import (
	"fmt"

	"github.com/godl/godl/internal/aes"
)

// Режимы шифрования, совместимые с Cryptodome.Cipher.AES.
const (
	ModeCBC = 2
	ModeCTR = 6
)

// AESCipher предоставляет интерфейс Encrypt/Decrypt, аналогичный Cryptodome.Cipher.AES.
type AESCipher struct {
	key  []byte
	mode int
	iv   []byte
}

// AES — 1-to-1 фасад модуля Cryptodome.Cipher.AES.
var AES = aesModule{}

type aesModule struct{}

// New создаёт AESCipher для режима ModeCBC или ModeCTR (аналог AES.new(key, mode, iv)).
func (aesModule) New(key []byte, mode int, iv []byte) (*AESCipher, error) {
	if mode != ModeCBC && mode != ModeCTR {
		return nil, fmt.Errorf("cryptodome: неподдерживаемый режим AES %d", mode)
	}
	return &AESCipher{key: key, mode: mode, iv: iv}, nil
}

// Encrypt шифрует plaintext в выбранном режиме.
func (c *AESCipher) Encrypt(plaintext []byte) ([]byte, error) {
	switch c.mode {
	case ModeCBC:
		return aes.EncryptCBC(plaintext, c.key, c.iv)
	case ModeCTR:
		return aes.DecryptCTR(plaintext, c.key, c.iv)
	default:
		return nil, fmt.Errorf("cryptodome: неподдерживаемый режим %d", c.mode)
	}
}

// Decrypt расшифровывает ciphertext в выбранном режиме.
func (c *AESCipher) Decrypt(ciphertext []byte) ([]byte, error) {
	switch c.mode {
	case ModeCBC:
		return aes.DecryptCBC(ciphertext, c.key, c.iv)
	case ModeCTR:
		return aes.DecryptCTR(ciphertext, c.key, c.iv)
	default:
		return nil, fmt.Errorf("cryptodome: неподдерживаемый режим %d", c.mode)
	}
}
