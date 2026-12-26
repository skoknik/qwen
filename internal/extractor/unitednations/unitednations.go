// Package unitednations — экстрактор UN Web TV webtv.un.org (1-to-1 аналог yt_dlp/extractor/unitednations.py).
package unitednations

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

func (e *Extractor) Name() string { return "unitednations" }

func (e *Extractor) Domains() []string {
	return []string{"webtv.un.org", "media.un.org"}
}

var reUNPath = regexp.MustCompile(`/(?:en|fr|es|ru|ar|zh)?/?asset/k1[a-z]/([a-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUNPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "un"
	if m := reUNPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://webtv.un.org/api/asset/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("UnitedNations: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type unVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON-метаданные UN Web TV.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v unVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON UnitedNations: %w", err)
	}
	var formats []model.Format
	if v.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "un-hls",
			URL:      v.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "un-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки UnitedNations %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "UN Web TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "unitednations",
		Formats:     formats,
	}, nil
}
