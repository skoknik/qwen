// Package pgatour — экстрактор PGA TOUR pgatour.com (1-to-1 аналог yt_dlp/extractor/pgatour.py).
package pgatour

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

func (e *Extractor) Name() string { return "pgatour" }

func (e *Extractor) Domains() []string {
	return []string{"pgatour.com", "www.pgatour.com"}
}

var rePGAID = regexp.MustCompile(`/video/[^/?#]+/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePGAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePGAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID PGA TOUR из %s", u)
	}
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/6082840763001/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("PGA TOUR API: %w", err)
	}
	return ParsePlaybackJSON(raw, m[1], u.String())
}

type pgaPlayback struct {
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

// ParsePlaybackJSON разбирает JSON Brightcove для PGA TOUR.
func ParsePlaybackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p pgaPlayback
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON PGA TOUR: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Name,
		Description: p.Description,
		Duration:    p.DurationMS / 1000.0,
		Thumbnail:   p.Poster,
		Uploader:    "PGA TOUR",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "pgatour",
	}
	for i, s := range p.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("pga-%d", i), URL: s.Src, ManifestURL: s.Src,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки PGA TOUR %s не найдены", id)
	}
	return info, nil
}
