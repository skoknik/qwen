// Package odkmedia — экстрактор ODK Media odkmedia.io (1-to-1 аналог yt_dlp/extractor/odkmedia.py).
package odkmedia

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

func (e *Extractor) Name() string { return "odkmedia" }

func (e *Extractor) Domains() []string {
	return []string{"odkmedia.io", "ondemandchina.com", "www.ondemandchina.com"}
}

var reODKMediaID = regexp.MustCompile(`/watch/([^/?#]+)|/episode/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reODKMediaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "odkmedia"
	if m := reODKMediaID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://api.odkmedia.io/v1/episodes/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ODKMedia: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type odkEpisode struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	DASHURL     string  `json:"dash_url"`
}

// ParseEpisodeJSON разбирает JSON-эпизод ODK Media.
func ParseEpisodeJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var ep odkEpisode
	if err := json.Unmarshal([]byte(raw), &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON ODKMedia: %w", err)
	}
	var formats []model.Format
	if ep.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "odk-hls",
			URL:      ep.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if ep.DASHURL != "" {
		formats = append(formats, model.Format{
			ID:       "odk-dash",
			URL:      ep.DASHURL,
			Ext:      "mpd",
			Protocol: "http_dash_segments",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки ODKMedia %s не найдены", id)
	}
	title := ep.Title
	if title == "" {
		title = "ODKMedia " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "odkmedia",
		Formats:     formats,
	}, nil
}
