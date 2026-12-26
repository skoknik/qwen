package utils

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Archive реализует --download-archive (формат строк "<extractor> <id>", совместимый с yt-dlp).
type Archive struct {
	mu      sync.RWMutex
	path    string
	entries map[string]struct{}
}

// OpenArchive загружает существующий файл архива или создаёт пустой в памяти.
func OpenArchive(path string) (*Archive, error) {
	a := &Archive{
		path:    path,
		entries: map[string]struct{}{},
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return a, nil
		}
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			a.entries[archiveKey(fields[0], fields[1])] = struct{}{}
		}
	}
	return a, sc.Err()
}

// Has проверяет, было ли видео уже скачано ранее.
func (a *Archive) Has(extractor, id string) bool {
	if a == nil {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	_, ok := a.entries[archiveKey(extractor, id)]
	return ok
}

// Record дописывает запись "<extractor> <id>" в архив на диск и в память.
func (a *Archive) Record(extractor, id string) error {
	if a == nil || a.path == "" {
		return nil
	}
	key := archiveKey(extractor, id)
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.entries[key]; exists {
		return nil
	}
	if dir := filepath.Dir(a.path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(a.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := fmt.Fprintln(f, key); err != nil {
		return err
	}
	a.entries[key] = struct{}{}
	return nil
}

func archiveKey(extractor, id string) string {
	return strings.ToLower(strings.TrimSpace(extractor)) + " " + strings.TrimSpace(id)
}
