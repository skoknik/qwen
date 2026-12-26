// Package threeqsdn — экстрактор 3Q SDN playout.3qsdn.com (1-to-1 аналог yt_dlp/extractor/threeqsdn.py).
package threeqsdn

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

func (e *Extractor) Name() string { return "threeqsdn" }

func (e *Extractor) Domains() []string {
	return []string{"playout.3qsdn.com", "3qsdn.com"}
}

var re3QID = regexp.MustCompile(`/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re3QID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "threeqsdn"
	if m := re3QID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://playout.3qsdn.com/config/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("3Q SDN: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type threeQConfig struct {
	Title   string `json:"title"`
	Poster  string `json:"poster"`
	Live    bool   `json:"streamContent"`
	Sources struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
		MP4  string `json:"progressive"`
	} `json:"sources"`
}

// ParseConfigJSON разбирает JSON-конфигурацию плеера 3Q SDN.
func ParseConfigJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c threeQConfig
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON 3Q SDN: %w", err)
	}
	var formats []model.Format
	if c.Sources.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "3q-hls",
			URL:      c.Sources.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.Sources.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "3q-dash",
			URL:      c.Sources.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.Sources.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "3q-mp4",
			URL:      c.Sources.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки 3Q SDN %s не найдены", id)
	}
	title := c.Title
	if title == "" {
		title = "3Q SDN " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  c.Poster,
		IsLive:     c.Live,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "threeqsdn",
		Formats:    formats,
	}, nil
}
