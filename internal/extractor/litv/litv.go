// Package litv — экстрактор LiTV (Тайвань) litv.tv (1-to-1 аналог yt_dlp/extractor/litv.py).
package litv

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

func (e *Extractor) Name() string { return "litv" }

func (e *Extractor) Domains() []string {
	return []string{"litv.tv", "www.litv.tv"}
}

var reLiTVPath = regexp.MustCompile(`/vod/(?:drama|anime|movie|show)/content\.do`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLiTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("content_id")
	if id == "" {
		id = "litv"
	}
	apiURL := fmt.Sprintf("https://www.litv.tv/vod/ajax/getUrl?content_id=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LiTV: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type litvResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	FullPath    string  `json:"fullpath"`
}

// ParseStreamJSON разбирает JSON-ответ VOD API LiTV.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r litvResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON LiTV: %w", err)
	}
	if r.FullPath == "" {
		return nil, fmt.Errorf("поток LiTV %s не найден", id)
	}
	title := r.Title
	if title == "" {
		title = "LiTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Description,
		Duration:    r.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "litv",
		Formats: []model.Format{{
			ID:       "litv-hls",
			URL:      r.FullPath,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
