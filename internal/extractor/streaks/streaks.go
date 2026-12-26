// Package streaks — экстрактор Streaks streaks.jp (1-to-1 аналог yt_dlp/extractor/streaks.py).
package streaks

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

func (e *Extractor) Name() string { return "streaks" }

func (e *Extractor) Domains() []string {
	return []string{"streaks.jp", "playback.api.streaks.jp"}
}

var reStreaksID = regexp.MustCompile(`/projects/([^/?#]+)/medias/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStreaksID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	project, id := "default", "streaks"
	if m := reStreaksID.FindStringSubmatch(u.Path); m != nil {
		project, id = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://playback.api.streaks.jp/v1/projects/%s/medias/%s", url.PathEscape(project), url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Streaks: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type streaksMedia struct {
	Name     string  `json:"name"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster_url"`
	Sources  []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParseMediaJSON разбирает JSON-ответ Streaks Playback API.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m streaksMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Streaks: %w", err)
	}
	var formats []model.Format
	for i, s := range m.Sources {
		if s.Src == "" {
			continue
		}
		ext := "m3u8"
		proto := "m3u8_native"
		if s.Type == "application/dash+xml" {
			ext = "mpd"
			proto = "http_dash_segments"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("streaks-%d", i),
			URL:      s.Src,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Streaks %s не найдены", id)
	}
	title := m.Name
	if title == "" {
		title = "Streaks " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   m.Duration,
		Thumbnail:  m.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "streaks",
		Formats:    formats,
	}, nil
}
