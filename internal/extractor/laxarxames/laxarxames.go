// Package laxarxames — экстрактор La Xarxa+ laxarxames.cat (1-to-1 аналог yt_dlp/extractor/laxarxames.py).
package laxarxames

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

func (e *Extractor) Name() string { return "laxarxames" }

func (e *Extractor) Domains() []string {
	return []string{"laxarxames.cat", "www.laxarxames.cat"}
}

var reAssetID = regexp.MustCompile(`/movie-details/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAssetID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "laxarxames"
	if m := reAssetID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.laxarxames.cat/v1/assets/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LaXarxaMes: %w", err)
	}
	return ParseAssetJSON(raw, id, u.String())
}

type lxmAsset struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseAssetJSON разбирает JSON-метаданные видео La Xarxa+.
func ParseAssetJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var a lxmAsset
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("разбор JSON LaXarxaMes: %w", err)
	}
	var formats []model.Format
	if a.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "lxm-hls",
			URL:      a.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if a.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "lxm-dash",
			URL:      a.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки LaXarxaMes %s не найдены", id)
	}
	title := a.Title
	if title == "" {
		title = "La Xarxa+ " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "laxarxames",
		Formats:     formats,
	}, nil
}
