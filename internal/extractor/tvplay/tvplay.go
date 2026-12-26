// Package tvplay — экстрактор TVPlay / Viafree / TV3 Play (1-to-1 аналог yt_dlp/extractor/tvplay.py).
package tvplay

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

func (e *Extractor) Name() string { return "tvplay" }

func (e *Extractor) Domains() []string {
	return []string{"tvplay.skaties.lv", "tv3play.tv3.ee", "tv3play.tv3.lt", "play.tv3.lt", "viafree.se"}
}

var reTVPlayID = regexp.MustCompile(`/(?:clip|episode|program|video)/[^/]*?-(\d+)|/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVPlayID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tvplay"
	if m := reTVPlayID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://playapi.mtgx.tv/v3/videos/stream/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TVPlay: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type tvplayResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Streams     struct {
		HLS    string `json:"hls"`
		Medium string `json:"medium"`
		High   string `json:"high"`
	} `json:"streams"`
}

// ParseStreamJSON разбирает JSON-потоки TVPlay / MTGx.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r tvplayResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON TVPlay: %w", err)
	}
	var formats []model.Format
	if r.Streams.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "tvplay-hls",
			URL:      r.Streams.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if r.Streams.High != "" {
		formats = append(formats, model.Format{
			ID:       "tvplay-high",
			URL:      r.Streams.High,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if r.Streams.Medium != "" {
		formats = append(formats, model.Format{
			ID:       "tvplay-med",
			URL:      r.Streams.Medium,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TVPlay %s не найдены", id)
	}
	title := r.Title
	if title == "" {
		title = "TVPlay " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tvplay",
		Formats:     formats,
	}, nil
}
