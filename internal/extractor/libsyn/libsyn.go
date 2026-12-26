// Package libsyn — экстрактор Libsyn html5-player.libsyn.com / directory.libsyn.com (1-to-1 аналог yt_dlp/extractor/libsyn.py).
package libsyn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "libsyn" }

func (e *Extractor) Domains() []string {
	return []string{"html5-player.libsyn.com", "directory.libsyn.com", "play.libsyn.com"}
}

var reLibsynID = regexp.MustCompile(`(?:/id/|/item_id/|/episode/index/id/)(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLibsynID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLibsynID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Libsyn из %s", u)
	}
	id := m[1]
	embedURL := "https://html5-player.libsyn.com/embed/episode/id/" + id + "/"
	htmlDoc, err := extractor.DownloadWebpage(ctx, embedURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Libsyn embed: %w", err)
	}
	return ParseEmbedHTML(htmlDoc, id, u.String())
}

var reLibsynPlaylistItem = regexp.MustCompile(`var\s+playlistItem\s*=\s*(\{.*?\});`)

type libsynItem struct {
	ID              json.Number `json:"id"`
	ItemTitle       string      `json:"item_title"`
	ShowTitle       string      `json:"show_title"`
	MediaURL        string      `json:"media_url"`
	MediaURLLibsyn  string      `json:"media_url_libsyn"`
	DownloadLink    string      `json:"download_link"`
	ThumbnailURL    string      `json:"thumbnail_url"`
	Duration        string      `json:"duration"`
	ReleaseDate     string      `json:"release_date"`
}

// ParseEmbedHTML разбирает var playlistItem из HTML-плеера Libsyn.
func ParseEmbedHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reLibsynPlaylistItem.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("playlistItem Libsyn %s не найден", fallbackID)
	}
	var item libsynItem
	if err := json.Unmarshal([]byte(m[1]), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON Libsyn: %w", err)
	}
	id := item.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      item.ItemTitle,
		Uploader:   item.ShowTitle,
		Thumbnail:  item.ThumbnailURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "libsyn",
	}
	seen := map[string]bool{}
	candidates := []struct {
		id  string
		url string
	}{
		{"main", item.MediaURL},
		{"libsyn", item.MediaURLLibsyn},
		{"download", item.DownloadLink},
	}
	for _, c := range candidates {
		if c.url == "" || seen[c.url] {
			continue
		}
		seen[c.url] = true
		ext := "mp3"
		hasVideo := false
		if strings.Contains(c.url, ".mp4") || strings.Contains(c.url, ".m4v") {
			ext = "mp4"
			hasVideo = true
		} else if strings.Contains(c.url, ".m4a") {
			ext = "m4a"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       c.id,
			URL:      c.url,
			Ext:      ext,
			Protocol: "https",
			HasVideo: hasVideo,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиапотоки Libsyn %s не найдены", id)
	}
	return info, nil
}
