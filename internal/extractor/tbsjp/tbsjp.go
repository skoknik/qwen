// Package tbsjp — экстрактор TBS Japan cu.tbs.co.jp (1-to-1 аналог yt_dlp/extractor/tbsjp.py).
package tbsjp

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

func (e *Extractor) Name() string { return "tbsjp" }

func (e *Extractor) Domains() []string {
	return []string{"cu.tbs.co.jp", "tbs.co.jp", "www.tbs.co.jp"}
}

var reTBSJPID = regexp.MustCompile(`/(?:episode|program)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTBSJPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tbsjp"
	if m := reTBSJPID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://cdn.cu.tbs.co.jp/api/v1/episode/" + url.PathEscape(id) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TBS JP API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type tbsJPEpisode struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseEpisodeJSON разбирает JSON эпизода TBS Free Japan.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var ep tbsJPEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON TBS JP: %w", err)
	}
	if ep.HLSURL == "" {
		return nil, fmt.Errorf("поток TBS JP %s не найден", id)
	}
	if ep.ID != "" {
		id = ep.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tbsjp",
		Formats: []model.Format{{
			ID:       "tbsjp-hls",
			URL:      ep.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
