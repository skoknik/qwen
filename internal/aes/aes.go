// Package aes — 1-to-1 аналог yt_dlp/aes.py: AES-128-CBC / CTR шифрование и расшифровка
// (используется для зашифрованных HLS-сегментов #EXT-X-KEY:METHOD=AES-128 и токенов).
package aes

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"fmt"
)

// DecryptCBC расшифровывает данные AES-CBC и снимает PKCS#7 padding.
func DecryptCBC(ciphertext, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes key: %w", err)
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("некорректная длина IV: %d (ожидалось %d)", len(iv), aes.BlockSize)
	}
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("длина шифротекста %d не кратна %d", len(ciphertext), aes.BlockSize)
	}
	out := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, ciphertext)
	return UnpadPKCS7(out)
}

// EncryptCBC дополняет данные по PKCS#7 и шифрует AES-CBC.
func EncryptCBC(plaintext, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes key: %w", err)
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("некорректная длина IV: %d", len(iv))
	}
	padded := PadPKCS7(plaintext, aes.BlockSize)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
	return out, nil
}

// DecryptCTR расшифровывает поток AES-CTR (аналог aes_ctr_decrypt из yt_dlp/aes.py).
func DecryptCTR(ciphertext, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes key: %w", err)
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("некорректная длина IV: %d", len(iv))
	}
	out := make([]byte, len(ciphertext))
	cipher.NewCTR(block, iv).XORKeyStream(out, ciphertext)
	return out, nil
}

// SequenceIV формирует 16-байтный IV из номера HLS-сегмента (RFC 8216 §5.2),
// когда в #EXT-X-KEY не указан явный атрибут IV.
func SequenceIV(seq uint64) []byte {
	iv := make([]byte, aes.BlockSize)
	binary.BigEndian.PutUint64(iv[8:], seq)
	return iv
}

// PadPKCS7 добавляет выравнивание PKCS#7 к буферу.
func PadPKCS7(data []byte, blockSize int) []byte {
	pad := blockSize - (len(data) % blockSize)
	out := make([]byte, len(data)+pad)
	copy(out, data)
	for i := len(data); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

// UnpadPKCS7 проверяет и удаляет выравнивание PKCS#7.
func UnpadPKCS7(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("пустой буфер PKCS#7")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > aes.BlockSize || pad > len(data) {
		return nil, fmt.Errorf("некорректный PKCS#7 padding: %d", pad)
	}
	for i := len(data) - pad; i < len(data); i++ {
		if int(data[i]) != pad {
			return nil, fmt.Errorf("повреждённый PKCS#7 padding")
		}
	}
	return data[:len(data)-pad], nil
}
