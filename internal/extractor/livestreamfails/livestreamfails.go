// Package livestreamfails — экстрактор клипов LivestreamFails livestreamfails.com (1-to-1 аналог yt_dlp/extractor/livestreamfails.py).
package livestreamfails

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

func (e *Extractor) Name() string { return "livestreamfails" }

func (e *Extractor) Domains() []string {
	return []string{"livestreamfails.com", "www.livestreamfails.com"}
}

var reLSFID = regexp.MustCompile(`/(?:clip|post)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLSFID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLSFID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID LivestreamFails из %s", u)
	}
	apiURL := "https://api.livestreamfails.com/clip/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("LivestreamFails API: %w", err)
	}
	return ParseClipJSON(raw, m[1], u.String())
}

type lsfClip struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	VideoID  string `json:"videoId"`
	Streamer struct {
		Label string `json:"label"`
	} `json:"streamer"`
}

// ParseClipJSON разбирает JSON api.livestreamfails.com/clip/<id>.
func ParseClipJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var c lsfClip
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON LivestreamFails: %w", err)
	}
	id := c.ID
	if id == "" {
		id = fallbackID
	}
	if c.VideoID == "" {
		return nil, fmt.Errorf("видеофайл LivestreamFails %s не найден", id)
	}
	mp4URL := "https://cdn.livestreamfails.com/video/" + c.VideoID + ".mp4"
	thumbURL := "https://cdn.livestreamfails.com/thumbnail/" + c.VideoID + ".jpg"
	return &model.VideoInfo{
		ID:         id,
		Title:      c.Label,
		Uploader:   c.Streamer.Label,
		Thumbnail:  thumbURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "livestreamfails",
		Formats: []model.Format{{
			ID: "mp4", URL: mp4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		}},
	}, nil
}
