// Package onenewsnz — экстрактор 1News New Zealand 1news.co.nz (1-to-1 аналог yt_dlp/extractor/onenewsnz.py).
package onenewsnz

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

func (e *Extractor) Name() string { return "onenewsnz" }

func (e *Extractor) Domains() []string {
	return []string{"1news.co.nz", "www.1news.co.nz", "tvnz.co.nz", "www.tvnz.co.nz"}
}

var reOneNewsPath = regexp.MustCompile(`/\d{4}/\d{2}/\d{2}/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOneNewsPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "onenewsnz"
	if m := reOneNewsPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.1news.co.nz/api/v1/article?slug=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("1News NZ API: %w", err)
	}
	return ParseArticleJSON(raw, id, u.String())
}

type oneNewsArticle struct {
	ID          string  `json:"id"`
	Headline    string  `json:"headline"`
	Description string  `json:"summary"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseArticleJSON разбирает JSON статьи с видео 1News NZ.
func ParseArticleJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var a oneNewsArticle
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON 1News NZ: %w", err)
	}
	if a.HLSURL == "" {
		return nil, fmt.Errorf("поток 1News NZ %s не найден", id)
	}
	if a.ID != "" {
		id = a.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       a.Headline,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "onenewsnz",
		Formats: []model.Format{{
			ID:       "1news-hls",
			URL:      a.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
