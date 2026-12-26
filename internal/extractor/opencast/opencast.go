// Package opencast — экстрактор Opencast (1-to-1 аналог yt_dlp/extractor/opencast.py).
package opencast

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

func (e *Extractor) Name() string { return "opencast" }

func (e *Extractor) Domains() []string {
	return []string{"opencast.org", "stable.opencast.org", "video.ethz.ch"}
}

var reOpencastID = regexp.MustCompile(`id=([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOpencastID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOpencastID.FindStringSubmatch(u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Opencast из %s", u)
	}
	id := m[1]
	apiURL := fmt.Sprintf("https://%s/search/episode.json?id=%s", u.Host, id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Opencast API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type opencastResp struct {
	SearchResults struct {
		Result struct {
			ID           string `json:"id"`
			Title        string `json:"dcTitle"`
			Creator      string `json:"dcCreator"`
			Mediapackage struct {
				DurationMS float64 `json:"duration"`
				Media      struct {
					Track []struct {
						ID       string `json:"id"`
						URL      string `json:"url"`
						Mimetype string `json:"mimetype"`
					} `json:"track"`
				} `json:"media"`
			} `json:"mediapackage"`
		} `json:"result"`
	} `json:"search-results"`
}

// ParseEpisodeJSON разбирает episode.json Opencast.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp opencastResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Opencast: %w", err)
	}
	r := resp.SearchResults.Result
	id := r.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Title,
		Uploader:   r.Creator,
		Duration:   r.Mediapackage.DurationMS / 1000.0,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "opencast",
	}
	for i, tr := range r.Mediapackage.Media.Track {
		if tr.URL == "" {
			continue
		}
		fid := tr.ID
		if fid == "" {
			fid = fmt.Sprintf("track-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      tr.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Opencast %s не найдены", id)
	}
	return info, nil
}
