// Package mainstreaming — экстрактор MainStreaming mainstreaming.tv (1-to-1 аналог yt_dlp/extractor/mainstreaming.py).
package mainstreaming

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

func (e *Extractor) Name() string { return "mainstreaming" }

func (e *Extractor) Domains() []string {
	return []string{"mainstreaming.tv", "webtools.msvdn.net"}
}

var reMainStreamingID = regexp.MustCompile(`/embed/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMainStreamingID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mainstreaming"
	if m := reMainStreamingID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://webtools.msvdn.net/api/embed/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MainStreaming: %w", err)
	}
	return ParseEmbedJSON(raw, id, u.String())
}

type msEmbed struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hls_url"`
	DASHURL     string  `json:"dash_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseEmbedJSON разбирает JSON-конфигурацию MainStreaming.
func ParseEmbedJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var e msEmbed
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return nil, fmt.Errorf("разбор JSON MainStreaming: %w", err)
	}
	var formats []model.Format
	if e.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "ms-hls",
			URL:      e.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if e.DASHURL != "" {
		formats = append(formats, model.Format{
			ID:       "ms-dash",
			URL:      e.DASHURL,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MainStreaming %s не найдены", id)
	}
	title := e.Title
	if title == "" {
		title = "MainStreaming " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: e.Description,
		Duration:    e.Duration,
		IsLive:      e.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mainstreaming",
		Formats:     formats,
	}, nil
}
