// Package arnes — экстрактор ARNES Video (Словения) video.arnes.si (1-to-1 аналог yt_dlp/extractor/arnes.py).
package arnes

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

func (e *Extractor) Name() string { return "arnes" }

func (e *Extractor) Domains() []string {
	return []string{"video.arnes.si"}
}

var reArnesPath = regexp.MustCompile(`/(?:watch|embed)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reArnesPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "arnes"
	if m := reArnesPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://video.arnes.si/api/asset/%s/play.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ARNES: %w", err)
	}
	return ParseAssetJSON(raw, id, u.String())
}

type arnesAsset struct {
	Data struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Thumbnail   string  `json:"thumbnailUrl"`
		Media       []struct {
			URL    string `json:"url"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"media"`
	} `json:"data"`
}

// ParseAssetJSON разбирает JSON-метаданные видеопортала ARNES.
func ParseAssetJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var a arnesAsset
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("разбор JSON ARNES: %w", err)
	}
	var formats []model.Format
	for i, m := range a.Data.Media {
		if m.URL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("arnes-%dp", m.Height),
			URL:      m.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    m.Width,
			Height:   m.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + m.Height - i,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("медиафайлы ARNES %s не найдены", id)
	}
	title := a.Data.Title
	if title == "" {
		title = "ARNES " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: a.Data.Description,
		Duration:    a.Data.Duration,
		Thumbnail:   a.Data.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "arnes",
		Formats:     formats,
	}, nil
}
