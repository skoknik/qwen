// Package markiza — экстрактор TV Markíza (Словакия) markiza.sk (1-to-1 аналог yt_dlp/extractor/markiza.py).
package markiza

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

func (e *Extractor) Name() string { return "markiza" }

func (e *Extractor) Domains() []string {
	return []string{"markiza.sk", "www.markiza.sk", "videoarchiv.markiza.sk"}
}

var reMarkizaPath = regexp.MustCompile(`/video/[^/]+/(\d+)(?:-[a-zA-Z0-9_-]+)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMarkizaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "markiza"
	if m := reMarkizaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://videoarchiv.markiza.sk/json/video_jwplayer7.json?id=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Markiza: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type markizaPlayer struct {
	Details struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Image       string  `json:"image"`
	} `json:"details"`
	Playlist []struct {
		Sources []struct {
			Src  string `json:"src"`
			Type string `json:"type"`
		} `json:"sources"`
	} `json:"playlist"`
}

// ParsePlayerJSON разбирает JSON-конфигурацию плеера TV Markíza.
func ParsePlayerJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p markizaPlayer
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Markiza: %w", err)
	}
	var formats []model.Format
	for _, item := range p.Playlist {
		for i, src := range item.Sources {
			if src.Src == "" {
				continue
			}
			ext := "mp4"
			proto := "https"
			if src.Type == "application/x-mpegURL" {
				ext = "m3u8"
				proto = "m3u8_native"
			}
			formats = append(formats, model.Format{
				ID:       fmt.Sprintf("markiza-%d", i),
				URL:      src.Src,
				Ext:      ext,
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  11080 - i*100,
			})
		}
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Markiza %s не найдены", id)
	}
	title := p.Details.Name
	if title == "" {
		title = "Markiza " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Details.Description,
		Duration:    p.Details.Duration,
		Thumbnail:   p.Details.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "markiza",
		Formats:     formats,
	}, nil
}
