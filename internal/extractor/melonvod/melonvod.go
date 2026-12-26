// Package melonvod — экстрактор Melon VOD (Корея) vod.melon.com (1-to-1 аналог yt_dlp/extractor/melonvod.py).
package melonvod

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

func (e *Extractor) Name() string { return "melonvod" }

func (e *Extractor) Domains() []string {
	return []string{"vod.melon.com", "www.melon.com", "m2.melon.com"}
}

var reMelonPath = regexp.MustCompile(`/video/detail2\.htm`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMelonPath.MatchString(u.Path) && u.Query().Get("mvId") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("mvId")
	if id == "" {
		id = "melonvod"
	}
	apiURL := fmt.Sprintf("https://vod.melon.com/video/streamingInfo.json?mvId=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MelonVOD: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type melonVideo struct {
	Title       string  `json:"mvName"`
	Artist      string  `json:"artistName"`
	Duration    float64 `json:"playTime"`
	Thumbnail   string  `json:"mvImg"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные Melon VOD.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v melonVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MelonVOD: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("потоки MelonVOD %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Melon VOD " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Artist,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "melonvod",
		Formats: []model.Format{
			{
				ID:       "melon-hls",
				URL:      v.StreamURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}
