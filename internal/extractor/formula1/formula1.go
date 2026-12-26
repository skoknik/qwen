// Package formula1 — экстрактор Formula 1 formula1.com (1-to-1 аналог yt_dlp/extractor/formula1.py).
package formula1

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

func (e *Extractor) Name() string { return "formula1" }

func (e *Extractor) Domains() []string {
	return []string{"formula1.com", "www.formula1.com"}
}

var reF1Path = regexp.MustCompile(`/en/video/[^/?#]+\.(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reF1Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reF1Path.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Formula 1 из %s", u)
	}
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/6057949432001/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Formula 1 Brightcove API: %w", err)
	}
	return ParsePlaybackJSON(raw, m[1], u.String())
}

type f1Playback struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParsePlaybackJSON разбирает JSON Brightcove для Formula 1.
func ParsePlaybackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p f1Playback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Formula 1: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Name,
		Description: p.Description,
		Duration:    p.DurationMS / 1000.0,
		Thumbnail:   p.Poster,
		Uploader:    "Formula 1",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "formula1",
	}
	for i, s := range p.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("f1-%d", i), URL: s.Src, ManifestURL: s.Src,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Formula 1 %s не найдены", id)
	}
	return info, nil
}
