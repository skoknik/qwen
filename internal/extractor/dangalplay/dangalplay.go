// Package dangalplay — экстрактор Dangal Play dangalplay.com (1-to-1 аналог yt_dlp/extractor/dangalplay.py).
package dangalplay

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

func (e *Extractor) Name() string { return "dangalplay" }

func (e *Extractor) Domains() []string {
	return []string{"dangalplay.com", "www.dangalplay.com"}
}

var reDangalPath = regexp.MustCompile(`/(?:movies|shows|episodes|videos)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDangalPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "dangalplay"
	if m := reDangalPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.dangalplay.com/catalog/item/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DangalPlay: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type dangalItem struct {
	Data struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"poster"`
		PlaybackURL string  `json:"playback_url"`
	} `json:"data"`
}

// ParseItemJSON разбирает JSON-ответ API Dangal Play.
func ParseItemJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var item dangalItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON DangalPlay: %w", err)
	}
	if item.Data.PlaybackURL == "" {
		return nil, fmt.Errorf("поток DangalPlay %s не найден", id)
	}
	title := item.Data.Title
	if title == "" {
		title = "DangalPlay " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Data.Description,
		Duration:    item.Data.Duration,
		Thumbnail:   item.Data.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dangalplay",
		Formats: []model.Format{{
			ID:       "dangal-hls",
			URL:      item.Data.PlaybackURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
