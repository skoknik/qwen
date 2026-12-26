// Package plugins — 1-to-1 аналог yt_dlp/plugins.py:
// поиск и обнаружение внешних плагинов (экстракторов и постобработчиков) в системных каталогах.
package plugins

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Kind задаёт тип подключаемого плагина.
type Kind string

const (
	KindExtractor     Kind = "extractor"
	KindPostProcessor Kind = "postprocessor"
)

// Plugin описывает найденный внешний плагин (бинарный/скриптовый модуль).
type Plugin struct {
	Name string
	Kind Kind
	Path string
}

// DefaultDirs возвращает стандартные директории плагинов (аналог yt-dlp XDG / home config).
func DefaultDirs() []string {
	var dirs []string
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		dirs = append(dirs, filepath.Join(cfg, "godl", "plugins"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, ".godl", "plugins"))
	}
	return dirs
}

// Discover сканирует переданные директории (или DefaultDirs) на наличие плагинов
// в подпапках extractor/ и postprocessor/.
func Discover(dirs []string) ([]Plugin, error) {
	if len(dirs) == 0 {
		dirs = DefaultDirs()
	}
	var out []Plugin
	seen := map[string]bool{}
	for _, root := range dirs {
		if root == "" {
			continue
		}
		for _, kind := range []Kind{KindExtractor, KindPostProcessor} {
			sub := filepath.Join(root, string(kind))
			entries, err := os.ReadDir(sub)
			if err != nil {
				continue
			}
			for _, ent := range entries {
				if ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
					continue
				}
				full := filepath.Join(sub, ent.Name())
				key := string(kind) + ":" + ent.Name()
				if seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, Plugin{
					Name: strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name())),
					Kind: kind,
					Path: full,
				})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}
