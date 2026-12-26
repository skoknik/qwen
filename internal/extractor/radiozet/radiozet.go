// Package radiozet — экстрактор Radio ZET (Польша) radiozet.pl (1-to-1 аналог yt_dlp/extractor/radiozet.py).
package radiozet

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

func (e *Extractor) Name() string { return "radiozet" }

func (e *Extractor) Domains() []string {
	return []string{"radiozet.pl", "www.radiozet.pl", "player.radiozet.pl"}
}

var reRadioZetPath = regexp.MustCompile(`/(?:Podcasty|Wideo|Radio)/([a-zA-Z0-9_/-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRadioZetPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "radiozet"
	if m := reRadioZetPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RadioZET: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reRZJSON = regexp.MustCompile(`(?s)data-podcast='(\{.*?\})'`)

type rzPodcast struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	AudioURL    string  `json:"audioUrl"`
}

// ParsePageHTML разбирает JSON-метаданные подкаста Radio ZET.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reRZJSON.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("подкаст RadioZET %s не найден", id)
	}
	var p rzPodcast
	if err := json.Unmarshal([]byte(m[1]), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON RadioZET: %w", err)
	}
	if p.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток RadioZET %s не найден", id)
	}
	title := p.Title
	if title == "" {
		title = "Radio ZET " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radiozet",
		Formats: []model.Format{{
			ID:       "radiozet-mp3",
			URL:      p.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
