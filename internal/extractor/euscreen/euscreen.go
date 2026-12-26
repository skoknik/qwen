// Package euscreen — экстрактор EUscreen euscreen.eu (1-to-1 аналог yt_dlp/extractor/euscreen.py).
package euscreen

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

func (e *Extractor) Name() string { return "euscreen" }

func (e *Extractor) Domains() []string {
	return []string{"euscreen.eu", "www.euscreen.eu"}
}

var reEUscreenID = regexp.MustCompile(`EUS_[A-Fa-f0-9]+`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEUscreenID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "euscreen"
	if m := reEUscreenID.FindString(u.String()); m != "" {
		id = m
	}
	apiURL := fmt.Sprintf("https://www.euscreen.eu/api/item/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("EUscreen: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type euscreenItem struct {
	Title       string `json:"title"`
	Description string `json:"summary"`
	Provider    string `json:"provider"`
	Thumbnail   string `json:"screenshot"`
	VideoURL    string `json:"videoUrl"`
}

// ParseItemJSON разбирает JSON-запись архива EUscreen.
func ParseItemJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var item euscreenItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON EUscreen: %w", err)
	}
	if item.VideoURL == "" {
		return nil, fmt.Errorf("видеопоток EUscreen %s не найден", id)
	}
	title := item.Title
	if title == "" {
		title = "EUscreen " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Uploader:    item.Provider,
		Thumbnail:   item.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "euscreen",
		Formats: []model.Format{{
			ID:       "euscreen-mp4",
			URL:      item.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
