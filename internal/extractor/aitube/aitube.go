// Package aitube — экстрактор Aitube (Казахстан) aitube.kz (1-to-1 аналог yt_dlp/extractor/aitube.py).
package aitube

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

func (e *Extractor) Name() string { return "aitube" }

func (e *Extractor) Domains() []string {
	return []string{"aitube.kz", "www.aitube.kz"}
}

var reAitubePath = regexp.MustCompile(`/video`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAitubePath.MatchString(u.Path) && u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Aitube из %s", u)
	}
	apiURL := "https://api.aitube.kz/v2/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Aitube API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type aitubeVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Channel     struct {
		Name string `json:"name"`
	} `json:"channel"`
	HLSURL string `json:"hls_url"`
	MP4URL string `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON видео Aitube.kz.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v aitubeVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Aitube: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	uploader := v.Channel.Name
	if uploader == "" {
		uploader = "Aitube"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "aitube",
	}
	if v.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.HLSURL, ManifestURL: v.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if v.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: v.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Aitube %s не найдены", id)
	}
	return info, nil
}
