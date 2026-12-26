// Package uol — экстрактор UOL mais.uol.com.br / uol.com.br (1-to-1 аналог yt_dlp/extractor/uol.py).
package uol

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

func (e *Extractor) Name() string { return "uol" }

func (e *Extractor) Domains() []string {
	return []string{"mais.uol.com.br", "uol.com.br", "www.uol.com.br", "tvuol.uol.com.br"}
}

var reUOLID = regexp.MustCompile(`/video/[^/?#]+-(\d+)|mediaId=(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUOLID.MatchString(u.Path) || u.Query().Get("mediaId") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("mediaId")
	if id == "" {
		if m := reUOLID.FindStringSubmatch(u.Path); m != nil {
			if m[1] != "" {
				id = m[1]
			} else {
				id = m[2]
			}
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь mediaId UOL из %s", u)
	}
	apiURL := "https://api.mais.uol.com.br/api/v3/media/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("UOL API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type uolMedia struct {
	Item struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Thumb       string  `json:"thumbLarge"`
		Formats     []struct {
			URL    string `json:"url"`
			Height int    `json:"height"`
		} `json:"formats"`
	} `json:"item"`
}

// ParseMediaJSON разбирает JSON UOL Mais Media API.
func ParseMediaJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var m uolMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON UOL: %w", err)
	}
	it := m.Item
	if it.ID != "" {
		id = it.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		Duration:    it.Duration,
		Thumbnail:   it.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "uol",
	}
	for i, f := range it.Formats {
		if f.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("uol-%d", i),
			URL:      f.URL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   f.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + f.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки UOL %s не найдены", id)
	}
	return info, nil
}
