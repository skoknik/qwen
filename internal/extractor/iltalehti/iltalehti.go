// Package iltalehti — экстрактор Iltalehti IL-TV iltalehti.fi (1-to-1 аналог yt_dlp/extractor/iltalehti.py).
package iltalehti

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

func (e *Extractor) Name() string { return "iltalehti" }

func (e *Extractor) Domains() []string {
	return []string{"iltalehti.fi", "www.iltalehti.fi"}
}

var reILTVPath = regexp.MustCompile(`/iltv[^/]*/a/([a-f0-9-]+)|/watch/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reILTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "iltalehti"
	if m := reILTVPath.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://api.il.fi/v1/articles/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Iltalehti API: %w", err)
	}
	return ParseArticleJSON(raw, id, u.String())
}

type ilArticle struct {
	Response struct {
		ArticleID   string  `json:"article_id"`
		Title       string  `json:"title"`
		Lead        string  `json:"lead"`
		Duration    float64 `json:"duration"`
		MainImage   string  `json:"main_image_url"`
		VideoStream string  `json:"video_stream_url"`
	} `json:"response"`
}

// ParseArticleJSON разбирает JSON Iltalehti API.
func ParseArticleJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var a ilArticle
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Iltalehti: %w", err)
	}
	r := a.Response
	if r.VideoStream == "" {
		return nil, fmt.Errorf("видеопоток Iltalehti %s не найден", id)
	}
	if r.ArticleID != "" {
		id = r.ArticleID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Lead,
		Duration:    r.Duration,
		Thumbnail:   r.MainImage,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "iltalehti",
		Formats: []model.Format{{
			ID:       "iltv-hls",
			URL:      r.VideoStream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
