// Package vevo — экстрактор Vevo vevo.com (1-to-1 аналог yt_dlp/extractor/vevo.py).
package vevo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "vevo" }

func (e *Extractor) Domains() []string {
	return []string{"vevo.com", "www.vevo.com"}
}

var reVevoISRC = regexp.MustCompile(`/watch/(?:[^/]+/[^/]+/)?([A-Z0-9]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVevoISRC.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVevoISRC.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ISRC Vevo из %s", u)
	}
	isrc := m[1]
	apiURL := "https://apiv2.vevo.com/video/" + isrc
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Vevo API: %w", err)
	}
	return ParseVideoJSON(raw, isrc, u.String())
}

type vevoVideo struct {
	ISRC         string `json:"isrc"`
	Title        string `json:"title"`
	Duration     int    `json:"duration"`
	ThumbnailURL string `json:"thumbnailUrl"`
	Artists      []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Streams []struct {
		URL     string `json:"url"`
		Format  string `json:"format"`
		Quality string `json:"quality"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON Vevo API v2.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v vevoVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Vevo: %w", err)
	}
	artist := ""
	if len(v.Artists) > 0 {
		artist = v.Artists[0].Name
	}
	dur := v.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Uploader:   artist,
		Artist:     artist,
		Track:      v.Title,
		Duration:   dur,
		Thumbnail:  v.ThumbnailURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "vevo",
	}
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.URL, ".m3u8") || strings.EqualFold(s.Format, "hls") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("vevo-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Vevo %s не найдены", id)
	}
	return info, nil
}
