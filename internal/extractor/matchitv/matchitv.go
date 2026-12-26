// Package matchitv — экстрактор MATCHi.tv matchi.tv (1-to-1 аналог yt_dlp/extractor/matchitv.py).
package matchitv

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

func (e *Extractor) Name() string { return "matchitv" }

func (e *Extractor) Domains() []string {
	return []string{"matchi.tv", "www.matchi.tv"}
}

var reMatchiID = regexp.MustCompile(`/video/(\d+)|/highlight/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMatchiID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "matchitv"
	if m := reMatchiID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://www.matchi.tv/api/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MATCHi.tv: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type matchiVideo struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLSURL    string  `json:"hls_url"`
	MP4URL    string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON-матч MATCHi.tv.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v matchiVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON MATCHi.tv: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "matchitv-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "matchitv-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MATCHi.tv %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "MATCHi.tv " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "matchitv",
		Formats:    formats,
	}, nil
}
