// Package arte — экстрактор ARTE.tv (1-to-1 аналог yt_dlp/extractor/arte.py).
package arte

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

func (e *Extractor) Name() string { return "arte" }

func (e *Extractor) Domains() []string {
	return []string{"arte.tv"}
}

var reArteVideo = regexp.MustCompile(`^/([a-z]{2})/videos/(\d{6}-\d{3}-[A-Z])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reArteVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reArteVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь lang/ID ARTE из %s", u)
	}
	lang, id := m[1], m[2]
	apiURL := fmt.Sprintf("https://api.arte.tv/api/player/v2/config/%s/%s", lang, id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ARTE Player API v2: %w", err)
	}
	return ParsePlayerConfig(raw, id, u.String())
}

type arteConfig struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Metadata struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Duration    struct {
					Seconds int `json:"seconds"`
				} `json:"duration"`
				Images []struct {
					URL string `json:"url"`
				} `json:"images"`
			} `json:"metadata"`
			Streams []struct {
				URL          string `json:"url"`
				Protocol     string `json:"protocol"`
				MainQuality  struct {
					Code  string `json:"code"`
					Label string `json:"label"`
				} `json:"mainQuality"`
			} `json:"streams"`
		} `json:"attributes"`
	} `json:"data"`
}

// ParsePlayerConfig разбирает JSON-ответ api.arte.tv/api/player/v2/config/<lang>/<id>.
func ParsePlayerConfig(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg arteConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON ARTE: %w", err)
	}
	attr := cfg.Data.Attributes
	id := cfg.Data.ID
	if id == "" {
		id = fallbackID
	}
	thumb := ""
	if len(attr.Metadata.Images) > 0 {
		thumb = attr.Metadata.Images[0].URL
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       attr.Metadata.Title,
		Description: attr.Metadata.Description,
		Duration:    float64(attr.Metadata.Duration.Seconds),
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "arte",
	}
	for i, s := range attr.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if strings.EqualFold(s.Protocol, "HLS") || strings.Contains(s.URL, ".m3u8") {
			proto = "m3u8"
		}
		h := 720
		if strings.Contains(s.MainQuality.Label, "1080") {
			h = 1080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("arte-%d-%s", i, s.MainQuality.Code),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
			Label:    s.MainQuality.Label,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ARTE %s не найдены", id)
	}
	return info, nil
}
