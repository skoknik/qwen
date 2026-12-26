// Package shemaroome — экстрактор ShemarooMe shemaroome.com (1-to-1 аналог yt_dlp/extractor/shemaroome.py).
package shemaroome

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

func (e *Extractor) Name() string { return "shemaroome" }

func (e *Extractor) Domains() []string {
	return []string{"shemaroome.com", "www.shemaroome.com"}
}

var reShemarooID = regexp.MustCompile(`/(?:movies|shows|songs)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShemarooID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "shemaroome"
	if m := reShemarooID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.shemaroome.com/api/v1/items/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ShemarooMe: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type shemarooItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseItemJSON разбирает JSON-элемент каталога ShemarooMe.
func ParseItemJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var item shemarooItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON ShemarooMe: %w", err)
	}
	var formats []model.Format
	if item.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "shemaroome-hls",
			URL:      item.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if item.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "shemaroome-mp4",
			URL:      item.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ShemarooMe %s не найдены", id)
	}
	title := item.Title
	if title == "" {
		title = "ShemarooMe " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "shemaroome",
		Formats:     formats,
	}, nil
}
