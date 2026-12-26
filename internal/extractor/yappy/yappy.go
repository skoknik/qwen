// Package yappy — экстрактор Yappy (Россия) yappy.media (1-to-1 аналог yt_dlp/extractor/yappy.py).
package yappy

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

func (e *Extractor) Name() string { return "yappy" }

func (e *Extractor) Domains() []string {
	return []string{"yappy.media", "www.yappy.media"}
}

var reYappyID = regexp.MustCompile(`/(?:video|s/v)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYappyID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYappyID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Yappy из %s", u)
	}
	apiURL := "https://yappy.media/api/video/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Yappy API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type yappyVideo struct {
	UUID        string  `json:"uuid"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Link        string  `json:"link"`
	Creator     struct {
		Nickname string `json:"nickname"`
	} `json:"creator"`
}

// ParseVideoJSON разбирает JSON ответа Yappy API.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v yappyVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Yappy: %w", err)
	}
	id := v.UUID
	if id == "" {
		id = fallbackID
	}
	title := v.Description
	if title == "" {
		title = "Yappy " + id
	}
	uploader := v.Creator.Nickname
	if uploader == "" {
		uploader = "Yappy"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "yappy",
	}
	if v.Link != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: v.Link,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеофайл Yappy %s не найден", id)
	}
	return info, nil
}
