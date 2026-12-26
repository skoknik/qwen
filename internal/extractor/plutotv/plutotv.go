// Package plutotv — экстрактор Pluto TV pluto.tv (1-to-1 аналог yt_dlp/extractor/plutotv.py).
package plutotv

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

func (e *Extractor) Name() string { return "plutotv" }

func (e *Extractor) Domains() []string {
	return []string{"pluto.tv", "www.pluto.tv"}
}

var rePlutoID = regexp.MustCompile(`/(?:movies|series/[^/]+/episode|on-demand/movies)/([a-f0-9]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePlutoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePlutoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID PlutoTV из %s", u)
	}
	id := m[1]
	apiURL := "https://service-vod.clusters.pluto.tv/v4/vod/items?ids=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("PlutoTV VOD API: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type plutoVOD struct {
	Items []struct {
		ID          string `json:"_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Stitched    struct {
			Path string `json:"path"`
		} `json:"stitched"`
	} `json:"items"`
}

// ParseVODJSON разбирает JSON Pluto TV VOD API v4.
func ParseVODJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v plutoVOD
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON PlutoTV: %w", err)
	}
	if len(v.Items) == 0 {
		return nil, fmt.Errorf("видео PlutoTV %s не найдено", id)
	}
	it := v.Items[0]
	dur := it.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	streamURL := it.Stitched.Path
	if streamURL != "" && streamURL[0] == '/' {
		streamURL = "https://cfd-v4-service-stitcher-dash-use1-1.prd.pluto.tv" + streamURL
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток PlutoTV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       it.Name,
		Description: it.Description,
		Duration:    dur,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "plutotv",
		Formats: []model.Format{{
			ID:       "pluto-hls",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
