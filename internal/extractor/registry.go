// Package extractor — реестр экстракторов (аналог yt_dlp/extractor/__init__.py).
package extractor

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// Options — настройки, передаваемые экстрактору.
type Options struct {
	Client        *utils.Client
	PlaylistItems string   // "1:10", ":5" — аналог --playlist-items
	NoPlaylist    bool     // --no-playlist: качать только видео, даже если есть &list=
	PlayerClients []string // переопределение клиентов InnerTube (android,ios,tv,web)
}

// Extractor — интерфейс сайта-источника (аналог InfoExtractor).
type Extractor interface {
	Name() string
	// Domains — домены, которые обрабатывает этот экстрактор (например "youtube.com").
	Domains() []string
	// Accept проверяет конкретный URL (путь, параметры).
	Accept(u *url.URL) bool
	Extract(ctx context.Context, u *url.URL, opts *Options) (*model.VideoInfo, error)
}

var (
	byName  = map[string]Extractor{}
	allList []Extractor
)

// Register добавляет экстрактор в реестр. Вызывается из init() пакетов сайтов.
func Register(e Extractor) {
	if _, dup := byName[e.Name()]; dup {
		panic("дублирующийся экстрактор: " + e.Name())
	}
	byName[e.Name()] = e
	allList = append(allList, e)
}

// Lookup подбирает экстрактор по URL.
func Lookup(raw string) (Extractor, *url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("некорректный URL: %w", err)
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	for _, e := range allList {
		for _, d := range e.Domains() {
			if host == d || strings.HasSuffix(host, "."+d) {
				if e.Accept(u) {
					return e, u, nil
				}
			}
		}
	}
	return nil, nil, fmt.Errorf("сайт %s пока не поддерживается", host)
}

// Names возвращает отсортированный список зарегистрированных экстракторов.
func Names() []string {
	out := make([]string, 0, len(byName))
	for n := range byName {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// IsDirectURL определяет прямую ссылку на медиафайл или HLS-манифест.
var directExts = []string{
	".mp4", ".webm", ".mkv", ".m4a", ".mp3", ".flac",
	".opus", ".ogg", ".mov", ".avi", ".wav", ".ts", ".m3u8",
}

func IsDirectURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	p := strings.ToLower(u.Path)
	for _, ext := range directExts {
		if strings.HasSuffix(p, ext) {
			return true
		}
	}
	return false
}
