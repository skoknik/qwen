// Package lenta — экстрактор Lenta.ru (Россия) lenta.ru (1-to-1 аналог yt_dlp/extractor/lenta.py).
package lenta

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

func (e *Extractor) Name() string { return "lenta" }

func (e *Extractor) Domains() []string {
	return []string{"lenta.ru", "www.lenta.ru", "m.lenta.ru"}
}

var (
	reLentaPath   = regexp.MustCompile(`/(?:news|articles|video)/\d{4}/\d{2}/\d{2}/[^/]+`)
	reLentaEagle  = regexp.MustCompile(`eagle\.id\s*=\s*(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLentaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Lenta.ru HTML: %w", err)
	}
	m := reLentaEagle.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("ID видео Lenta.ru не найден на %s", u)
	}
	apiURL := "https://eagleplatform.com/api/v2/media/" + string(m[1]) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Lenta.ru Media API: %w", err)
	}
	return ParseMediaJSON(raw, string(m[1]), u.String())
}

type lentaMedia struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Duration float64 `json:"duration"`
	Snapshot string  `json:"snapshot"`
	HLSURL   string  `json:"hls_url"`
	MP4URL   string  `json:"mp4_url"`
}

// ParseMediaJSON разбирает JSON видео Lenta.ru / EaglePlatform.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m lentaMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Lenta.ru: %w", err)
	}
	id := fallbackID
	if m.ID > 0 {
		id = fmt.Sprintf("%d", m.ID)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      m.Name,
		Duration:   m.Duration,
		Thumbnail:  m.Snapshot,
		Uploader:   "Lenta.ru",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "lenta",
	}
	if m.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: m.HLSURL, ManifestURL: m.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if m.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: m.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Lenta.ru %s не найдены", id)
	}
	return info, nil
}
