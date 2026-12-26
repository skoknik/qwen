// Package twentymin — экстрактор 20 Minuten (Швейцария) 20min.ch / 20minutes.fr (1-to-1 аналог yt_dlp/extractor/twentymin.py).
package twentymin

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

func (e *Extractor) Name() string { return "twentymin" }

func (e *Extractor) Domains() []string {
	return []string{"20min.ch", "www.20min.ch", "20minutes.ch", "www.20minutes.ch", "tio.ch"}
}

var re20MinPath = regexp.MustCompile(`/(?:video|story)/[a-z0-9-]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re20MinPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "twentymin"
	if m := re20MinPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.20min.ch/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TwentyMin: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tmVideo struct {
	Title       string  `json:"title"`
	Lead        string  `json:"lead"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4High     string  `json:"mp4High"`
	MP4Low      string  `json:"mp4Low"`
}

// ParseVideoJSON разбирает JSON-метаданные 20 Minuten.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v tmVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TwentyMin: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "20min-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4High != "" {
		formats = append(formats, model.Format{
			ID:       "20min-high",
			URL:      v.MP4High,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.MP4Low != "" {
		formats = append(formats, model.Format{
			ID:       "20min-low",
			URL:      v.MP4Low,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10360,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TwentyMin %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "20 Minuten " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Lead,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "twentymin",
		Formats:     formats,
	}, nil
}
