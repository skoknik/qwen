// Package globo — экстрактор Globoplay / G1 globoplay.globo.com (1-to-1 аналог yt_dlp/extractor/globo.py).
package globo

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

func (e *Extractor) Name() string { return "globo" }

func (e *Extractor) Domains() []string {
	return []string{"globoplay.globo.com", "g1.globo.com", "ge.globo.com", "gshow.globo.com"}
}

var reGloboID = regexp.MustCompile(`/(?:v|videos)/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGloboID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGloboID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Globo из %s", u)
	}
	id := m[1]
	apiURL := "https://playback.video.globo.com/v4/video-session?video_id=" + id + "&player_type=desktop"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Globo playback API: %w", err)
	}
	return ParseSessionJSON(raw, id, u.String())
}

type globoSession struct {
	Resource struct {
		Title    string `json:"title"`
		Duration int    `json:"duration"`
		URL      string `json:"url"`
		Sources  []struct {
			URL  string `json:"url"`
			Type string `json:"type"`
		} `json:"sources"`
	} `json:"resource"`
}

// ParseSessionJSON разбирает JSON playback.video.globo.com/v4/video-session.
func ParseSessionJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var s globoSession
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Globo: %w", err)
	}
	r := s.Resource
	dur := r.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Title,
		Duration:   dur,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "globo",
	}
	if r.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "globo-hls",
			URL:      r.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, src := range r.Sources {
		if src.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("globo-%d", i),
			URL:      src.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Globo %s не найдены", id)
	}
	return info, nil
}
