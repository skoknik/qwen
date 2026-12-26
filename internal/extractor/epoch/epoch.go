// Package epoch — экстрактор The Epoch Times / EpochTV theepochtimes.com (1-to-1 аналог yt_dlp/extractor/epoch.py).
package epoch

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

func (e *Extractor) Name() string { return "epoch" }

func (e *Extractor) Domains() []string {
	return []string{"theepochtimes.com", "www.theepochtimes.com"}
}

var reEpochPath = regexp.MustCompile(`/epochtv/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEpochPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "epoch"
	if m := reEpochPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Epoch: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reEpochLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type epochLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML разбирает JSON-LD VideoObject страницы EpochTV.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reEpochLD.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("видео Epoch %s не найдено", id)
	}
	var ld epochLD
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Epoch: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток Epoch %s не найден", id)
	}
	title := ld.Name
	if title == "" {
		title = "EpochTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "epoch",
		Formats: []model.Format{{
			ID:       "epoch-hls",
			URL:      ld.ContentURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
