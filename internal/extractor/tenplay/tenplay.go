// Package tenplay — экстрактор 10 Play 10play.com.au (1-to-1 аналог yt_dlp/extractor/tenplay.py).
package tenplay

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

func (e *Extractor) Name() string { return "tenplay" }

func (e *Extractor) Domains() []string {
	return []string{"10play.com.au", "www.10play.com.au"}
}

var reTenPlayID = regexp.MustCompile(`/(tpv[0-9a-z]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTenPlayID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTenPlayID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID 10play из %s", u)
	}
	id := m[1]
	apiURL := "https://10play.com.au/api/v1/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("10play API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tenPlayVideo struct {
	AltID       string `json:"altId"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	PlaybackURL string `json:"playbackApiEndpoint"`
	HLSURL      string `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON 10play.com.au/api/v1/videos/<id>.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v tenPlayVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON 10play: %w", err)
	}
	stream := v.HLSURL
	if stream == "" {
		stream = v.PlaybackURL
	}
	if stream == "" {
		return nil, fmt.Errorf("потоки 10play %s не найдены", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Series:      v.Subtitle,
		Duration:    float64(v.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tenplay",
		Formats: []model.Format{{
			ID:       "tenplay-hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
