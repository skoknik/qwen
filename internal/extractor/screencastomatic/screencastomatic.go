// Package screencastomatic — экстрактор ScreenPal / Screencast-O-Matic (1-to-1 аналог yt_dlp/extractor/screencastomatic.py).
package screencastomatic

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

func (e *Extractor) Name() string { return "screencastomatic" }

func (e *Extractor) Domains() []string {
	return []string{"screencast-o-matic.com", "screenpal.com", "go.screenpal.com"}
}

var reSOMID = regexp.MustCompile(`/(?:watch|player|u/[^/]+)/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSOMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "som"
	if m := reSOMID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://screenpal.com/api/watch/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ScreencastOMatic: %w", err)
	}
	return ParseWatchJSON(raw, id, u.String())
}

type somWatch struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4         string  `json:"mp4"`
	HLS         string  `json:"hls"`
}

// ParseWatchJSON разбирает JSON-метаданные скринкаста ScreenPal / Screencast-O-Matic.
func ParseWatchJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var w somWatch
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		return nil, fmt.Errorf("разбор JSON ScreencastOMatic: %w", err)
	}
	var formats []model.Format
	if w.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "som-hls",
			URL:      w.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if w.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "som-mp4",
			URL:      w.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ScreencastOMatic %s не найдены", id)
	}
	title := w.Title
	if title == "" {
		title = "ScreenPal " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: w.Description,
		Duration:    w.Duration,
		Thumbnail:   w.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "screencastomatic",
		Formats:     formats,
	}, nil
}
