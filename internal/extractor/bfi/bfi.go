// Package bfi — экстрактор British Film Institute Player player.bfi.org.uk (1-to-1 аналог yt_dlp/extractor/bfi.py).
package bfi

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

func (e *Extractor) Name() string { return "bfi" }

func (e *Extractor) Domains() []string {
	return []string{"player.bfi.org.uk"}
}

var reBFIPath = regexp.MustCompile(`/(?:free|rentals|subscription)/film/watch-([^/?#]+)`)
var reBFIConfig = regexp.MustCompile(`data-video-config=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBFIPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBFIPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BFI Player из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка BFI Player: %w", err)
	}
	cm := reBFIConfig.FindSubmatch(page)
	if cm == nil {
		return nil, fmt.Errorf("конфигурация BFI Player %s не найдена", id)
	}
	return ParseFilmJSON(cm[1], id, u.String())
}

type bfiResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"synopsis"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseFilmJSON разбирает JSON фильма BFI Player.
func ParseFilmJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp bfiResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON BFI Player: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток BFI Player %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "BFI Player",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bfi",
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
