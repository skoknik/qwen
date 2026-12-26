// Package banbye — экстрактор BanBye (Польша) banbye.com (1-to-1 аналог yt_dlp/extractor/banbye.py).
package banbye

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

func (e *Extractor) Name() string { return "banbye" }

func (e *Extractor) Domains() []string {
	return []string{"banbye.com", "www.banbye.com"}
}

var reBanByePath = regexp.MustCompile(`/(?:en/)?watch/(v_[a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBanByePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "banbye"
	if m := reBanByePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.banbye.com/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("BanBye: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type banbyeVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"desc"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumb"`
	PlaylistURL string  `json:"playlistUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные видео BanBye.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v banbyeVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON BanBye: %w", err)
	}
	if v.PlaylistURL == "" {
		return nil, fmt.Errorf("поток BanBye %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "BanBye " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "banbye",
		Formats: []model.Format{{
			ID:       "banbye-hls",
			URL:      v.PlaylistURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
