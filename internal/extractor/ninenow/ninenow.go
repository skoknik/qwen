// Package ninenow — экстрактор 9Now (Австралия) 9now.com.au (1-to-1 аналог yt_dlp/extractor/ninenow.py).
package ninenow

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

func (e *Extractor) Name() string { return "ninenow" }

func (e *Extractor) Domains() []string {
	return []string{"9now.com.au", "www.9now.com.au"}
}

var reNineNowPath = regexp.MustCompile(`^/([^/]+)/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNineNowPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNineNowPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь 9Now из %s", u)
	}
	apiURL := fmt.Sprintf("https://tv-api.9now.com.au/v2/pages/tv-series/%s/seasons/%s/episodes/%s?device=web", m[1], m[2], m[3])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("9Now API: %w", err)
	}
	return ParseEpisodeJSON(raw, m[3], u.String())
}

type nineNowResp struct {
	Episode struct {
		ID          string  `json:"id"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		DurationMS  float64 `json:"duration"`
		Image       struct {
			Sizes struct {
				W1280 string `json:"w1280"`
			} `json:"sizes"`
		} `json:"image"`
		Video struct {
			ReferenceID string `json:"referenceId"`
			StreamURL   string `json:"streamUrl"`
		} `json:"video"`
	} `json:"episode"`
}

// ParseEpisodeJSON разбирает JSON tv-api.9now.com.au.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r nineNowResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON 9Now: %w", err)
	}
	ep := r.Episode
	id := ep.ID
	if id == "" {
		id = fallbackID
	}
	streamURL := ep.Video.StreamURL
	if streamURL == "" && ep.Video.ReferenceID != "" {
		streamURL = "https://edge.api.brightcove.com/playback/v1/accounts/4460760524001/videos/ref:" + ep.Video.ReferenceID
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток 9Now %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Name,
		Description: ep.Description,
		Duration:    ep.DurationMS / 1000.0,
		Thumbnail:   ep.Image.Sizes.W1280,
		Uploader:    "9Now",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ninenow",
		Formats: []model.Format{{
			ID: "hls", URL: streamURL, ManifestURL: streamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
