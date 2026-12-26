// Package adobepass — экстрактор и провайдер авторизации Adobe Pass / MVPD (1-to-1 аналог yt_dlp/extractor/adobepass.py).
package adobepass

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

func (e *Extractor) Name() string { return "adobepass" }

func (e *Extractor) Domains() []string {
	return []string{"api.auth.adobe.com", "sp.auth.adobe.com"}
}

var reAdobePassPath = regexp.MustCompile(`/api/v1/(?:authorize|mediatoken)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAdobePassPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "adobepass"
	if m := reAdobePassPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AdobePass: %w", err)
	}
	return ParseTokenJSON(raw, id, u.String())
}

type mvpdToken struct {
	ResourceID  string  `json:"resource_id"`
	Title       string  `json:"title"`
	MVPD        string  `json:"mvpd"`
	Duration    float64 `json:"duration"`
	StreamURL   string  `json:"stream_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseTokenJSON разбирает JSON-ответ Adobe Pass MVPD с авторизованным потоком.
func ParseTokenJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var t mvpdToken
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return nil, fmt.Errorf("разбор JSON AdobePass: %w", err)
	}
	if t.ResourceID != "" {
		id = t.ResourceID
	}
	var formats []model.Format
	if t.StreamURL != "" {
		formats = append(formats, model.Format{
			ID:       "adobepass-hls",
			URL:      t.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if t.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "adobepass-mp4",
			URL:      t.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки AdobePass %s не найдены", id)
	}
	title := t.Title
	if title == "" {
		title = "AdobePass " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   t.MVPD,
		Duration:   t.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "adobepass",
		Formats:    formats,
	}, nil
}
