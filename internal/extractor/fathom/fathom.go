// Package fathom — экстрактор Fathom Video (AI записи встреч) fathom.video (1-to-1 аналог yt_dlp/extractor/fathom.py).
package fathom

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

func (e *Extractor) Name() string { return "fathom" }

func (e *Extractor) Domains() []string {
	return []string{"fathom.video", "www.fathom.video", "app.fathom.video"}
}

var (
	reFathomID   = regexp.MustCompile(`/(?:share|calls)/([a-zA-Z0-9_-]+)`)
	reFathomData = regexp.MustCompile(`(?s)data-page="([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFathomID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFathomID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Fathom из %s", u)
	}
	apiURL := "https://fathom.video/share/" + m[1] + "/metadata.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Fathom API: %w", err)
	}
	return ParseShareJSON(raw, m[1], u.String())
}

type fathomShare struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail_url"`
	HostName    string  `json:"host_name"`
	HLSURL      string  `json:"hls_url"`
	DownloadURL string  `json:"download_url"`
}

// ParseShareJSON разбирает JSON метаданных записи Fathom Video.
func ParseShareJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var s fathomShare
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Fathom: %w", err)
	}
	id := s.ID
	if id == "" {
		id = fallbackID
	}
	uploader := s.HostName
	if uploader == "" {
		uploader = "Fathom"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      s.Title,
		Duration:   s.Duration,
		Thumbnail:  s.Thumbnail,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "fathom",
	}
	if s.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: s.HLSURL, ManifestURL: s.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if s.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: s.DownloadURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Fathom %s не найдены", id)
	}
	return info, nil
}
