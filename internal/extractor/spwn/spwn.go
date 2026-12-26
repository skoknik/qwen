// Package spwn — экстрактор SPWN spwn.jp (1-to-1 аналог yt_dlp/extractor/spwn.py).
package spwn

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

func (e *Extractor) Name() string { return "spwn" }

func (e *Extractor) Domains() []string {
	return []string{"spwn.jp", "virtual.spwn.jp"}
}

var reSpwnID = regexp.MustCompile(`/events/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSpwnID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "spwn"
	if m := reSpwnID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://public.spwn.jp/event-pages/%s/data.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SPWN: %w", err)
	}
	return ParseEventJSON(raw, id, u.String())
}

type spwnEvent struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	IsLive      bool    `json:"is_live"`
}

// ParseEventJSON разбирает JSON-событие SPWN.
func ParseEventJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ev spwnEvent
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		return nil, fmt.Errorf("разбор JSON SPWN: %w", err)
	}
	if ev.HLSURL == "" {
		return nil, fmt.Errorf("поток SPWN %s не найден", id)
	}
	title := ev.Title
	if title == "" {
		title = "SPWN " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ev.Description,
		Duration:    ev.Duration,
		Thumbnail:   ev.Thumbnail,
		IsLive:      ev.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "spwn",
		Formats: []model.Format{{
			ID:       "spwn-hls",
			URL:      ev.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
