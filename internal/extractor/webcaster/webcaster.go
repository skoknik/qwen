// Package webcaster — экстрактор Webcaster webcaster.pro (1-to-1 аналог yt_dlp/extractor/webcaster.py).
package webcaster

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

func (e *Extractor) Name() string { return "webcaster" }

func (e *Extractor) Domains() []string {
	return []string{"webcaster.pro", "bl.webcaster.pro"}
}

var reWebcasterID = regexp.MustCompile(`/media/start/free/([a-zA-Z0-9_-]+)|/feed/start/free_([a-f0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWebcasterID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "webcaster"
	if m := reWebcasterID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://bl.webcaster.pro/media/start/free/%s?format=json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Webcaster: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type webcasterFeed struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	HLSURL   string  `json:"hls"`
	MP4URL   string  `json:"mp4"`
}

// ParseFeedJSON разбирает JSON-ответ Webcaster.pro.
func ParseFeedJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var f webcasterFeed
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return nil, fmt.Errorf("разбор JSON Webcaster: %w", err)
	}
	var formats []model.Format
	if f.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "webcaster-hls",
			URL:      f.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if f.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "webcaster-mp4",
			URL:      f.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Webcaster %s не найдены", id)
	}
	title := f.Title
	if title == "" {
		title = "Webcaster " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   f.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "webcaster",
		Formats:    formats,
	}, nil
}
