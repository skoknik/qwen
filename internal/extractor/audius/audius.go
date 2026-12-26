// Package audius — экстрактор Audius audius.co (1-to-1 аналог yt_dlp/extractor/audius.py).
package audius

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

func (e *Extractor) Name() string { return "audius" }

func (e *Extractor) Domains() []string {
	return []string{"audius.co", "www.audius.co"}
}

var reAudiusPath = regexp.MustCompile(`^/([^/?#]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAudiusPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	apiURL := "https://discoveryprovider.audius.co/v1/resolve?url=" + url.QueryEscape(u.String()) + "&app_name=godl"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Audius API: %w", err)
	}
	return ParseTrackJSON(raw, u.String())
}

type audiusResp struct {
	Data struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		User        struct {
			Name   string `json:"name"`
			Handle string `json:"handle"`
		} `json:"user"`
	} `json:"data"`
}

// ParseTrackJSON разбирает JSON трека Audius Discovery API.
func ParseTrackJSON(data []byte, pageURL string) (*model.VideoInfo, error) {
	var resp audiusResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Audius: %w", err)
	}
	d := resp.Data
	if d.ID == "" {
		return nil, fmt.Errorf("ID трека Audius не найден")
	}
	streamURL := "https://discoveryprovider.audius.co/v1/tracks/" + d.ID + "/stream?app_name=godl"
	return &model.VideoInfo{
		ID:          d.ID,
		Title:       d.Title,
		Track:       d.Title,
		Artist:      d.User.Name,
		Uploader:    d.User.Name,
		UploaderID:  d.User.Handle,
		Description: d.Description,
		Duration:    d.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "audius",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      streamURL,
			Ext:      "mp3",
			ACodec:   "mp3",
			VCodec:   "none",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1000,
		}},
	}, nil
}
