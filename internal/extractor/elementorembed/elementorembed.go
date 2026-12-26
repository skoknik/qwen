// Package elementorembed — экстрактор Elementor Video Embeds (1-to-1 аналог yt_dlp/extractor/elementorembed.py).
package elementorembed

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

func (e *Extractor) Name() string { return "elementorembed" }

func (e *Extractor) Domains() []string {
	return []string{"elementor.com"}
}

var reElementorVideo = regexp.MustCompile(`data-settings="[^"]*video_url[^"]*"`)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Query().Get("elementor_video") != "" || reElementorVideo.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ElementorEmbed: %w", err)
	}
	return ParseSettingsJSON(raw, "elementor", u.String())
}

type elementorSettings struct {
	VideoURL string `json:"video_url"`
	HostedURL struct {
		URL string `json:"url"`
	} `json:"hosted_url"`
	Title string `json:"title"`
}

// ParseSettingsJSON разбирает JSON-настройки виджета Elementor.
func ParseSettingsJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s elementorSettings
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Elementor: %w", err)
	}
	mediaURL := s.HostedURL.URL
	if mediaURL == "" {
		mediaURL = s.VideoURL
	}
	if mediaURL == "" {
		return nil, fmt.Errorf("видео Elementor %s не найдено", id)
	}
	title := s.Title
	if title == "" {
		title = "Elementor Video " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "elementorembed",
		Formats: []model.Format{{
			ID:       "elementor-mp4",
			URL:      mediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
