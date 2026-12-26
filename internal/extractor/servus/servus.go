// Package servus — экстрактор ServusTV On servustv.com (1-to-1 аналог yt_dlp/extractor/servus.py).
package servus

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

func (e *Extractor) Name() string { return "servus" }

func (e *Extractor) Domains() []string {
	return []string{"servustv.com", "www.servustv.com"}
}

var reServusID = regexp.MustCompile(`/v/(aa-[a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reServusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reServusID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ServusTV из %s", u)
	}
	id := m[1]
	apiURL := "https://api-player.redbull.com/stv/servus-tv-playnet?videoId=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ServusTV API: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type servusResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	VideoURL    string  `json:"videoUrl"`
	Subtitles   []struct {
		Language string `json:"language"`
		URL      string `json:"url"`
	} `json:"subtitles"`
}

// ParsePlayerJSON разбирает ответ api-player.redbull.com ServusTV.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp servusResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON ServusTV: %w", err)
	}
	if resp.VideoURL == "" {
		return nil, fmt.Errorf("поток ServusTV %s не найден", id)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		Uploader:    "ServusTV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "servus",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.VideoURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}
	for _, s := range resp.Subtitles {
		if s.URL != "" {
			info.Subtitles = append(info.Subtitles, model.Subtitle{
				Lang: s.Language,
				URL:  s.URL,
				Ext:  "vtt",
			})
		}
	}
	return info, nil
}
