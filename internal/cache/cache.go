// Package cache — 1-to-1 аналог yt_dlp/cache.py: файловый JSON-кэш
// для плееров YouTube (base.js), client_id SoundCloud, токенов авторизации.
package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Cache хранит секционированные JSON-значения на диске (например youtube-nsig, soundcloud).
type Cache struct {
	RootDir  string
	Disabled bool
}

// New создаёт файловый кэш. Если rootDir пуст, используется os.UserCacheDir()/godl.
func New(rootDir string) *Cache {
	if rootDir == "" {
		if dir, err := os.UserCacheDir(); err == nil {
			rootDir = filepath.Join(dir, "godl")
		} else {
			rootDir = filepath.Join(os.TempDir(), "godl-cache")
		}
	}
	return &Cache{RootDir: rootDir}
}

var reUnsafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func (c *Cache) filePath(section, key string) string {
	s := reUnsafe.ReplaceAllString(strings.TrimSpace(section), "_")
	k := reUnsafe.ReplaceAllString(strings.TrimSpace(key), "_")
	return filepath.Join(c.RootDir, s, k+".json")
}

// Store сохраняет произвольную структуру в кэш.
func (c *Cache) Store(section, key string, data any) error {
	if c == nil || c.Disabled {
		return nil
	}
	p := c.filePath(section, key)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o600)
}

// Load читает значение из кэша в dst. Возвращает false, если записи нет.
func (c *Cache) Load(section, key string, dst any) (bool, error) {
	if c == nil || c.Disabled {
		return false, nil
	}
	p := c.filePath(section, key)
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return false, err
	}
	return true, nil
}

// Remove очищает всю директорию кэша (--rm-cache-dir).
func (c *Cache) Remove() error {
	if c == nil || c.RootDir == "" {
		return nil
	}
	return os.RemoveAll(c.RootDir)
}
