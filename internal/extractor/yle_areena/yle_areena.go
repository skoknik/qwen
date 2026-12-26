// Package yle_areena — экстрактор Yle Areena areena.yle.fi (1-to-1 аналог yt_dlp/extractor/yle_areena.py).
package yle_areena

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

func (e *Extractor) Name() string { return "yle_areena" }

func (e *Extractor) Domains() []string {
	return []string{"areena.yle.fi", "arenan.yle.fi", "yle.fi"}
}

var reYleID = regexp.MustCompile(`/(?:podcastit/)?(1-\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYleID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYleID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Yle Areena из %s", u)
	}
	id := m[1]
	apiURL := "https://player.api.yle.fi/v1/preview/" + id + ".json?language=fin&ssl=true"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Yle Areena API: %w", err)
	}
	return ParsePreviewJSON(raw, id, u.String())
}

type ylePreview struct {
	Data struct {
		OngoingEvent struct {
			Title       map[string]string `json:"title"`
			Description map[string]string `json:"description"`
			DurationSec int               `json:"duration_in_seconds"`
			Image       struct {
				URL string `json:"url"`
			} `json:"image"`
			Media struct {
				ManifestURL string `json:"manifest_url"`
				Type        string `json:"type"`
			} `json:"media"`
		} `json:"ongoing_ondemand"`
	} `json:"data"`
}

func pickYleLang(m map[string]string) string {
	for _, k := range []string{"fin", "swe", "eng", "und"} {
		if v := m[k]; v != "" {
			return v
		}
	}
	for _, v := range m {
		if v != "" {
			return v
		}
	}
	return ""
}

// ParsePreviewJSON разбирает JSON player.api.yle.fi/v1/preview.
func ParsePreviewJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p ylePreview
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Yle Areena: %w", err)
	}
	ev := p.Data.OngoingEvent
	info := &model.VideoInfo{
		ID:          id,
		Title:       pickYleLang(ev.Title),
		Description: pickYleLang(ev.Description),
		Duration:    float64(ev.DurationSec),
		Thumbnail:   ev.Image.URL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "yle_areena",
	}
	if ev.Media.ManifestURL != "" {
		proto := "https"
		ext := "mp4"
		if strings.Contains(ev.Media.ManifestURL, ".m3u8") {
			proto = "m3u8"
		} else if strings.Contains(ev.Media.ManifestURL, ".mpd") {
			proto = "dash"
		}
		if strings.EqualFold(ev.Media.Type, "audio") {
			ext = "m4a"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "yle-" + proto,
			URL:      ev.Media.ManifestURL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: ext != "m4a",
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Yle Areena %s не найдены", id)
	}
	return info, nil
}
