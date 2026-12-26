// Package orf — экстрактор ORF ON / TVthek / FM4 / Ö1 on.orf.at (1-to-1 аналог yt_dlp/extractor/orf.py).
package orf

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

func (e *Extractor) Name() string { return "orf" }

func (e *Extractor) Domains() []string {
	return []string{"on.orf.at", "tvthek.orf.at", "sound.orf.at", "orf.at"}
}

var reORFID = regexp.MustCompile(`/(?:video|episode|collection|audio)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reORFID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reORFID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ORF из %s", u)
	}
	id := m[1]
	apiURL := "https://api-tvthek.orf.at/api/v4.3/public/episode/encrypted/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ORF API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type orfEpisode struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"exact_duration"`
	ImageURL    string `json:"preview_image_url"`
	Sources     struct {
		HLS []struct {
			Src     string `json:"src"`
			Quality string `json:"quality"`
		} `json:"hls"`
		Progressive []struct {
			Src    string `json:"src"`
			Height int    `json:"height"`
		} `json:"progressive"`
	} `json:"sources"`
}

// ParseEpisodeJSON разбирает JSON-эпизод ORF ON / TVthek API.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep orfEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON ORF: %w", err)
	}
	dur := ep.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    dur,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "orf",
	}
	for i, h := range ep.Sources.HLS {
		if h.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("orf-hls-%d", i),
			URL:      h.Src,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, p := range ep.Sources.Progressive {
		if p.Src == "" {
			continue
		}
		ext := "mp4"
		if strings.HasSuffix(p.Src, ".mp3") {
			ext = "mp3"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("orf-http-%d", i),
			URL:      p.Src,
			Ext:      ext,
			Protocol: "https",
			Height:   p.Height,
			HasVideo: ext != "mp3",
			HasAudio: true,
			Quality:  10000 + p.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ORF %s не найдены", id)
	}
	return info, nil
}
