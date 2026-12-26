// Package zetland — экстрактор Zetland zetland.dk (1-to-1 аналог yt_dlp/extractor/zetland.py).
package zetland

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

func (e *Extractor) Name() string { return "zetland" }

func (e *Extractor) Domains() []string {
	return []string{"zetland.dk", "www.zetland.dk"}
}

var reZetlandID = regexp.MustCompile(`/historie/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZetlandID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "zetland"
	if m := reZetlandID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.zetland.dk/api/stories/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Zetland: %w", err)
	}
	return ParseStoryJSON(raw, id, u.String())
}

type zetlandStory struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	Duration    float64 `json:"duration"`
	AudioURL    string  `json:"audio_url"`
	HLSURL      string  `json:"hls_url"`
}

// ParseStoryJSON разбирает аудиостатью Zetland.
func ParseStoryJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s zetlandStory
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Zetland: %w", err)
	}
	var formats []model.Format
	if s.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "zetland-audio",
			URL:      s.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if s.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "zetland-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: false,
			HasAudio: true,
			Quality:  256,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудио Zetland %s не найдено", id)
	}
	title := s.Title
	if title == "" {
		title = "Zetland " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Uploader:    s.Author,
		Duration:    s.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "zetland",
		Formats:     formats,
	}, nil
}
