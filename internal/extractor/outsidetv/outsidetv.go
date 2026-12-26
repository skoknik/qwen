// Package outsidetv — экстрактор Outside Watch / Outside TV watch.outsideonline.com (1-to-1 аналог yt_dlp/extractor/outsidetv.py).
package outsidetv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "outsidetv" }

func (e *Extractor) Domains() []string {
	return []string{"outsidetv.com", "www.outsidetv.com", "watch.outsideonline.com"}
}

var reOutsidePath = regexp.MustCompile(`/(?:video|home/video|watch)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOutsidePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "outsidetv"
	if m := reOutsidePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://cdn.jwplayer.com/v2/media/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("OutsideTV: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type outsideMedia struct {
	Title    string `json:"title"`
	Playlist []struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Image       string  `json:"image"`
		Sources     []struct {
			File string `json:"file"`
			Type string `json:"type"`
		} `json:"sources"`
	} `json:"playlist"`
}

// ParseMediaJSON разбирает JSON-плейлист Outside TV.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m outsideMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON OutsideTV: %w", err)
	}
	if len(m.Playlist) == 0 {
		return nil, fmt.Errorf("видео OutsideTV %s не найдено", id)
	}
	item := m.Playlist[0]
	var formats []model.Format
	for i, s := range item.Sources {
		if s.File == "" {
			continue
		}
		ext := "mp4"
		proto := "https"
		if s.Type == "application/vnd.apple.mpegurl" {
			ext = "m3u8"
			proto = "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("outside-%d", i),
			URL:      s.File,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки OutsideTV %s не найдены", id)
	}
	title := item.Title
	if title == "" {
		title = m.Title
	}
	if title == "" {
		title = "OutsideTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "outsidetv",
		Formats:     formats,
	}, nil
}
