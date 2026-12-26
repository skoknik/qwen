// Package kika — экстрактор KiKA kika.de (1-to-1 аналог yt_dlp/extractor/kika.py).
package kika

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

func (e *Extractor) Name() string { return "kika" }

func (e *Extractor) Domains() []string {
	return []string{"kika.de", "www.kika.de"}
}

var reKikaID = regexp.MustCompile(`/videos/([a-zA-Z0-9_-]+)|/(?:sendungen|filme)/[^/?#]+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKikaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "kika"
	if m := reKikaID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://www.kika.de/_next-api/proxy/v1/videos/" + url.PathEscape(id) + "/assets"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("KiKA API: %w", err)
	}
	return ParseAssetsJSON(raw, id, u.String())
}

type kikaAssets struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"previewImageUrl"`
	HbbtvAssets []struct {
		URL    string `json:"url"`
		Height int    `json:"frameHeight"`
	} `json:"hbbtvAssets"`
	Assets []struct {
		URL    string `json:"url"`
		Height int    `json:"frameHeight"`
	} `json:"assets"`
}

// ParseAssetsJSON разбирает JSON видео-ассетов KiKA.
func ParseAssetsJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var a kikaAssets
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON KiKA: %w", err)
	}
	if a.ID != "" {
		id = a.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kika",
	}
	all := append(a.Assets, a.HbbtvAssets...)
	for i, s := range all {
		if s.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("kika-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки KiKA %s не найдены", id)
	}
	return info, nil
}
