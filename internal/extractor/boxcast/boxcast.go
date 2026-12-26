// Package boxcast — экстрактор трансляций BoxCast boxcast.tv (1-to-1 аналог yt_dlp/extractor/boxcast.py).
package boxcast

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

func (e *Extractor) Name() string { return "boxcast" }

func (e *Extractor) Domains() []string {
	return []string{"boxcast.tv", "www.boxcast.tv"}
}

var reBoxCastID = regexp.MustCompile(`/(?:view-broadcast|channel)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBoxCastID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBoxCastID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BoxCast из %s", u)
	}
	apiURL := "https://api.boxcast.com/broadcasts/" + url.PathEscape(m[1]) + "/view"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BoxCast API: %w", err)
	}
	return ParseViewJSON(raw, m[1], u.String())
}

type boxcastView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Preview     string `json:"preview"`
	Playlist    string `json:"playlist"`
	ChannelName string `json:"channel_name"`
}

// ParseViewJSON разбирает JSON api.boxcast.com/broadcasts/<id>/view.
func ParseViewJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v boxcastView
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON BoxCast: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	if v.Playlist == "" {
		return nil, fmt.Errorf("плейлист BoxCast %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Name,
		Description: v.Description,
		Uploader:    v.ChannelName,
		Thumbnail:   v.Preview,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "boxcast",
		Formats: []model.Format{{
			ID: "hls", URL: v.Playlist, ManifestURL: v.Playlist,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
