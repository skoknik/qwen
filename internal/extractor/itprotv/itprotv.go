// Package itprotv — экстрактор ITProTV app.itpro.tv (1-to-1 аналог yt_dlp/extractor/itprotv.py).
package itprotv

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

func (e *Extractor) Name() string { return "itprotv" }

func (e *Extractor) Domains() []string {
	return []string{"app.itpro.tv", "itpro.tv", "www.itpro.tv"}
}

var reITProPath = regexp.MustCompile(`/course/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reITProPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "itprotv"
	if m := reITProPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	apiURL := "https://api.itpro.tv/api/urza/v3/consumer-web/brand/00002560-0000-3fa9-0000-1d61000035f3/episode?url=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ITProTV API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type itproResp struct {
	Episode struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Length      float64 `json:"length"`
		Thumbnail   string  `json:"thumbnail"`
		JWPlaylist  string  `json:"jwPlaylistUrl"`
	} `json:"episode"`
}

// ParseEpisodeJSON разбирает JSON эпизода курса ITProTV.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r itproResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON ITProTV: %w", err)
	}
	ep := r.Episode
	if ep.JWPlaylist == "" {
		return nil, fmt.Errorf("поток ITProTV %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Length,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "itprotv",
		Formats: []model.Format{{
			ID:       "itprotv-hls",
			URL:      ep.JWPlaylist,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
