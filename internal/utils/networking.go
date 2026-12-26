// Сетевые утилиты: case-insensitive словарь заголовков и генератор User-Agent
// (1-to-1 аналог yt_dlp/utils/networking.py).
package utils

import (
	"math/rand"
	"strings"
)

// HTTPHeaderDict хранит HTTP-заголовки с регистронезависимым доступом.
type HTTPHeaderDict struct {
	data map[string]string
	orig map[string]string
}

// NewHTTPHeaderDict создаёт новый словарь заголовков.
func NewHTTPHeaderDict(initial map[string]string) *HTTPHeaderDict {
	d := &HTTPHeaderDict{
		data: map[string]string{},
		orig: map[string]string{},
	}
	for k, v := range initial {
		d.Set(k, v)
	}
	return d
}

// Set записывает заголовок (перезаписывая существующий независимо от регистра).
func (h *HTTPHeaderDict) Set(key, val string) {
	lk := strings.ToLower(strings.TrimSpace(key))
	h.data[lk] = val
	h.orig[lk] = key
}

// Get возвращает значение заголовка без учёта регистра.
func (h *HTTPHeaderDict) Get(key string) string {
	return h.data[strings.ToLower(strings.TrimSpace(key))]
}

// Delete удаляет заголовок без учёта регистра.
func (h *HTTPHeaderDict) Delete(key string) {
	lk := strings.ToLower(strings.TrimSpace(key))
	delete(h.data, lk)
	delete(h.orig, lk)
}

// ToMap возвращает обычную карту map[string]string с оригинальными именами ключей.
func (h *HTTPHeaderDict) ToMap() map[string]string {
	out := make(map[string]string, len(h.data))
	for lk, v := range h.data {
		out[h.orig[lk]] = v
	}
	return out
}

var commonUserAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:128.0) Gecko/20100101 Firefox/128.0",
}

// RandomUserAgent возвращает случайный актуальный десктопный User-Agent (аналог random_user_agent).
func RandomUserAgent() string {
	return commonUserAgents[rand.Intn(len(commonUserAgents))]
}
