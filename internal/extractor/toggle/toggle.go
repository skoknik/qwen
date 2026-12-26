// Package toggle — экстрактор meWATCH / Toggle Singapore mewatch.sg (1-to-1 аналог yt_dlp/extractor/toggle.py).
package toggle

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

func (e *Extractor) Name() string { return "toggle" }

func (e *Extractor) Domains() []string {
	return []string{"mewatch.sg", "www.mewatch.sg", "toggle.sg"}
}

var reMeWatchID = regexp.MustCompile(`/watch/[^/]*?-(\d+)|/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMeWatchID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "toggle"
	if m := reMeWatchID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://cdn.mewatch.sg/api/items/%s?ff=idp,ldp,rpt,cd&lang=en", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Toggle: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type toggleItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	DASH        string  `json:"dash"`
}

// ParseItemJSON разбирает JSON-метаданные эпизода meWATCH / Toggle.
func ParseItemJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var it toggleItem
	if err := json.Unmarshal([]byte(raw), &it); err != nil {
		return nil, fmt.Errorf("разбор JSON Toggle: %w", err)
	}
	var formats []model.Format
	if it.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "toggle-hls",
			URL:      it.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if it.DASH != "" {
		formats = append(formats, model.Format{
			ID:       "toggle-dash",
			URL:      it.DASH,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Toggle %s не найдены", id)
	}
	title := it.Title
	if title == "" {
		title = "meWATCH " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: it.Description,
		Duration:    it.Duration,
		Thumbnail:   it.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "toggle",
		Formats:     formats,
	}, nil
}
