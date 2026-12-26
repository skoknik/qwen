// Package ku6 — экстрактор Ku6 ku6.com (1-to-1 аналог yt_dlp/extractor/ku6.py).
package ku6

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

func (e *Extractor) Name() string { return "ku6" }

func (e *Extractor) Domains() []string {
	return []string{"ku6.com", "www.ku6.com", "v.ku6.com"}
}

var reKu6ID = regexp.MustCompile(`/(?:video/detail\?id=|show/)([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	if u.Path == "/video/detail" && u.Query().Get("id") != "" {
		return true
	}
	return reKu6ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		if m := reKu6ID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		id = "ku6"
	}
	apiURL := fmt.Sprintf("https://www.ku6.com/video/detail?id=%s&format=json", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Ku6: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type ku6Resp struct {
	Data struct {
		Title     string  `json:"title"`
		Duration  float64 `json:"duration"`
		PicPath   string  `json:"picPath"`
		PlayURL   string  `json:"playUrl"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON-метаданные ролика Ku6.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r ku6Resp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Ku6: %w", err)
	}
	if r.Data.PlayURL == "" {
		return nil, fmt.Errorf("потоки Ku6 %s не найдены", id)
	}
	title := r.Data.Title
	if title == "" {
		title = "Ku6 " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   r.Data.Duration,
		Thumbnail:  r.Data.PicPath,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ku6",
		Formats: []model.Format{{
			ID:       "ku6-mp4",
			URL:      r.Data.PlayURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
