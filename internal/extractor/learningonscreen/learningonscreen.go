// Package learningonscreen — экстрактор Learning on Screen / BoB learningonscreen.ac.uk (1-to-1 аналог yt_dlp/extractor/learningonscreen.py).
package learningonscreen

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

func (e *Extractor) Name() string { return "learningonscreen" }

func (e *Extractor) Domains() []string {
	return []string{"learningonscreen.ac.uk", "www.learningonscreen.ac.uk"}
}

var reBoBID = regexp.MustCompile(`/ondemand/index\.php/(?:prog|clip)/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBoBID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "bob"
	if m := reBoBID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://learningonscreen.ac.uk/ondemand/api/prog/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LearningOnScreen: %w", err)
	}
	return ParseProgJSON(raw, id, u.String())
}

type bobProg struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Channel     string  `json:"channel"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
}

// ParseProgJSON разбирает JSON-метаданные записи Learning on Screen (BoB).
func ParseProgJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p bobProg
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON LearningOnScreen: %w", err)
	}
	if p.HLS == "" {
		return nil, fmt.Errorf("потоки LearningOnScreen %s не найдены", id)
	}
	title := p.Title
	if title == "" {
		title = "LearningOnScreen " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Description,
		Uploader:    p.Channel,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "learningonscreen",
		Formats: []model.Format{{
			ID:       "bob-hls",
			URL:      p.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
