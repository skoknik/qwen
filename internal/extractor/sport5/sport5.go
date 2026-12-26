// Package sport5 — экстрактор Sport 5 (Израиль) sport5.co.il (1-to-1 аналог yt_dlp/extractor/sport5.py).
package sport5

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

func (e *Extractor) Name() string { return "sport5" }

func (e *Extractor) Domains() []string {
	return []string{"sport5.co.il", "www.sport5.co.il", "vod.sport5.co.il"}
}

var reSport5Path = regexp.MustCompile(`/(?:articles|vod|video)\.aspx`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSport5Path.MatchString(u.Path) || u.Query().Get("docID") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("docID")
	if id == "" {
		id = "sport5"
	}
	apiURL := fmt.Sprintf("https://vod.sport5.co.il/api/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Sport5: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type sport5Video struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Sport 5.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v sport5Video
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Sport5: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток Sport5 %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Sport 5 " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sport5",
		Formats: []model.Format{{
			ID:       "sport5-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
