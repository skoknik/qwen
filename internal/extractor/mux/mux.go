// Package mux — экстрактор Mux Video stream.mux.com / player.mux.com (1-to-1 аналог yt_dlp/extractor/mux.py).
package mux

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "mux" }

func (e *Extractor) Domains() []string {
	return []string{"stream.mux.com", "player.mux.com"}
}

var reMuxID = regexp.MustCompile(`^/([A-Za-z0-9_-]{12,})(?:\.m3u8)?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMuxID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	_ = ctx
	_ = opts
	return ParsePlaybackURL(u)
}

// ParsePlaybackURL формирует VideoInfo для Mux Playback ID.
func ParsePlaybackURL(u *url.URL) (*model.VideoInfo, error) {
	m := reMuxID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь Playback ID Mux из %s", u)
	}
	id := m[1]
	hlsURL := "https://stream.mux.com/" + id + ".m3u8"
	if token := u.Query().Get("token"); token != "" {
		hlsURL += "?token=" + url.QueryEscape(token)
	}
	thumbURL := "https://image.mux.com/" + id + "/thumbnail.jpg"
	return &model.VideoInfo{
		ID:         id,
		Title:      "Mux " + id,
		Thumbnail:  thumbURL,
		Uploader:   "Mux",
		URL:        u.String(),
		WebpageURL: u.String(),
		Extractor:  "mux",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hlsURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
