// Package wimtv — экстрактор WimTV wim.tv (1-to-1 аналог yt_dlp/extractor/wimtv.py).
package wimtv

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

func (e *Extractor) Name() string { return "wimtv" }

func (e *Extractor) Domains() []string {
	return []string{"wim.tv", "www.wim.tv"}
}

var reWimTVID = regexp.MustCompile(`/video/([a-f0-9-]+)|/live/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWimTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "wimtv"
	if m := reWimTVID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://www.wim.tv/wimtv-webapp/rest/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WimTV: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type wimTVVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseVideoJSON разбирает JSON-метаданные WimTV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v wimTVVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON WimTV: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток WimTV %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "WimTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		IsLive:      v.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wimtv",
		Formats: []model.Format{{
			ID:       "wimtv-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
