// Package adn — экстрактор Animation Digital Network (ADN) animationdigitalnetwork.com (1-to-1 аналог yt_dlp/extractor/adn.py).
package adn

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

func (e *Extractor) Name() string { return "adn" }

func (e *Extractor) Domains() []string {
	return []string{"animationdigitalnetwork.com", "www.animationdigitalnetwork.com", "animationdigitalnetwork.fr", "www.animationdigitalnetwork.fr"}
}

var reADNID = regexp.MustCompile(`/video/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reADNID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reADNID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ADN из %s", u)
	}
	apiURL := "https://gw.api.animationdigitalnetwork.com/player/video/" + m[1] + "/configuration"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ADN API: %w", err)
	}
	return ParseConfigJSON(raw, m[1], u.String())
}

type adnConfig struct {
	Player struct {
		Video struct {
			ID       int     `json:"id"`
			Title    string  `json:"title"`
			Duration float64 `json:"duration"`
			Image    string  `json:"image"`
			Links    struct {
				Streaming struct {
					Vostf struct {
						FHD string `json:"fhd"`
						HD  string `json:"hd"`
					} `json:"vostf"`
				} `json:"streaming"`
			} `json:"links"`
		} `json:"video"`
	} `json:"player"`
}

// ParseConfigJSON разбирает JSON конфигурации плеера ADN.
func ParseConfigJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg adnConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON ADN: %w", err)
	}
	v := cfg.Player.Video
	id := fallbackID
	if v.ID > 0 {
		id = fmt.Sprintf("%d", v.ID)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.Image,
		Uploader:   "ADN",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "adn",
	}
	if v.Links.Streaming.Vostf.FHD != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "fhd", URL: v.Links.Streaming.Vostf.FHD, ManifestURL: v.Links.Streaming.Vostf.FHD,
			Ext: "mp4", Protocol: "m3u8", Width: 1920, Height: 1080, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if v.Links.Streaming.Vostf.HD != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hd", URL: v.Links.Streaming.Vostf.HD, ManifestURL: v.Links.Streaming.Vostf.HD,
			Ext: "mp4", Protocol: "m3u8", Width: 1280, Height: 720, HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ADN %s не найдены", id)
	}
	return info, nil
}
