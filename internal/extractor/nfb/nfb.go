// Package nfb — экстрактор National Film Board of Canada (1-to-1 аналог yt_dlp/extractor/nfb.py).
package nfb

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

func (e *Extractor) Name() string { return "nfb" }

func (e *Extractor) Domains() []string {
	return []string{"nfb.ca", "www.nfb.ca", "onf.ca", "www.onf.ca"}
}

var reNFBSlug = regexp.MustCompile(`/film/([^/?#]+)`)
var reNFBEmbed = regexp.MustCompile(`window\.__INITIAL_STATE__\s*=\s*(\{.*?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNFBSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNFBSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug NFB из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка NFB: %w", err)
	}
	sm := reNFBEmbed.FindSubmatch(page)
	if sm == nil {
		return nil, fmt.Errorf("данные фильма NFB %s не найдены", m[1])
	}
	return ParseFilmJSON(sm[1], m[1], u.String())
}

type nfbResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"synopsis"`
	Director    string  `json:"director"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLSURL      string  `json:"hls_url"`
}

// ParseFilmJSON разбирает JSON фильма NFB/ONF.
func ParseFilmJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp nfbResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON NFB: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток NFB %s не найден", id)
	}
	uploader := resp.Director
	if uploader == "" {
		uploader = "NFB"
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nfb",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
