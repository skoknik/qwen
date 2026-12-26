// Package brilliantpala — экстрактор Brilliant Pala E-Learning elearn.brilliantpala.org (1-to-1 аналог yt_dlp/extractor/brilliantpala.py).
package brilliantpala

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

func (e *Extractor) Name() string { return "brilliantpala" }

func (e *Extractor) Domains() []string {
	return []string{"elearn.brilliantpala.org", "courses.brilliantpala.org"}
}

var reBPPath = regexp.MustCompile(`/courses/\d+/contents/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBPPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "brilliantpala"
	if m := reBPPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://elearn.brilliantpala.org/api/v2/contents/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("BrilliantPala: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type bpContent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	StreamURL   string  `json:"stream_url"`
}

// ParseContentJSON разбирает JSON-метаданные учебного видео Brilliant Pala.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c bpContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON BrilliantPala: %w", err)
	}
	if c.StreamURL == "" {
		return nil, fmt.Errorf("поток BrilliantPala %s не найден", id)
	}
	title := c.Title
	if title == "" {
		title = "BrilliantPala " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "brilliantpala",
		Formats: []model.Format{{
			ID:       "bp-hls",
			URL:      c.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
