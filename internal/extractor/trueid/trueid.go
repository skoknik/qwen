// Package trueid — экстрактор TrueID (Таиланд) trueid.net (1-to-1 аналог yt_dlp/extractor/trueid.py).
package trueid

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

func (e *Extractor) Name() string { return "trueid" }

func (e *Extractor) Domains() []string {
	return []string{"trueid.net", "www.trueid.net", "movie.trueid.net", "tv.trueid.net"}
}

var reTrueIDPath = regexp.MustCompile(`/watch/[a-z-]+/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTrueIDPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "trueid"
	if m := reTrueIDPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://movie.trueid.net/api/v1/stream/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TrueID: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type trueVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseVideoJSON разбирает JSON-метаданные TrueID.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v trueVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TrueID: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "trueid-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "trueid-dash",
			URL:      v.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TrueID %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "TrueID " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "trueid",
		Formats:     formats,
	}, nil
}
