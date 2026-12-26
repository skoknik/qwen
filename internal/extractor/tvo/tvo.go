// Package tvo — экстрактор TVOntario tvo.org (1-to-1 аналог yt_dlp/extractor/tvo.py).
package tvo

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

func (e *Extractor) Name() string { return "tvo" }

func (e *Extractor) Domains() []string {
	return []string{"tvo.org", "www.tvo.org"}
}

var reTVOSlug = regexp.MustCompile(`/video/([^?#]+)`)
var reBrightcoveID = regexp.MustCompile(`data-video-id=["'](\d{8,})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVOSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTVOSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь TVO из %s", u)
	}
	slug := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка TVO: %w", err)
	}
	bm := reBrightcoveID.FindSubmatch(page)
	if bm == nil {
		return nil, fmt.Errorf("Brightcove ID на странице TVO %s не найден", slug)
	}
	bcID := string(bm[1])
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/18140038001/videos/" + bcID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVO Brightcove API: %w", err)
	}
	return ParseBrightcoveJSON(raw, bcID, u.String())
}

type tvoBCResp struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParseBrightcoveJSON разбирает метаданные Brightcove для TVO.
func ParseBrightcoveJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp tvoBCResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TVO: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Name,
		Description: resp.Description,
		Duration:    resp.DurationMS / 1000.0,
		Thumbnail:   resp.Poster,
		Uploader:    "TVO",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvo",
	}
	for i, s := range resp.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("bc-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TVO %s не найдены", id)
	}
	return info, nil
}
