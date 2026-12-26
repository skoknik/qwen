// Package openrec — экстрактор OPENREC.tv openrec.tv (1-to-1 аналог yt_dlp/extractor/openrec.py).
package openrec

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

func (e *Extractor) Name() string { return "openrec" }

func (e *Extractor) Domains() []string {
	return []string{"openrec.tv", "www.openrec.tv"}
}

var reOpenrecID = regexp.MustCompile(`/(?:live|movie)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOpenrecID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOpenrecID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID OPENREC из %s", u)
	}
	id := m[1]
	apiURL := "https://public.openrec.tv/external/api/v5/movies/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("OPENREC API: %w", err)
	}
	return ParseMovieJSON(raw, id, u.String())
}

type openrecMovie struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Introduction string `json:"introduction"`
	OnairStatus  int    `json:"onair_status"`
	ThumbnailURL string `json:"thumbnail_url"`
	Channel      struct {
		Name string `json:"name"`
	} `json:"channel"`
	Media struct {
		URL       string `json:"url"`
		URLPublic string `json:"url_public"`
	} `json:"media"`
}

// ParseMovieJSON разбирает JSON public.openrec.tv/external/api/v5/movies/<id>.
func ParseMovieJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var m openrecMovie
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON OPENREC: %w", err)
	}
	stream := m.Media.URL
	if stream == "" {
		stream = m.Media.URLPublic
	}
	if stream == "" {
		return nil, fmt.Errorf("поток OPENREC %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Introduction,
		Uploader:    m.Channel.Name,
		Thumbnail:   m.ThumbnailURL,
		IsLive:      m.OnairStatus == 1,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "openrec",
		Formats: []model.Format{{
			ID:       "openrec-hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
