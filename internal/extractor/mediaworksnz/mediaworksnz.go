// Package mediaworksnz — экстрактор MediaWorks NZ / ThreeNow threenow.co.nz / newshub.co.nz (1-to-1 аналог yt_dlp/extractor/mediaworksnz.py).
package mediaworksnz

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

func (e *Extractor) Name() string { return "mediaworksnz" }

func (e *Extractor) Domains() []string {
	return []string{"threenow.co.nz", "www.threenow.co.nz", "newshub.co.nz", "www.newshub.co.nz"}
}

var reMWNZPath = regexp.MustCompile(`/(?:shows|video|home)/[^/]+/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMWNZPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mediaworksnz"
	if m := reMWNZPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://now-api.mediaworks.nz/now-api/v3/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MediaWorksNZ: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mwnzVideo struct {
	Title       string  `json:"title"`
	Synopsis    string  `json:"synopsis"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные ThreeNow / MediaWorks NZ.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v mwnzVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MediaWorksNZ: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("потоки MediaWorksNZ %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "MediaWorks NZ " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Synopsis,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mediaworksnz",
		Formats: []model.Format{
			{
				ID:       "mwnz-hls",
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
