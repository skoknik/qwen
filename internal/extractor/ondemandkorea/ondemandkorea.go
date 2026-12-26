// Package ondemandkorea — экстрактор OnDemandKorea ondemandkorea.com (1-to-1 аналог yt_dlp/extractor/ondemandkorea.py).
package ondemandkorea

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

func (e *Extractor) Name() string { return "ondemandkorea" }

func (e *Extractor) Domains() []string {
	return []string{"ondemandkorea.com", "www.ondemandkorea.com"}
}

var reODKID = regexp.MustCompile(`/player/vod/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reODKID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reODKID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID OnDemandKorea из %s", u)
	}
	apiURL := "https://odkmedia.io/odx/api/v3/playback/" + m[1] + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("OnDemandKorea API: %w", err)
	}
	return ParsePlaybackJSON(raw, m[1], u.String())
}

type odkPlayback struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"synopsis"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Sources     []struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParsePlaybackJSON разбирает JSON воспроизведения OnDemandKorea.
func ParsePlaybackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p odkPlayback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON OnDemandKorea: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		Uploader:    "OnDemandKorea",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ondemandkorea",
	}
	for i, s := range p.Sources {
		if s.URL == "" {
			continue
		}
		proto := "m3u8"
		manifest := s.URL
		if s.Type == "mp4" {
			proto = "https"
			manifest = ""
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("src-%d", i), URL: s.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки OnDemandKorea %s не найдены", id)
	}
	return info, nil
}
