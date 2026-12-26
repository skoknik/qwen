// Package noice — экстрактор Noice open.noice.id (1-to-1 аналог yt_dlp/extractor/noice.py).
package noice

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

func (e *Extractor) Name() string { return "noice" }

func (e *Extractor) Domains() []string {
	return []string{"open.noice.id", "noice.id"}
}

var reNoiceID = regexp.MustCompile(`/content/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNoiceID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "noice"
	if m := reNoiceID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.noice.id/v1/content/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Noice: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type noiceContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"image"`
	AudioURL    string  `json:"audio_url"`
	HLSURL      string  `json:"hls_url"`
}

// ParseContentJSON разбирает JSON-контент подкаста Noice.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c noiceContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Noice: %w", err)
	}
	var formats []model.Format
	if c.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "noice-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if c.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "noice-audio",
			URL:      c.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  256,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудио Noice %s не найдено", id)
	}
	title := c.Title
	if title == "" {
		title = "Noice " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "noice",
		Formats:     formats,
	}, nil
}
