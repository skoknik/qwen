// Package theweatherchannel — экстрактор The Weather Channel weather.com (1-to-1 аналог yt_dlp/extractor/theweatherchannel.py).
package theweatherchannel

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

func (e *Extractor) Name() string { return "theweatherchannel" }

func (e *Extractor) Domains() []string {
	return []string{"weather.com", "www.weather.com"}
}

var reTWCPath = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTWCPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "twc"
	if m := reTWCPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://weather.com/api/v1/p/redux-dal?slug=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TheWeatherChannel API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type twcResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Variants    []struct {
		URL    string `json:"url"`
		Height int    `json:"height"`
		Format string `json:"format"`
	} `json:"variants"`
}

// ParseVideoJSON разбирает JSON видео The Weather Channel.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r twcResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON TWC: %w", err)
	}
	if r.ID != "" {
		id = r.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "theweatherchannel",
	}
	for i, v := range r.Variants {
		if v.URL == "" {
			continue
		}
		proto := "https"
		if v.Format == "hls" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("twc-%d", i),
			URL:      v.URL,
			Ext:      "mp4",
			Protocol: proto,
			Height:   v.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + v.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TheWeatherChannel %s не найдены", id)
	}
	return info, nil
}
