// Package eltrecetv — экстрактор El Trece TV (Аргентина) eltrecetv.com.ar (1-to-1 аналог yt_dlp/extractor/eltrecetv.py).
package eltrecetv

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

func (e *Extractor) Name() string { return "eltrecetv" }

func (e *Extractor) Domains() []string {
	return []string{"eltrecetv.com.ar", "www.eltrecetv.com.ar", "ciudad.com.ar", "tn.com.ar"}
}

var (
	reElTrecePath = regexp.MustCompile(`^/[^/]+/[^/]+`)
	reElTreceID   = regexp.MustCompile(`data-video-id="([a-zA-Z0-9_-]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reElTrecePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("El Trece TV HTML: %w", err)
	}
	m := reElTreceID.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("ID видео El Trece TV не найден на %s", u)
	}
	apiURL := "https://api.vodgc.net/player/conf/eltrece/" + string(m[1]) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("El Trece TV API: %w", err)
	}
	return ParsePlayerJSON(raw, string(m[1]), u.String())
}

type elTrecePlayer struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	M3U8URL     string  `json:"m3u8_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParsePlayerJSON разбирает JSON плеера El Trece TV.
func ParsePlayerJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p elTrecePlayer
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON El Trece TV: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Poster,
		Uploader:    "El Trece TV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "eltrecetv",
	}
	if p.M3U8URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: p.M3U8URL, ManifestURL: p.M3U8URL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if p.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: p.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки El Trece TV %s не найдены", id)
	}
	return info, nil
}
