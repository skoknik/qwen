// Package tvc — экстрактор ТВ Центр tvc.ru (1-to-1 аналог yt_dlp/extractor/tvc.py).
package tvc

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

func (e *Extractor) Name() string { return "tvc" }

func (e *Extractor) Domains() []string {
	return []string{"tvc.ru", "www.tvc.ru"}
}

var reTVCID = regexp.MustCompile(`/video/iframe/id/(\d+)|/news/show/id/(\d+)|/channel/brand/id/\d+/show/episodes/episode_id/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTVCID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TVC из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	if id == "" {
		id = m[3]
	}
	apiURL := "https://www.tvc.ru/video/json/id/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVC API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tvcResp struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Picture  string  `json:"picture"`
	Path     struct {
		Quality []struct {
			URL    string `json:"url"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"quality"`
	} `json:"path"`
}

// ParseVideoJSON разбирает JSON видео ТВ Центр.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp tvcResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TVC: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Thumbnail:  resp.Picture,
		Uploader:   "TVC",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tvc",
	}
	for i, q := range resp.Path.Quality {
		if q.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%d", i),
			URL:      q.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    q.Width,
			Height:   q.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + q.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TVC %s не найдены", id)
	}
	return info, nil
}
