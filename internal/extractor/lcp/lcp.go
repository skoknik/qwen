// Package lcp — экстрактор LCP (La Chaîne Parlementaire, Франция) lcp.fr (1-to-1 аналог yt_dlp/extractor/lcp.py).
package lcp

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

func (e *Extractor) Name() string { return "lcp" }

func (e *Extractor) Domains() []string {
	return []string{"lcp.fr", "www.lcp.fr", "play.lcp.fr"}
}

var (
	reLCPPath = regexp.MustCompile(`/(?:programmes|emissions|embed)/[^/]+`)
	reLCPPlay = regexp.MustCompile(`play\.lcp\.fr/embed/(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLCPPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("LCP HTML: %w", err)
	}
	id := "lcp"
	if m := reLCPPlay.FindSubmatch(rawHTML); m != nil {
		id = string(m[1])
	}
	apiURL := "https://play.lcp.fr/api/v1/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("LCP API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type lcpVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON видео LCP.fr.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v lcpVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON LCP: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		Uploader:    "LCP",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lcp",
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
		return nil, fmt.Errorf("потоки LCP %s не найдены", id)
	}
	return info, nil
}
